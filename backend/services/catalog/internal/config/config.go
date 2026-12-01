package config

import "shopbot/pkg/env"

type Config struct {
	HTTPAddr      string
	DatabaseURL   string
	InternalToken string
	MediaDir      string // uploaded product photos
}

func Load() (Config, error) {
	dsn, err := env.Required("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}
	return Config{
		HTTPAddr:      env.String("HTTP_ADDR", ":8081"),
		DatabaseURL:   dsn,
		InternalToken: env.String("INTERNAL_TOKEN", ""),
		MediaDir:      env.String("MEDIA_DIR", "./data/media"),
	}, nil
}
