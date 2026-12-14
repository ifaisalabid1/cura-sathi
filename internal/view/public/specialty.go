package public

// SpecialtyPage is a published specialty with its treatments, and the
// hospitals and doctors who practise it.
type SpecialtyPage struct {
	Page

	Specialty  SpecialtyDetail
	Treatments []TreatmentCard
	Hospitals  []HospitalCard
	Doctors    []DoctorCard
	FAQs       []FAQ
}

// SpecialtyDetail is what the page says about the specialty itself.
type SpecialtyDetail struct {
	Slug, Name, Summary string
	BodyHTML            string // Cleaned when it was saved.
	Image               Picture
}

// TreatmentCard links to a treatment.
type TreatmentCard struct {
	Slug, Name, Summary string
}

// Trail is the way from the home page to the specialty.
func (s SpecialtyDetail) Trail() []Link {
	return []Link{{"Home", "/"}, {"Specialties", "/specialties"}, {s.Name, SpecialtyPath(s.Slug)}}
}

// EnquiryPath is the enquiry form. The form has no specialty field, but the
// address is saved with the enquiry, so staff can see where it came from.
func (s SpecialtyDetail) EnquiryPath() string {
	return "/enquiry?specialty=" + s.Slug
}
