package public

import "slices"

// The headings of the listing pages.
const (
	SpecialtiesHeading = "Medical specialties"
	TreatmentsHeading  = "Treatments in India"
	GuidesHeading      = "Patient guides"
)

// The trails to the listing pages, from the home page.
var (
	SpecialtiesTrail = []Link{{"Home", "/"}, {"Specialties", "/specialties"}}
	TreatmentsTrail  = []Link{{"Home", "/"}, {"Treatments", "/treatments"}}
	HospitalsTrail   = []Link{{"Home", "/"}, {"Hospitals", "/hospitals"}}
	DoctorsTrail     = []Link{{"Home", "/"}, {"Doctors", "/doctors"}}
	GuidesTrail      = []Link{{"Home", "/"}, {"Guides", "/guides"}}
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

// DoctorsPage lists the published doctors, in one specialty or all of them.
type DoctorsPage struct {
	Page

	Specialty   *SpecialtyLink  // The specialty shown, or nil for every one.
	Specialties []SpecialtyLink // Every specialty with a published doctor.
	Total       int             // The published doctors in every specialty.
	Doctors     []DoctorCard
}

// SpecialtyLink leads to the doctors in a specialty.
type SpecialtyLink struct {
	Slug, Name string
	Doctors    int
}

// Heading names the page.
func (p DoctorsPage) Heading() string {
	if p.Specialty != nil {
		return p.Specialty.Name + " specialists"
	}

	return "Specialist doctors in India"
}

// Intro introduces the list.
func (p DoctorsPage) Intro() string {
	if p.Specialty != nil {
		return "Senior " + p.Specialty.Name + " specialists at our partner hospitals. Open a profile to see their experience, treatments and hospitals."
	}

	return "Senior specialists at our partner hospitals. Choose a specialty, or open a profile to see a doctor's experience, treatments and hospitals."
}

// Trail is the way from the home page to the list.
func (p DoctorsPage) Trail() []Link {
	if p.Specialty != nil {
		return append(slices.Clone(DoctorsTrail), Link{p.Specialty.Name, SpecialistsPath(p.Specialty.Slug)})
	}

	return DoctorsTrail
}

// showing reports whether the list is narrowed to the specialty with slug. An
// empty slug stands for every specialty.
func (p DoctorsPage) showing(slug string) bool {
	if p.Specialty == nil {
		return slug == ""
	}

	return p.Specialty.Slug == slug
}

// GuidesPage lists the published guides, newest first.
type GuidesPage struct {
	Page

	Guides []GuideCard
}
