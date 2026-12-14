package web

import (
	"cmp"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/turnstile"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// enquiryAction names the enquiry form to Turnstile, so a token made for any
// other form is refused.
const enquiryAction = "enquiry"

// handleEnquiryPage shows the form on its own page. A link from a hospital,
// doctor or treatment says what the patient is asking about, such as
// /enquiry?doctor=dr-kavita-rao. Unknown slugs are ignored.
func (s *server) handleEnquiryPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	// The query is kept, so staff can see which link the patient followed.
	form, err := s.newEnquiryForm(ctx, r.URL.RequestURI())
	if err == nil {
		err = s.addSubjects(ctx, &form, query.Get("hospital"), query.Get("doctor"))
	}

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if slug := query.Get("treatment"); slug != "" {
		treatment, err := s.services.Catalog.PublishedTreatment(ctx, slug)
		if err != nil && !errors.Is(err, database.ErrNotFound) {
			s.serverError(w, r, err)
			return
		}

		form.Values.TreatmentID = treatment.Treatment.ID
	}

	s.render(w, r, http.StatusOK, public.Enquiry(s.enquiryPage(r, form)))
}

// handleSendEnquiry saves an enquiry from any page's form. A mistake shows the
// form again on the enquiry page, with what the patient entered.
func (s *server) handleSendEnquiry(w http.ResponseWriter, r *http.Request) {
	if !s.parseUpload(w, r) {
		return
	}

	ctx := r.Context()

	form, err := s.newEnquiryForm(ctx, r.PostFormValue("source_path"))
	if err == nil {
		err = s.addSubjects(ctx, &form, r.PostFormValue("hospital"), r.PostFormValue("doctor"))
	}

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	form.Values = public.EnquiryValues{
		Name:    r.PostFormValue("name"),
		Phone:   r.PostFormValue("phone"),
		Email:   r.PostFormValue("email"),
		Country: r.PostFormValue("country"),
		Message: r.PostFormValue("message"),
		Consent: r.PostFormValue("consent") == "yes",
	}

	// Only a treatment the form offered is kept, so a made-up number cannot
	// reach the database.
	if id, err := strconv.ParseInt(r.PostFormValue("treatment_id"), 10, 64); err == nil && form.Offers(id) {
		form.Values.TreatmentID = id
	}

	// The bot check comes before anything is stored, so a bot's files never
	// reach storage. If Cloudflare cannot be asked, the enquiry is refused too:
	// letting it through would let bots in whenever the check is down.
	err = s.services.Turnstile.Verify(ctx, r.PostFormValue("cf-turnstile-response"), enquiryAction, infoFrom(ctx).IP)
	if err != nil {
		status, problem := http.StatusUnprocessableEntity, "The check against spam did not pass. Please try again"

		if !errors.Is(err, turnstile.ErrFailed) {
			s.logger.ErrorContext(ctx, "bot check could not be made", "error", err)
			status = http.StatusServiceUnavailable
			problem = "We could not run the check against spam just now. Please try again in a minute, or message us on WhatsApp"
		}

		form.Errors = validation.Errors{"bot_check": problem}
		s.render(w, r, status, public.Enquiry(s.enquiryPage(r, form)))

		return
	}

	in := enquiry.Submission{
		Name:        form.Values.Name,
		Phone:       form.Values.Phone,
		Email:       form.Values.Email,
		Country:     form.Values.Country,
		Message:     form.Values.Message,
		TreatmentID: optionalID(form.Values.TreatmentID),
		SourcePath:  form.SourcePath,
		Consent:     form.Values.Consent,
	}

	if form.Hospital != nil {
		in.HospitalID = &form.Hospital.ID
	}

	if form.Doctor != nil {
		in.DoctorID = &form.Doctor.ID
	}

	for _, header := range r.MultipartForm.File["reports"] {
		file, err := header.Open()
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		defer func(file multipart.File) { _ = file.Close() }(file)

		in.Reports = append(in.Reports, enquiry.Upload{Name: header.Filename, File: file})
	}

	created, err := s.services.Enquiries.Submit(ctx, in)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		form.Errors = problems
		s.render(w, r, http.StatusUnprocessableEntity, public.Enquiry(s.enquiryPage(r, form)))

		return
	}

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	// A redirect, so that reloading the next page cannot send the form twice.
	http.Redirect(w, r, "/enquiry/thanks?ref="+url.QueryEscape(created.Reference), http.StatusSeeOther)
}

