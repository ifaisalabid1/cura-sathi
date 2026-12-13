package web

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleFAQs(w http.ResponseWriter, r *http.Request) {
	owner, described, ok := s.faqOwnerFromQuery(w, r)
	if !ok {
		return
	}

	faqs, err := s.services.Content.FAQs(r.Context(), owner)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	page := s.adminPage(r, described.Heading())
	s.render(w, r, http.StatusOK, admin.FAQListPage(page, admin.FAQList{Owner: described, FAQs: faqs}))
}

func (s *server) handleNewFAQ(w http.ResponseWriter, r *http.Request) {
	_, described, ok := s.faqOwnerFromQuery(w, r)
	if !ok {
		return
	}

	s.renderFAQForm(w, r, http.StatusOK, admin.FAQForm{Owner: described})
}

func (s *server) handleCreateFAQ(w http.ResponseWriter, r *http.Request) {
	owner, described, ok := s.faqOwnerFromQuery(w, r)
	if !ok || !s.parseForm(w, r) {
		return
	}

	in := faqInput(r)

	faq, err := s.services.Content.CreateFAQ(r.Context(), owner, in)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		form := admin.FAQForm{Owner: described, Question: in.Question, AnswerHTML: in.AnswerHTML, Errors: problems}
		s.renderFAQForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/faqs/"+strconv.FormatInt(faq.ID, 10)+"?saved=1", http.StatusSeeOther)
}

