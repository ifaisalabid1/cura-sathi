// Package config loads and validates application settings from the environment.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Environment is the deployment environment the application runs in.
type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

// Config holds every setting the application reads at startup.
type Config struct {
	Env           Environment
	HTTPAddr      string
	LogLevel      slog.Level
	DatabaseURL   string
	BaseURL       string // Without a trailing slash.
	EncryptionKey []byte
	SMTP          SMTP
	EnquiryEmail  string // Receives an alert for every new enquiry.
}

// SMTP holds the settings of the mail server.
type SMTP struct {
	Host     string
	Port     int
	Username string // Empty for a server without a login.
	Password string
	From     string // Such as "Cura Sathi <hello@example.com>".
}

// Load reads the environment and reports all invalid settings at once.
func Load() (Config, error) {
	var errs []error

	cfg := Config{
		Env:         Environment(getEnv("APP_ENV", string(Development))),
		HTTPAddr:    getEnv("HTTP_ADDR", "127.0.0.1:8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		SMTP: SMTP{
			Host:     os.Getenv("SMTP_HOST"),
			Username: os.Getenv("SMTP_USERNAME"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     os.Getenv("SMTP_FROM"),
		},
		EnquiryEmail: os.Getenv("ENQUIRY_EMAIL"),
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

	var err error

	if cfg.BaseURL, err = parseBaseURL(os.Getenv("BASE_URL"), cfg.Env); err != nil {
		errs = append(errs, fmt.Errorf("BASE_URL: %w", err))
	}

	if cfg.EncryptionKey, err = parseKey(os.Getenv("ENCRYPTION_KEY")); err != nil {
		errs = append(errs, fmt.Errorf("ENCRYPTION_KEY: %w", err))
	}

	if cfg.SMTP.Host == "" {
		errs = append(errs, errors.New("SMTP_HOST: is required"))
	}

	if cfg.SMTP.Port, err = strconv.Atoi(getEnv("SMTP_PORT", "587")); err != nil {
		errs = append(errs, errors.New("SMTP_PORT: must be a number"))
	}

	if _, err := mail.ParseAddress(cfg.SMTP.From); err != nil {
		errs = append(errs, errors.New(`SMTP_FROM: must be an address, such as "Cura Sathi <hello@example.com>"`))
	}

	if _, err := mail.ParseAddress(cfg.EnquiryEmail); err != nil {
		errs = append(errs, errors.New("ENQUIRY_EMAIL: must be an email address"))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func parseBaseURL(value string, env Environment) (string, error) {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("must be a full address, such as https://example.com")
	}

	if strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", errors.New("must contain only the scheme and host")
	}

	if env == Production && u.Scheme != "https" {
		return "", errors.New("must use https in production")
	}

	return u.Scheme + "://" + u.Host, nil
}

// parseKey never repeats value in an error, because it is a secret.
func parseKey(value string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(key) != 32 {
		return nil, errors.New("must be 32 random bytes in base64, from: openssl rand -base64 32")
	}

	return key, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
