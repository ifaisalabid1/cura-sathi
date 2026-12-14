package web

import (
	"cmp"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// treatmentGuides is how many patient guides a treatment page shows.
const treatmentGuides = 3

// handlePublicTreatment shows a published treatment with the hospitals and
// doctors who offer it. A slug it had before leads to the current one.
func (s *server) handlePublicTreatment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := r.PathValue("slug")

	found, err := s.services.Catalog.PublishedTreatment(ctx, slug)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	t := found.Treatment

	if t.Slug != slug {
		http.Redirect(w, r, public.TreatmentPath(t.Slug), http.StatusMovedPermanently)
		return
	}

	// Each list holds only published records.
	hospitals, err := s.services.Catalog.PublishedHospitals(ctx, catalog.HospitalFilter{TreatmentID: &t.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	doctors, err := s.services.Catalog.PublishedDoctors(ctx, catalog.DoctorFilter{TreatmentID: &t.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	articles, err := s.services.Content.PublishedArticles(ctx, &t.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	siblings, err := s.services.Catalog.PublishedTreatments(ctx, &t.SpecialtyID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	faqs, err := s.services.Content.PublishedFAQs(ctx, content.FAQOwner{TreatmentID: &t.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := public.TreatmentPage{
		Page: s.publicPage(r,
			cmp.Or(t.SEOTitle, t.Name+" in India")+" | Cura Sathi",
			cmp.Or(t.SEODescription, t.Summary)),
		Treatment: public.TreatmentDetail{
			Slug:      t.Slug,
			Name:      t.Name,
			Summary:   t.Summary,
			BodyHTML:  t.BodyHTML,
			Specialty: public.Link{Label: found.SpecialtyName, Href: public.SpecialtyPath(found.SpecialtySlug)},
			Image:     s.picture(found.ImageKey, found.ImageAlt, found.ImageWidth, found.ImageHeight),
		},
		Hospitals: s.hospitalCards(hospitals),
		Doctors:   s.doctorCards(doctors),
		Guides:    s.guideCards(articles[:min(len(articles), treatmentGuides)]),
		FAQs:      faqsOf(faqs),
	}

	for _, sibling := range siblings {
		if sibling.ID != t.ID {
			page.Related = append(page.Related, public.Link{Label: sibling.Name, Href: public.TreatmentPath(sibling.Slug)})
		}
	}

	shareImage(&page.Page, page.Treatment.Image)
	page.Schema = public.TreatmentSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Treatment(page))
}
