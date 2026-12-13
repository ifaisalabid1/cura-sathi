// Package web turns HTTP requests into calls to the services.
package web

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"
)

// Config holds the settings the web layer needs.
type Config struct {
	Production bool
	ImagesURL  string // Images may load from here as well as from the site.
}

// NewHandler returns the handler for every request, wrapped in the middleware
// that identifies, logs, protects and limits it.
func NewHandler(logger *slog.Logger, pool *pgxpool.Pool, cfg Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.Handle("GET /readyz", handleReady(logger, pool))

	// A loose limit for everything. Sign-in and the enquiry form get tighter
	// ones of their own.
	visitors := newRateLimiter(rate.Every(time.Second/30), 120)

	// Each layer wraps the one before, so a request passes through them from
	// the last to the first.
	handler := http.NewCrossOriginProtection().Handler(mux)
	handler = limitBody(logger, handler)
	handler = visitors.wrap(handler)
	handler = secureHeaders(cfg, handler)
	handler = recoverPanics(logger, handler)
	handler = logRequests(logger, handler)
	handler = withRequestInfo(handler)

	return handler
}
