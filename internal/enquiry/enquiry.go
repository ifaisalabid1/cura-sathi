// Package enquiry takes patient enquiries and tracks them until they are done.
package enquiry

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
)

// ErrErased means the personal details are gone, so the enquiry is read-only.
var ErrErased = errors.New("enquiry has been erased")

// Config holds what the emails about an enquiry need.
type Config struct {
	AlertEmail string // Receives an alert for every new enquiry.
	BaseURL    string
}

// Service stores enquiries and their history. It does not check roles; callers
// decide who may do what.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	files   *media.Service
	cfg     Config
}

// NewService returns a Service backed by pool that keeps report files in files.
func NewService(pool *pgxpool.Pool, files *media.Service, cfg Config) *Service {
	return &Service{pool: pool, queries: db.New(pool), files: files, cfg: cfg}
}
