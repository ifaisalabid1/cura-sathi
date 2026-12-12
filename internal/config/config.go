// Package config loads and validates application settings from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
)

// Environment is the deployment environment the application runs in.
type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

// Config holds every setting the application reads at startup.
type Config struct {
	Env         Environment
	HTTPAddr    string
	LogLevel    slog.Level
	DatabaseURL string
}

// Load reads the environment and reports all invalid settings at once.
func Load() (Config, error) {
	var errs []error

	cfg := Config{
		Env:         Environment(getEnv("APP_ENV", string(Development))),
		HTTPAddr:    getEnv("HTTP_ADDR", "127.0.0.1:8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.Env != Development && cfg.Env != Production {
		errs = append(errs, fmt.Errorf("APP_ENV: must be %q or %q, got %q", Development, Production, cfg.Env))
	}

	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		errs = append(errs, fmt.Errorf("HTTP_ADDR: %w", err))
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL: is required"))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
