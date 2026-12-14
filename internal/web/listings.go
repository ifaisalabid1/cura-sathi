package web

import (
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handlePublicSpecialties lists the published specialties, with how many
// published treatments each has.
func (s *server) handlePublicSpecialties(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	specialties, err := s.services.Catalog.PublishedSpecialties(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	treatments, err := s.services.Catalog.PublishedTreatments(ctx, nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	counts := make(map[string]int)
	for _, t := range treatments {
		counts[t.SpecialtySlug]++
	}

	page := public.SpecialtiesPage{
		Page: s.publicPage(r,
			"Medical specialties in India | Cura Sathi",
			"Browse the medical specialties our partner hospitals in India offer and get a free specialist opinion. No fee: you pay the hospital directly."),
	}

	for _, sp := range specialties {
		page.Specialties = append(page.Specialties, public.SpecialtyCard{
			Slug:       sp.Slug,
			Name:       sp.Name,
			Summary:    sp.Summary,
			Treatments: counts[sp.Slug],
			Image:      s.picture(sp.ImageKey, sp.ImageAlt, sp.ImageWidth, sp.ImageHeight),
		})
	}

	page.Schema = public.SpecialtiesSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Specialties(page))
}

// handlePublicTreatments lists the published treatments under their
// specialties, both in name order.
func (s *server) handlePublicTreatments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	specialties, err := s.services.Catalog.PublishedSpecialties(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	treatments, err := s.services.Catalog.PublishedTreatments(ctx, nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	bySpecialty := make(map[string][]public.TreatmentCard)
	for _, t := range treatments {
		bySpecialty[t.SpecialtySlug] = append(bySpecialty[t.SpecialtySlug],
			public.TreatmentCard{Slug: t.Slug, Name: t.Name, Summary: t.Summary})
	}

	page := public.TreatmentsPage{
		Page: s.publicPage(r,
			"Treatments in India | Cura Sathi",
			"Browse treatments at accredited partner hospitals in India, grouped by specialty, and get a free specialist opinion and plan."),
	}

	// A specialty with no published treatments is left out.
	for _, sp := range specialties {
		if cards := bySpecialty[sp.Slug]; len(cards) > 0 {
			page.Sections = append(page.Sections, public.TreatmentSection{
				Specialty:  public.SpecialtyCard{Slug: sp.Slug, Name: sp.Name},
				Treatments: cards,
			})
		}
	}

	page.Schema = public.TreatmentsSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Treatments(page))
}
