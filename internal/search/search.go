// Package search finds public pages from what a visitor types.
package search

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

// Kind is the type of record a result is.
type Kind string

// The kinds of record a search can find.
const (
	Specialty Kind = "specialty"
	Treatment Kind = "treatment"
	Hospital  Kind = "hospital"
	Doctor    Kind = "doctor"
	Guide     Kind = "guide"
)

// Result is a public record that matched, best match first.
type Result struct {
	Kind                Kind
	Slug, Name, Summary string
}

const (
	minQueryRunes = 2   // Shorter than this means nothing to search for.
	maxQueryRunes = 100 // Longer is cut, so a pasted essay costs little.
	maxResults    = 30
)

// Service searches the public records.
type Service struct {
	queries *db.Queries
}

// NewService returns a Service backed by pool.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{queries: db.New(pool)}
}

// Clean tidies what a visitor typed: spaces are collapsed and anything past
// the length limit is cut. It reports whether what remains is long enough to
// search for.
func Clean(query string) (string, bool) {
	query = strings.Join(strings.Fields(query), " ")

	if utf8.RuneCountInString(query) > maxQueryRunes {
		query = strings.TrimSpace(string([]rune(query)[:maxQueryRunes]))
	}

	return query, utf8.RuneCountInString(query) >= minQueryRunes
}

// Search returns the public records that best match query, best first. A
// query too short to mean anything finds nothing, without asking the database.
func (s *Service) Search(ctx context.Context, query string) ([]Result, error) {
	query, ok := Clean(query)
	if !ok {
		return nil, nil
	}

	rows, err := s.queries.SearchPublished(ctx, db.SearchPublishedParams{
		Query:      query,
		MaxResults: maxResults,
	})
	// What visitors type may describe their health, so it stays out of the
	// error, and so out of the logs.
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	results := make([]Result, 0, len(rows))
	for _, row := range rows {
		results = append(results, Result{
			Kind:    Kind(row.Kind),
			Slug:    row.Slug,
			Name:    row.Name,
			Summary: row.Summary,
		})
	}

	return results, nil
}
