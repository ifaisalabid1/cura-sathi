package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleErasePage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	detail, ok := s.openEnquiry(w, r, id)
	if !ok {
		return
	}

	s.renderErase(w, r, http.StatusOK, detail, admin.EraseForm{})
}

func (s *server) handleErase(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	detail, ok := s.openEnquiry(w, r, id)
	if !ok {
		return
	}

	confirm := strings.TrimSpace(r.PostFormValue("confirm"))
	if !strings.EqualFold(confirm, detail.Enquiry.Reference) {
		s.renderErase(w, r, http.StatusUnprocessableEntity, detail, admin.EraseForm{
			Confirm: confirm,
			Error:   "Type the reference exactly as shown to confirm.",
		})

		return
	}

	err := s.services.Enquiries.Erase(r.Context(), staffFrom(r.Context()).ID, id)
	s.enquiryChanged(w, r, id, err, admin.EnquiryForm{})
}

// renderErase asks for confirmation. An enquiry that is already erased has
// nothing left to erase, so the browser goes back to it.
func (s *server) renderErase(w http.ResponseWriter, r *http.Request, status int, detail enquiry.Detail, form admin.EraseForm) {
	if detail.Enquiry.ErasedAt != nil {
		http.Redirect(w, r, "/admin/enquiries/"+strconv.FormatInt(detail.Enquiry.ID, 10), http.StatusSeeOther)
		return
	}

	s.render(w, r, status, admin.EraseEnquiry(s.adminPage(r, "Erase personal details"), detail.Enquiry, form))
}
