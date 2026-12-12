// Package catalog manages the medical directory: specialties and treatments.
package catalog

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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
	queries *db.Queries
}

// NewService returns a Service that runs its queries on conn.
func NewService(conn db.DBTX) *Service {
	return &Service{queries: db.New(conn)}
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
	p.Name = strings.Join(strings.Fields(p.Name), " ")
	p.Summary = strings.TrimSpace(p.Summary)
	p.BodyHTML = richtext.Sanitize(p.BodyHTML)
	p.SEOTitle = strings.TrimSpace(p.SEOTitle)
	p.SEODescription = strings.TrimSpace(p.SEODescription)

	if strings.TrimSpace(p.Slug) == "" {
		p.Slug = p.Name
	}

	p.Slug = slug.Make(p.Slug)

	errs.Required("name", p.Name)
	errs.MaxLength("name", p.Name, 120)
	errs.MaxLength("slug", p.Slug, 120)
	errs.MaxLength("summary", p.Summary, 300)
	errs.MaxLength("seo_title", p.SEOTitle, 100)
	errs.MaxLength("seo_description", p.SEODescription, 200)

	if p.Name != "" && p.Slug == "" {
		errs.Add("slug", "must contain at least one letter or number")
	}

	return p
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

	switch pgErr.ConstraintName {
	case "specialties_slug_key", "treatments_slug_key":
		return validation.Errors{"slug": "is already in use"}
	case "specialties_name_key", "treatments_name_key":
		return validation.Errors{"name": "is already in use"}
	case "specialties_publishable", "treatments_publishable":
		return validation.Errors{"published": "needs a summary and page text"}
	case "treatments_specialty_id_fkey":
		return validation.Errors{"specialty_id": "does not exist"}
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
