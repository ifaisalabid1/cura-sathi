package public

// EnquiryForm holds what the enquiry form offers. Its fields match
// enquiry.Submission.
type EnquiryForm struct {
	Treatments []TreatmentGroup
	Consent    string // The exact words the patient agrees to.
	SourcePath string // The page the form is on.
}

// TreatmentGroup lists a specialty's treatments.
type TreatmentGroup struct {
	Specialty  string
	Treatments []TreatmentOption
}

// TreatmentOption is a treatment a patient may ask about.
type TreatmentOption struct {
	ID   int64
	Name string
}

type country struct {
	Code, Name string // Code is ISO 3166-1 alpha-2.
}

// countries are where most patients come from. Anyone else picks "Another
// country" and the coordinator asks.
var countries = []country{
	{"IN", "India"},
	{"BD", "Bangladesh"},
	{"NP", "Nepal"},
	{"BT", "Bhutan"},
	{"LK", "Sri Lanka"},
	{"MV", "Maldives"},
	{"MM", "Myanmar"},
	{"AF", "Afghanistan"},
	{"AE", "United Arab Emirates"},
	{"OM", "Oman"},
	{"SA", "Saudi Arabia"},
	{"QA", "Qatar"},
	{"KW", "Kuwait"},
	{"BH", "Bahrain"},
	{"IQ", "Iraq"},
	{"YE", "Yemen"},
	{"KE", "Kenya"},
	{"NG", "Nigeria"},
	{"TZ", "Tanzania"},
	{"UG", "Uganda"},
	{"ET", "Ethiopia"},
	{"SD", "Sudan"},
	{"SO", "Somalia"},
	{"UZ", "Uzbekistan"},
	{"GB", "United Kingdom"},
	{"US", "United States"},
	{"CA", "Canada"},
	{"AU", "Australia"},
}
