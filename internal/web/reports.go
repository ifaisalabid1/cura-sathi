package web

import (
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// handleOpenReport records that a report was opened, then sends the browser to
// a short-lived link that downloads it. It is a link rather than a form,
// because the security policy stops forms from redirecting to the storage
// domain. Recording on GET matches how opening an enquiry is recorded.
func (s *server) handleOpenReport(w http.ResponseWriter, r *http.Request) {
	id, reportID, ok := s.reportIDs(w, r)
	if !ok {
		return
	}

	link, err := s.services.Enquiries.OpenReport(r.Context(), staffFrom(r.Context()).ID, id, reportID)
	if err != nil {
		s.enquiryFailed(w, r, err)
		return
	}

	http.Redirect(w, r, link, http.StatusSeeOther)
}

func (s *server) handleDeleteReportPage(w http.ResponseWriter, r *http.Request) {
	id, reportID, ok := s.reportIDs(w, r)
	if !ok {
		return
	}

	detail, ok := s.openEnquiry(w, r, id)
	if !ok {
		return
	}

	for _, report := range detail.Reports {
		if report.ID == reportID {
			s.render(w, r, http.StatusOK, admin.DeleteReport(s.adminPage(r, "Delete report"), detail.Enquiry, report))
			return
		}
	}

	s.notFound(w, r)
}

func (s *server) handleDeleteReport(w http.ResponseWriter, r *http.Request) {
	id, reportID, ok := s.reportIDs(w, r)
	if !ok {
		return
	}

	err := s.services.Enquiries.DeleteReport(r.Context(), staffFrom(r.Context()).ID, id, reportID)
	s.enquiryChanged(w, r, id, err, admin.EnquiryForm{})
}

func (s *server) reportIDs(w http.ResponseWriter, r *http.Request) (id, reportID int64, ok bool) {
	if id, ok = s.pathID(w, r, "id"); !ok {
		return 0, 0, false
	}

	if reportID, ok = s.pathID(w, r, "report"); !ok {
		return 0, 0, false
	}

	return id, reportID, true
}
