// Package page holds the editable fields shared by every page on the site.
package page

import (
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/richtext"
	"github.com/ifaisalabid1/cura-sathi/internal/slug"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// Page holds the fields shared by catalog records, articles and static pages.
type Page struct {
	Name           string // The main heading.
	Slug           string // Generated from Name when empty.
	Summary        string
	BodyHTML       string
	SEOTitle       string
	SEODescription string
	ImageID        *int64 // The cover image, also shown when the page is shared.
}

// Clean normalises the page and records any problems in errs.
func (p Page) Clean(errs validation.Errors) Page {
	p.Name, p.Slug = CleanNameAndSlug(p.Name, p.Slug, errs)
	p.Summary = strings.TrimSpace(p.Summary)
	p.BodyHTML = richtext.Sanitize(p.BodyHTML)
	p.SEOTitle = strings.TrimSpace(p.SEOTitle)
	p.SEODescription = strings.TrimSpace(p.SEODescription)

	errs.MaxLength("summary", p.Summary, 300)
	errs.MaxLength("seo_title", p.SEOTitle, 100)
	errs.MaxLength("seo_description", p.SEODescription, 200)

	return p
}

// CleanNameAndSlug normalises both values, generating the slug when it is empty.
func CleanNameAndSlug(name, rawSlug string, errs validation.Errors) (cleanName, cleanSlug string) {
	cleanName = CollapseSpaces(name)

	if strings.TrimSpace(rawSlug) == "" {
		rawSlug = cleanName
	}

	cleanSlug = slug.Make(rawSlug)

	errs.Required("name", cleanName)
	errs.MaxLength("name", cleanName, 120)
	errs.MaxLength("slug", cleanSlug, 120)

	if cleanName != "" && cleanSlug == "" {
		errs.Add("slug", "must contain at least one letter or number")
	}

	return cleanName, cleanSlug
}

// CollapseSpaces trims s and reduces every run of whitespace to one space.
func CollapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
