package catalog

import (
	"context"
	"fmt"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// CityInput holds the editable fields of a city.
type CityInput struct {
	Name  string
	Slug  string // Generated from Name when empty.
	State string
}

func (in CityInput) clean() (CityInput, error) {
	errs := validation.Errors{}
	in.Name, in.Slug = page.CleanNameAndSlug(in.Name, in.Slug, errs)
	in.State = page.CollapseSpaces(in.State)

	errs.Required("state", in.State)
	errs.MaxLength("state", in.State, 80)

	return in, errs.Err()
}

// CreateCity saves a new city.
func (s *Service) CreateCity(ctx context.Context, in CityInput) (db.City, error) {
	in, err := in.clean()
	if err != nil {
		return db.City{}, err
	}

	city, err := s.queries.CreateCity(ctx, db.CreateCityParams{
		Slug:  in.Slug,
		Name:  in.Name,
		State: in.State,
	})
	if err != nil {
		return db.City{}, fmt.Errorf("create city: %w", database.TranslateError(err))
	}

	return city, nil
}

// UpdateCity replaces every editable field of a city.
func (s *Service) UpdateCity(ctx context.Context, id int64, in CityInput) (db.City, error) {
	in, err := in.clean()
	if err != nil {
		return db.City{}, err
	}

	city, err := s.queries.UpdateCity(ctx, db.UpdateCityParams{
		ID:    id,
		Slug:  in.Slug,
		Name:  in.Name,
		State: in.State,
	})
	if err != nil {
		return db.City{}, fmt.Errorf("update city %d: %w", id, database.TranslateError(err))
	}

	return city, nil
}

// DeleteCity removes a city, or returns database.ErrInUse if it has hospitals.
func (s *Service) DeleteCity(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteCity(ctx, id)); err != nil {
		return fmt.Errorf("delete city %d: %w", id, err)
	}

	return nil
}

// City returns a city by ID.
func (s *Service) City(ctx context.Context, id int64) (db.City, error) {
	city, err := s.queries.GetCity(ctx, id)
	if err != nil {
		return db.City{}, fmt.Errorf("get city %d: %w", id, database.TranslateError(err))
	}

	return city, nil
}

// CityBySlug returns a city by slug.
func (s *Service) CityBySlug(ctx context.Context, slug string) (db.City, error) {
	city, err := s.queries.GetCityBySlug(ctx, slug)
	if err != nil {
		return db.City{}, fmt.Errorf("get city %q: %w", slug, database.TranslateError(err))
	}

	return city, nil
}

// Cities lists every city.
func (s *Service) Cities(ctx context.Context) ([]db.City, error) {
	cities, err := s.queries.ListCities(ctx)
	if err != nil {
		return nil, fmt.Errorf("list cities: %w", err)
	}

	return cities, nil
}
