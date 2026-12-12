// Package content manages articles, static pages and FAQs.
package content

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

// Service reads and writes editorial content.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

// NewService returns a Service backed by pool.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, queries: db.New(pool)}
}
