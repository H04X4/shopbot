// Command importer copies products from other stores into the catalog.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"shopbot/importer/internal/catalogclient"
	"shopbot/importer/internal/config"
	"shopbot/importer/internal/devon"
	"shopbot/importer/internal/letu"
	"shopbot/importer/internal/mvideo"
	"shopbot/importer/internal/service"
	"shopbot/importer/internal/transport/httpapi"
	"shopbot/pkg/httpx"
	"shopbot/pkg/logger"
)

func main() {
	log := logger.New("importer")
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	svc := service.New(log,
		catalogclient.New(cfg.CatalogURL, cfg.InternalToken),
		mvideo.New(cfg.MVideoURL, cfg.MVideoImagesURL, cfg.MVideoCookies),
		devon.New(cfg.DevonURL),
		letu.New(cfg.LetuURL),
	)
	handler := httpx.Chain(httpapi.New(log, svc).Routes(),
		httpx.Recover(log),
		httpx.Logging(log),
		httpx.InternalAuth(cfg.InternalToken),
	)
	if err := httpx.Serve(ctx, log, cfg.HTTPAddr, handler); err != nil {
		log.Error("http server", "err", err)
		os.Exit(1)
	}
}
