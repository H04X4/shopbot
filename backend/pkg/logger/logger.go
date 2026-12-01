// Package logger builds the structured slog logger shared by all services.
package logger

import (
	"log/slog"
	"os"
	"strings"
)

// New returns a logger tagged with the service name.
// LOG_FORMAT=json switches to JSON output, LOG_LEVEL=debug enables debug logs.
func New(service string) *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}
	var h slog.Handler
	if strings.EqualFold(os.Getenv("LOG_FORMAT"), "json") {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}

	log := slog.New(h).With("service", service)
	slog.SetDefault(log)
	return log
}
