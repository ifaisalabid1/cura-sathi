package admin

import (
	"strconv"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// Deletion describes a record a page asks to confirm deleting.
type Deletion struct {
	Kind   string // Such as "city".
	Name   string
	Note   string // Optional, such as what stops the delete.
	Action string // Where the confirmation is posted.
	Cancel string // Where Cancel leads.
}

// CityForm is what the city form shows.
type CityForm struct {
	ID     int64 // Zero for a new city.
	Name   string
	Slug   string
	State  string
	Errors validation.Errors
}

// SpecialtyForm is what the specialty form shows.
type SpecialtyForm struct {
	ID          int64 // Zero for a new specialty.
	Page        page.Page
	PublishedAt *time.Time
	Saved       bool // Shows that the last change was saved.
	Errors      validation.Errors
}

func cityPath(id int64) string {
	return "/admin/cities/" + strconv.FormatInt(id, 10)
}

func specialtyPath(id int64) string {
	return "/admin/specialties/" + strconv.FormatInt(id, 10)
}

// optionalID writes an ID for a hidden field, or nothing for none.
func optionalID(id *int64) string {
	if id == nil {
		return ""
	}

	return strconv.FormatInt(*id, 10)
}

// formAction is where a form posts: the list for a new record, or the record
// itself.
func formAction(id int64, list string, path func(int64) string) string {
	if id == 0 {
		return list
	}

	return path(id)
}

// publishProblem is why publishing was refused, if it was.
func publishProblem(errs validation.Errors) string {
	if errs["published"] == "" {
		return ""
	}

	return "To publish, it " + errs["published"] + "."
}
