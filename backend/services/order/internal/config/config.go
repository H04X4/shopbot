package config

import (
	"time"

	"shopbot/pkg/env"
)

type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	NatsURL         string
	CatalogURL      string
	InternalToken   string
	PaymentTTL      time.Duration // time the client has to pay after receiving requisites
	MaxActiveOrders int           // per customer, protects from spam
	ExpiryInterval  time.Duration
	OutboxInterval  time.Duration
	Location        *time.Location
}

func Load() (Config, error) {
	dsn, err := env.Required("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}
	loc, err := time.LoadLocation(env.String("TIMEZONE", "Europe/Moscow"))
	if err != nil {
		return Config{}, err
	}
	return Config{
		Location:        loc,
		HTTPAddr:        env.String("HTTP_ADDR", ":8082"),
		DatabaseURL:     dsn,
		NatsURL:         env.String("NATS_URL", "nats://localhost:4222"),
		CatalogURL:      env.String("CATALOG_URL", "http://localhost:8081"),
		InternalToken:   env.String("INTERNAL_TOKEN", ""),
		PaymentTTL:      env.Duration("PAYMENT_TTL", 15*time.Minute),
		MaxActiveOrders: env.Int("MAX_ACTIVE_ORDERS", 5),
		ExpiryInterval:  env.Duration("EXPIRY_INTERVAL", 15*time.Second),
		OutboxInterval:  env.Duration("OUTBOX_INTERVAL", 300*time.Millisecond),
	}, nil
}
