// Command server runs the Cura Sathi web application.
//
// Usage:
//
//	server                 start the web server
//	server migrate up      apply pending migrations
//	server migrate down    roll back the most recent migration
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"github.com/ifaisalabid1/cura-sathi/internal/config"
	"github.com/ifaisalabid1/cura-sathi/internal/database"
)

var errUsage = errors.New("usage: server [migrate up|down]")

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	// Reject bad arguments before touching config or the database.
	isServe := len(args) == 0
	isUp := slices.Equal(args, []string{"migrate", "up"})
	isDown := slices.Equal(args, []string{"migrate", "down"})

	if !isServe && !isUp && !isDown {
		return errUsage
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := newLogger(os.Stdout, cfg)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	switch {
	case isUp:
		return database.MigrateUp(ctx, pool, logger)
	case isDown:
		return database.MigrateDown(ctx, pool, logger)
	default:
		return serve(ctx, cfg, logger, pool)
	}
}

func newLogger(w io.Writer, cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}

	if cfg.Env == config.Production {
		return slog.New(slog.NewJSONHandler(w, opts))
	}

	return slog.New(slog.NewTextHandler(w, opts))
}
