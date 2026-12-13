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

	// libraryImage matches the address of an image from the media library,
	// resized or not. Its file name is a 32-character hash, which images from
	// other sites will not have.
	libraryImage = regexp.MustCompile(`^https?://[^\s?#]+/[0-9a-f]{32}\.(?:jpg|png|webp)$`)

	// imgTag matches an img element in sanitised HTML, where a ">" inside an
	// attribute value is always escaped.
	imgTag = regexp.MustCompile(`<img\b[^>]*>`)
)

// Sanitize keeps only the markup the editor is meant to produce. It returns an
// empty string when the result has no visible content, such as "<p></p>".
func Sanitize(input string) string {
	clean := strings.TrimSpace(editorPolicy.Sanitize(input))

	// The policy drops an image address from another site but keeps the
	// element, so remove images left without one.
	clean = imgTag.ReplaceAllStringFunc(clean, func(tag string) string {
		if strings.Contains(tag, ` src="`) {
			return tag
		}

		return ""
	})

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
	p.AllowAttrs("src").Matching(libraryImage).OnElements("img")
	p.AllowAttrs("alt").OnElements("img")
	p.AllowAttrs("width", "height").Matching(bluemonday.Integer).OnElements("img")
	p.AllowAttrs("colspan", "rowspan").Matching(regexp.MustCompile(`^[1-9][0-9]?$`)).OnElements("th", "td")

	p.AllowURLSchemes("https", "http", "mailto", "tel")
	p.AllowRelativeURLs(true)
	p.RequireParseableURLs(true)

	return p
}
