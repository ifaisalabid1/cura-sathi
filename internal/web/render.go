package web

import (
	"bytes"
	"net/http"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/assets"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// render writes a page in full, or a 500 if it fails, so a half-rendered page
// never reaches the browser.
func (s *server) render(w http.ResponseWriter, r *http.Request, status int, page templ.Component) {
	var buf bytes.Buffer

	if err := page.Render(r.Context(), &buf); err != nil {
		s.serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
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
