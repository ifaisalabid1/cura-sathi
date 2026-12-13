package admin

import (
	"strconv"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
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

// Option is one choice in a menu of records.
type Option struct {
	ID    int64
	Label string
}

// OptionGroup is a heading over some of the choices in a list.
type OptionGroup struct {
	Label   string // Empty for a list without headings.
	Options []Option
}

// CityForm is what the city form shows.
type CityForm struct {
	ID     int64 // Zero for a new city.
	Name   string
	Slug   string
	State  string
	Errors validation.Errors
}

// AccreditationForm is what the accreditation form shows.
type AccreditationForm struct {
	ID       int64 // Zero for a new accreditation.
	Name     string
	FullName string
	Slug     string
	Errors   validation.Errors
}

// SpecialtyForm is what the specialty form shows.
type SpecialtyForm struct {
	ID          int64 // Zero for a new specialty.
	Page        page.Page
	PublishedAt *time.Time
	Cover       *LibraryImage // The image Page.ImageID points to.
	Saved       bool          // Shows that the last change was saved.
	Errors      validation.Errors
}

// TreatmentForm is what the treatment form shows.
type TreatmentForm struct {
	ID          int64 // Zero for a new treatment.
	Page        page.Page
	SpecialtyID int64
	Specialties []Option // The specialty menu.
	PublishedAt *time.Time
	Cover       *LibraryImage
	Saved       bool
	Errors      validation.Errors

	// DraftSpecialty names the chosen specialty while it is a draft, which
	// keeps the treatment hidden even when it is published.
	DraftSpecialty string
}

// HospitalForm is what the hospital form shows. The numbers stay as typed, so
// a mistake can be shown and corrected.
type HospitalForm struct {
	ID               int64 // Zero for a new hospital.
	Page             page.Page
	CityID           int64
	Address          string
	EstablishedYear  string
	BedCount         string
	AccreditationIDs []int64
	TreatmentIDs     []int64
	PublishedAt      *time.Time
	Cover            *LibraryImage
	Saved            bool
	Errors           validation.Errors

	Cities         []Option      // The city menu.
	Accreditations []OptionGroup // The accreditation checkboxes.
	Treatments     []OptionGroup // The treatment checkboxes, by specialty.
}

// DoctorForm is what the doctor form shows. Languages and the year stay as
// typed, so a mistake can be shown and corrected.
type DoctorForm struct {
	ID                 int64 // Zero for a new doctor.
	Page               page.Page
	SpecialtyID        int64
	JobTitle           string
	Qualifications     string
	Languages          string // Comma-separated.
	PractisingSince    string
	RegistrationNumber string
	HospitalIDs        []int64
	TreatmentIDs       []int64
	PublishedAt        *time.Time
	Cover              *LibraryImage
	Saved              bool
	Errors             validation.Errors

	Specialties    []Option      // The specialty menu.
	Hospitals      []OptionGroup // The hospital checkboxes, by city.
	Treatments     []OptionGroup // The treatment checkboxes, by specialty.
	DraftSpecialty string        // As on TreatmentForm.
}

// TreatmentList is what the treatment list shows.
type TreatmentList struct {
	Treatments  []db.ListTreatmentsRow
	Specialties []Option // The filter menu.
	SpecialtyID int64    // The filter. Zero shows every specialty.
}

func cityPath(id int64) string {
	return "/admin/cities/" + strconv.FormatInt(id, 10)
}

func accreditationPath(id int64) string {
	return "/admin/accreditations/" + strconv.FormatInt(id, 10)
}

func specialtyPath(id int64) string {
	return "/admin/specialties/" + strconv.FormatInt(id, 10)
}

func hospitalPath(id int64) string {
	return "/admin/hospitals/" + strconv.FormatInt(id, 10)
}

func doctorPath(id int64) string {
	return "/admin/doctors/" + strconv.FormatInt(id, 10)
}

func treatmentPath(id int64) string {
	return "/admin/treatments/" + strconv.FormatInt(id, 10)
}

// newTreatmentURL starts a treatment, in a specialty when one is given.
func newTreatmentURL(specialtyID int64) string {
	if specialtyID == 0 {
		return "/admin/treatments/new"
	}

	return "/admin/treatments/new?specialty=" + strconv.FormatInt(specialtyID, 10)
}

func specialtyTreatmentsURL(id int64) string {
	return "/admin/treatments?specialty=" + strconv.FormatInt(id, 10)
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
