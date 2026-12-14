package web

import (
	"cmp"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handlePublicGuides lists the published guides, newest first.
func (s *server) handlePublicGuides(w http.ResponseWriter, r *http.Request) {
	articles, err := s.services.Content.PublishedArticles(r.Context(), nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := public.GuidesPage{
		Page: s.publicPage(r,
			"Patient guides for treatment in India | Cura Sathi",
			"Medically reviewed guides for patients planning treatment in India: choosing a hospital, second opinions, medical visas and travel."),
		Guides: s.guideCards(articles),
	}

	if len(page.Guides) > 0 {
		page.Guides[0].Eager = true
	}

	page.Schema = public.GuidesSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Guides(page))
}

// handlePublicGuide shows a published guide. A slug it had before leads to
// the current one.
func (s *server) handlePublicGuide(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	// The treatments come with the guide, without drafts.
	found, err := s.services.Content.PublishedArticle(r.Context(), slug)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	a := found.Article

	if a.Slug != slug {
		http.Redirect(w, r, public.GuidePath(a.Slug), http.StatusMovedPermanently)
		return
	}

	page := public.GuidePage{
		Page: s.publicPage(r,
			cmp.Or(a.SEOTitle, a.Name)+" | Cura Sathi",
			cmp.Or(a.SEODescription, a.Summary)),
		Guide: public.GuideDetail{
			Slug:     a.Slug,
			Name:     a.Name,
			Summary:  a.Summary,
			BodyHTML: a.BodyHTML,
			// The query returns only published guides.
			Published: derefOr(a.PublishedAt, a.CreatedAt),
			Updated:   a.UpdatedAt,
			Image:     s.picture(found.ImageKey, found.ImageAlt, found.ImageWidth, found.ImageHeight),
		},
	}

	// The reviewer columns are NULL unless the doctor's own page is public.
	if found.ReviewerSlug != nil {
		page.Guide.Reviewer = &public.Reviewer{
			Slug:           *found.ReviewerSlug,
			Name:           derefOr(found.ReviewerName, ""),
			JobTitle:       derefOr(found.ReviewerJobTitle, ""),
			Qualifications: derefOr(found.ReviewerQualifications, ""),
		}

		if a.ReviewedOn != nil {
			page.Guide.Reviewer.On = *a.ReviewedOn
		}
	}

	for _, t := range found.Treatments {
		page.Treatments = append(page.Treatments, public.Link{Label: t.Name, Href: public.TreatmentPath(t.Slug)})
	}

	shareImage(&page.Page, page.Guide.Image)
	page.Schema = public.GuideSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Guide(page))
}
