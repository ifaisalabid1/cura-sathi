package admin

import (
	"strconv"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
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

// FAQOwner is the record a list of questions belongs to. The zero value is
// the list for the whole site.
type FAQOwner struct {
	Kind string // "specialty", "treatment" or "hospital"; empty for the whole site.
	ID   int64
	Name string
}

// FAQList is what a list of questions shows.
type FAQList struct {
	Owner FAQOwner
	FAQs  []db.FAQ
}

// FAQForm is what the form for one question shows.
type FAQForm struct {
	ID          int64 // Zero for a new question.
	Owner       FAQOwner
	Question    string
	AnswerHTML  string
	PublishedAt *time.Time
	Saved       bool
	Errors      validation.Errors
}

// FAQListURL is the address of the questions of a record of kind, such as
// "treatment". An empty kind gives the questions of the whole site.
func FAQListURL(kind string, id int64) string {
	if kind == "" {
		return "/admin/faqs"
	}

	return "/admin/faqs?" + kind + "=" + strconv.FormatInt(id, 10)
}

// Heading names the list, such as "Questions about Heart Bypass".
func (o FAQOwner) Heading() string {
	if o.Kind == "" {
		return "Site-wide questions"
	}

	return "Questions about " + o.Name
}

func (o FAQOwner) listURL() string {
	return FAQListURL(o.Kind, o.ID)
}

func (o FAQOwner) newURL() string {
	if o.Kind == "" {
		return "/admin/faqs/new"
	}

	return "/admin/faqs/new?" + o.Kind + "=" + strconv.FormatInt(o.ID, 10)
}

// recordURL is the owner's own page, or empty for the whole site.
func (o FAQOwner) recordURL() string {
	switch o.Kind {
	case "specialty":
		return specialtyPath(o.ID)
	case "treatment":
		return treatmentPath(o.ID)
	case "hospital":
		return hospitalPath(o.ID)
	default:
		return ""
	}
}

// shownOn says where visitors see the list.
func (o FAQOwner) shownOn() string {
	if o.Kind == "" {
		return "Questions about the service as a whole, for the FAQ page."
	}

	return "Shown on the " + o.Kind + "'s page."
}

func faqPath(id int64) string {
	return "/admin/faqs/" + strconv.FormatInt(id, 10)
}

// action is where the form for a question posts: to the owner's list for a
// new one.
func (f FAQForm) action() string {
	if f.ID == 0 {
		return f.Owner.listURL()
	}

	return faqPath(f.ID)
}

func articlePath(id int64) string {
	return "/admin/articles/" + strconv.FormatInt(id, 10)
}

func staticPagePath(id int64) string {
	return "/admin/pages/" + strconv.FormatInt(id, 10)
}
