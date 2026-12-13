package admin

import (
	"strconv"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// ArticleForm is what the article form shows. The review date stays as typed,
// so a mistake can be shown and corrected.
type ArticleForm struct {
	ID           int64 // Zero for a new article.
	Page         page.Page
	ReviewerID   int64  // Zero for none.
	ReviewedOn   string // As a date field sends it, such as 2026-12-14.
	TreatmentIDs []int64
	PublishedAt  *time.Time
	Cover        *LibraryImage
	Saved        bool
	Errors       validation.Errors

	Reviewers      []Option      // The reviewer menu.
	Treatments     []OptionGroup // The treatment checkboxes, by specialty.
	HiddenReviewer string        // The chosen reviewer, when visitors cannot see them.
}

// StaticPageForm is what the form for a static page, such as About, shows.
type StaticPageForm struct {
	ID          int64 // Zero for a new page.
	Page        page.Page
	PublishedAt *time.Time
	Cover       *LibraryImage
	Saved       bool
	Errors      validation.Errors
}

func articlePath(id int64) string {
	return "/admin/articles/" + strconv.FormatInt(id, 10)
}

func staticPagePath(id int64) string {
	return "/admin/pages/" + strconv.FormatInt(id, 10)
}