func (s *server) handleFAQ(w http.ResponseWriter, r *http.Request) {
	faq, described, ok := s.openFAQ(w, r)
	if !ok {
		return
	}

	form := faqForm(faq, described)
	form.Saved = r.URL.Query().Has("saved")

	s.renderFAQForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateFAQ(w http.ResponseWriter, r *http.Request) {
	faq, described, ok := s.openFAQ(w, r)
	if !ok || !s.parseForm(w, r) {
		return
	}

	in := faqInput(r)

	_, err := s.services.Content.UpdateFAQ(r.Context(), faq.ID, in)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		// The form shows what was typed, beside whether the question is public.
		form := faqForm(faq, described)
		form.Question, form.AnswerHTML, form.Errors = in.Question, in.AnswerHTML, problems

		s.renderFAQForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/faqs/"+strconv.FormatInt(faq.ID, 10)+"?saved=1", http.StatusSeeOther)
}

func (s *server) handlePublishFAQ(w http.ResponseWriter, r *http.Request) {
	s.setFAQPublished(w, r, true)
}

func (s *server) handleUnpublishFAQ(w http.ResponseWriter, r *http.Request) {
	s.setFAQPublished(w, r, false)
}

// setFAQPublished publishes or unpublishes a question. A saved question always
// has an answer, so there is nothing to report.
func (s *server) setFAQPublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Content.PublishFAQ(r.Context(), id)
	} else {
		_, err = s.services.Content.UnpublishFAQ(r.Context(), id)
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/faqs/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// handleMoveFAQ swaps a question with the one above or below it, then shows
// the list where the question now is.
func (s *server) handleMoveFAQ(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	ctx := r.Context()

	faq, err := s.services.Content.FAQ(ctx, id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	owner := faqOwnerOf(faq)

	faqs, err := s.services.Content.FAQs(ctx, owner)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	ids := make([]int64, len(faqs))
	at := 0

	for i, f := range faqs {
		ids[i] = f.ID
		if f.ID == id {
			at = i
		}
	}

	switch direction := r.PostFormValue("direction"); {
	case direction == "up" && at > 0:
		ids[at-1], ids[at] = ids[at], ids[at-1]
	case direction == "down" && at < len(ids)-1:
		ids[at], ids[at+1] = ids[at+1], ids[at]
	case direction != "up" && direction != "down":
		s.errorPage(w, r, http.StatusBadRequest, "Choose to move the question up or down.")
		return
	}

	if err := s.services.Content.ReorderFAQs(ctx, owner, ids); err != nil {
		s.serverError(w, r, err)
		return
	}

	kind, ownerID := faqKind(owner)
	http.Redirect(w, r, admin.FAQListURL(kind, ownerID)+"#faq-"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *server) handleDeleteFAQPage(w http.ResponseWriter, r *http.Request) {
	faq, _, ok := s.openFAQ(w, r)
	if !ok {
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete question"), admin.Deletion{
		Kind:   "question",
		Name:   faq.Question,
		Action: r.URL.Path,
		Cancel: "/admin/faqs/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteFAQ(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	// Read first, to know which list to go back to.
	faq, err := s.services.Content.FAQ(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	if err := s.services.Content.DeleteFAQ(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	kind, ownerID := faqKind(faqOwnerOf(faq))
	http.Redirect(w, r, admin.FAQListURL(kind, ownerID), http.StatusSeeOther)
}

func (s *server) renderFAQForm(w http.ResponseWriter, r *http.Request, status int, form admin.FAQForm) {
	title := "New question"
	if form.ID != 0 {
		title = "Edit question"
	}

	s.render(w, r, status, admin.FAQFormPage(s.adminPage(r, title), form))
}

// openFAQ finds the question in the path and the record it belongs to. It
// answers with an error page and returns false when it cannot.
func (s *server) openFAQ(w http.ResponseWriter, r *http.Request) (db.FAQ, admin.FAQOwner, bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return db.FAQ{}, admin.FAQOwner{}, false
	}

	faq, err := s.services.Content.FAQ(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return db.FAQ{}, admin.FAQOwner{}, false
	}

	described, err := s.describeFAQOwner(r.Context(), faqOwnerOf(faq))
	if err != nil {
		s.serverError(w, r, err)
		return db.FAQ{}, admin.FAQOwner{}, false
	}

	return faq, described, true
}

// faqOwnerFromQuery reads which list of questions a request is about: the
// ID in ?specialty=, ?treatment= or ?hospital=, or the whole site without
// one. It answers with a 404 and returns false for anything else, or for a
// record that does not exist.
func (s *server) faqOwnerFromQuery(w http.ResponseWriter, r *http.Request) (content.FAQOwner, admin.FAQOwner, bool) {
	query := r.URL.Query()

	var owner content.FAQOwner

	fields := []struct {
		key string
		id  **int64
	}{
		{"specialty", &owner.SpecialtyID},
		{"treatment", &owner.TreatmentID},
		{"hospital", &owner.HospitalID},
	}

	found := 0

	for _, field := range fields {
		value := query.Get(field.key)
		if value == "" {
			continue
		}

		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			s.notFound(w, r)
			return content.FAQOwner{}, admin.FAQOwner{}, false
		}

		*field.id = &id
		found++
	}

	if found > 1 {
		s.notFound(w, r)
		return content.FAQOwner{}, admin.FAQOwner{}, false
	}

	described, err := s.describeFAQOwner(r.Context(), owner)
	if err != nil {
		s.failed(w, r, err)
		return content.FAQOwner{}, admin.FAQOwner{}, false
	}

	return owner, described, true
}

// describeFAQOwner looks up the name of the record owner stands for. It
// returns database.ErrNotFound when there is no such record.
func (s *server) describeFAQOwner(ctx context.Context, owner content.FAQOwner) (admin.FAQOwner, error) {
	kind, id := faqKind(owner)
	described := admin.FAQOwner{Kind: kind, ID: id}

	switch kind {
	case "specialty":
		specialty, err := s.services.Catalog.Specialty(ctx, id)
		described.Name = specialty.Name

		return described, err
	case "treatment":
		treatment, err := s.services.Catalog.Treatment(ctx, id)
		described.Name = treatment.Name

		return described, err
	case "hospital":
		hospital, err := s.services.Catalog.Hospital(ctx, id)
		described.Name = hospital.Name

		return described, err
	default:
		return described, nil
	}
}

// faqKind names the kind of record owner is, with its ID, as the admin
// addresses do. Both are empty for the whole site.
func faqKind(owner content.FAQOwner) (kind string, id int64) {
	switch {
	case owner.SpecialtyID != nil:
		return "specialty", *owner.SpecialtyID
	case owner.TreatmentID != nil:
		return "treatment", *owner.TreatmentID
	case owner.HospitalID != nil:
		return "hospital", *owner.HospitalID
	default:
		return "", 0
	}
}

func faqOwnerOf(faq db.FAQ) content.FAQOwner {
	return content.FAQOwner{SpecialtyID: faq.SpecialtyID, TreatmentID: faq.TreatmentID, HospitalID: faq.HospitalID}
}

// faqForm shows a saved question.
func faqForm(faq db.FAQ, owner admin.FAQOwner) admin.FAQForm {
	return admin.FAQForm{
		ID:          faq.ID,
		Owner:       owner,
		Question:    faq.Question,
		AnswerHTML:  faq.AnswerHTML,
		PublishedAt: faq.PublishedAt,
	}
}

func faqInput(r *http.Request) content.FAQInput {
	return content.FAQInput{
		Question:   r.PostFormValue("question"),
		AnswerHTML: r.PostFormValue("answer_html"),
	}
}
