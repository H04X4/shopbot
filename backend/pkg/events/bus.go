// Package events wraps NATS JetStream: durable publishing with de-duplication
// and an ordered, at-least-once consumer.
package events

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"shopbot/pkg/contracts"
)

type Bus struct {
	log *slog.Logger
	nc  *nats.Conn
	js  jetstream.JetStream
}

// Connect dials NATS, retrying for up to a minute while the server starts.
func Connect(ctx context.Context, log *slog.Logger, url, name string) (*Bus, error) {
	deadline := time.Now().Add(60 * time.Second)
	for {
		nc, err := nats.Connect(url,
			nats.Name(name),
			nats.MaxReconnects(-1),
			nats.ReconnectWait(2*time.Second),
			nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
				if err != nil {
					log.Warn("nats disconnected", "err", err)
				}
			}),
			nats.ReconnectHandler(func(_ *nats.Conn) { log.Info("nats reconnected") }),
		)
		if err == nil {
			js, err := jetstream.New(nc)
			if err != nil {
				nc.Close()
				return nil, err
			}
			return &Bus{log: log, nc: nc, js: js}, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("nats is not reachable: %w", err)
		}
		log.Warn("waiting for nats", "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func (b *Bus) Close() {
	if b.nc != nil {
		_ = b.nc.Drain()
	}
}

// EnsureOrdersStream creates (or updates) the ORDERS stream.
func (b *Bus) EnsureOrdersStream(ctx context.Context) error {
	_, err := b.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:       contracts.OrdersStream,
		Subjects:   []string{contracts.OrdersSubjects},
		Storage:    jetstream.FileStorage,
		Retention:  jetstream.LimitsPolicy,
		MaxAge:     14 * 24 * time.Hour,
		Duplicates: 10 * time.Minute,
	})
	if err != nil {
		return fmt.Errorf("ensure stream: %w", err)
	}
	return nil
}

// Publish stores data on subject. msgID makes retries idempotent.
func (b *Bus) Publish(ctx context.Context, subject, msgID string, data []byte) error {
	_, err := b.js.Publish(ctx, subject, data, jetstream.WithMsgID(msgID))
	return err
}

// Handler processes one message. Returning an error schedules a redelivery.
type Handler func(ctx context.Context, subject string, data []byte) error

// ErrPermanent marks failures that must not be retried.
var ErrPermanent = errors.New("permanent failure")

// Consume attaches a durable consumer to the ORDERS stream and blocks until
// ctx is cancelled. Messages are processed strictly one by one so that events
// of one order are always handled in order.
func (b *Bus) Consume(ctx context.Context, durable string, h Handler) error {
	cons, err := b.js.CreateOrUpdateConsumer(ctx, contracts.OrdersStream, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: contracts.OrdersSubjects,
		AckPolicy:     jetstream.AckExplicitPolicy,
		DeliverPolicy: jetstream.DeliverAllPolicy,
		AckWait:       60 * time.Second,
		MaxDeliver:    8,
		MaxAckPending: 1,
	})
	if err != nil {
		return fmt.Errorf("create consumer: %w", err)
	}

	cc, err := cons.Consume(func(msg jetstream.Msg) {
		err := h(ctx, msg.Subject(), msg.Data())
		switch {
		case err == nil:
			_ = msg.Ack()
		case errors.Is(err, ErrPermanent):
			b.log.Error("event dropped", "subject", msg.Subject(), "err", err)
			_ = msg.Term()
		default:
			attempt := uint64(1)
			if md, mdErr := msg.Metadata(); mdErr == nil {
				attempt = md.NumDelivered
			}
			delay := time.Duration(attempt*attempt) * time.Second
			b.log.Warn("event failed, will retry", "subject", msg.Subject(), "attempt", attempt, "delay", delay, "err", err)
			_ = msg.NakWithDelay(delay)
		}
	}, jetstream.ConsumeErrHandler(func(_ jetstream.ConsumeContext, err error) {
		b.log.Warn("consume error", "err", err)
	}))
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	<-ctx.Done()
	cc.Stop()
	return nil
}
