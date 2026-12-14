package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// problemTitles name the errors staff and visitors can run into.
var problemTitles = map[int]string{
	http.StatusBadRequest:            "The form could not be read",
	http.StatusUnauthorized:          "You have been signed out",
	http.StatusForbidden:             "Not allowed",
	http.StatusNotFound:              "Page not found",
	http.StatusConflict:              "This cannot be changed",
	http.StatusRequestEntityTooLarge: "Too large",
	http.StatusTooManyRequests:       "Too many requests",
	http.StatusInternalServerError:   "Something went wrong",
}

// errorPage answers with an error, on a page in the admin design for admin
// addresses and in the public design for all others.
func (s *server) errorPage(w http.ResponseWriter, r *http.Request, status int, message string) {
	title, ok := problemTitles[status]
	if !ok {
		title = http.StatusText(status)
	}

	var requestID string
	if status >= http.StatusInternalServerError {
		requestID = infoFrom(r.Context()).ID
	}

	var page templ.Component

	if isAdminPath(r.URL.Path) {
		problem := admin.Problem{Status: status, Message: message, RequestID: requestID}
		page = admin.ErrorPage(s.adminPage(r, title), problem)
	} else {
		p := s.publicPage(r, title+" | Cura Sathi", message)
		p.NoIndex = true
		page = public.ErrorPage(p, public.Problem{Status: status, Title: title, Message: message, RequestID: requestID})
	}

	// Not through render, which answers its own failures with this page.
	if err := writePage(w, r, status, page); err != nil {
		s.logger.ErrorContext(r.Context(), "error page failed", "error", err)
		http.Error(w, message, status)
	}
}

func (s *server) notFound(w http.ResponseWriter, r *http.Request) {
	s.errorPage(w, r, http.StatusNotFound, "This page does not exist, or what it showed has been deleted.")
}

// failed answers a request that a service refused or could not finish.
func (s *server) failed(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, database.ErrNotFound):
		s.notFound(w, r)
	case errors.Is(err, database.ErrInUse):
		s.errorPage(w, r, http.StatusConflict, "Other records still use this, so it cannot be deleted. Remove it from them first.")
	case errors.Is(err, enquiry.ErrErased):
		s.errorPage(w, r, http.StatusConflict, "This enquiry has been erased, so it can no longer be changed.")
	default:
		s.serverError(w, r, err)
	}
}

// blameName moves an address problem, such as a clash, to the name when the
// address was left empty, because it was then made from the name, and the name
// is what to change.
func blameName(problems validation.Errors, typedSlug string) {
	if strings.TrimSpace(typedSlug) == "" && problems["slug"] != "" && problems["name"] == "" {
		problems["name"] = "gives a web address that " + problems["slug"] + ". Change it, or type a different web address"
		delete(problems, "slug")
	}
}

// serverError logs an unexpected error and answers with a 500, keeping the
// details out of the response.
func (s *server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.ErrorContext(r.Context(), "request failed", "error", err)
	s.errorPage(w, r, http.StatusInternalServerError, "The server could not finish this request. Please try again.")
}
