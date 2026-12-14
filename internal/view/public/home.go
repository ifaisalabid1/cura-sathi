package public

import "time"

// HomePage is everything the home page shows.
type HomePage struct {
	Page

	HospitalTotal int // Every published hospital, not only those shown.
	DoctorTotal   int

	Specialties []SpecialtyCard
	Hospitals   []HospitalCard
	Doctors     []DoctorCard
	Cities      []CityLink
	Guides      []GuideCard
	FAQs        []FAQ
	Form        EnquiryForm
}

// SpecialtyCard links to a specialty.
type SpecialtyCard struct {
	Slug, Name, Summary string
	Treatments          int // How many it has. Zero hides the count.
	Image               Picture
	Eager               bool // Loads the photo at once, as a listing's first card.
}

// HospitalCard links to a hospital.
type HospitalCard struct {
	Slug, Name, Summary string
	City                string
	Accreditations      []string
	Beds                int32 // Zero when unknown.
	Image               Picture
	Eager               bool // Loads the photo at once, as a listing's first card.
}

// DoctorCard links to a doctor.
type DoctorCard struct {
	Slug, Name     string
	JobTitle       string
	Qualifications string
	Specialty      string
	Hospital       string // The first the doctor works at, or empty.
	Experience     string // Such as "25+ years", or empty.
	Languages      []string
	Image          Picture
	Eager          bool // Loads the photo at once, as a listing's first card.
}

// CityLink leads to the hospitals in a city.
type CityLink struct {
	Slug, Name string
	Hospitals  int
}

// GuideCard links to an article.
type GuideCard struct {
	Slug, Name, Summary string
	Published           time.Time
	Image               Picture
	Eager               bool // Loads the photo at once, as a listing's first card.
}

// FAQ is a question with its answer, which was cleaned when it was saved.
type FAQ struct {
	Question   string
	AnswerHTML string
}

// The addresses of public pages, kept here so every link agrees.
func SpecialtyPath(slug string) string { return "/specialties/" + slug }
func TreatmentPath(slug string) string { return "/treatments/" + slug }
func HospitalPath(slug string) string  { return "/hospitals/" + slug }
func DoctorPath(slug string) string    { return "/doctors/" + slug }
func GuidePath(slug string) string     { return "/guides/" + slug }
func CityPath(slug string) string      { return "/hospitals?city=" + slug }

// SpecialistsPath lists the doctors in a specialty.
func SpecialistsPath(slug string) string { return "/doctors?specialty=" + slug }
