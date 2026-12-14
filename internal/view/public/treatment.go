package public

// TreatmentPage is a published treatment with the hospitals and doctors who
// offer it.
type TreatmentPage struct {
	Page

	Treatment TreatmentDetail
	Hospitals []HospitalCard
	Doctors   []DoctorCard
	Guides    []GuideCard
	Related   []Link // Other treatments in the same specialty.
	FAQs      []FAQ
}

// TreatmentDetail is what the page says about the treatment itself.
type TreatmentDetail struct {
	Slug, Name, Summary string
	BodyHTML            string // Cleaned when it was saved.
	Specialty           Link
	Image               Picture
}

// Trail is the way from the home page to the treatment.
func (t TreatmentDetail) Trail() []Link {
	return []Link{{"Home", "/"}, {"Specialties", "/specialties"}, t.Specialty, {t.Name, TreatmentPath(t.Slug)}}
}

// EnquiryPath is the enquiry form, asking about the treatment.
func (t TreatmentDetail) EnquiryPath() string {
	return "/enquiry?treatment=" + t.Slug
}

// plural picks the word that agrees with n.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}
