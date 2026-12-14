// Package public holds the templates of the pages patients see.
package public

import (
	"strings"

	"github.com/a-h/templ"
)

// The care desk's contact details, shown on every page. Replace them with the
// real ones before launch.
const (
	siteName     = "Cura Sathi"
	phoneDisplay = "+91 98300 00000"
	phoneE164    = "+919830000000"
	email        = "care@curasathi.in"
	whatsAppURL  = "https://wa.me/919830000000"
)

// Page holds what the frame around every public page needs.
type Page struct {
	Title       string // The whole <title>, as search results show it.
	Description string // For search results and link previews.
	Canonical   string // The absolute address search engines should index.
	CSS, JS     string
	Path        string  // This page's path, to mark the current menu item.
	Schema      any     // Structured data for search engines, or nil.
	NoIndex     bool    // Keeps the page out of search results.
	Image       Picture // Shown when the page is shared, such as on WhatsApp.
	Preloads    []Preload
}

// Preload asks the browser to fetch an image early, before the stylesheet
// that uses it has loaded.
type Preload struct {
	Href  string
	Media string // The media query the stylesheet uses the image for.
}

// Picture is an image with the widths a browser may choose from.
type Picture struct {
	Src    string
	Srcset string // Empty when images are not resized.
	Alt    string
	Width  int32
	Height int32
}

// Empty reports whether there is no image.
func (p Picture) Empty() bool {
	return p.Src == ""
}

// SiteSchema describes the organisation and the website, for the home page.
// Cura Sathi arranges care and does not provide it, so it is an Organization
// rather than a MedicalOrganization.
func SiteSchema(baseURL string) any {
	org := baseURL + "/#organization"

	return map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":       "Organization",
				"@id":         org,
				"name":        siteName,
				"url":         baseURL + "/",
				"email":       email,
				"telephone":   phoneE164,
				"description": "Free help for patients from India and abroad to choose accredited hospitals and senior specialists in India.",
			},
			map[string]any{
				"@type":      "WebSite",
				"@id":        baseURL + "/#website",
				"url":        baseURL + "/",
				"name":       siteName,
				"inLanguage": "en",
				"publisher":  map[string]any{"@id": org},
			},
		},
	}
}

// initials gives up to two letters of a name, for a doctor without a photo.
func initials(name string) string {
	var letters []rune

	for _, word := range strings.Fields(name) {
		if word == "Dr" || word == "Dr." {
			continue
		}

		letters = append(letters, []rune(word)[0])
		if len(letters) == 2 {
			break
		}
	}

	return string(letters)
}

// navItem is a link in the main menu.
type navItem struct {
	Label, Href string
}

var mainNav = []navItem{
	{"Specialties", "/specialties"},
	{"Treatments", "/treatments"},
	{"Hospitals", "/hospitals"},
	{"Doctors", "/doctors"},
	{"Guides", "/guides"},
	{"About", "/about-us"},
}

// currentAttrs marks a menu link that leads to this page, or to a section the
// page is inside.
func (p Page) currentAttrs(href string) templ.Attributes {
	if p.Path == href || strings.HasPrefix(p.Path, href+"/") {
		return templ.Attributes{"aria-current": "page"}
	}

	return nil
}
