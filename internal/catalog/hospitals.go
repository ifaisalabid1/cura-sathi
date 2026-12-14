package catalog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// HospitalInput holds the editable fields of a hospital and its links.
type HospitalInput struct {
	page.Page

	CityID           int64
	Address          string
	EstablishedYear  *int32
	BedCount         *int32
	AccreditationIDs []int64
	TreatmentIDs     []int64
}

func (in HospitalInput) clean() (HospitalInput, error) {
	errs := validation.Errors{}
	in.Page = in.Clean(errs)
	in.Address = strings.TrimSpace(in.Address)

	errs.MaxLength("address", in.Address, 300)

	if in.CityID <= 0 {
		errs.Add("city_id", "is required")
	}

	if year := in.EstablishedYear; year != nil && (*year < 1600 || int(*year) > time.Now().Year()) {
		errs.Add("established_year", "must be a past year, such as 1998")
	}

	if in.BedCount != nil && *in.BedCount <= 0 {
		errs.Add("bed_count", "must be greater than zero")
	}

	return in, errs.Err()
}

// Hospital is a hospital with everything staff see when editing it.
type Hospital struct {
	db.Hospital

	City           db.City
	Accreditations []db.Accreditation
	Treatments     []db.ListHospitalTreatmentsRow
}

// PublicHospital is a published hospital with its city, cover image and public
// treatments.
type PublicHospital struct {
	db.GetPublishedHospitalBySlugRow

	Accreditations []db.Accreditation
	Treatments     []db.ListHospitalTreatmentsRow
}

// HospitalFilter narrows a list of hospitals. Nil fields are ignored.
type HospitalFilter struct {
	CityID      *int64
	TreatmentID *int64
	SpecialtyID *int64 // Hospitals offering any published treatment in it.
}

// CreateHospital saves a new draft hospital with its links.
func (s *Service) CreateHospital(ctx context.Context, in HospitalInput) (db.Hospital, error) {
	in, err := in.clean()
	if err != nil {
		return db.Hospital{}, err
	}

	var hospital db.Hospital

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		created, err := q.CreateHospital(ctx, db.CreateHospitalParams{
			CityID:          in.CityID,
			Slug:            in.Slug,
			Name:            in.Name,
			Summary:         in.Summary,
			BodyHTML:        in.BodyHTML,
			SEOTitle:        in.SEOTitle,
			SEODescription:  in.SEODescription,
			ImageID:         in.ImageID,
			Address:         in.Address,
			EstablishedYear: in.EstablishedYear,
			BedCount:        in.BedCount,
		})
		if err != nil {
			return err
		}

		hospital = created

		return replaceHospitalLinks(ctx, q, created.ID, in)
	})
	if err != nil {
		return db.Hospital{}, fmt.Errorf("create hospital: %w", database.TranslateError(err))
	}

	return hospital, nil
}

// UpdateHospital replaces every editable field of a hospital and its links.
func (s *Service) UpdateHospital(ctx context.Context, id int64, in HospitalInput) (db.Hospital, error) {
	in, err := in.clean()
	if err != nil {
		return db.Hospital{}, err
	}

	var hospital db.Hospital

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		updated, err := q.UpdateHospital(ctx, db.UpdateHospitalParams{
			ID:              id,
			CityID:          in.CityID,
			Slug:            in.Slug,
			Name:            in.Name,
			Summary:         in.Summary,
			BodyHTML:        in.BodyHTML,
			SEOTitle:        in.SEOTitle,
			SEODescription:  in.SEODescription,
			ImageID:         in.ImageID,
			Address:         in.Address,
			EstablishedYear: in.EstablishedYear,
			BedCount:        in.BedCount,
		})
		if err != nil {
			return err
		}

		hospital = updated

		return replaceHospitalLinks(ctx, q, id, in)
	})
	if err != nil {
		return db.Hospital{}, fmt.Errorf("update hospital %d: %w", id, database.TranslateError(err))
	}

	return hospital, nil
}

func replaceHospitalLinks(ctx context.Context, q *db.Queries, hospitalID int64, in HospitalInput) error {
	if err := q.ClearHospitalAccreditations(ctx, hospitalID); err != nil {
		return err
	}

	if err := q.AddHospitalAccreditations(ctx, db.AddHospitalAccreditationsParams{
		HospitalID:       hospitalID,
		AccreditationIds: in.AccreditationIDs,
	}); err != nil {
		return err
	}

	if err := q.ClearHospitalTreatments(ctx, hospitalID); err != nil {
		return err
	}

	return q.AddHospitalTreatments(ctx, db.AddHospitalTreatmentsParams{
		HospitalID:   hospitalID,
		TreatmentIds: in.TreatmentIDs,
	})
}

