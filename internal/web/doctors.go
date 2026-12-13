package web

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleDoctors(w http.ResponseWriter, r *http.Request) {
	doctors, err := s.services.Catalog.Doctors(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.DoctorList(s.adminPage(r, "Doctors"), doctors))
}

func (s *server) handleNewDoctor(w http.ResponseWriter, r *http.Request) {
	s.renderDoctorForm(w, r, http.StatusOK, admin.DoctorForm{})
}

func (s *server) handleCreateDoctor(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in, problems := doctorInput(r)
	if problems == nil {
		doctor, err := s.services.Catalog.CreateDoctor(r.Context(), in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/doctors/"+strconv.FormatInt(doctor.ID, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	form := typedDoctorForm(r, in)
	form.Errors = problems

	s.renderDoctorForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handleDoctor(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	doctor, err := s.services.Catalog.Doctor(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := doctorForm(doctor)
	form.Saved = r.URL.Query().Has("saved")

	s.renderDoctorForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateDoctor(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in, problems := doctorInput(r)
	if problems == nil {
		_, err := s.services.Catalog.UpdateDoctor(r.Context(), id, in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/doctors/"+strconv.FormatInt(id, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	// The form shows what was typed, beside whether the doctor is public.
	doctor, err := s.services.Catalog.Doctor(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := typedDoctorForm(r, in)
	form.ID, form.PublishedAt, form.Errors = id, doctor.PublishedAt, problems

	s.renderDoctorForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handlePublishDoctor(w http.ResponseWriter, r *http.Request) {
	s.setDoctorPublished(w, r, true)
}

func (s *server) handleUnpublishDoctor(w http.ResponseWriter, r *http.Request) {
	s.setDoctorPublished(w, r, false)
}

func (s *server) setDoctorPublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Catalog.PublishDoctor(r.Context(), id)
	} else {
		_, err = s.services.Catalog.UnpublishDoctor(r.Context(), id)
	}

	if problems, ok := errors.AsType[validation.Errors](err); ok {
		doctor, err := s.services.Catalog.Doctor(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := doctorForm(doctor)
		form.Errors = problems

		s.renderDoctorForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/doctors/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// renderDoctorForm fills in the menu, checkboxes and cover image, which every
// view of the form needs.
func (s *server) renderDoctorForm(w http.ResponseWriter, r *http.Request, status int, form admin.DoctorForm) {
	ctx := r.Context()

	specialties, err := s.services.Catalog.Specialties(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	hospitals, err := s.services.Catalog.Hospitals(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	treatments, err := s.services.Catalog.Treatments(ctx, nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if form.Cover, err = s.cover(r, form.Page.ImageID); err != nil {
		s.serverError(w, r, err)
		return
	}

	form.Specialties, form.DraftSpecialty = specialtyOptions(specialties, form.SpecialtyID)
	form.Hospitals = hospitalGroups(hospitals)
	form.Treatments = treatmentGroups(treatments)

	title := "New doctor"
	if form.ID != 0 {
		title = "Edit doctor"
	}

	s.render(w, r, status, admin.DoctorFormPage(s.adminPage(r, title), form))
}

func (s *server) handleDeleteDoctorPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	doctor, err := s.services.Catalog.Doctor(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete doctor"), admin.Deletion{
		Kind:   "doctor",
		Name:   doctor.Name,
		Note:   "A doctor that enquiries refer to, or who reviewed articles, cannot be deleted.",
		Action: r.URL.Path,
		Cancel: "/admin/doctors/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteDoctor(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Catalog.DeleteDoctor(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/doctors", http.StatusSeeOther)
}

// doctorForm shows a saved doctor.
func doctorForm(doctor catalog.Doctor) admin.DoctorForm {
	form := admin.DoctorForm{
		ID: doctor.ID,
		Page: page.Page{
			Name:           doctor.Name,
			Slug:           doctor.Slug,
			Summary:        doctor.Summary,
			BodyHTML:       doctor.BodyHTML,
			SEOTitle:       doctor.SEOTitle,
			SEODescription: doctor.SEODescription,
			ImageID:        doctor.ImageID,
		},
		SpecialtyID:        doctor.SpecialtyID,
		JobTitle:           doctor.JobTitle,
		Qualifications:     doctor.Qualifications,
		Languages:          strings.Join(doctor.Languages, ", "),
		PractisingSince:    formatNumber(doctor.PractisingSince),
		RegistrationNumber: doctor.RegistrationNumber,
		PublishedAt:        doctor.PublishedAt,
	}

	for _, hospital := range doctor.Hospitals {
		form.HospitalIDs = append(form.HospitalIDs, hospital.ID)
	}

	for _, treatment := range doctor.Treatments {
		form.TreatmentIDs = append(form.TreatmentIDs, treatment.ID)
	}

	return form
}

// typedDoctorForm shows the doctor form as it was sent.
func typedDoctorForm(r *http.Request, in catalog.DoctorInput) admin.DoctorForm {
	return admin.DoctorForm{
		Page:               in.Page,
		SpecialtyID:        in.SpecialtyID,
		JobTitle:           in.JobTitle,
		Qualifications:     in.Qualifications,
		Languages:          r.PostFormValue("languages"),
		PractisingSince:    r.PostFormValue("practising_since"),
		RegistrationNumber: in.RegistrationNumber,
		HospitalIDs:        in.HospitalIDs,
		TreatmentIDs:       in.TreatmentIDs,
	}
}

// doctorInput reads the doctor form. Languages are split at commas; the
// service tidies and removes repeats.
func doctorInput(r *http.Request) (catalog.DoctorInput, validation.Errors) {
	in, problems := pageInput(r)
	if problems == nil {
		problems = validation.Errors{}
	}

	specialtyID, _ := strconv.ParseInt(r.PostFormValue("specialty_id"), 10, 64)

	doctor := catalog.DoctorInput{
		Page:               in,
		SpecialtyID:        specialtyID,
		JobTitle:           r.PostFormValue("job_title"),
		Qualifications:     r.PostFormValue("qualifications"),
		Languages:          strings.Split(r.PostFormValue("languages"), ","),
		PractisingSince:    optionalNumber(r.PostFormValue("practising_since"), "practising_since", problems),
		RegistrationNumber: r.PostFormValue("registration_number"),
		HospitalIDs:        formIDs(r, "hospital_ids"),
		TreatmentIDs:       formIDs(r, "treatment_ids"),
	}

	if len(problems) == 0 {
		return doctor, nil
	}

	return doctor, problems
}

// hospitalGroups puts hospitals under their city, both in name order, marking
// those visitors cannot see.
func hospitalGroups(hospitals []db.ListHospitalsRow) []admin.OptionGroup {
	hospitals = slices.Clone(hospitals)
	slices.SortStableFunc(hospitals, func(a, b db.ListHospitalsRow) int {
		return cmp.Compare(a.CityName, b.CityName)
	})

	var groups []admin.OptionGroup

	for _, hospital := range hospitals {
		if len(groups) == 0 || groups[len(groups)-1].Label != hospital.CityName {
			groups = append(groups, admin.OptionGroup{Label: hospital.CityName})
		}

		label := hospital.Name
		if hospital.PublishedAt == nil {
			label += " (draft)"
		}

		group := &groups[len(groups)-1]
		group.Options = append(group.Options, admin.Option{ID: hospital.ID, Label: label})
	}

	return groups
}
