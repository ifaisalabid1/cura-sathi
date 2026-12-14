package web

import (
	"cmp"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/slug"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handlePublicPage shows a published static page, such as /about-us. A slug
// it had before leads to the current one.
func (s *server) handlePublicPage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("slug")

	// Requests such as /favicon.ico or /wp-login.php can never be a page, so
	// they are refused without asking the database.
	if slug.Make(name) != name {
		s.notFound(w, r)
		return
	}

	found, err := s.services.Content.PublishedPage(r.Context(), name)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	p := found.Page

	if p.Slug != name {
		http.Redirect(w, r, "/"+p.Slug, http.StatusMovedPermanently)
		return
	}

	page := public.StaticPage{
		Page: s.publicPage(r,
			cmp.Or(p.SEOTitle, p.Name)+" | Cura Sathi",
			cmp.Or(p.SEODescription, p.Summary)),
		Detail: public.StaticDetail{
			Slug:     p.Slug,
			Name:     p.Name,
			Summary:  p.Summary,
			BodyHTML: p.BodyHTML,
			Updated:  p.UpdatedAt,
			Image:    s.picture(found.ImageKey, found.ImageAlt, found.ImageWidth, found.ImageHeight),
		},
	}

	shareImage(&page.Page, page.Detail.Image)
	page.Schema = public.StaticSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Static(page))
}
