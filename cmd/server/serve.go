package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/assets"
	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/config"
	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/email"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/search"
	"github.com/ifaisalabid1/cura-sathi/internal/turnstile"
	"github.com/ifaisalabid1/cura-sathi/internal/web"
)

const (
	shutdownTimeout = 15 * time.Second
	cleanupInterval = time.Hour
	emailInterval   = 10 * time.Second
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

	storage := newMediaService(a)

	enquiries := enquiry.NewService(a.pool, storage, enquiry.Config{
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

	files, err := assets.Load()
	if err != nil {
		return err
	}

	// Every widget is shown on the site itself, so Cloudflare must report the
	// site's own host. BASE_URL was checked when the config loaded.
	site, err := url.Parse(a.cfg.BaseURL)
	if err != nil {
		return err
	}

	handler := web.NewHandler(logger, a.pool, web.Config{
		Production:       a.cfg.Env == config.Production,
		BaseURL:          a.cfg.BaseURL,
		ImagesURL:        a.cfg.Storage.ImagesURL,
		Assets:           files,
		TurnstileSiteKey: a.cfg.Turnstile.SiteKey,
	}, web.Services{
		Auth:      users,
		Enquiries: enquiries,
		Media:     storage,
		Catalog:   catalog.NewService(a.pool),
		Content:   content.NewService(a.pool),
		Search:    search.NewService(a.pool),
		Turnstile: turnstile.New(turnstile.Config{
			SecretKey:     a.cfg.Turnstile.SecretKey,
			Hostname:      site.Hostname(),
			AllowTestKeys: a.cfg.Env != config.Production,
		}),
	})

	srv := &http.Server{
		Addr:              a.cfg.HTTPAddr,
		Handler:           handler,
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
