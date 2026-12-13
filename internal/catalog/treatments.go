package catalog

import (
	"context"
	"fmt"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// TreatmentInput holds the editable fields of a treatment.
type TreatmentInput struct {
	page.Page

	SpecialtyID int64
}

func (in TreatmentInput) clean() (TreatmentInput, error) {
	errs := validation.Errors{}
	in.Page = in.Clean(errs)

	if in.SpecialtyID <= 0 {
		errs.Add("specialty_id", "is required")
	}

	return in, errs.Err()
}

// CreateTreatment saves a new draft treatment.
func (s *Service) CreateTreatment(ctx context.Context, in TreatmentInput) (db.Treatment, error) {
	in, err := in.clean()
	if err != nil {
		return db.Treatment{}, err
	}

	treatment, err := s.queries.CreateTreatment(ctx, db.CreateTreatmentParams{
		SpecialtyID:    in.SpecialtyID,
		Slug:           in.Slug,
		Name:           in.Name,
		Summary:        in.Summary,
		BodyHTML:       in.BodyHTML,
		SEOTitle:       in.SEOTitle,
		SEODescription: in.SEODescription,
		ImageID:        in.ImageID,
	})
	if err != nil {
		return db.Treatment{}, fmt.Errorf("create treatment: %w", database.TranslateError(err))
	}

	return treatment, nil
}

// UpdateTreatment replaces every editable field of a treatment.
func (s *Service) UpdateTreatment(ctx context.Context, id int64, in TreatmentInput) (db.Treatment, error) {
	in, err := in.clean()
	if err != nil {
		return db.Treatment{}, err
	}

	treatment, err := s.queries.UpdateTreatment(ctx, db.UpdateTreatmentParams{
		ID:             id,
		SpecialtyID:    in.SpecialtyID,
		Slug:           in.Slug,
		Name:           in.Name,
		Summary:        in.Summary,
		BodyHTML:       in.BodyHTML,
		SEOTitle:       in.SEOTitle,
		SEODescription: in.SEODescription,
		ImageID:        in.ImageID,
	})
	if err != nil {
		return db.Treatment{}, fmt.Errorf("update treatment %d: %w", id, database.TranslateError(err))
	}

	return treatment, nil
}

// PublishTreatment makes a treatment public once its specialty is public too.
// It needs a summary and page text.
func (s *Service) PublishTreatment(ctx context.Context, id int64) (db.Treatment, error) {
	treatment, err := s.queries.PublishTreatment(ctx, id)
	if err != nil {
		return db.Treatment{}, fmt.Errorf("publish treatment %d: %w", id, database.TranslateError(err))
	}

	return treatment, nil
}

// UnpublishTreatment returns a treatment to draft.
func (s *Service) UnpublishTreatment(ctx context.Context, id int64) (db.Treatment, error) {
	treatment, err := s.queries.UnpublishTreatment(ctx, id)
	if err != nil {
		return db.Treatment{}, fmt.Errorf("unpublish treatment %d: %w", id, database.TranslateError(err))
	}

	return treatment, nil
}

// DeleteTreatment removes a treatment, or returns database.ErrInUse if records refer to it.
func (s *Service) DeleteTreatment(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteTreatment(ctx, id)); err != nil {
		return fmt.Errorf("delete treatment %d: %w", id, err)
	}

	return nil
}

// Treatment returns a treatment by ID, including drafts.
func (s *Service) Treatment(ctx context.Context, id int64) (db.Treatment, error) {
	treatment, err := s.queries.GetTreatment(ctx, id)
	if err != nil {
		return db.Treatment{}, fmt.Errorf("get treatment %d: %w", id, database.TranslateError(err))
	}

	return treatment, nil
}

// Treatments lists treatments including drafts. A nil specialtyID lists all.
func (s *Service) Treatments(ctx context.Context, specialtyID *int64) ([]db.ListTreatmentsRow, error) {
	treatments, err := s.queries.ListTreatments(ctx, specialtyID)
	if err != nil {
		return nil, fmt.Errorf("list treatments: %w", err)
	}

	return treatments, nil
}

// PublishedTreatment returns a public treatment by its current or a former slug.
// Redirect when the returned Slug differs from the one asked for.
func (s *Service) PublishedTreatment(ctx context.Context, slug string) (db.GetPublishedTreatmentBySlugRow, error) {
	treatment, err := s.queries.GetPublishedTreatmentBySlug(ctx, slug)
	if err != nil {
		return db.GetPublishedTreatmentBySlugRow{}, fmt.Errorf("get published treatment %q: %w", slug, database.TranslateError(err))
	}

	return treatment, nil
}

// PublishedTreatments lists public treatments. A nil specialtyID lists all.
func (s *Service) PublishedTreatments(ctx context.Context, specialtyID *int64) ([]db.ListPublishedTreatmentsRow, error) {
	treatments, err := s.queries.ListPublishedTreatments(ctx, specialtyID)
	if err != nil {
		return nil, fmt.Errorf("list published treatments: %w", err)
	}

	return treatments, nil
}
