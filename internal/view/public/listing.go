package public

import "slices"

// The headings of the listing pages.
const (
	SpecialtiesHeading = "Medical specialties"
	TreatmentsHeading  = "Treatments in India"
)

// The trails to the listing pages, from the home page.
var (
	SpecialtiesTrail = []Link{{"Home", "/"}, {"Specialties", "/specialties"}}
	TreatmentsTrail  = []Link{{"Home", "/"}, {"Treatments", "/treatments"}}
	HospitalsTrail   = []Link{{"Home", "/"}, {"Hospitals", "/hospitals"}}
)

// SpecialtiesPage lists every published specialty.
type SpecialtiesPage struct {
	Page

	Specialties []SpecialtyCard
}

// TreatmentsPage lists every published treatment, by specialty.
type TreatmentsPage struct {
	Page

	Sections []TreatmentSection
}

// TreatmentSection is one specialty's treatments.
type TreatmentSection struct {
	Specialty  SpecialtyCard
	Treatments []TreatmentCard
}

// HospitalsPage lists the published hospitals, in one city or all of them.
type HospitalsPage struct {
	Page

	City      *CityLink  // The city shown, or nil for every city.
	Cities    []CityLink // Every city with a published hospital.
	Total     int        // The published hospitals in every city.
	Hospitals []HospitalCard
}

// Heading names the page.
func (p HospitalsPage) Heading() string {
	if p.City != nil {
		return "Hospitals in " + p.City.Name
	}

	return "Partner hospitals in India"
}

// Intro introduces the list.
func (p HospitalsPage) Intro() string {
	if p.City != nil {
		return hospitalCount(p.City.Hospitals) + " in " + p.City.Name +
			" that we work with. Open one to see its treatments, accreditations and doctors."
	}

	return "The hospitals we work with across India. Choose a city, or open a hospital to see its treatments, accreditations and doctors."
}

// Trail is the way from the home page to the list.
func (p HospitalsPage) Trail() []Link {
	if p.City != nil {
		return append(slices.Clone(HospitalsTrail), Link{p.City.Name, CityPath(p.City.Slug)})
	}

	return HospitalsTrail
}

// showing reports whether the list is narrowed to the city with slug. An
// empty slug stands for every city.
func (p HospitalsPage) showing(slug string) bool {
	if p.City == nil {
		return slug == ""
	}

	return p.City.Slug == slug
}