// PublishHospital makes a hospital public. It needs a summary and page text.
func (s *Service) PublishHospital(ctx context.Context, id int64) (db.Hospital, error) {
	hospital, err := s.queries.PublishHospital(ctx, id)
	if err != nil {
		return db.Hospital{}, fmt.Errorf("publish hospital %d: %w", id, database.TranslateError(err))
	}

	return hospital, nil
}

// UnpublishHospital returns a hospital to draft.
func (s *Service) UnpublishHospital(ctx context.Context, id int64) (db.Hospital, error) {
	hospital, err := s.queries.UnpublishHospital(ctx, id)
	if err != nil {
		return db.Hospital{}, fmt.Errorf("unpublish hospital %d: %w", id, database.TranslateError(err))
	}

	return hospital, nil
}

// DeleteHospital removes a hospital and its links, or returns database.ErrInUse if
// other records refer to it.
func (s *Service) DeleteHospital(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteHospital(ctx, id)); err != nil {
		return fmt.Errorf("delete hospital %d: %w", id, err)
	}

	return nil
}

// Hospital returns a hospital by ID, including drafts and draft treatments.
func (s *Service) Hospital(ctx context.Context, id int64) (Hospital, error) {
	row, err := s.queries.GetHospital(ctx, id)
	if err != nil {
		return Hospital{}, fmt.Errorf("get hospital %d: %w", id, database.TranslateError(err))
	}

	accreditations, treatments, err := s.hospitalLinks(ctx, id, true)
	if err != nil {
		return Hospital{}, err
	}

	return Hospital{
		Hospital:       row.Hospital,
		City:           row.City,
		Accreditations: accreditations,
		Treatments:     treatments,
	}, nil
}

// PublishedHospital returns a public hospital, with its public treatments, by
// its current or a former slug. Redirect when the returned Slug differs from the
// one asked for.
func (s *Service) PublishedHospital(ctx context.Context, slug string) (PublicHospital, error) {
	row, err := s.queries.GetPublishedHospitalBySlug(ctx, slug)
	if err != nil {
		return PublicHospital{}, fmt.Errorf("get published hospital %q: %w", slug, database.TranslateError(err))
	}

	accreditations, treatments, err := s.hospitalLinks(ctx, row.Hospital.ID, false)
	if err != nil {
		return PublicHospital{}, err
	}

	return PublicHospital{
		GetPublishedHospitalBySlugRow: row,
		Accreditations:                accreditations,
		Treatments:                    treatments,
	}, nil
}

func (s *Service) hospitalLinks(
	ctx context.Context, id int64, includeDrafts bool,
) ([]db.Accreditation, []db.ListHospitalTreatmentsRow, error) {
	accreditations, err := s.queries.ListHospitalAccreditations(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("list accreditations of hospital %d: %w", id, err)
	}

	treatments, err := s.queries.ListHospitalTreatments(ctx, db.ListHospitalTreatmentsParams{
		HospitalID:    id,
		IncludeDrafts: includeDrafts,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list treatments of hospital %d: %w", id, err)
	}

	return accreditations, treatments, nil
}

// Hospitals lists every hospital, including drafts.
func (s *Service) Hospitals(ctx context.Context) ([]db.ListHospitalsRow, error) {
	hospitals, err := s.queries.ListHospitals(ctx)
	if err != nil {
		return nil, fmt.Errorf("list hospitals: %w", err)
	}

	return hospitals, nil
}

// PublishedHospitals lists the public hospitals that match filter.
func (s *Service) PublishedHospitals(ctx context.Context, filter HospitalFilter) ([]db.ListPublishedHospitalsRow, error) {
	hospitals, err := s.queries.ListPublishedHospitals(ctx, db.ListPublishedHospitalsParams{
		CityID:      filter.CityID,
		TreatmentID: filter.TreatmentID,
		SpecialtyID: filter.SpecialtyID,
	})
	if err != nil {
		return nil, fmt.Errorf("list published hospitals: %w", err)
	}

	return hospitals, nil
}
