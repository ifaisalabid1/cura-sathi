package web

import (
	"cmp"
	"net/http"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handlePublicDoctor shows a published doctor with the hospitals they work at
// and the treatments they perform. A slug they had before leads to the
// current one.
func (s *server) handlePublicDoctor(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	// The hospitals and treatments come with the doctor, without drafts.
	d, err := s.services.Catalog.PublishedDoctor(r.Context(), slug)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	if d.Slug != slug {
		http.Redirect(w, r, public.DoctorPath(d.Slug), http.StatusMovedPermanently)
		return
	}

	page := public.DoctorPage{
		Page: s.publicPage(r,
			cmp.Or(d.SEOTitle, d.Name+", "+d.SpecialtyName)+" | Cura Sathi",
			cmp.Or(d.SEODescription, d.Summary)),
		Doctor: public.DoctorDetail{
			Slug:           d.Slug,
			Name:           d.Name,
			Summary:        d.Summary,
			BodyHTML:       d.BodyHTML,
			JobTitle:       d.JobTitle,
			Qualifications: d.Qualifications,
			Specialty:      public.Link{Label: d.SpecialtyName, Href: public.SpecialtyPath(d.SpecialtySlug)},
			Experience:     experience(d.PractisingSince, time.Now()),
			Languages:      d.Languages,
			Image:          s.picture(d.ImageKey, d.ImageAlt, d.ImageWidth, d.ImageHeight),
		},
	}

	for _, h := range d.Hospitals {
		page.Hospitals = append(page.Hospitals, public.HospitalLink{
			Link: public.Link{Label: h.Name, Href: public.HospitalPath(h.Slug)},
			City: h.CityName,
		})
	}

	for _, t := range d.Treatments {
		page.Treatments = append(page.Treatments, public.Link{Label: t.Name, Href: public.TreatmentPath(t.Slug)})
	}

	shareImage(&page.Page, page.Doctor.Image)
	page.Schema = public.DoctorSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Doctor(page))
}
