package web

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleHospitals(w http.ResponseWriter, r *http.Request) {
	hospitals, err := s.services.Catalog.Hospitals(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.HospitalList(s.adminPage(r, "Hospitals"), hospitals))
}

func (s *server) handleNewHospital(w http.ResponseWriter, r *http.Request) {
	s.renderHospitalForm(w, r, http.StatusOK, admin.HospitalForm{})
}

func (s *server) handleCreateHospital(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in, problems := hospitalInput(r)
	if problems == nil {
		hospital, err := s.services.Catalog.CreateHospital(r.Context(), in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/hospitals/"+strconv.FormatInt(hospital.ID, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	form := typedHospitalForm(r, in)
	form.Errors = problems

	s.renderHospitalForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handleHospital(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	hospital, err := s.services.Catalog.Hospital(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := hospitalForm(hospital)
	form.Saved = r.URL.Query().Has("saved")

	s.renderHospitalForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateHospital(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in, problems := hospitalInput(r)
	if problems == nil {
		_, err := s.services.Catalog.UpdateHospital(r.Context(), id, in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/hospitals/"+strconv.FormatInt(id, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	// The form shows what was typed, beside whether the hospital is public.
	hospital, err := s.services.Catalog.Hospital(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := typedHospitalForm(r, in)
	form.ID, form.PublishedAt, form.Errors = id, hospital.PublishedAt, problems

	s.renderHospitalForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handlePublishHospital(w http.ResponseWriter, r *http.Request) {
	s.setHospitalPublished(w, r, true)
}

func (s *server) handleUnpublishHospital(w http.ResponseWriter, r *http.Request) {
	s.setHospitalPublished(w, r, false)
}

func (s *server) setHospitalPublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Catalog.PublishHospital(r.Context(), id)
	} else {
		_, err = s.services.Catalog.UnpublishHospital(r.Context(), id)
	}

	if problems, ok := errors.AsType[validation.Errors](err); ok {
		hospital, err := s.services.Catalog.Hospital(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := hospitalForm(hospital)
		form.Errors = problems

		s.renderHospitalForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/hospitals/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// renderHospitalForm fills in the menus, checkboxes and cover image, which
// every view of the form needs.
func (s *server) renderHospitalForm(w http.ResponseWriter, r *http.Request, status int, form admin.HospitalForm) {
	ctx := r.Context()

	cities, err := s.services.Catalog.Cities(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	accreditations, err := s.services.Catalog.Accreditations(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	treatments, err := s.services.Catalog.Treatments(ctx, nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if form.Cover, err = s.cover(r, form.Page.ImageID); err != nil {
		s.serverError(w, r, err)
		return
	}

	for _, city := range cities {
		form.Cities = append(form.Cities, admin.Option{ID: city.ID, Label: city.Name + ", " + city.State})
	}

	if len(accreditations) > 0 {
		group := admin.OptionGroup{}
		for _, accreditation := range accreditations {
			group.Options = append(group.Options, admin.Option{ID: accreditation.ID, Label: accreditation.Name})
		}

		form.Accreditations = []admin.OptionGroup{group}
	}

	form.Treatments = treatmentGroups(treatments)

	title := "New hospital"
	if form.ID != 0 {
		title = "Edit hospital"
	}

	s.render(w, r, status, admin.HospitalFormPage(s.adminPage(r, title), form))
}

func (s *server) handleDeleteHospitalPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	hospital, err := s.services.Catalog.Hospital(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete hospital"), admin.Deletion{
		Kind:   "hospital",
		Name:   hospital.Name + ", " + hospital.City.Name,
		Note:   "A hospital that doctors or enquiries refer to cannot be deleted. Its FAQs are deleted with it.",
		Action: r.URL.Path,
		Cancel: "/admin/hospitals/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteHospital(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Catalog.DeleteHospital(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/hospitals", http.StatusSeeOther)
}

// hospitalForm shows a saved hospital.
func hospitalForm(hospital catalog.Hospital) admin.HospitalForm {
	form := admin.HospitalForm{
		ID: hospital.ID,
		Page: page.Page{
			Name:           hospital.Name,
			Slug:           hospital.Slug,
			Summary:        hospital.Summary,
			BodyHTML:       hospital.BodyHTML,
			SEOTitle:       hospital.SEOTitle,
			SEODescription: hospital.SEODescription,
			ImageID:        hospital.ImageID,
		},
		CityID:          hospital.CityID,
		Address:         hospital.Address,
		EstablishedYear: formatNumber(hospital.EstablishedYear),
		BedCount:        formatNumber(hospital.BedCount),
		PublishedAt:     hospital.PublishedAt,
	}

	for _, accreditation := range hospital.Accreditations {
		form.AccreditationIDs = append(form.AccreditationIDs, accreditation.ID)
	}

	for _, treatment := range hospital.Treatments {
		form.TreatmentIDs = append(form.TreatmentIDs, treatment.ID)
	}

	return form
}

// typedHospitalForm shows the hospital form as it was sent, with the numbers
// exactly as typed.
func typedHospitalForm(r *http.Request, in catalog.HospitalInput) admin.HospitalForm {
	return admin.HospitalForm{
		Page:             in.Page,
		CityID:           in.CityID,
		Address:          in.Address,
		EstablishedYear:  r.PostFormValue("established_year"),
		BedCount:         r.PostFormValue("bed_count"),
		AccreditationIDs: in.AccreditationIDs,
		TreatmentIDs:     in.TreatmentIDs,
	}
}

// hospitalInput reads the hospital form. Numbers that are not whole numbers
// are reported here, before the service sees them.
func hospitalInput(r *http.Request) (catalog.HospitalInput, validation.Errors) {
	in, problems := pageInput(r)
	if problems == nil {
		problems = validation.Errors{}
	}

	cityID, _ := strconv.ParseInt(r.PostFormValue("city_id"), 10, 64)

	hospital := catalog.HospitalInput{
		Page:             in,
		CityID:           cityID,
		Address:          r.PostFormValue("address"),
		EstablishedYear:  optionalNumber(r.PostFormValue("established_year"), "established_year", problems),
		BedCount:         optionalNumber(r.PostFormValue("bed_count"), "bed_count", problems),
		AccreditationIDs: formIDs(r, "accreditation_ids"),
		TreatmentIDs:     formIDs(r, "treatment_ids"),
	}

	if len(problems) == 0 {
		return hospital, nil
	}

	return hospital, problems
}

// optionalNumber reads a whole number that may be left empty. A value that is
// not one is recorded in problems under field.
func optionalNumber(value, field string, problems validation.Errors) *int32 {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	number, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		problems.Add(field, "must be a whole number")
		return nil
	}

	n := int32(number)

	return &n
}

func formatNumber(n *int32) string {
	if n == nil {
		return ""
	}

	return strconv.Itoa(int(*n))
}

// formIDs reads the IDs a group of checkboxes sent. Values that are not IDs
// cannot come from the form, so they are skipped.
func formIDs(r *http.Request, name string) []int64 {
	var ids []int64

	for _, value := range r.PostForm[name] {
		if id, err := strconv.ParseInt(value, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}

// treatmentGroups puts treatments under their specialty, both in name order,
// marking those visitors cannot see.
func treatmentGroups(treatments []db.ListTreatmentsRow) []admin.OptionGroup {
	treatments = slices.Clone(treatments)
	slices.SortStableFunc(treatments, func(a, b db.ListTreatmentsRow) int {
		return cmp.Compare(a.SpecialtyName, b.SpecialtyName)
	})

	var groups []admin.OptionGroup

	for _, treatment := range treatments {
		if len(groups) == 0 || groups[len(groups)-1].Label != treatment.SpecialtyName {
			groups = append(groups, admin.OptionGroup{Label: treatment.SpecialtyName})
		}

		label := treatment.Name
		if treatment.PublishedAt == nil || treatment.SpecialtyPublishedAt == nil {
			label += " (draft)"
		}

		group := &groups[len(groups)-1]
		group.Options = append(group.Options, admin.Option{ID: treatment.ID, Label: label})
	}

	return groups
}
