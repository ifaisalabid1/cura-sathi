package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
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
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	detail, err := s.services.Enquiries.Open(r.Context(), staffFrom(r.Context()).ID, id)
	if errors.Is(err, database.ErrNotFound) {
		http.NotFound(w, r)
		return
	}

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.Enquiry(s.adminPage(r, detail.Enquiry.Reference), detail))
}
