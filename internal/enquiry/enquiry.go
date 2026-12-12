// Package enquiry takes patient enquiries and tracks them until they are done.
package enquiry

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

// ErrErased means the personal details are gone, so the enquiry is read-only.
var ErrErased = errors.New("enquiry has been erased")

// Service stores enquiries and their history. It does not check roles; callers
// decide who may do what.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

// NewService returns a Service backed by pool.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, queries: db.New(pool)}
}
