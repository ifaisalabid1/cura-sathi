// Package catalog manages the medical directory: cities, specialties,
// treatments, accreditations, hospitals and doctors.
package catalog

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/richtext"
	"github.com/ifaisalabid1/cura-sathi/internal/slug"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

var (
	// ErrNotFound means the record does not exist or is not visible.
	ErrNotFound = errors.New("catalog: not found")
	// ErrInUse means other records still depend on the one being deleted.
	ErrInUse = errors.New("catalog: still in use")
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

// inTx runs fn in a transaction that is rolled back if fn returns an error.
func (s *Service) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(s.queries.WithTx(tx))
	})
}

// Page holds the editable fields shared by every catalog page.
type Page struct {
	Name           string
	Slug           string // Generated from Name when empty.
	Summary        string
	BodyHTML       string
	SEOTitle       string
	SEODescription string
}

// clean normalises the page and records any problems in errs.
func (p Page) clean(errs validation.Errors) Page {
	p.Name, p.Slug = cleanNameAndSlug(p.Name, p.Slug, errs)
	p.Summary = strings.TrimSpace(p.Summary)
	p.BodyHTML = richtext.Sanitize(p.BodyHTML)
	p.SEOTitle = strings.TrimSpace(p.SEOTitle)
	p.SEODescription = strings.TrimSpace(p.SEODescription)

	errs.MaxLength("summary", p.Summary, 300)
	errs.MaxLength("seo_title", p.SEOTitle, 100)
	errs.MaxLength("seo_description", p.SEODescription, 200)

	return p
}

// cleanNameAndSlug normalises both values, generating the slug when it is empty.
func cleanNameAndSlug(name, rawSlug string, errs validation.Errors) (cleanName, cleanSlug string) {
	cleanName = collapseSpaces(name)

	if strings.TrimSpace(rawSlug) == "" {
		rawSlug = cleanName
	}

	cleanSlug = slug.Make(rawSlug)

	errs.Required("name", cleanName)
	errs.MaxLength("name", cleanName, 120)
	errs.MaxLength("slug", cleanSlug, 120)

	if cleanName != "" && cleanSlug == "" {
		errs.Add("slug", "must contain at least one letter or number")
	}

	return cleanName, cleanSlug
}

// collapseSpaces trims s and reduces every run of whitespace to one space.
func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// translate turns database errors into errors callers can act on.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return err
	}

	constraint := pgErr.ConstraintName

	switch {
	case strings.HasSuffix(constraint, "_slug_key"):
		return validation.Errors{"slug": "is already in use"}
	case strings.HasSuffix(constraint, "_publishable"):
		return validation.Errors{"published": "needs a summary and page text"}
	case constraint == "cities_name_state_key":
		return validation.Errors{"name": "already exists in this state"}
	case constraint == "hospitals_city_id_name_key":
		return validation.Errors{"name": "already exists in this city"}
	case strings.HasSuffix(constraint, "_name_key"):
		return validation.Errors{"name": "is already in use"}
	case strings.HasSuffix(constraint, "_specialty_id_fkey"):
		return validation.Errors{"specialty_id": "does not exist"}
	case constraint == "hospitals_city_id_fkey":
		return validation.Errors{"city_id": "does not exist"}
	case constraint == "hospital_accreditations_accreditation_id_fkey":
		return validation.Errors{"accreditation_ids": "include one that does not exist"}
	case constraint == "doctor_hospitals_hospital_id_fkey":
		return validation.Errors{"hospital_ids": "include one that does not exist"}
	case strings.HasSuffix(constraint, "_treatment_id_fkey"):
		return validation.Errors{"treatment_ids": "include one that does not exist"}
	default:
		return err
	}
}

// translateDelete is translate for deletes, where a foreign key failure means
// the record is still referenced.
func translateDelete(rows int64, err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		// 23001 restrict_violation, 23503 foreign_key_violation.
		if pgErr.Code == "23001" || pgErr.Code == "23503" {
			return ErrInUse
		}
	}

	if err == nil && rows == 0 {
		return ErrNotFound
	}

	return err
}
