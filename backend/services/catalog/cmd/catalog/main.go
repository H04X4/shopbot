// Command catalog serves categories and products.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"shopbot/catalog/internal/config"
	"shopbot/catalog/internal/media"
	"shopbot/catalog/internal/repository"
	"shopbot/catalog/internal/service"
	"shopbot/catalog/internal/transport/httpapi"
	"shopbot/catalog/migrations"
	"shopbot/pkg/httpx"
	"shopbot/pkg/logger"
	"shopbot/pkg/postgres"
)

func main() {
	log := logger.New("catalog")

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

	mediaStore, err := media.New(cfg.MediaDir)
	if err != nil {
		log.Error("media", "err", err)
		os.Exit(1)
	}

	svc := service.New(repository.NewPostgres(pool))
	h := httpapi.New(log, svc, mediaStore)

	handler := httpx.Chain(h.Routes(),
		httpx.Recover(log),
		httpx.Logging(log),
		httpx.InternalAuth(cfg.InternalToken),
	)

	if err := httpx.Serve(ctx, log, cfg.HTTPAddr, handler); err != nil {
		log.Error("http server", "err", err)
		os.Exit(1)
	}
}
