package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

const (
	sessionCookie   = "session"
	challengeCookie = "sign-in" // Between the password and the code.
)

// cookieName adds the __Host- prefix in production. Browsers then accept the
// cookie only over HTTPS, for this exact host and for the whole site.
func (s *server) cookieName(name string) string {
	if s.cfg.Production {
		return "__Host-" + name
	}

	return name
}

// setCookie stores a secret that scripts cannot read and that other sites
// cannot send along with their own forms.
func (s *server) setCookie(w http.ResponseWriter, name, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cookieName(name),
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.cfg.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *server) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cookieName(name),
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cfg.Production,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *server) cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(s.cookieName(name))
	if err != nil {
		return ""
	}

	return cookie.Value
}

// requireStaff lets only signed-in staff through. A visitor who is not signed
// in is sent to the sign-in page, or gets 401 if they were not asking for a
// page.
func (s *server) requireStaff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token := s.cookieValue(r, sessionCookie); token != "" {
			user, err := s.services.Auth.Authenticate(r.Context(), token)
			if err == nil {
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), staffKey, user)))
				return
			}

			if !errors.Is(err, auth.ErrNotSignedIn) {
				s.serverError(w, r, err)
				return
			}

			s.clearCookie(w, sessionCookie)
		}

		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			http.Redirect(w, r, "/admin/sign-in?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}

		s.errorPage(w, r, http.StatusUnauthorized, "Your session has ended. Sign in again, then repeat what you were doing.")
	})
}

// staffFrom returns the signed-in staff member. Use it only behind requireStaff.
func staffFrom(ctx context.Context) db.User {
	user, _ := ctx.Value(staffKey).(db.User)
	return user
}

// safeNext returns where to go after signing in. Only admin pages qualify, so
// a crafted sign-in link cannot send staff to another site.
func safeNext(next string) string {
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" || u.User != nil ||
		strings.Contains(next, `\`) || !strings.HasPrefix(u.Path, "/admin/") {
		return "/admin/"
	}

	return u.RequestURI()
}

// requireAdmin lets only admins through. Use it inside requireStaff.
func (s *server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if staffFrom(r.Context()).Role != db.UserRoleAdmin {
			s.errorPage(w, r, http.StatusForbidden, "Only admins can do this. Ask an admin if it needs doing.")
			return
		}

		next.ServeHTTP(w, r)
	})
}
