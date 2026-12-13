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

// Static pages, such as About, are called pages in the admin and in their
// addresses. Their handlers say StaticPage so they cannot be confused with
// admin.Page, which every admin screen is drawn in.

func (s *server) handleStaticPages(w http.ResponseWriter, r *http.Request) {
	pages, err := s.services.Content.Pages(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.StaticPageList(s.adminPage(r, "Pages"), pages))
}

func (s *server) handleNewStaticPage(w http.ResponseWriter, r *http.Request) {
	s.renderStaticPageForm(w, r, http.StatusOK, admin.StaticPageForm{})
}

func (s *server) handleCreateStaticPage(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in, problems := pageInput(r)
	if problems == nil {
		created, err := s.services.Content.CreatePage(r.Context(), in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/pages/"+strconv.FormatInt(created.ID, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	s.renderStaticPageForm(w, r, http.StatusUnprocessableEntity, admin.StaticPageForm{Page: in, Errors: problems})
}

func (s *server) handleStaticPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	found, err := s.services.Content.Page(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := staticPageForm(found)
	form.Saved = r.URL.Query().Has("saved")

	s.renderStaticPageForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateStaticPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in, problems := pageInput(r)
	if problems == nil {
		_, err := s.services.Content.UpdatePage(r.Context(), id, in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/pages/"+strconv.FormatInt(id, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	// The form shows what was typed, beside whether the page is public.
	found, err := s.services.Content.Page(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := staticPageForm(found)
	form.Page, form.Errors = in, problems

	s.renderStaticPageForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handlePublishStaticPage(w http.ResponseWriter, r *http.Request) {
	s.setStaticPagePublished(w, r, true)
}

func (s *server) handleUnpublishStaticPage(w http.ResponseWriter, r *http.Request) {
	s.setStaticPagePublished(w, r, false)
}

func (s *server) setStaticPagePublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Content.PublishPage(r.Context(), id)
	} else {
		_, err = s.services.Content.UnpublishPage(r.Context(), id)
	}

	if problems, ok := errors.AsType[validation.Errors](err); ok {
		found, err := s.services.Content.Page(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := staticPageForm(found)
		form.Errors = problems

		s.renderStaticPageForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/pages/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *server) renderStaticPageForm(w http.ResponseWriter, r *http.Request, status int, form admin.StaticPageForm) {
	cover, err := s.cover(r, form.Page.ImageID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	form.Cover = cover

	title := "New page"
	if form.ID != 0 {
		title = "Edit page"
	}

	s.render(w, r, status, admin.StaticPageFormPage(s.adminPage(r, title), form))
}

func (s *server) handleDeleteStaticPagePage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	found, err := s.services.Content.Page(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete page"), admin.Deletion{
		Kind:   "page",
		Name:   found.Name,
		Note:   "Links to it from other sites will stop working. To hide it for now, unpublish it instead.",
		Action: r.URL.Path,
		Cancel: "/admin/pages/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteStaticPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Content.DeletePage(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/pages", http.StatusSeeOther)
}

// staticPageForm shows a saved page.
func staticPageForm(found db.Page) admin.StaticPageForm {
	return admin.StaticPageForm{
		ID: found.ID,
		Page: page.Page{
			Name:           found.Name,
			Slug:           found.Slug,
			Summary:        found.Summary,
			BodyHTML:       found.BodyHTML,
			SEOTitle:       found.SEOTitle,
			SEODescription: found.SEODescription,
			ImageID:        found.ImageID,
		},
		PublishedAt: found.PublishedAt,
	}
}
