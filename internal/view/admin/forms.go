package admin

import (
	"strings"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// SignInForm is what the sign-in page shows.
type SignInForm struct {
	Email string
	Next  string // Where to go after signing in.
	Error string
}

// CodeForm is what the page asking for a code shows.
type CodeForm struct {
	Next  string
	Error string
}

// SetupForm is what the setup page shows.
type SetupForm struct {
	Action string // The address of the setup link itself.
	Name   string
	Email  string
	QRCode templ.SafeURL // The QR code as a data: URL.
	Secret string        // For apps that cannot scan the QR code.
	Errors validation.Errors
}

// groupSecret splits a secret into groups of four, which are easier to type.
func groupSecret(secret string) string {
	var groups []string

	for len(secret) > 4 {
		groups = append(groups, secret[:4])
		secret = secret[4:]
	}

	return strings.Join(append(groups, secret), " ")
}

// invalid marks a field with a problem for screen readers and points them to
// the message below it.
func invalid(errs validation.Errors, field string) templ.Attributes {
	if errs[field] == "" {
		return nil
	}

	return templ.Attributes{"aria-invalid": "true", "aria-describedby": field + "-error"}
}
