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
	"slices"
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
	Storage       Storage
	Turnstile     Turnstile
}

// SMTP holds the settings of the mail server.
type SMTP struct {
	Host     string
	Port     int
	Username string // Empty for a server without a login.
	Password string
	From     string // Such as "Cura Sathi <hello@example.com>".
}

// Storage holds the settings of the S3-compatible file storage.
type Storage struct {
	Endpoint        string // The S3 API, such as https://<account>.r2.cloudflarestorage.com.
	AccessKeyID     string
	SecretAccessKey string
	ImagesBucket    string
	ImagesURL       string // Where ImagesBucket is served publicly, without a trailing slash.
	ResizeImages    bool   // Serve smaller copies through Cloudflare Images.
	ReportsBucket   string // Private, for patients' medical reports.
}

// Turnstile holds the keys of the Cloudflare Turnstile widget on the enquiry
// form. In development, Cloudflare's test keys stand in for real ones.
type Turnstile struct {
	SiteKey   string // Public: it goes into the page.
	SecretKey string
}

// testSecretKeys are Cloudflare's published test secrets. They pass or fail
// every check whatever the visitor does, so they must never reach production.
var testSecretKeys = []string{
	"1x0000000000000000000000000000000AA",
	"2x0000000000000000000000000000000AA",
	"3x0000000000000000000000000000000AA",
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
		Storage: Storage{
			AccessKeyID:     os.Getenv("STORAGE_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("STORAGE_SECRET_ACCESS_KEY"),
			ImagesBucket:    os.Getenv("STORAGE_IMAGES_BUCKET"),
			ReportsBucket:   os.Getenv("STORAGE_REPORTS_BUCKET"),
		},
		Turnstile: Turnstile{
			SiteKey:   os.Getenv("TURNSTILE_SITE_KEY"),
			SecretKey: os.Getenv("TURNSTILE_SECRET_KEY"),
		},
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

	if cfg.Storage.Endpoint, err = parseURL(os.Getenv("STORAGE_ENDPOINT"), cfg.Env); err != nil {
		errs = append(errs, fmt.Errorf("STORAGE_ENDPOINT: %w", err))
	}

	if cfg.Storage.AccessKeyID == "" || cfg.Storage.SecretAccessKey == "" {
		errs = append(errs, errors.New("STORAGE_ACCESS_KEY_ID and STORAGE_SECRET_ACCESS_KEY: are required"))
	}

	if cfg.Storage.ImagesBucket == "" {
		errs = append(errs, errors.New("STORAGE_IMAGES_BUCKET: is required"))
	}

	if cfg.Storage.ImagesURL, err = parseURL(os.Getenv("STORAGE_IMAGES_URL"), cfg.Env); err != nil {
		errs = append(errs, fmt.Errorf("STORAGE_IMAGES_URL: %w", err))
	}

	if cfg.Storage.ReportsBucket == "" || cfg.Storage.ReportsBucket == cfg.Storage.ImagesBucket {
		errs = append(errs, errors.New("STORAGE_REPORTS_BUCKET: is required and must differ from the images bucket"))
	}

	if cfg.Storage.ResizeImages, err = strconv.ParseBool(getEnv("RESIZE_IMAGES", "false")); err != nil {
		errs = append(errs, errors.New("RESIZE_IMAGES: must be true or false"))
	}

	if cfg.Turnstile.SiteKey == "" || cfg.Turnstile.SecretKey == "" {
		errs = append(errs, errors.New("TURNSTILE_SITE_KEY and TURNSTILE_SECRET_KEY: are required"))
	}

	if cfg.Env == Production && slices.Contains(testSecretKeys, cfg.Turnstile.SecretKey) {
		errs = append(errs, errors.New("TURNSTILE_SECRET_KEY: must not be a Cloudflare test key in production"))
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

// parseURL accepts a full address that may include a path, and returns it
// without a trailing slash.
func parseURL(value string, env Environment) (string, error) {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("must be a full address, such as https://example.com")
	}

	if u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", errors.New("must not contain a query, fragment or login")
	}

	if env == Production && u.Scheme != "https" {
		return "", errors.New("must use https in production")
	}

	return strings.TrimRight(u.String(), "/"), nil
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
