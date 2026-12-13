package catalog

import (
	"context"
	"fmt"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// CreateSpecialty saves a new draft specialty.
func (s *Service) CreateSpecialty(ctx context.Context, in page.Page) (db.Specialty, error) {
	errs := validation.Errors{}
	in = in.Clean(errs)

	if err := errs.Err(); err != nil {
		return db.Specialty{}, err
	}

	specialty, err := s.queries.CreateSpecialty(ctx, db.CreateSpecialtyParams{
		Slug:           in.Slug,
		Name:           in.Name,
		Summary:        in.Summary,
		BodyHTML:       in.BodyHTML,
		SEOTitle:       in.SEOTitle,
		SEODescription: in.SEODescription,
		ImageID:        in.ImageID,
	})
	if err != nil {
		return db.Specialty{}, fmt.Errorf("create specialty: %w", database.TranslateError(err))
	}

	return specialty, nil
}

// UpdateSpecialty replaces every editable field of a specialty.
func (s *Service) UpdateSpecialty(ctx context.Context, id int64, in page.Page) (db.Specialty, error) {
	errs := validation.Errors{}
	in = in.Clean(errs)

	if err := errs.Err(); err != nil {
		return db.Specialty{}, err
	}

	specialty, err := s.queries.UpdateSpecialty(ctx, db.UpdateSpecialtyParams{
		ID:             id,
		Slug:           in.Slug,
		Name:           in.Name,
		Summary:        in.Summary,
		BodyHTML:       in.BodyHTML,
		SEOTitle:       in.SEOTitle,
		SEODescription: in.SEODescription,
		ImageID:        in.ImageID,
	})
	if err != nil {
		return db.Specialty{}, fmt.Errorf("update specialty %d: %w", id, database.TranslateError(err))
	}

	return specialty, nil
}

// PublishSpecialty makes a specialty public. It needs a summary and page text.
func (s *Service) PublishSpecialty(ctx context.Context, id int64) (db.Specialty, error) {
	specialty, err := s.queries.PublishSpecialty(ctx, id)
	if err != nil {
		return db.Specialty{}, fmt.Errorf("publish specialty %d: %w", id, database.TranslateError(err))
	}

	return specialty, nil
}

// UnpublishSpecialty returns a specialty to draft, which also hides its
// treatments and doctors.
func (s *Service) UnpublishSpecialty(ctx context.Context, id int64) (db.Specialty, error) {
	specialty, err := s.queries.UnpublishSpecialty(ctx, id)
	if err != nil {
		return db.Specialty{}, fmt.Errorf("unpublish specialty %d: %w", id, database.TranslateError(err))
	}

	return specialty, nil
}

// DeleteSpecialty removes a specialty, or returns database.ErrInUse if it has
// treatments or doctors.
func (s *Service) DeleteSpecialty(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteSpecialty(ctx, id)); err != nil {
		return fmt.Errorf("delete specialty %d: %w", id, err)
	}

	return nil
}

// Specialty returns a specialty by ID, including drafts.
func (s *Service) Specialty(ctx context.Context, id int64) (db.Specialty, error) {
	specialty, err := s.queries.GetSpecialty(ctx, id)
	if err != nil {
		return db.Specialty{}, fmt.Errorf("get specialty %d: %w", id, database.TranslateError(err))
	}

	return specialty, nil
}

// Specialties lists every specialty, including drafts.
func (s *Service) Specialties(ctx context.Context) ([]db.ListSpecialtiesRow, error) {
	specialties, err := s.queries.ListSpecialties(ctx)
	if err != nil {
		return nil, fmt.Errorf("list specialties: %w", err)
	}

	return specialties, nil
}

// PublishedSpecialty returns a public specialty by its current or a former slug.
// Redirect when the returned Slug differs from the one asked for.
func (s *Service) PublishedSpecialty(ctx context.Context, slug string) (db.GetPublishedSpecialtyBySlugRow, error) {
	specialty, err := s.queries.GetPublishedSpecialtyBySlug(ctx, slug)
	if err != nil {
		return db.GetPublishedSpecialtyBySlugRow{}, fmt.Errorf("get published specialty %q: %w", slug, database.TranslateError(err))
	}

	return specialty, nil
}

// PublishedSpecialties lists the public specialties.
func (s *Service) PublishedSpecialties(ctx context.Context) ([]db.ListPublishedSpecialtiesRow, error) {
	specialties, err := s.queries.ListPublishedSpecialties(ctx)
	if err != nil {
		return nil, fmt.Errorf("list published specialties: %w", err)
	}

	return specialties, nil
}
