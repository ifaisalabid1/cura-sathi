package web

import (
	"errors"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleCities(w http.ResponseWriter, r *http.Request) {
	cities, err := s.services.Catalog.Cities(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.CityList(s.adminPage(r, "Cities"), cities))
}

func (s *server) handleNewCity(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, admin.CityFormPage(s.adminPage(r, "New city"), admin.CityForm{}))
}

func (s *server) handleCreateCity(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in := cityInput(r)

	_, err := s.services.Catalog.CreateCity(r.Context(), in)
	s.citySaved(w, r, "New city", cityForm(0, in), err)
}

func (s *server) handleCity(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	city, err := s.services.Catalog.City(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := cityForm(city.ID, catalog.CityInput{Name: city.Name, Slug: city.Slug, State: city.State})
	s.render(w, r, http.StatusOK, admin.CityFormPage(s.adminPage(r, city.Name), form))
}

func (s *server) handleUpdateCity(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in := cityInput(r)

	_, err := s.services.Catalog.UpdateCity(r.Context(), id, in)
	s.citySaved(w, r, "Edit city", cityForm(id, in), err)
}

// citySaved answers the city form: back to the list when it was saved, or the
// form again with the problems.
func (s *server) citySaved(w http.ResponseWriter, r *http.Request, title string, form admin.CityForm, err error) {
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		blameName(problems, form.Slug)
		form.Errors = problems
		s.render(w, r, http.StatusUnprocessableEntity, admin.CityFormPage(s.adminPage(r, title), form))

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/cities", http.StatusSeeOther)
}

func (s *server) handleDeleteCityPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	city, err := s.services.Catalog.City(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete city"), admin.Deletion{
		Kind:   "city",
		Name:   city.Name + ", " + city.State,
		Note:   "A city that hospitals are in cannot be deleted.",
		Action: r.URL.Path,
		Cancel: "/admin/cities/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteCity(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Catalog.DeleteCity(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/cities", http.StatusSeeOther)
}

func cityInput(r *http.Request) catalog.CityInput {
	return catalog.CityInput{
		Name:  r.PostFormValue("name"),
		Slug:  r.PostFormValue("slug"),
		State: r.PostFormValue("state"),
	}
}

func cityForm(id int64, in catalog.CityInput) admin.CityForm {
	return admin.CityForm{ID: id, Name: in.Name, Slug: in.Slug, State: in.State}
}
