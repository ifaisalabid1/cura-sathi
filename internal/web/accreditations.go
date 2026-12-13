package web

import (
	"errors"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleAccreditations(w http.ResponseWriter, r *http.Request) {
	accreditations, err := s.services.Catalog.Accreditations(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.AccreditationList(s.adminPage(r, "Accreditations"), accreditations))
}

func (s *server) handleNewAccreditation(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, admin.AccreditationFormPage(s.adminPage(r, "New accreditation"), admin.AccreditationForm{}))
}

func (s *server) handleCreateAccreditation(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in := accreditationInput(r)

	_, err := s.services.Catalog.CreateAccreditation(r.Context(), in)
	s.accreditationSaved(w, r, "New accreditation", accreditationForm(0, in), err)
}

func (s *server) handleAccreditation(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	accreditation, err := s.services.Catalog.Accreditation(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := accreditationForm(accreditation.ID, catalog.AccreditationInput{
		Name:     accreditation.Name,
		Slug:     accreditation.Slug,
		FullName: accreditation.FullName,
	})
	s.render(w, r, http.StatusOK, admin.AccreditationFormPage(s.adminPage(r, accreditation.Name), form))
}

func (s *server) handleUpdateAccreditation(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in := accreditationInput(r)

	_, err := s.services.Catalog.UpdateAccreditation(r.Context(), id, in)
	s.accreditationSaved(w, r, "Edit accreditation", accreditationForm(id, in), err)
}

// accreditationSaved answers the accreditation form: back to the list when it
// was saved, or the form again with the problems.
func (s *server) accreditationSaved(w http.ResponseWriter, r *http.Request, title string, form admin.AccreditationForm, err error) {
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		blameName(problems, form.Slug)
		form.Errors = problems
		s.render(w, r, http.StatusUnprocessableEntity, admin.AccreditationFormPage(s.adminPage(r, title), form))

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/accreditations", http.StatusSeeOther)
}

func (s *server) handleDeleteAccreditationPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	accreditation, err := s.services.Catalog.Accreditation(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete accreditation"), admin.Deletion{
		Kind:   "accreditation",
		Name:   accreditation.Name + " (" + accreditation.FullName + ")",
		Note:   "An accreditation that hospitals hold cannot be deleted.",
		Action: r.URL.Path,
		Cancel: "/admin/accreditations/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteAccreditation(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Catalog.DeleteAccreditation(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/accreditations", http.StatusSeeOther)
}

func accreditationInput(r *http.Request) catalog.AccreditationInput {
	return catalog.AccreditationInput{
		Name:     r.PostFormValue("name"),
		Slug:     r.PostFormValue("slug"),
		FullName: r.PostFormValue("full_name"),
	}
}

func accreditationForm(id int64, in catalog.AccreditationInput) admin.AccreditationForm {
	return admin.AccreditationForm{ID: id, Name: in.Name, FullName: in.FullName, Slug: in.Slug}
}
