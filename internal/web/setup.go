package web

import (
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// handleSetupPage shows the form behind a setup link.
func (s *server) handleSetupPage(w http.ResponseWriter, r *http.Request) {
	s.renderSetup(w, r, http.StatusOK, nil)
}

// handleSetup saves the password and authenticator chosen through a setup link
// and shows the recovery codes, once.
func (s *server) handleSetup(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	password := r.PostFormValue("password")
	if password != r.PostFormValue("password_confirm") {
		s.renderSetup(w, r, http.StatusUnprocessableEntity, validation.Errors{
			"password_confirm": "does not match the password",
		})

		return
	}

	codes, err := s.services.Auth.CompleteSetup(r.Context(), r.PathValue("token"), password, r.PostFormValue("code"))

	var fields validation.Errors

	switch {
	case err == nil:
		noReferrer(w)
		s.render(w, r, http.StatusOK, admin.RecoveryCodes(s.adminPage(r, "Your recovery codes"), codes))
	case errors.As(err, &fields):
		s.renderSetup(w, r, http.StatusUnprocessableEntity, fields)
	case errors.Is(err, auth.ErrInvalidSetupLink):
		s.renderSetup(w, r, http.StatusNotFound, nil) // Shows that the link does not work.
	default:
		s.serverError(w, r, err)
	}
}

// renderSetup shows the setup form for the link in the address with any
// problems, or explains that the link no longer works.
func (s *server) renderSetup(w http.ResponseWriter, r *http.Request, status int, problems validation.Errors) {
	noReferrer(w)

	setup, err := s.services.Auth.Setup(r.Context(), r.PathValue("token"))
	if errors.Is(err, auth.ErrInvalidSetupLink) {
		s.render(w, r, http.StatusNotFound, admin.SetupLinkInvalid(s.adminPage(r, "Setup link not valid")))
		return
	}

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, status, admin.Setup(s.adminPage(r, "Set up your account"), admin.SetupForm{
		Action: r.URL.Path,
		Name:   setup.User.Name,
		Email:  setup.User.Email,
		QRCode: templ.SafeURL("data:image/png;base64," + base64.StdEncoding.EncodeToString(setup.QRCode)),
		Secret: setup.Secret,
		Errors: problems,
	}))
}

// noReferrer keeps the secret in a setup link out of Referer headers, even for
// requests to this site.
func noReferrer(w http.ResponseWriter) {
	w.Header().Set("Referrer-Policy", "no-referrer")
}
