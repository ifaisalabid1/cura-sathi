package web

import (
	"cmp"
	"net/http"
	"slices"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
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

	if len(page.Specialties) > 0 {
		page.Specialties[0].Eager = true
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

// handlePublicHospitals lists the published hospitals. A city in the query,
// such as /hospitals?city=mumbai, narrows the list to that city and makes it
// a page of its own, with its own title and canonical address.
func (s *server) handlePublicHospitals(w http.ResponseWriter, r *http.Request) {
	hospitals, err := s.services.Catalog.PublishedHospitals(r.Context(), catalog.HospitalFilter{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := public.HospitalsPage{
		Page: s.publicPage(r,
			"Partner hospitals in India | Cura Sathi",
			"Compare partner hospitals across India by city, accreditation and treatment, and get a free specialist opinion. No fee: you pay the hospital directly."),
		Cities: citiesOf(hospitals),
		Total:  len(hospitals),
	}

	// Only a city with published hospitals has a page, so search engines
	// never find an empty one.
	if slug := r.URL.Query().Get("city"); slug != "" {
		i := slices.IndexFunc(page.Cities, func(c public.CityLink) bool { return c.Slug == slug })
		if i < 0 {
			s.notFound(w, r)
			return
		}

		city := page.Cities[i]
		page.City = &city
		page.Title = page.Heading() + " | Cura Sathi"
		page.Description = "Compare partner hospitals in " + city.Name +
			" and get a free specialist opinion. No fee: you pay the hospital directly."
		page.Canonical = s.cfg.BaseURL + public.CityPath(city.Slug)

		hospitals = slices.DeleteFunc(hospitals, func(h db.ListPublishedHospitalsRow) bool { return h.CitySlug != slug })
	}

	page.Hospitals = s.hospitalCards(hospitals)
	if len(page.Hospitals) > 0 {
		page.Hospitals[0].Eager = true
	}
	page.Schema = public.HospitalsSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Hospitals(page))
}

// handlePublicDoctors lists the published doctors. A specialty in the query,
// such as /doctors?specialty=oncology, narrows the list to that specialty and
// makes it a page of its own, with its own title and canonical address.
func (s *server) handlePublicDoctors(w http.ResponseWriter, r *http.Request) {
	doctors, err := s.services.Catalog.PublishedDoctors(r.Context(), catalog.DoctorFilter{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := public.DoctorsPage{
		Page: s.publicPage(r,
			"Specialist doctors in India | Cura Sathi",
			"Find senior specialists at partner hospitals across India and ask for a free opinion on your reports. No fee: you pay the hospital directly."),
		Specialties: specialtiesOf(doctors),
		Total:       len(doctors),
	}

	// Only a specialty with published doctors has a page, so search engines
	// never find an empty one.
	if slug := r.URL.Query().Get("specialty"); slug != "" {
		i := slices.IndexFunc(page.Specialties, func(sp public.SpecialtyLink) bool { return sp.Slug == slug })
		if i < 0 {
			s.notFound(w, r)
			return
		}

		specialty := page.Specialties[i]
		page.Specialty = &specialty
		page.Title = page.Heading() + " in India | Cura Sathi"
		page.Description = "Find senior " + specialty.Name + " specialists at partner hospitals in India and ask for a free opinion on your reports."
		page.Canonical = s.cfg.BaseURL + public.SpecialistsPath(specialty.Slug)

		doctors = slices.DeleteFunc(doctors, func(d db.ListPublishedDoctorsRow) bool { return d.SpecialtySlug != slug })
	}

	page.Doctors = s.doctorCards(doctors)

	if len(page.Doctors) > 0 {
		page.Doctors[0].Eager = true
	}

	page.Schema = public.DoctorsSchema(s.cfg.BaseURL, page)

	s.render(w, r, http.StatusOK, public.Doctors(page))
}

// specialtiesOf counts the doctors in each specialty, busiest first.
func specialtiesOf(doctors []db.ListPublishedDoctorsRow) []public.SpecialtyLink {
	var specialties []public.SpecialtyLink

	for _, d := range doctors {
		i := slices.IndexFunc(specialties, func(sp public.SpecialtyLink) bool { return sp.Slug == d.SpecialtySlug })
		if i < 0 {
			specialties = append(specialties, public.SpecialtyLink{Slug: d.SpecialtySlug, Name: d.SpecialtyName})
			i = len(specialties) - 1
		}

		specialties[i].Doctors++
	}

	slices.SortStableFunc(specialties, func(a, b public.SpecialtyLink) int {
		return cmp.Or(cmp.Compare(b.Doctors, a.Doctors), cmp.Compare(a.Name, b.Name))
	})

	return specialties
}
