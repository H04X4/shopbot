// Package worker runs background jobs of the order service.
package worker

import (
	"context"
	"log/slog"
	"time"
)

type Expirer interface {
	ExpireOverdue(ctx context.Context) (int, error)
}

// RunExpiry periodically cancels orders whose payment time is over.
func RunExpiry(ctx context.Context, log *slog.Logger, svc Expirer, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n, err := svc.ExpireOverdue(ctx)
			if err != nil && ctx.Err() == nil {
				log.Warn("expire overdue orders", "err", err)
			}
			if n > 0 {
				log.Info("orders expired", "count", n)
			}
		}
	}
}
