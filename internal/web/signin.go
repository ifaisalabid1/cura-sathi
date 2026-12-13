package web

import (
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// handleSignInPage shows the sign-in form, or the dashboard to staff who are
// already signed in.
func (s *server) handleSignInPage(w http.ResponseWriter, r *http.Request) {
	if s.signedIn(r) {
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
		return
	}

	s.render(w, r, http.StatusOK, admin.SignIn(s.adminPage(r, "Sign in"), admin.SignInForm{
		Next: safeNext(r.URL.Query().Get("next")),
	}))
}

// handleSignIn checks the email and password, then asks for a code.
func (s *server) handleSignIn(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	form := admin.SignInForm{
		Email: r.PostFormValue("email"),
		Next:  safeNext(r.PostFormValue("next")),
	}

	challenge, err := s.services.Auth.StartSignIn(r.Context(), form.Email, r.PostFormValue("password"))
	if err != nil {
		s.signInFailed(w, r, err, form)
		return
	}

	s.setCookie(w, challengeCookie, challenge.Value, challenge.ExpiresAt)
	http.Redirect(w, r, "/admin/sign-in/code?next="+url.QueryEscape(form.Next), http.StatusSeeOther)
}

// handleCodePage asks for the code, once the password was right.
func (s *server) handleCodePage(w http.ResponseWriter, r *http.Request) {
	if s.cookieValue(r, challengeCookie) == "" {
		http.Redirect(w, r, "/admin/sign-in", http.StatusSeeOther)
		return
	}

	s.render(w, r, http.StatusOK, admin.SignInCode(s.adminPage(r, "Enter your code"), admin.CodeForm{
		Next: safeNext(r.URL.Query().Get("next")),
	}))
}

// handleSignInCode checks the code from the authenticator app, or a recovery
// code, and starts a session.
func (s *server) handleSignInCode(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	next := safeNext(r.PostFormValue("next"))

	session, err := s.services.Auth.FinishSignIn(r.Context(), s.cookieValue(r, challengeCookie), r.PostFormValue("code"))
	if errors.Is(err, auth.ErrChallengeExpired) {
		s.clearCookie(w, challengeCookie)
		s.signInFailed(w, r, err, admin.SignInForm{Next: next})

		return
	}

	if err != nil {
		status, message, ok := authProblem(w, err)
		if !ok {
			s.serverError(w, r, err)
			return
		}

		s.render(w, r, status, admin.SignInCode(s.adminPage(r, "Enter your code"), admin.CodeForm{
			Next:  next,
			Error: message,
		}))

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
	http.Redirect(w, r, next, http.StatusSeeOther)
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

// signInFailed shows the sign-in form again with what went wrong. The email is
// kept; the password never is.
func (s *server) signInFailed(w http.ResponseWriter, r *http.Request, err error, form admin.SignInForm) {
	status, message, ok := authProblem(w, err)
	if !ok {
		s.serverError(w, r, err)
		return
	}

	form.Error = message
	s.render(w, r, status, admin.SignIn(s.adminPage(r, "Sign in"), form))
}

// authProblem turns a failed sign-in into a status and a message for the
// form. It returns false for an error that was not the visitor's doing.
func authProblem(w http.ResponseWriter, err error) (status int, message string, ok bool) {
	var locked *auth.LockedError

	switch {
	case errors.As(err, &locked):
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(locked.RetryAfter.Seconds()))))
		return http.StatusTooManyRequests, "Too many failed attempts. Please try again in " + locked.RetryAfter.String() + ".", true
	case errors.Is(err, auth.ErrInvalidCredentials):
		return http.StatusUnauthorized, "The email or password is not correct.", true
	case errors.Is(err, auth.ErrInvalidCode):
		return http.StatusUnauthorized, "That code is not correct, or was used before.", true
	case errors.Is(err, auth.ErrChallengeExpired):
		return http.StatusUnauthorized, "Signing in took too long. Please start again.", true
	default:
		return 0, "", false
	}
}

// signedIn reports whether the request comes with a working session.
func (s *server) signedIn(r *http.Request) bool {
	token := s.cookieValue(r, sessionCookie)
	if token == "" {
		return false
	}

	_, err := s.services.Auth.Authenticate(r.Context(), token)

	return err == nil
}

// parseForm reads a posted form, or answers with an error and returns false.
func (s *server) parseForm(w http.ResponseWriter, r *http.Request) bool {
	return s.formRead(w, r, r.ParseForm())
}

// parseUpload reads a posted form with files. Up to 1 MB of the files is kept
// in memory and the rest in temporary files, which the server removes after
// the request.
func (s *server) parseUpload(w http.ResponseWriter, r *http.Request) bool {
	return s.formRead(w, r, r.ParseMultipartForm(1<<20))
}

// formRead answers a form that could not be read, and reports whether it was.
func (s *server) formRead(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return true
	}

	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		s.errorPage(w, r, http.StatusRequestEntityTooLarge, "What you sent is larger than this form accepts.")
	} else {
		s.errorPage(w, r, http.StatusBadRequest, "Please go back and try again.")
	}

	return false
}
