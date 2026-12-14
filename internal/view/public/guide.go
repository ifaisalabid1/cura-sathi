package public

import (
	"slices"
	"time"
)

// GuidePage is a published guide with the treatments it covers.
type GuidePage struct {
	Page

	Guide      GuideDetail
	Treatments []Link
}

// GuideDetail is the guide itself.
type GuideDetail struct {
	Slug, Name, Summary string
	BodyHTML            string // Cleaned when it was saved.
	Published, Updated  time.Time
	Reviewer            *Reviewer // Nil when no published doctor reviewed it.
	Image               Picture
}

// Reviewer is the doctor who checked a guide.
type Reviewer struct {
	Slug, Name     string
	JobTitle       string
	Qualifications string
	On             time.Time // Zero when the date is unknown.
}

// Trail is the way from the home page to the guide.
func (g GuideDetail) Trail() []Link {
	return append(slices.Clone(GuidesTrail), Link{g.Name, GuidePath(g.Slug)})
}

// Revised reports whether the guide changed on a later day than it was
// published. Dates in the form 2006-01-02 sort as text.
func (g GuideDetail) Revised() bool {
	return g.Updated.Format(time.DateOnly) > g.Published.Format(time.DateOnly)
}
