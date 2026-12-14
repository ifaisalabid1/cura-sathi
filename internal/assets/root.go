package assets

import (
	"embed"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// root holds the files that browsers and crawlers ask for at fixed addresses
// at the top of the site, such as /favicon.ico.
//
//go:embed root
var root embed.FS

// rootTypes names each file in root with its content type. Go's own table
// lacks some of them, such as .webmanifest.
var rootTypes = map[string]string{
	"apple-touch-icon.png": "image/png",
	"favicon.ico":          "image/x-icon",
	"favicon.svg":          "image/svg+xml",
	"icon-192.png":         "image/png",
	"icon-512.png":         "image/png",
	"share.png":            "image/png",
	"site.webmanifest":     "application/manifest+json",
}

// RootFiles lists the files served at the top of the site.
func RootFiles() []string {
	return slices.Sorted(maps.Keys(rootTypes))
}

// RootHandler serves a file from root by its path. The names never change, so
// browsers keep them for a day rather than a year.
func RootHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")

		kind, ok := rootTypes[name]
		if !ok {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, root, "root/"+name)
	})
}
