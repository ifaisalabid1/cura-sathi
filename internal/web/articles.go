package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleArticles(w http.ResponseWriter, r *http.Request) {
	articles, err := s.services.Content.Articles(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ArticleList(s.adminPage(r, "Articles"), articles))
}

func (s *server) handleNewArticle(w http.ResponseWriter, r *http.Request) {
	s.renderArticleForm(w, r, http.StatusOK, admin.ArticleForm{})
}

func (s *server) handleCreateArticle(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in, problems := articleInput(r)
	if problems == nil {
		article, err := s.services.Content.CreateArticle(r.Context(), in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/articles/"+strconv.FormatInt(article.ID, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	form := typedArticleForm(r, in)
	form.Errors = problems

	s.renderArticleForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handleArticle(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	article, err := s.services.Content.Article(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := articleForm(article)
	form.Saved = r.URL.Query().Has("saved")

	s.renderArticleForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateArticle(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in, problems := articleInput(r)
	if problems == nil {
		_, err := s.services.Content.UpdateArticle(r.Context(), id, in)

		switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
		case err == nil:
			http.Redirect(w, r, "/admin/articles/"+strconv.FormatInt(id, 10)+"?saved=1", http.StatusSeeOther)
			return
		case isInvalid:
			blameName(invalid, in.Slug)
			problems = invalid
		default:
			s.failed(w, r, err)
			return
		}
	}

	// The form shows what was typed, beside whether the article is public.
	article, err := s.services.Content.Article(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := typedArticleForm(r, in)
	form.ID, form.PublishedAt, form.Errors = id, article.PublishedAt, problems

	s.renderArticleForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handlePublishArticle(w http.ResponseWriter, r *http.Request) {
	s.setArticlePublished(w, r, true)
}

func (s *server) handleUnpublishArticle(w http.ResponseWriter, r *http.Request) {
	s.setArticlePublished(w, r, false)
}

func (s *server) setArticlePublished(w http.ResponseWriter, r *http.Request, publish bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if publish {
		_, err = s.services.Content.PublishArticle(r.Context(), id)
	} else {
		_, err = s.services.Content.UnpublishArticle(r.Context(), id)
	}

	if problems, ok := errors.AsType[validation.Errors](err); ok {
		article, err := s.services.Content.Article(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := articleForm(article)
		form.Errors = problems

		s.renderArticleForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/articles/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// renderArticleForm fills in the reviewer menu, checkboxes and cover image,
// which every view of the form needs.
func (s *server) renderArticleForm(w http.ResponseWriter, r *http.Request, status int, form admin.ArticleForm) {
	ctx := r.Context()

	doctors, err := s.services.Catalog.Doctors(ctx)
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

	form.Reviewers, form.HiddenReviewer = reviewerOptions(doctors, form.ReviewerID)
	form.Treatments = treatmentGroups(treatments)

	title := "New article"
	if form.ID != 0 {
		title = "Edit article"
	}

	s.render(w, r, status, admin.ArticleFormPage(s.adminPage(r, title), form))
}

func (s *server) handleDeleteArticlePage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	article, err := s.services.Content.Article(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.ConfirmDelete(s.adminPage(r, "Delete article"), admin.Deletion{
		Kind:   "article",
		Name:   article.Name,
		Action: r.URL.Path,
		Cancel: "/admin/articles/" + r.PathValue("id"),
	}))
}

func (s *server) handleDeleteArticle(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Content.DeleteArticle(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/articles", http.StatusSeeOther)
}

// articleForm shows a saved article.
func articleForm(article content.Article) admin.ArticleForm {
	form := admin.ArticleForm{
		ID: article.ID,
		Page: page.Page{
			Name:           article.Name,
			Slug:           article.Slug,
			Summary:        article.Summary,
			BodyHTML:       article.BodyHTML,
			SEOTitle:       article.SEOTitle,
			SEODescription: article.SEODescription,
			ImageID:        article.ImageID,
		},
		PublishedAt: article.PublishedAt,
	}

	if article.ReviewerID != nil {
		form.ReviewerID = *article.ReviewerID
	}

	if article.ReviewedOn != nil {
		form.ReviewedOn = article.ReviewedOn.Format(time.DateOnly)
	}

	for _, treatment := range article.Treatments {
		form.TreatmentIDs = append(form.TreatmentIDs, treatment.ID)
	}

	return form
}

// typedArticleForm shows the article form as it was sent.
func typedArticleForm(r *http.Request, in content.ArticleInput) admin.ArticleForm {
	form := admin.ArticleForm{
		Page:         in.Page,
		ReviewedOn:   r.PostFormValue("reviewed_on"),
		TreatmentIDs: in.TreatmentIDs,
	}

	if in.ReviewerID != nil {
		form.ReviewerID = *in.ReviewerID
	}

	return form
}

// articleInput reads the article form. The review date comes from a date
// field, as YYYY-MM-DD.
func articleInput(r *http.Request) (content.ArticleInput, validation.Errors) {
	in, problems := pageInput(r)
	if problems == nil {
		problems = validation.Errors{}
	}

	article := content.ArticleInput{
		Page:         in,
		TreatmentIDs: formIDs(r, "treatment_ids"),
	}

	if value := r.PostFormValue("reviewer_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			problems.Add("reviewer_id", "is not a valid doctor")
		} else {
			article.ReviewerID = &id
		}
	}

	if value := strings.TrimSpace(r.PostFormValue("reviewed_on")); value != "" {
		day, err := time.Parse(time.DateOnly, value)
		if err != nil {
			problems.Add("reviewed_on", "must be a date, such as 2026-12-14")
		} else {
			article.ReviewedOn = &day
		}
	}

	if len(problems) == 0 {
		return article, nil
	}

	return article, problems
}

// reviewerOptions lists doctors for the reviewer menu, marking those visitors
// cannot see. hidden is the chosen doctor's name when they are one of those.
func reviewerOptions(doctors []db.ListDoctorsRow, chosen int64) (options []admin.Option, hidden string) {
	options = make([]admin.Option, 0, len(doctors))

	for _, doctor := range doctors {
		label := doctor.Name
		if doctor.PublishedAt == nil || doctor.SpecialtyPublishedAt == nil {
			label += " (draft)"

			if doctor.ID == chosen {
				hidden = doctor.Name
			}
		}

		options = append(options, admin.Option{ID: doctor.ID, Label: label})
	}

	return options, hidden
}
