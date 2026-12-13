package catalog

import (
	"context"
	"fmt"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// AccreditationInput holds the editable fields of an accreditation.
type AccreditationInput struct {
	Name     string // Short form, such as "JCI".
	Slug     string // Generated from Name when empty.
	FullName string // Such as "Joint Commission International".
}

func (in AccreditationInput) clean() (AccreditationInput, error) {
	errs := validation.Errors{}
	in.Name, in.Slug = page.CleanNameAndSlug(in.Name, in.Slug, errs)
	in.FullName = page.CollapseSpaces(in.FullName)

	errs.Required("full_name", in.FullName)
	errs.MaxLength("full_name", in.FullName, 200)

	return in, errs.Err()
}

// CreateAccreditation saves a new accreditation.
func (s *Service) CreateAccreditation(ctx context.Context, in AccreditationInput) (db.Accreditation, error) {
	in, err := in.clean()
	if err != nil {
		return db.Accreditation{}, err
	}

	accreditation, err := s.queries.CreateAccreditation(ctx, db.CreateAccreditationParams{
		Slug:     in.Slug,
		Name:     in.Name,
		FullName: in.FullName,
	})
	if err != nil {
		return db.Accreditation{}, fmt.Errorf("create accreditation: %w", database.TranslateError(err))
	}

	return accreditation, nil
}

// UpdateAccreditation replaces every editable field of an accreditation.
func (s *Service) UpdateAccreditation(ctx context.Context, id int64, in AccreditationInput) (db.Accreditation, error) {
	in, err := in.clean()
	if err != nil {
		return db.Accreditation{}, err
	}

	accreditation, err := s.queries.UpdateAccreditation(ctx, db.UpdateAccreditationParams{
		ID:       id,
		Slug:     in.Slug,
		Name:     in.Name,
		FullName: in.FullName,
	})
	if err != nil {
		return db.Accreditation{}, fmt.Errorf("update accreditation %d: %w", id, database.TranslateError(err))
	}

	return accreditation, nil
}

// DeleteAccreditation removes an accreditation, or returns database.ErrInUse if a
// hospital holds it.
func (s *Service) DeleteAccreditation(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteAccreditation(ctx, id)); err != nil {
		return fmt.Errorf("delete accreditation %d: %w", id, err)
	}

	return nil
}

// Accreditation returns an accreditation by ID.
func (s *Service) Accreditation(ctx context.Context, id int64) (db.Accreditation, error) {
	accreditation, err := s.queries.GetAccreditation(ctx, id)
	if err != nil {
		return db.Accreditation{}, fmt.Errorf("get accreditation %d: %w", id, database.TranslateError(err))
	}

	return accreditation, nil
}

// Accreditations lists every accreditation.
func (s *Service) Accreditations(ctx context.Context) ([]db.Accreditation, error) {
	accreditations, err := s.queries.ListAccreditations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list accreditations: %w", err)
	}

	return accreditations, nil
}
