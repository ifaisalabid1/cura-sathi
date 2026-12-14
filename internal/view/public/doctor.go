package public

import "strings"

// DoctorPage is a published doctor with where they work and what they treat.
type DoctorPage struct {
	Page

	Doctor     DoctorDetail
	Hospitals  []HospitalLink
	Treatments []Link
}

// DoctorDetail is what the page says about the doctor.
type DoctorDetail struct {
	Slug, Name, Summary string
	BodyHTML            string // Cleaned when it was saved.
	JobTitle            string
	Qualifications      string
	Specialty           Link
	Experience          string // Such as "25+ years", or empty.
	Languages           []string
	Image               Picture
}

// HospitalLink leads to a hospital in a city.
type HospitalLink struct {
	Link

	City string
}

// Trail is the way from the home page to the doctor.
func (d DoctorDetail) Trail() []Link {
	return []Link{{"Home", "/"}, {"Doctors", "/doctors"}, {d.Name, DoctorPath(d.Slug)}}
}

// EnquiryPath is the enquiry form, asking for the doctor's opinion.
func (d DoctorDetail) EnquiryPath() string {
	return "/enquiry?doctor=" + d.Slug
}

// SpokenLanguages lists the languages the doctor consults in.
func (d DoctorDetail) SpokenLanguages() string {
	return strings.Join(d.Languages, ", ")
}
