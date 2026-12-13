package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleSpecialties(w http.ResponseWriter, r *http.Request) {
	specialties, err := s.services.Catalog.Specialties(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.SpecialtyList(s.adminPage(r, "Specialties"), specialties))
}

func (s *server) handleNewSpecialty(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, admin.SpecialtyFormPage(s.adminPage(r, "New specialty"), admin.SpecialtyForm{}))
}

func (s *server) handleCreateSpecialty(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in, problems := pageInput(r)
	if problems != nil {
		s.renderSpecialtyForm(w, r, http.StatusUnprocessableEntity, admin.SpecialtyForm{Page: in, Errors: problems})
		return
	}

	specialty, err := s.services.Catalog.CreateSpecialty(r.Context(), in)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		blameName(problems, in.Slug)
		s.renderSpecialtyForm(w, r, http.StatusUnprocessableEntity, admin.SpecialtyForm{Page: in, Errors: problems})
		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/specialties/"+strconv.FormatInt(specialty.ID, 10)+"?saved=1", http.StatusSeeOther)
}

func (s *server) handleSpecialty(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	specialty, err := s.services.Catalog.Specialty(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := specialtyForm(specialty)
	form.Saved = r.URL.Query().Has("saved")

	s.renderSpecialtyForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateSpecialty(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in, problems := pageInput(r)
	if problems == nil {
		_, err := s.services.Catalog.UpdateSpecialty(r.Context(), id, in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/specialties/"+strconv.FormatInt(id, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	// The form shows what was typed, beside whether the specialty is public.
	specialty, err := s.services.Catalog.Specialty(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := specialtyForm(specialty)
	form.Page, form.Errors = in, problems

	s.renderSpecialtyForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handlePublishSpecialty(w http.ResponseWriter, r *http.Request) {
	s.setSpecialtyPublished(w, r, true)
}

func (s *server) handleUnpublishSpecialty(w http.ResponseWriter, r *http.Request) {
	s.setSpecialtyPublished(w, r, false)
}

func (s *server) setSpecialtyPublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Catalog.PublishSpecialty(r.Context(), id)
	} else {
		_, err = s.services.Catalog.UnpublishSpecialty(r.Context(), id)
	}

	if problems, ok := errors.AsType[validation.Errors](err); ok {
		specialty, err := s.services.Catalog.Specialty(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := specialtyForm(specialty)
		form.Errors = problems

		s.renderSpecialtyForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/specialties/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *server) renderSpecialtyForm(w http.ResponseWriter, r *http.Request, status int, form admin.SpecialtyForm) {
	cover, err := s.cover(r, form.Page.ImageID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	form.Cover = cover

	title := "New specialty"
	if form.ID != 0 {
		title = "Edit specialty"
	}

	s.render(w, r, status, admin.SpecialtyFormPage(s.adminPage(r, title), form))
}

func (s *server) handleDeleteSpecialtyPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	specialty, err := s.services.Catalog.Specialty(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete specialty"), admin.Deletion{
		Kind:   "specialty",
		Name:   specialty.Name,
		Note:   "A specialty that treatments or doctors belong to cannot be deleted.",
		Action: r.URL.Path,
		Cancel: "/admin/specialties/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteSpecialty(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Catalog.DeleteSpecialty(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/specialties", http.StatusSeeOther)
}

func specialtyForm(specialty db.Specialty) admin.SpecialtyForm {
	return admin.SpecialtyForm{
		ID: specialty.ID,
		Page: page.Page{
			Name:           specialty.Name,
			Slug:           specialty.Slug,
			Summary:        specialty.Summary,
			BodyHTML:       specialty.BodyHTML,
			SEOTitle:       specialty.SEOTitle,
			SEODescription: specialty.SEODescription,
			ImageID:        specialty.ImageID,
		},
		PublishedAt: specialty.PublishedAt,
	}
}

// pageInput reads the fields every page form has. The cover image travels in a
// hidden field, so saving the form never drops it.
func pageInput(r *http.Request) (page.Page, validation.Errors) {
	in := page.Page{
		Name:           r.PostFormValue("name"),
		Slug:           r.PostFormValue("slug"),
		Summary:        r.PostFormValue("summary"),
		BodyHTML:       r.PostFormValue("body_html"),
		SEOTitle:       r.PostFormValue("seo_title"),
		SEODescription: r.PostFormValue("seo_description"),
	}

	if value := r.PostFormValue("image_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return in, validation.Errors{"image_id": "is not a valid image"}
		}

		in.ImageID = &id
	}

	return in, nil
}
