package web

import (
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// handleActivity shows the activity log, for admins only.
func (s *server) handleActivity(w http.ResponseWriter, r *http.Request) {
	filter := activityFilter(r)

	query := enquiry.ActivityFilter{Page: filter.Page}

	if filter.ActorID != 0 {
		query.ActorID = &filter.ActorID
	}

	if filter.Kind != "" {
		query.Kind = &filter.Kind
	}

	activity, err := s.services.Enquiries.Activity(r.Context(), query)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	users, err := s.services.Auth.Users(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	staff := make([]admin.Option, 0, len(users))
	for _, row := range users {
		staff = append(staff, admin.Option{ID: row.User.ID, Label: row.User.Name})
	}

	filter.Page = activity.Page

	s.render(w, r, http.StatusOK, admin.ActivityLogPage(s.adminPage(r, "Activity"), admin.ActivityLog{
		Filter:   filter,
		Activity: activity,
		Staff:    staff,
	}))
}

// activityFilter reads the activity filter from the address. Values it does
// not know are ignored, as in the inbox.
func activityFilter(r *http.Request) admin.ActivityFilter {
	query := r.URL.Query()

	var filter admin.ActivityFilter

	if id, err := strconv.ParseInt(query.Get("who"), 10, 64); err == nil && id > 0 {
		filter.ActorID = id
	}

	if kind := db.EnquiryEventKind(query.Get("what")); kind.Valid() {
		filter.Kind = kind
	}

	filter.Page, _ = strconv.Atoi(query.Get("page"))

	return filter
}
