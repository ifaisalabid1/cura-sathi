package public

import (
	"strings"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// EnquiryForm holds what the enquiry form offers and, after a failed attempt,
// what the patient entered and what was wrong with it. Its fields match
// enquiry.Submission.
type EnquiryForm struct {
	Treatments []TreatmentGroup
	Consent    string // The exact words the patient agrees to.
	SourcePath string // The page the form was first shown on.
	Values     EnquiryValues
	Errors     validation.Errors
	Hospital   *Subject // What the patient is asking about, if they came
	Doctor     *Subject // from a hospital's or doctor's page.
	BotCheck   BotCheck
}

// BotCheck is the Cloudflare Turnstile widget that tells people from bots.
type BotCheck struct {
	SiteKey string
	Action  string // Names this form, so a token made for another is refused.
}

// EnquiryValues are what the patient entered. Browsers never refill a file
// field, so reports are not among them.
type EnquiryValues struct {
	Name, Phone, Email, Country, Message string
	TreatmentID                          int64
	Consent                              bool
}

// Subject is a hospital or doctor an enquiry is about.
type Subject struct {
	ID     int64
	Slug   string
	Name   string
	Detail string // Such as the city or specialty.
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

// Offers reports whether id is one of the treatments in the form.
func (f EnquiryForm) Offers(id int64) bool {
	for _, group := range f.Treatments {
		for _, t := range group.Treatments {
			if t.ID == id {
				return true
			}
		}
	}

	return false
}

// describe links a field to its hint and its problem, if it has either, and
// marks it invalid when it has a problem.
func (f EnquiryForm) describe(name, id string, hint bool) templ.Attributes {
	var ids []string

	if hint {
		ids = append(ids, id+"-hint")
	}

	attrs := templ.Attributes{}

	if f.Errors[name] != "" {
		ids = append(ids, id+"-error")
		attrs["aria-invalid"] = "true"
	}

	if len(ids) > 0 {
		attrs["aria-describedby"] = strings.Join(ids, " ")
	}

	return attrs
}

// EnquiryPage is the form on a page of its own.
type EnquiryPage struct {
	Page

	Form EnquiryForm
}

// ThanksPage confirms that an enquiry arrived.
type ThanksPage struct {
	Page

	Reference string // Empty if the address did not carry a valid one.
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
