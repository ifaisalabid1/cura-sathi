package web

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// handleSignIn checks the email and password, then asks for a code.
func (s *server) handleSignIn(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	challenge, err := s.services.Auth.StartSignIn(r.Context(), r.PostFormValue("email"), r.PostFormValue("password"))
	if err != nil {
		s.authError(w, r, err)
		return
	}

	s.setCookie(w, challengeCookie, challenge.Value, challenge.ExpiresAt)

	next := url.QueryEscape(safeNext(r.PostFormValue("next")))
	http.Redirect(w, r, "/admin/sign-in/code?next="+next, http.StatusSeeOther)
}

// handleSignInCode checks the code from the authenticator app, or a recovery
// code, and starts a session.
func (s *server) handleSignInCode(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	session, err := s.services.Auth.FinishSignIn(r.Context(), s.cookieValue(r, challengeCookie), r.PostFormValue("code"))
	if err != nil {
		if errors.Is(err, auth.ErrChallengeExpired) {
			s.clearCookie(w, challengeCookie)
		}

		s.authError(w, r, err)

		return
	}

	// A session from before is ended, so each sign-in has a token of its own.
	if old := s.cookieValue(r, sessionCookie); old != "" {
		if err := s.services.Auth.SignOut(r.Context(), old); err != nil {
			s.serverError(w, r, err)
			return
		}
	}

	s.clearCookie(w, challengeCookie)
	s.setCookie(w, sessionCookie, session.Value, session.ExpiresAt)
	http.Redirect(w, r, safeNext(r.PostFormValue("next")), http.StatusSeeOther)
}

// handleSignOut ends the session.
func (s *server) handleSignOut(w http.ResponseWriter, r *http.Request) {
	if err := s.services.Auth.SignOut(r.Context(), s.cookieValue(r, sessionCookie)); err != nil {
		s.serverError(w, r, err)
		return
	}

	s.clearCookie(w, sessionCookie)
	http.Redirect(w, r, "/admin/sign-in", http.StatusSeeOther)
}

// handleSetup saves the password and authenticator chosen through a setup link
// and shows the recovery codes, once.
func (s *server) handleSetup(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	codes, err := s.services.Auth.CompleteSetup(r.Context(), r.PathValue("token"),
		r.PostFormValue("password"), r.PostFormValue("code"))
	if err != nil {
		s.authError(w, r, err)
		return
	}

	// A plain list until the admin pages exist.
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "Your account is ready. Keep these recovery codes somewhere safe:\n\n%s\n",
		strings.Join(codes, "\n"))
}

// handleDashboard is a stand-in until the admin pages exist.
func (s *server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	staff := staffFrom(r.Context())

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "Signed in as %s (%s)\n", staff.Name, staff.Role)
}

// authError answers a failed sign-in or setup. Until the admin pages exist it
// sends the message as plain text; then it will show the form again.
func (s *server) authError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		locked *auth.LockedError
		fields validation.Errors
	)

	switch {
	case errors.As(err, &locked):
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(locked.RetryAfter.Seconds()))))
		http.Error(w, "Too many failed attempts. Please try again in "+locked.RetryAfter.String()+".",
			http.StatusTooManyRequests)
	case errors.Is(err, auth.ErrInvalidCredentials):
		http.Error(w, "The email or password is not correct.", http.StatusUnauthorized)
	case errors.Is(err, auth.ErrInvalidCode):
		http.Error(w, "That code is not correct, or was used before.", http.StatusUnauthorized)
	case errors.Is(err, auth.ErrChallengeExpired):
		http.Error(w, "Signing in took too long. Please start again.", http.StatusUnauthorized)
	case errors.Is(err, auth.ErrInvalidSetupLink):
		http.Error(w, "This setup link has expired or was already used. Ask an admin for a new one.",
			http.StatusNotFound)
	case errors.As(err, &fields):
		http.Error(w, fields.Error(), http.StatusUnprocessableEntity)
	default:
		s.serverError(w, r, err)
	}
}

// parseForm reads a posted form, or answers with an error and returns false.
func (s *server) parseForm(w http.ResponseWriter, r *http.Request) bool {
	err := r.ParseForm()
	if err == nil {
		return true
	}

	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		http.Error(w, "The request is too large.", http.StatusRequestEntityTooLarge)
	} else {
		http.Error(w, "The form could not be read.", http.StatusBadRequest)
	}

	return false
}

// serverError logs an unexpected error and answers with a plain 500, keeping
// the details out of the response.
func (s *server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.ErrorContext(r.Context(), "request failed", "error", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
