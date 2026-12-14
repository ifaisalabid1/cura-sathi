// Package assets serves the stylesheets and scripts that Vite builds from the
// web folder. They are embedded, so the server binary is all that is deployed.
package assets

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

// The entries the pages load, named as in vite.config.js.
const (
	AdminCSS  = "web/admin/admin.css"
	AdminJS   = "web/admin/admin.js"
	PublicCSS = "web/public/public.css"
	PublicJS  = "web/public/public.js"

	// The home page's hero photo, which the stylesheet sets as a background.
	HeroSmall = "web/public/images/hero-960.webp"
	HeroLarge = "web/public/images/hero-1920.webp"
)

// static holds a placeholder, so the package builds before Vite has run.
//
//go:embed all:static
var static embed.FS

// Assets finds the built files and serves them.
type Assets struct {
	files    fs.FS
	manifest map[string]struct {
		File string `json:"file"`
	}
}

// Load reads the manifest Vite wrote and checks that every entry the pages use
// was built.
func Load() (*Assets, error) {
	files, err := fs.Sub(static, "static/dist")
	if err != nil {
		return nil, fmt.Errorf("open built files: %w", err)
	}

	a := &Assets{files: files}

	data, err := fs.ReadFile(files, ".vite/manifest.json")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("the stylesheets and scripts are not built; run make assets")
	}

	if err != nil {
		return nil, fmt.Errorf("read asset manifest: %w", err)
	}

	if err := json.Unmarshal(data, &a.manifest); err != nil {
		return nil, fmt.Errorf("parse asset manifest: %w", err)
	}

	for _, entry := range []string{AdminCSS, AdminJS, PublicCSS, PublicJS, HeroSmall, HeroLarge} {
		if a.manifest[entry].File == "" {
			return nil, fmt.Errorf("asset manifest has no %s; run make assets", entry)
		}
	}

	return a, nil
}

// URL returns the address of the built file for an entry, such as AdminCSS.
func (a *Assets) URL(entry string) string {
	return "/" + a.manifest[entry].File
}

// Handler serves the built files. A file's name changes with its content, so
// browsers may keep it for a year.
func (a *Assets) Handler() http.Handler {
	files := http.FileServerFS(a.files)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only files: no folder listings, and nothing missing gets cached.
		info, err := fs.Stat(a.files, strings.TrimPrefix(r.URL.Path, "/"))
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, r)
	})
}
