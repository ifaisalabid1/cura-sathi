package catalog

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// DoctorInput holds the editable fields of a doctor and their links.
type DoctorInput struct {
	page.Page

	SpecialtyID        int64
	JobTitle           string
	Qualifications     string
	Languages          []string
	PractisingSince    *int32
	RegistrationNumber string // Staff only, never shown publicly.
	HospitalIDs        []int64
	TreatmentIDs       []int64
}

func (in DoctorInput) clean() (DoctorInput, error) {
	errs := validation.Errors{}
	in.Page = in.Clean(errs)
	in.JobTitle = page.CollapseSpaces(in.JobTitle)
	in.Qualifications = page.CollapseSpaces(in.Qualifications)
	in.Languages = cleanLanguages(in.Languages)
	in.RegistrationNumber = page.CollapseSpaces(in.RegistrationNumber)

	errs.MaxLength("job_title", in.JobTitle, 150)
	errs.MaxLength("qualifications", in.Qualifications, 300)
	errs.MaxLength("registration_number", in.RegistrationNumber, 100)

	if in.SpecialtyID <= 0 {
		errs.Add("specialty_id", "is required")
	}

	if len(in.Languages) > 15 {
		errs.Add("languages", "must list at most 15")
	}

	for _, language := range in.Languages {
		errs.MaxLength("languages", language, 40)
	}

	if year := in.PractisingSince; year != nil && (*year < 1940 || int(*year) > time.Now().Year()) {
		errs.Add("practising_since", "must be a past year, such as 1998")
	}

	return in, errs.Err()
}

// cleanLanguages drops blanks and repeats. The result is never nil, because
// the database column does not accept NULL.
func cleanLanguages(languages []string) []string {
	cleaned := make([]string, 0, len(languages))

	for _, language := range languages {
		language = page.CollapseSpaces(language)

		isRepeat := slices.ContainsFunc(cleaned, func(existing string) bool {
			return strings.EqualFold(existing, language)
		})

		if language != "" && !isRepeat {
			cleaned = append(cleaned, language)
		}
	}

	return cleaned
}

// Doctor is a doctor with their links, for staff.
type Doctor struct {
	db.Doctor

	Hospitals  []db.ListDoctorHospitalsRow
	Treatments []db.ListDoctorTreatmentsRow
}

// PublicDoctor is a published doctor with their public links. It has no
// registration number.
type PublicDoctor struct {
	db.GetPublishedDoctorBySlugRow

	Hospitals  []db.ListDoctorHospitalsRow
	Treatments []db.ListDoctorTreatmentsRow
}

// DoctorFilter narrows a list of doctors. Nil fields are ignored.
type DoctorFilter struct {
	SpecialtyID *int64
	HospitalID  *int64
	TreatmentID *int64
}

// CreateDoctor saves a new draft doctor with their links.
func (s *Service) CreateDoctor(ctx context.Context, in DoctorInput) (db.Doctor, error) {
	in, err := in.clean()
	if err != nil {
		return db.Doctor{}, err
	}

	var doctor db.Doctor

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		created, err := q.CreateDoctor(ctx, db.CreateDoctorParams{
			SpecialtyID:        in.SpecialtyID,
			Slug:               in.Slug,
			Name:               in.Name,
			Summary:            in.Summary,
			BodyHTML:           in.BodyHTML,
			SEOTitle:           in.SEOTitle,
			SEODescription:     in.SEODescription,
			ImageID:            in.ImageID,
			JobTitle:           in.JobTitle,
			Qualifications:     in.Qualifications,
			Languages:          in.Languages,
			PractisingSince:    in.PractisingSince,
			RegistrationNumber: in.RegistrationNumber,
		})
		if err != nil {
			return err
		}

		doctor = created

		return replaceDoctorLinks(ctx, q, created.ID, in)
	})
	if err != nil {
		return db.Doctor{}, fmt.Errorf("create doctor: %w", database.TranslateError(err))
	}

	return doctor, nil
}

// UpdateDoctor replaces every editable field of a doctor and their links.
func (s *Service) UpdateDoctor(ctx context.Context, id int64, in DoctorInput) (db.Doctor, error) {
	in, err := in.clean()
	if err != nil {
		return db.Doctor{}, err
	}

	var doctor db.Doctor

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		updated, err := q.UpdateDoctor(ctx, db.UpdateDoctorParams{
			ID:                 id,
			SpecialtyID:        in.SpecialtyID,
			Slug:               in.Slug,
			Name:               in.Name,
			Summary:            in.Summary,
			BodyHTML:           in.BodyHTML,
			SEOTitle:           in.SEOTitle,
			SEODescription:     in.SEODescription,
			ImageID:            in.ImageID,
			JobTitle:           in.JobTitle,
			Qualifications:     in.Qualifications,
			Languages:          in.Languages,
			PractisingSince:    in.PractisingSince,
			RegistrationNumber: in.RegistrationNumber,
		})
		if err != nil {
			return err
		}

		doctor = updated

		return replaceDoctorLinks(ctx, q, id, in)
	})
	if err != nil {
		return db.Doctor{}, fmt.Errorf("update doctor %d: %w", id, database.TranslateError(err))
	}

	return doctor, nil
}

