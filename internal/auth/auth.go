// Package auth manages staff accounts, their credentials and signing in.
package auth

import (
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

var (
	// ErrInvalidSetupLink means a setup link is unknown, used, expired or
	// replaced by a newer one.
	ErrInvalidSetupLink = errors.New("setup link is not valid")
	// ErrLastAdmin means the change would leave nobody able to manage the site.
	ErrLastAdmin = errors.New("at least one admin must stay enabled")
)

// Service manages staff accounts and signs people in.
type Service struct {
	pool      *pgxpool.Pool
	queries   *db.Queries
	secrets   secretBox
	passwords passwordHasher
	decoyHash string // Checked when there is no account, to take the same time.
}

// NewService returns a Service that protects TOTP secrets with encryptionKey,
// which must be 32 bytes long.
func NewService(pool *pgxpool.Pool, encryptionKey []byte) (*Service, error) {
	secrets, err := newSecretBox(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create secret box: %w", err)
	}

	return &Service{
		pool:      pool,
		queries:   db.New(pool),
		secrets:   secrets,
		passwords: newPasswordHasher(),
		decoyHash: hashPassword(rand.Text()),
	}, nil
}
