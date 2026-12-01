package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"shopbot/pkg/httpx"
)

type ctxKey struct{}

// UserFrom returns the authenticated user put into ctx by Middleware.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok
}

type Options struct {
	BotToken  string
	MaxAge    time.Duration
	DevAuth   bool
	DevUserID int64
}

// Middleware authenticates requests with the header
// "Authorization: tma <initData>" sent by the Mini App.
func Middleware(log *slog.Logger, opts Options) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "tma "))

			if opts.DevAuth && (raw == "" || raw == "dev") {
				u := User{ID: opts.DevUserID, FirstName: "Тестовый", LastName: "Покупатель", Username: "dev_buyer", AllowsWriteToPM: true}
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
				return
			}

			data, err := Validate(raw, opts.BotToken, opts.MaxAge, time.Now())
			if err != nil {
				if !errors.Is(err, ErrMissing) {
					log.Warn("init data rejected", "err", err, "remote", r.RemoteAddr)
				}
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "откройте магазин через Telegram")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, data.User)))
		})
	}
}
