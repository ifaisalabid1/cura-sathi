package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleEnquiries(w http.ResponseWriter, r *http.Request) {
	filter := inboxFilter(r)
	staff := staffFrom(r.Context())

	query := enquiry.Filter{
		Search:         filter.Search,
		UnassignedOnly: filter.Assigned == "none",
		Page:           filter.Page,
	}

	if filter.Status != "" {
		query.Status = &filter.Status
	}

	if filter.Assigned == "me" {
		query.AssignedTo = &staff.ID
	}

	list, err := s.services.Enquiries.List(r.Context(), query)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	filter.Page = list.Page

	s.render(w, r, http.StatusOK, admin.EnquiryInbox(s.adminPage(r, "Enquiries"), admin.Inbox{
		Filter: filter,
		List:   list,
	}))
}

// inboxFilter reads the inbox filter from the address. Values it does not
// know are ignored rather than rejected, so an old bookmark still works.
func inboxFilter(r *http.Request) admin.InboxFilter {
	query := r.URL.Query()

	filter := admin.InboxFilter{Search: query.Get("q")}

	if status := db.EnquiryStatus(query.Get("status")); status.Valid() {
		filter.Status = status
	}

	if assigned := query.Get("assigned"); assigned == "me" || assigned == "none" {
		filter.Assigned = assigned
	}

	filter.Page, _ = strconv.Atoi(query.Get("page"))

	return filter
}

func (s *server) handleEnquiry(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	s.renderEnquiry(w, r, http.StatusOK, id, admin.EnquiryForm{})
}

// renderEnquiry shows an enquiry. form holds what was entered into a form
// that had a problem.
func (s *server) renderEnquiry(w http.ResponseWriter, r *http.Request, status int, id int64, form admin.EnquiryForm) {
	detail, ok := s.openEnquiry(w, r, id)
	if !ok {
		return
	}

	users, err := s.services.Auth.Users(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	// Anyone who can sign in, plus the current assignee even if they no longer
	// can, so the form does not quietly unassign them.
	current := detail.Enquiry.AssignedTo
	for _, user := range users {
		if (user.IsSetUp && user.User.DisabledAt == nil) || (current != nil && *current == user.User.ID) {
			form.Staff = append(form.Staff, user.User)
		}
	}

	if form.Status == "" {
		form.Status = detail.Enquiry.Status
		form.CloseReason = detail.Enquiry.CloseReason
	}

	s.render(w, r, status, admin.Enquiry(s.adminPage(r, detail.Enquiry.Reference), detail, form))
}

func (s *server) handleEnquiryStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	status := db.EnquiryStatus(r.PostFormValue("status"))
	closeReason := r.PostFormValue("close_reason")

	err := s.services.Enquiries.SetStatus(r.Context(), staffFrom(r.Context()).ID, id, status, closeReason)
	s.enquiryChanged(w, r, id, err, admin.EnquiryForm{Status: status, CloseReason: closeReason})
}

func (s *server) handleEnquiryAssign(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	var assignee *int64

	if value := r.PostFormValue("assigned_to"); value != "" {
		userID, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			s.enquiryChanged(w, r, id, validation.Errors{"assigned_to": "is not an active user"}, admin.EnquiryForm{})
			return
		}

		assignee = &userID
	}

	err := s.services.Enquiries.Assign(r.Context(), staffFrom(r.Context()).ID, id, assignee)
	s.enquiryChanged(w, r, id, err, admin.EnquiryForm{})
}

func (s *server) handleEnquiryNote(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	body := r.PostFormValue("body")

	_, err := s.services.Enquiries.AddNote(r.Context(), staffFrom(r.Context()).ID, id, body)
	s.enquiryChanged(w, r, id, err, admin.EnquiryForm{Note: body})
}

// enquiryChanged answers a form on an enquiry page. When the change worked,
// the browser goes back to the page, so reloading it does not post again.
// When the input had a problem, the page is shown again with the message.
func (s *server) enquiryChanged(w http.ResponseWriter, r *http.Request, id int64, err error, form admin.EnquiryForm) {
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		form.Errors = problems
		s.renderEnquiry(w, r, http.StatusUnprocessableEntity, id, form)

		return
	}

	if err != nil {
		s.enquiryFailed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/enquiries/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// enquiryFailed answers a change to an enquiry that could not be made.
func (s *server) enquiryFailed(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, database.ErrNotFound):
		s.notFound(w, r)
	case errors.Is(err, enquiry.ErrErased):
		s.errorPage(w, r, http.StatusConflict, "This enquiry has been erased, so it can no longer be changed.")
	default:
		s.serverError(w, r, err)
	}
}

// pathID reads a record's ID from the named part of the address, or answers
// 404.
func (s *server) pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return 0, false
	}

	return id, true
}

// openEnquiry loads an enquiry and records that the signed-in staff member
// saw it, or answers with an error and returns false.
func (s *server) openEnquiry(w http.ResponseWriter, r *http.Request, id int64) (enquiry.Detail, bool) {
	detail, err := s.services.Enquiries.Open(r.Context(), staffFrom(r.Context()).ID, id)
	if errors.Is(err, database.ErrNotFound) {
		s.notFound(w, r)
		return enquiry.Detail{}, false
	}

	if err != nil {
		s.serverError(w, r, err)
		return enquiry.Detail{}, false
	}

	return detail, true
}
