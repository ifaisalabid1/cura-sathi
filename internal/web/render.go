package web

import (
	"bytes"
	"net/http"

	"github.com/a-h/templ"

	"github.com/ifaisalabid1/cura-sathi/internal/assets"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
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

// publicPage fills in what every public page needs. The canonical address
// leaves out the query string, so filtered and tracked links count as one page.
func (s *server) publicPage(r *http.Request, title, description string) public.Page {
	return public.Page{
		Title:       title,
		Description: description,
		Canonical:   s.cfg.BaseURL + r.URL.Path,
		CSS:         s.cfg.Assets.URL(assets.PublicCSS),
		JS:          s.cfg.Assets.URL(assets.PublicJS),
		Path:        r.URL.Path,
		Image: public.Picture{
			Src:    s.cfg.BaseURL + "/share.png",
			Alt:    "Cura Sathi: treatment in India, guided like family",
			Width:  1200,
			Height: 630,
		},
	}
}

// shareImage shows a page's own picture when the page is shared, in place of
// the site's card. The size is left out, as the picture may have been resized.
func shareImage(page *public.Page, p public.Picture) {
	if !p.Empty() {
		page.Image = public.Picture{Src: p.Src, Alt: p.Alt}
	}
}
