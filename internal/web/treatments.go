package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleTreatments(w http.ResponseWriter, r *http.Request) {
	list := admin.TreatmentList{}

	var filter *int64

	// An unknown value shows every treatment, like the inbox filters.
	if id, err := strconv.ParseInt(r.URL.Query().Get("specialty"), 10, 64); err == nil {
		filter, list.SpecialtyID = &id, id
	}

	treatments, err := s.services.Catalog.Treatments(r.Context(), filter)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	specialties, err := s.services.Catalog.Specialties(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	list.Treatments = treatments
	list.Specialties, _ = specialtyOptions(specialties, 0)

	s.render(w, r, http.StatusOK, admin.TreatmentListPage(s.adminPage(r, "Treatments"), list))
}

func (s *server) handleNewTreatment(w http.ResponseWriter, r *http.Request) {
	form := admin.TreatmentForm{}

	// Arriving from a specialty's treatments, the menu starts on it.
	if id, err := strconv.ParseInt(r.URL.Query().Get("specialty"), 10, 64); err == nil {
		form.SpecialtyID = id
	}

	s.renderTreatmentForm(w, r, http.StatusOK, form)
}

func (s *server) handleCreateTreatment(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in, problems := treatmentInput(r)
	if problems == nil {
		treatment, err := s.services.Catalog.CreateTreatment(r.Context(), in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/treatments/"+strconv.FormatInt(treatment.ID, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	s.renderTreatmentForm(w, r, http.StatusUnprocessableEntity, admin.TreatmentForm{
		Page:        in.Page,
		SpecialtyID: in.SpecialtyID,
		Errors:      problems,
	})
}

func (s *server) handleTreatment(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	treatment, err := s.services.Catalog.Treatment(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := treatmentForm(treatment)
	form.Saved = r.URL.Query().Has("saved")

	s.renderTreatmentForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateTreatment(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in, problems := treatmentInput(r)
	if problems == nil {
		_, err := s.services.Catalog.UpdateTreatment(r.Context(), id, in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/treatments/"+strconv.FormatInt(id, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	// The form shows what was typed, beside whether the treatment is public.
	treatment, err := s.services.Catalog.Treatment(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := treatmentForm(treatment)
	form.Page, form.SpecialtyID, form.Errors = in.Page, in.SpecialtyID, problems

	s.renderTreatmentForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handlePublishTreatment(w http.ResponseWriter, r *http.Request) {
	s.setTreatmentPublished(w, r, true)
}

func (s *server) handleUnpublishTreatment(w http.ResponseWriter, r *http.Request) {
	s.setTreatmentPublished(w, r, false)
}

func (s *server) setTreatmentPublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Catalog.PublishTreatment(r.Context(), id)
	} else {
		_, err = s.services.Catalog.UnpublishTreatment(r.Context(), id)
	}

	if problems, ok := errors.AsType[validation.Errors](err); ok {
		treatment, err := s.services.Catalog.Treatment(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := treatmentForm(treatment)
		form.Errors = problems

		s.renderTreatmentForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/treatments/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// renderTreatmentForm fills in the specialty menu and the cover image, which
// every view of the form needs.
func (s *server) renderTreatmentForm(w http.ResponseWriter, r *http.Request, status int, form admin.TreatmentForm) {
	specialties, err := s.services.Catalog.Specialties(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	form.Specialties, form.DraftSpecialty = specialtyOptions(specialties, form.SpecialtyID)

	if form.Cover, err = s.cover(r, form.Page.ImageID); err != nil {
		s.serverError(w, r, err)
		return
	}

	title := "New treatment"
	if form.ID != 0 {
		title = "Edit treatment"
	}

	s.render(w, r, status, admin.TreatmentFormPage(s.adminPage(r, title), form))
}

func (s *server) handleDeleteTreatmentPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	treatment, err := s.services.Catalog.Treatment(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete treatment"), admin.Deletion{
		Kind:   "treatment",
		Name:   treatment.Name,
		Note:   "A treatment that hospitals, doctors, FAQs or enquiries refer to cannot be deleted.",
		Action: r.URL.Path,
		Cancel: "/admin/treatments/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteTreatment(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Catalog.DeleteTreatment(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/treatments", http.StatusSeeOther)
}

func treatmentForm(treatment db.Treatment) admin.TreatmentForm {
	return admin.TreatmentForm{
		ID: treatment.ID,
		Page: page.Page{
			Name:           treatment.Name,
			Slug:           treatment.Slug,
			Summary:        treatment.Summary,
			BodyHTML:       treatment.BodyHTML,
			SEOTitle:       treatment.SEOTitle,
			SEODescription: treatment.SEODescription,
			ImageID:        treatment.ImageID,
		},
		SpecialtyID: treatment.SpecialtyID,
		PublishedAt: treatment.PublishedAt,
	}
}

// treatmentInput reads the treatment form. A specialty that is not a number is
// left at zero, which the service reports as missing.
func treatmentInput(r *http.Request) (catalog.TreatmentInput, validation.Errors) {
	in, problems := pageInput(r)
	specialtyID, _ := strconv.ParseInt(r.PostFormValue("specialty_id"), 10, 64)

	return catalog.TreatmentInput{Page: in, SpecialtyID: specialtyID}, problems
}

// specialtyOptions turns specialties into menu choices, marking drafts. It
// also returns the name of the chosen specialty if that one is a draft.
func specialtyOptions(specialties []db.ListSpecialtiesRow, chosen int64) (options []admin.Option, draft string) {
	options = make([]admin.Option, 0, len(specialties))

	for _, specialty := range specialties {
		label := specialty.Name
		if specialty.PublishedAt == nil {
			label += " (draft)"

			if specialty.ID == chosen {
				draft = specialty.Name
			}
		}

		options = append(options, admin.Option{ID: specialty.ID, Label: label})
	}

	return options, draft
}
