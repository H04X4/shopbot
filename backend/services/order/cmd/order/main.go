// Command order owns the order lifecycle and publishes order events.
package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	_ "time/tzdata" // embed time zones: the runtime image has none

	"shopbot/order/internal/catalogclient"
	"shopbot/order/internal/config"
	"shopbot/order/internal/outbox"
	"shopbot/order/internal/repository"
	"shopbot/order/internal/service"
	"shopbot/order/internal/transport/httpapi"
	"shopbot/order/internal/worker"
	"shopbot/order/migrations"
	"shopbot/pkg/events"
	"shopbot/pkg/httpx"
	"shopbot/pkg/logger"
	"shopbot/pkg/postgres"
)

func main() {
	log := logger.New("order")

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, log, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, log, pool, migrations.FS); err != nil {
		log.Error("migrations", "err", err)
		os.Exit(1)
	}

	bus, err := events.Connect(ctx, log, cfg.NatsURL, "order-service")
	if err != nil {
		log.Error("nats", "err", err)
		os.Exit(1)
	}
	defer bus.Close()
	if err := bus.EnsureOrdersStream(ctx); err != nil {
		log.Error("nats stream", "err", err)
		os.Exit(1)
	}

	svc := service.New(log, repository.NewPostgres(pool), catalogclient.New(cfg.CatalogURL, cfg.InternalToken), service.Options{
		PaymentTTL:      cfg.PaymentTTL,
		MaxActiveOrders: cfg.MaxActiveOrders,
		Location:        cfg.Location,
	})

	var wg sync.WaitGroup
	wg.Go(func() { outbox.NewRelay(log, pool, bus, cfg.OutboxInterval).Run(ctx) })
	wg.Go(func() { worker.RunExpiry(ctx, log, svc, cfg.ExpiryInterval) })

	handler := httpx.Chain(httpapi.New(log, svc).Routes(),
		httpx.Recover(log),
		httpx.Logging(log),
		httpx.InternalAuth(cfg.InternalToken),
	)
	if err := httpx.Serve(ctx, log, cfg.HTTPAddr, handler); err != nil {
		log.Error("http server", "err", err)
		stop()
	}
	wg.Wait()
}
