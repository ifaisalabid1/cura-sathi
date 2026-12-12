package main

import (
	"context"
	"log/slog"
	"time"
)

// runEvery calls job now and then at every interval until ctx is cancelled. A
// failed run is logged and tried again at the next interval.
func runEvery(
	ctx context.Context, logger *slog.Logger, name string, interval time.Duration,
	job func(ctx context.Context) error,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := job(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "background job failed", "job", name, "error", err)
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}
