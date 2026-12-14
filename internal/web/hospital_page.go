package web

import (
	"cmp"
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handlePublicHospital shows a published hospital. A slug it had before leads to
// the current one, so old links and search results keep working.
func (s *server) handlePublicHospital(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := r.PathValue("slug")

	found, err := s.services.Catalog.PublishedHospital(ctx, slug)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	h, city := found.Hospital, found.City

	if h.Slug != slug {
		http.Redirect(w, r, public.HospitalPath(h.Slug), http.StatusMovedPermanently)
		return
	}

	// Only published doctors and questions are listed.
	doctors, err := s.services.Catalog.PublishedDoctors(ctx, catalog.DoctorFilter{HospitalID: &h.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	faqs, err := s.services.Content.PublishedFAQs(ctx, content.FAQOwner{HospitalID: &h.ID})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := public.HospitalPage{
		Page: s.publicPage(r,
			cmp.Or(h.SEOTitle, h.Name+", "+city.Name)+" | Cura Sathi",
			cmp.Or(h.SEODescription, h.Summary)),
		Hospital: public.HospitalDetail{
			Slug:        h.Slug,
			Name:        h.Name,
			Summary:     h.Summary,
			BodyHTML:    h.BodyHTML,
			Address:     h.Address,
			City:        city.Name,
			State:       city.State,
			Established: derefOr(h.EstablishedYear, 0),
			Beds:        derefOr(h.BedCount, 0),
			Image:       s.picture(found.ImageKey, found.ImageAlt, found.ImageWidth, found.ImageHeight),
		},
		Doctors: s.doctorCards(doctors),
		FAQs:    faqsOf(faqs),
	}

	for _, a := range found.Accreditations {
		page.Hospital.Accreditations = append(page.Hospital.Accreditations,
			public.Accreditation{Name: a.Name, FullName: a.FullName})
	}

	// The treatments come sorted by specialty, so each specialty's run is
	// gathered in turn. Drafts were left out by the query.
	for _, t := range found.Treatments {
		n := len(page.Specialties)
		if n == 0 || page.Specialties[n-1].Name != t.SpecialtyName {
			page.Specialties = append(page.Specialties, public.SpecialtyLinks{Name: t.SpecialtyName})
			n++
		}

		page.Specialties[n-1].Treatments = append(page.Specialties[n-1].Treatments,
			public.Link{Label: t.Name, Href: public.TreatmentPath(t.Slug)})
	}

	shareImage(&page.Page, page.Hospital.Image)
	page.Schema = public.HospitalSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Hospital(page))
}
