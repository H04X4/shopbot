// Command gateway is the public API for the Telegram Mini App: it validates
// Telegram init data and routes requests to the internal services.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"shopbot/gateway/internal/auth"
	"shopbot/gateway/internal/clients"
	"shopbot/gateway/internal/config"
	"shopbot/gateway/internal/transport/httpapi"
	"shopbot/pkg/httpx"
	"shopbot/pkg/logger"
)

func main() {
	log := logger.New("gateway")

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}
	if cfg.DevAuth {
		log.Warn("DEV_AUTH is enabled: requests without Telegram init data are accepted as a test user")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	authMW := auth.Middleware(log, auth.Options{
		BotToken:  cfg.BotToken,
		MaxAge:    cfg.AuthMaxAge,
		DevAuth:   cfg.DevAuth,
		DevUserID: cfg.DevUserID,
	})
	h := httpapi.New(log, httpapi.Deps{
		Catalog:       clients.NewCatalog(cfg.CatalogURL, cfg.InternalToken),
		Orders:        clients.NewOrders(cfg.OrderURL, cfg.InternalToken),
		Bot:           clients.NewBot(cfg.BotURL, cfg.InternalToken),
		Auth:          authMW,
		Owners:        cfg.AdminIDs,
		ShopName:      cfg.ShopName,
		CatalogURL:    cfg.CatalogURL,
		OrderURL:      cfg.OrderURL,
		BotURL:        cfg.BotURL,
		ImporterURL:   cfg.ImporterURL,
		InternalToken: cfg.InternalToken,
		StaticDir:     cfg.StaticDir,
		RecordVisits:  !cfg.DevAuth,
	})

	handler := httpx.Chain(h.Routes(),
		httpx.Recover(log),
		httpx.Logging(log),
		httpapi.CORS(cfg.CORSOrigins),
	)
	if err := httpx.Serve(ctx, log, cfg.HTTPAddr, handler); err != nil {
		log.Error("http server", "err", err)
		os.Exit(1)
	}
}
