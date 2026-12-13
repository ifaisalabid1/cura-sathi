package web

import (
	"bytes"
	"net/http"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/assets"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// render writes a page, or a 500 if it fails.
func (s *server) render(w http.ResponseWriter, r *http.Request, status int, page templ.Component) {
	if err := writePage(w, r, status, page); err != nil {
		s.serverError(w, r, err)
	}
}

// writePage renders page in full before writing any of it, so a half-rendered
// page never reaches the browser.
func writePage(w http.ResponseWriter, r *http.Request, status int, page templ.Component) error {
	var buf bytes.Buffer

	if err := page.Render(r.Context(), &buf); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)

	return nil
}

// adminPage fills in what every admin page needs.
func (s *server) adminPage(r *http.Request, title string) admin.Page {
	return admin.Page{
		Title: title,
		Staff: staffFrom(r.Context()),
		CSS:   s.cfg.Assets.URL(assets.AdminCSS),
		JS:    s.cfg.Assets.URL(assets.AdminJS),
	}
}
