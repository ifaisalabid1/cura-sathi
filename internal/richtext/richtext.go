// Package richtext sanitises HTML written in the admin editor.
package richtext

import (
	"html"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	editorPolicy = newEditorPolicy()
	textPolicy   = bluemonday.StrictPolicy()
)

// Sanitize keeps only the markup the editor is meant to produce. It returns an
// empty string when the result has no visible content, such as "<p></p>".
func Sanitize(input string) string {
	clean := strings.TrimSpace(editorPolicy.Sanitize(input))

	text := html.UnescapeString(textPolicy.Sanitize(clean))
	if strings.TrimSpace(text) == "" && !strings.Contains(clean, "<img ") {
		return ""
	}

	return clean
}

func newEditorPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	// h1 is left out because the page template owns it.
	p.AllowElements(
		"h2", "h3", "h4", "p", "br", "hr", "blockquote",
		"strong", "em", "u", "s", "ul", "ol", "li",
		"table", "tbody", "tr", "th", "td",
	)

	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("src", "alt").OnElements("img")
	p.AllowAttrs("width", "height").Matching(bluemonday.Integer).OnElements("img")
	p.AllowAttrs("colspan", "rowspan").Matching(regexp.MustCompile(`^[1-9][0-9]?$`)).OnElements("th", "td")

	p.AllowURLSchemes("https", "http", "mailto", "tel")
	p.AllowRelativeURLs(true)
	p.RequireParseableURLs(true)

	return p
}
