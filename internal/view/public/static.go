package public

import "time"

// StaticPage is a page written in the admin, such as About us.
type StaticPage struct {
	Page

	Detail StaticDetail
}

// StaticDetail is the page's own content.
type StaticDetail struct {
	Slug, Name, Summary string
	BodyHTML            string // Cleaned when it was saved.
	Updated             time.Time
	Image               Picture
}

// Path is the page's address. Static pages sit at the top level.
func (d StaticDetail) Path() string {
	return "/" + d.Slug
}

// Trail is the way from the home page to the page.
func (d StaticDetail) Trail() []Link {
	return []Link{{"Home", "/"}, {d.Name, d.Path()}}
}
