// Package catalog manages the medical directory: cities, specialties,
// treatments, accreditations, hospitals and doctors.
package catalog

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

// Service reads and writes catalog records.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

// NewService returns a Service backed by pool.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, queries: db.New(pool)}
}
