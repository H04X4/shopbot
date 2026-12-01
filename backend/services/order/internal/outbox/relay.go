// Package outbox relays events stored in the outbox table to the message bus.
package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Publisher interface {
	Publish(ctx context.Context, subject, msgID string, data []byte) error
}

type Relay struct {
	log      *slog.Logger
	pool     *pgxpool.Pool
	pub      Publisher
	interval time.Duration
}

func NewRelay(log *slog.Logger, pool *pgxpool.Pool, pub Publisher, interval time.Duration) *Relay {
	return &Relay{log: log, pool: pool, pub: pub, interval: interval}
}

// Run publishes pending events until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	cleanup := time.NewTicker(time.Hour)
	defer cleanup.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			if _, err := r.pool.Exec(ctx,
				`DELETE FROM outbox WHERE published_at < now() - interval '7 days'`); err != nil {
				r.log.Warn("outbox cleanup", "err", err)
			}
		case <-ticker.C:
			if err := r.flush(ctx); err != nil && ctx.Err() == nil {
				r.log.Warn("outbox flush", "err", err)
			}
		}
	}
}

// flush publishes a batch in id order and stops at the first failure so that
// consumers always see events in the order they happened.
func (r *Relay) flush(ctx context.Context) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, event_id::text, subject, payload
			FROM outbox WHERE published_at IS NULL
			ORDER BY id LIMIT 100
			FOR UPDATE SKIP LOCKED`)
		if err != nil {
			return err
		}
		type item struct {
			id      int64
			eventID string
			subject string
			payload []byte
		}
		var batch []item
		for rows.Next() {
			var it item
			if err := rows.Scan(&it.id, &it.eventID, &it.subject, &it.payload); err != nil {
				rows.Close()
				return err
			}
			batch = append(batch, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		for _, it := range batch {
			pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := r.pub.Publish(pubCtx, it.subject, it.eventID, it.payload)
			cancel()
			if err != nil {
				if _, uerr := tx.Exec(ctx,
					`UPDATE outbox SET attempts = attempts + 1, last_error = $2 WHERE id = $1`,
					it.id, err.Error()); uerr != nil {
					return uerr
				}
				return fmt.Errorf("publish %s: %w", it.subject, err)
			}
			if _, err := tx.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = $1`, it.id); err != nil {
				return err
			}
			r.log.Debug("event published", "subject", it.subject, "event_id", it.eventID)
		}
		return nil
	})
}