func replaceDoctorLinks(ctx context.Context, q *db.Queries, doctorID int64, in DoctorInput) error {
	if err := q.ClearDoctorHospitals(ctx, doctorID); err != nil {
		return err
	}

	if err := q.AddDoctorHospitals(ctx, db.AddDoctorHospitalsParams{
		DoctorID:    doctorID,
		HospitalIds: in.HospitalIDs,
	}); err != nil {
		return err
	}

	if err := q.ClearDoctorTreatments(ctx, doctorID); err != nil {
		return err
	}

	return q.AddDoctorTreatments(ctx, db.AddDoctorTreatmentsParams{
		DoctorID:     doctorID,
		TreatmentIds: in.TreatmentIDs,
	})
}

// PublishDoctor makes a doctor public once their specialty is public too. It
// needs a summary and page text.
func (s *Service) PublishDoctor(ctx context.Context, id int64) (db.Doctor, error) {
	doctor, err := s.queries.PublishDoctor(ctx, id)
	if err != nil {
		return db.Doctor{}, fmt.Errorf("publish doctor %d: %w", id, database.TranslateError(err))
	}

	return doctor, nil
}

// UnpublishDoctor returns a doctor to draft.
func (s *Service) UnpublishDoctor(ctx context.Context, id int64) (db.Doctor, error) {
	doctor, err := s.queries.UnpublishDoctor(ctx, id)
	if err != nil {
		return db.Doctor{}, fmt.Errorf("unpublish doctor %d: %w", id, database.TranslateError(err))
	}

	return doctor, nil
}

// DeleteDoctor removes a doctor and their links, or returns database.ErrInUse if other
// records refer to them.
func (s *Service) DeleteDoctor(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteDoctor(ctx, id)); err != nil {
		return fmt.Errorf("delete doctor %d: %w", id, err)
	}

	return nil
}

// Doctor returns a doctor by ID, including drafts and draft links.
func (s *Service) Doctor(ctx context.Context, id int64) (Doctor, error) {
	doctor, err := s.queries.GetDoctor(ctx, id)
	if err != nil {
		return Doctor{}, fmt.Errorf("get doctor %d: %w", id, database.TranslateError(err))
	}

	hospitals, treatments, err := s.doctorLinks(ctx, id, true)
	if err != nil {
		return Doctor{}, err
	}

	return Doctor{Doctor: doctor, Hospitals: hospitals, Treatments: treatments}, nil
}

// PublishedDoctor returns a public doctor, with their public links, by their
// current or a former slug. Redirect when the returned Slug differs from the one
// asked for.
func (s *Service) PublishedDoctor(ctx context.Context, slug string) (PublicDoctor, error) {
	doctor, err := s.queries.GetPublishedDoctorBySlug(ctx, slug)
	if err != nil {
		return PublicDoctor{}, fmt.Errorf("get published doctor %q: %w", slug, database.TranslateError(err))
	}

	hospitals, treatments, err := s.doctorLinks(ctx, doctor.ID, false)
	if err != nil {
		return PublicDoctor{}, err
	}

	return PublicDoctor{
		GetPublishedDoctorBySlugRow: doctor,
		Hospitals:                   hospitals,
		Treatments:                  treatments,
	}, nil
}

func (s *Service) doctorLinks(
	ctx context.Context, id int64, includeDrafts bool,
) ([]db.ListDoctorHospitalsRow, []db.ListDoctorTreatmentsRow, error) {
	hospitals, err := s.queries.ListDoctorHospitals(ctx, db.ListDoctorHospitalsParams{
		DoctorID:      id,
		IncludeDrafts: includeDrafts,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list hospitals of doctor %d: %w", id, err)
	}

	treatments, err := s.queries.ListDoctorTreatments(ctx, db.ListDoctorTreatmentsParams{
		DoctorID:      id,
		IncludeDrafts: includeDrafts,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list treatments of doctor %d: %w", id, err)
	}

	return hospitals, treatments, nil
}

// Doctors lists every doctor, including drafts.
func (s *Service) Doctors(ctx context.Context) ([]db.ListDoctorsRow, error) {
	doctors, err := s.queries.ListDoctors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list doctors: %w", err)
	}

	return doctors, nil
}

// PublishedDoctors lists the public doctors that match filter.
func (s *Service) PublishedDoctors(ctx context.Context, filter DoctorFilter) ([]db.ListPublishedDoctorsRow, error) {
	doctors, err := s.queries.ListPublishedDoctors(ctx, db.ListPublishedDoctorsParams{
		SpecialtyID: filter.SpecialtyID,
		HospitalID:  filter.HospitalID,
		TreatmentID: filter.TreatmentID,
	})
	if err != nil {
		return nil, fmt.Errorf("list published doctors: %w", err)
	}

	return doctors, nil
}
