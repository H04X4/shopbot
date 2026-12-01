package config

import (
	"errors"
	"strings"
	"time"

	"shopbot/pkg/env"
)

type Config struct {
	HTTPAddr      string
	BotToken      string
	CatalogURL    string
	OrderURL      string
	BotURL        string // bot internal API: admins, admin chat, settings
	ImporterURL   string // product import from other stores
	InternalToken string
	AdminIDs      []int64 // owners: always have access to the admin panel
	ShopName      string
	StaticDir     string // serve the built Mini App from here (optional)
	AuthMaxAge    time.Duration
	CORSOrigins   []string

	// DevAuth lets the Mini App work in a regular browser without Telegram.
	// Never enable it in production.
	DevAuth   bool
	DevUserID int64
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:      env.String("HTTP_ADDR", ":8080"),
		BotToken:      env.String("BOT_TOKEN", ""),
		CatalogURL:    env.String("CATALOG_URL", "http://localhost:8081"),
		OrderURL:      env.String("ORDER_URL", "http://localhost:8082"),
		BotURL:        env.String("BOT_URL", "http://localhost:8083"),
		ImporterURL:   env.String("IMPORTER_URL", "http://localhost:8084"),
		AdminIDs:      env.Int64List("ADMIN_IDS"),
		ShopName:      env.String("SHOP_NAME", "Магазин"),
		StaticDir:     env.String("STATIC_DIR", ""),
		InternalToken: env.String("INTERNAL_TOKEN", ""),
		AuthMaxAge:    env.Duration("AUTH_MAX_AGE", 24*time.Hour),
		DevAuth:       env.Bool("DEV_AUTH", false),
		DevUserID:     env.Int64("DEV_USER_ID", 100000001),
	}
	if raw := env.String("CORS_ORIGINS", ""); raw != "" {
		for _, o := range strings.Split(raw, ",") {
			if o = strings.TrimSpace(o); o != "" {
				cfg.CORSOrigins = append(cfg.CORSOrigins, o)
			}
		}
	}
	if cfg.BotToken == "" && !cfg.DevAuth {
		return cfg, errors.New("env BOT_TOKEN is required (or set DEV_AUTH=true for local development)")
	}
	return cfg, nil
}
