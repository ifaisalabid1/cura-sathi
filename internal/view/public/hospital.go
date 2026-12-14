package public

// HospitalPage is a published hospital with what it offers.
type HospitalPage struct {
	Page

	Hospital    HospitalDetail
	Specialties []SpecialtyLinks // The hospital's treatments, by specialty.
	Doctors     []DoctorCard
	FAQs        []FAQ
}

// HospitalDetail is what the page says about the hospital itself.
type HospitalDetail struct {
	Slug, Name, Summary string
	BodyHTML            string // Cleaned when it was saved.
	Address             string
	City, State         string
	Established         int32 // Zero when unknown.
	Beds                int32 // Zero when unknown.
	Accreditations      []Accreditation
	Image               Picture
}

// Accreditation is a quality standard a hospital meets.
type Accreditation struct {
	Name     string // Such as "JCI".
	FullName string // Such as "Joint Commission International".
}

// SpecialtyLinks lists links to treatments within one specialty.
type SpecialtyLinks struct {
	Name       string
	Treatments []Link
}

// Link is a labelled address.
type Link struct {
	Label, Href string
}

// EnquiryPath is the enquiry form, asking about a hospital.
func (h HospitalDetail) EnquiryPath() string {
	return "/enquiry?hospital=" + h.Slug
}
