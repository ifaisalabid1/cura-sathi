package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/config"
	"github.com/ifaisalabid1/cura-sathi/internal/email"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
)

const (
	shutdownTimeout  = 15 * time.Second
	readinessTimeout = 2 * time.Second
	cleanupInterval  = time.Hour
	emailInterval    = 10 * time.Second
)

func serve(ctx context.Context, a app) error {
	logger := a.logger

	users, err := auth.NewService(a.pool, a.cfg.EncryptionKey)
	if err != nil {
		return err
	}

	emails, err := email.NewService(a.pool, logger, email.Config{
		Host:       a.cfg.SMTP.Host,
		Port:       a.cfg.SMTP.Port,
		Username:   a.cfg.SMTP.Username,
		Password:   a.cfg.SMTP.Password,
		From:       a.cfg.SMTP.From,
		RequireTLS: a.cfg.Env == config.Production,
	})
	if err != nil {
		return fmt.Errorf("set up email: %w", err)
	}

	enquiries := enquiry.NewService(a.pool, newMediaService(a), enquiry.Config{
		AlertEmail: a.cfg.EnquiryEmail,
		BaseURL:    a.cfg.BaseURL,
	})

	// Jobs stop on any return, and the pool is closed only after they have.
	var jobs sync.WaitGroup
	defer jobs.Wait()

	ctx, cancelJobs := context.WithCancel(ctx)
	defer cancelJobs()

	jobs.Go(func() { runEvery(ctx, logger, "auth clean-up", cleanupInterval, users.DeleteExpired) })
	jobs.Go(func() { runEvery(ctx, logger, "email clean-up", cleanupInterval, emails.DeleteOld) })
	jobs.Go(func() { runEvery(ctx, logger, "send emails", emailInterval, emails.SendDue) })
	jobs.Go(func() { runEvery(ctx, logger, "report clean-up", cleanupInterval, enquiries.DeleteExpiredReports) })

	srv := &http.Server{
		Addr:              a.cfg.HTTPAddr,
		Handler:           newRouter(logger, a.pool),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	serveErr := make(chan error, 1)

	go func() {
		logger.Info("server starting", "addr", a.cfg.HTTPAddr, "env", a.cfg.Env)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	logger.Info("server shutting down", "timeout", shutdownTimeout.String())

	// ctx is already cancelled, so the drain period needs its own deadline.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", errors.Join(err, srv.Close()))
	}

	logger.Info("server stopped")

	return nil
}

func newRouter(logger *slog.Logger, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /readyz", handleReady(logger, pool))

	return mux
}

// handleHealth reports that the process is alive.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeStatus(w, http.StatusOK, "ok")
}

// handleReady reports whether the server can reach the database.
func handleReady(logger *slog.Logger, pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			logger.ErrorContext(ctx, "readiness check failed", "error", err)
			writeStatus(w, http.StatusServiceUnavailable, "database unavailable")

			return
		}

		writeStatus(w, http.StatusOK, "ready")
	}
}

func writeStatus(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, message+"\n")
}