// handleEnquiryThanks confirms an enquiry. The reference comes from the
// address and is only shown back, never looked up, so the page reveals
// nothing about any enquiry.
func (s *server) handleEnquiryThanks(w http.ResponseWriter, r *http.Request) {
	page := s.publicPage(r, "Thank you | Cura Sathi", "We have your enquiry and will be in touch within one working day.")
	page.NoIndex = true

	thanks := public.ThanksPage{Page: page}

	if ref := r.URL.Query().Get("ref"); enquiry.IsReference(ref) {
		thanks.Reference = ref
	}

	s.render(w, r, http.StatusOK, public.Thanks(thanks))
}

func (s *server) enquiryPage(r *http.Request, form public.EnquiryForm) public.EnquiryPage {
	page := s.publicPage(r,
		"Get a free treatment plan | Cura Sathi",
		"Send your medical reports for a free opinion from senior specialists at accredited hospitals in India. A coordinator replies within one working day.")

	return public.EnquiryPage{Page: page, Form: form}
}

// newEnquiryForm offers the published treatments, grouped by specialty, with
// India chosen as the patient's country.
func (s *server) newEnquiryForm(ctx context.Context, sourcePath string) (public.EnquiryForm, error) {
	form := public.EnquiryForm{
		Consent:    enquiry.ConsentText,
		SourcePath: sourcePath,
		Values:     public.EnquiryValues{Country: "IN"},
		BotCheck:   public.BotCheck{SiteKey: s.cfg.TurnstileSiteKey, Action: enquiryAction},
	}

	treatments, err := s.services.Catalog.PublishedTreatments(ctx, nil)
	if err != nil {
		return form, err
	}

	groups := map[string]*public.TreatmentGroup{}

	for _, t := range treatments {
		group, ok := groups[t.SpecialtyName]
		if !ok {
			group = &public.TreatmentGroup{Specialty: t.SpecialtyName}
			groups[t.SpecialtyName] = group
		}

		group.Treatments = append(group.Treatments, public.TreatmentOption{ID: t.ID, Name: t.Name})
	}

	for _, group := range groups {
		form.Treatments = append(form.Treatments, *group)
	}

	slices.SortFunc(form.Treatments, func(a, b public.TreatmentGroup) int {
		return cmp.Compare(a.Specialty, b.Specialty)
	})

	return form, nil
}

// addSubjects records the published hospital and doctor with these slugs, if
// there are such. An empty or unknown slug is left out.
func (s *server) addSubjects(ctx context.Context, form *public.EnquiryForm, hospitalSlug, doctorSlug string) error {
	if hospitalSlug != "" {
		hospital, err := s.services.Catalog.PublishedHospital(ctx, hospitalSlug)
		switch {
		case err == nil:
			form.Hospital = &public.Subject{
				ID:     hospital.Hospital.ID,
				Slug:   hospital.Hospital.Slug,
				Name:   hospital.Hospital.Name,
				Detail: hospital.City.Name,
			}
		case !errors.Is(err, database.ErrNotFound):
			return err
		}
	}

	if doctorSlug != "" {
		doctor, err := s.services.Catalog.PublishedDoctor(ctx, doctorSlug)
		switch {
		case err == nil:
			form.Doctor = &public.Subject{
				ID:     doctor.ID,
				Slug:   doctor.Slug,
				Name:   doctor.Name,
				Detail: doctor.SpecialtyName,
			}
		case !errors.Is(err, database.ErrNotFound):
			return err
		}
	}

	return nil
}

// optionalID turns zero, meaning none chosen, into nil.
func optionalID(id int64) *int64 {
	if id == 0 {
		return nil
	}

	return &id
}
