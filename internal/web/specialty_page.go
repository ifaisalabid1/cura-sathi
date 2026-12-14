package web

import (
	"cmp"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handlePublicSpecialty shows a published specialty with its treatments and
// the hospitals and doctors who practise it. A slug it had before leads to the
// current one.
func (s *server) handlePublicSpecialty(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := r.PathValue("slug")

	found, err := s.services.Catalog.PublishedSpecialty(ctx, slug)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	sp := found.Specialty

	if sp.Slug != slug {
		http.Redirect(w, r, public.SpecialtyPath(sp.Slug), http.StatusMovedPermanently)
		return
	}

	// Each list holds only published records.
	treatments, err := s.services.Catalog.PublishedTreatments(ctx, &sp.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	hospitals, err := s.services.Catalog.PublishedHospitals(ctx, catalog.HospitalFilter{SpecialtyID: &sp.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	doctors, err := s.services.Catalog.PublishedDoctors(ctx, catalog.DoctorFilter{SpecialtyID: &sp.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	faqs, err := s.services.Content.PublishedFAQs(ctx, content.FAQOwner{SpecialtyID: &sp.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := public.SpecialtyPage{
		Page: s.publicPage(r,
			cmp.Or(sp.SEOTitle, sp.Name+" in India")+" | Cura Sathi",
			cmp.Or(sp.SEODescription, sp.Summary)),
		Specialty: public.SpecialtyDetail{
			Slug:     sp.Slug,
			Name:     sp.Name,
			Summary:  sp.Summary,
			BodyHTML: sp.BodyHTML,
			Image:    s.picture(found.ImageKey, found.ImageAlt, found.ImageWidth, found.ImageHeight),
		},
		Hospitals: s.hospitalCards(hospitals),
		Doctors:   s.doctorCards(doctors),
		FAQs:      faqsOf(faqs),
	}

	for _, t := range treatments {
		page.Treatments = append(page.Treatments, public.TreatmentCard{Slug: t.Slug, Name: t.Name, Summary: t.Summary})
	}

	shareImage(&page.Page, page.Specialty.Image)
	page.Schema = public.SpecialtySchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Specialty(page))
}
