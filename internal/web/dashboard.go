package web

import (
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	counts, err := s.services.Enquiries.CountByStatus(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.Dashboard(s.adminPage(r, "Dashboard"), counts))
}
