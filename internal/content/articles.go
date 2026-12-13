package content

import (
	"context"
	"fmt"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// indiaTime is a fixed zone because India has no daylight saving time.
var indiaTime = time.FixedZone("IST", 5*60*60+30*60)

// ArticleInput holds the editable fields of an article and its links.
type ArticleInput struct {
	page.Page

	ReviewerID   *int64     // The doctor who medically reviewed the article.
	ReviewedOn   *time.Time // Only the calendar date is used.
	TreatmentIDs []int64
}

func (in ArticleInput) clean() (ArticleInput, error) {
	errs := validation.Errors{}
	in.Page = in.Clean(errs)

	if in.ReviewerID != nil && in.ReviewedOn == nil {
		errs.Add("reviewed_on", "is required when there is a reviewer")
	}

	if in.ReviewerID == nil && in.ReviewedOn != nil {
		errs.Add("reviewer_id", "is required when there is a review date")
	}

	if in.ReviewedOn != nil {
		today := time.Now().In(indiaTime).Format(time.DateOnly)
		if in.ReviewedOn.Format(time.DateOnly) > today {
			errs.Add("reviewed_on", "cannot be in the future")
		}
	}

	return in, errs.Err()
}

// Article is an article with its treatments, for staff.
type Article struct {
	db.Article

	Treatments []db.ListArticleTreatmentsRow
}

// PublicArticle is a published article with its public treatments. Show the
// review date only when ReviewerName is set.
type PublicArticle struct {
	db.GetPublishedArticleBySlugRow

	Treatments []db.ListArticleTreatmentsRow
}

// CreateArticle saves a new draft article with its links.
func (s *Service) CreateArticle(ctx context.Context, in ArticleInput) (db.Article, error) {
	in, err := in.clean()
	if err != nil {
		return db.Article{}, err
	}

	var article db.Article

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		created, err := q.CreateArticle(ctx, db.CreateArticleParams{
			Slug:           in.Slug,
			Name:           in.Name,
			Summary:        in.Summary,
			BodyHTML:       in.BodyHTML,
			SEOTitle:       in.SEOTitle,
			SEODescription: in.SEODescription,
			ImageID:        in.ImageID,
			ReviewerID:     in.ReviewerID,
			ReviewedOn:     in.ReviewedOn,
		})
		if err != nil {
			return err
		}

		article = created

		return replaceArticleTreatments(ctx, q, created.ID, in.TreatmentIDs)
	})
	if err != nil {
		return db.Article{}, fmt.Errorf("create article: %w", database.TranslateError(err))
	}

	return article, nil
}

// UpdateArticle replaces every editable field of an article and its links.
func (s *Service) UpdateArticle(ctx context.Context, id int64, in ArticleInput) (db.Article, error) {
	in, err := in.clean()
	if err != nil {
		return db.Article{}, err
	}

	var article db.Article

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		updated, err := q.UpdateArticle(ctx, db.UpdateArticleParams{
			ID:             id,
			Slug:           in.Slug,
			Name:           in.Name,
			Summary:        in.Summary,
			BodyHTML:       in.BodyHTML,
			SEOTitle:       in.SEOTitle,
			SEODescription: in.SEODescription,
			ImageID:        in.ImageID,
			ReviewerID:     in.ReviewerID,
			ReviewedOn:     in.ReviewedOn,
		})
		if err != nil {
			return err
		}

		article = updated

		return replaceArticleTreatments(ctx, q, id, in.TreatmentIDs)
	})
	if err != nil {
		return db.Article{}, fmt.Errorf("update article %d: %w", id, database.TranslateError(err))
	}

	return article, nil
}

func replaceArticleTreatments(ctx context.Context, q *db.Queries, articleID int64, treatmentIDs []int64) error {
	if err := q.ClearArticleTreatments(ctx, articleID); err != nil {
		return err
	}

	return q.AddArticleTreatments(ctx, db.AddArticleTreatmentsParams{
		ArticleID:    articleID,
		TreatmentIds: treatmentIDs,
	})
}

// PublishArticle makes an article public. It needs a summary and page text.
func (s *Service) PublishArticle(ctx context.Context, id int64) (db.Article, error) {
	article, err := s.queries.PublishArticle(ctx, id)
	if err != nil {
		return db.Article{}, fmt.Errorf("publish article %d: %w", id, database.TranslateError(err))
	}

	return article, nil
}

// UnpublishArticle returns an article to draft.
func (s *Service) UnpublishArticle(ctx context.Context, id int64) (db.Article, error) {
	article, err := s.queries.UnpublishArticle(ctx, id)
	if err != nil {
		return db.Article{}, fmt.Errorf("unpublish article %d: %w", id, database.TranslateError(err))
	}

	return article, nil
}

// DeleteArticle removes an article and its links.
func (s *Service) DeleteArticle(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteArticle(ctx, id)); err != nil {
		return fmt.Errorf("delete article %d: %w", id, err)
	}

	return nil
}

// Article returns an article by ID, including drafts and draft treatments.
func (s *Service) Article(ctx context.Context, id int64) (Article, error) {
	article, err := s.queries.GetArticle(ctx, id)
	if err != nil {
		return Article{}, fmt.Errorf("get article %d: %w", id, database.TranslateError(err))
	}

	treatments, err := s.articleTreatments(ctx, id, true)
	if err != nil {
		return Article{}, err
	}

	return Article{Article: article, Treatments: treatments}, nil
}

// PublishedArticle returns a public article, with its public treatments, by its
// current or a former slug. Redirect when the returned Slug differs from the one
// asked for.
func (s *Service) PublishedArticle(ctx context.Context, slug string) (PublicArticle, error) {
	row, err := s.queries.GetPublishedArticleBySlug(ctx, slug)
	if err != nil {
		return PublicArticle{}, fmt.Errorf("get published article %q: %w", slug, database.TranslateError(err))
	}

	treatments, err := s.articleTreatments(ctx, row.Article.ID, false)
	if err != nil {
		return PublicArticle{}, err
	}

	return PublicArticle{GetPublishedArticleBySlugRow: row, Treatments: treatments}, nil
}

func (s *Service) articleTreatments(
	ctx context.Context, id int64, includeDrafts bool,
) ([]db.ListArticleTreatmentsRow, error) {
	treatments, err := s.queries.ListArticleTreatments(ctx, db.ListArticleTreatmentsParams{
		ArticleID:     id,
		IncludeDrafts: includeDrafts,
	})
	if err != nil {
		return nil, fmt.Errorf("list treatments of article %d: %w", id, err)
	}

	return treatments, nil
}

// Articles lists every article including drafts, newest first.
func (s *Service) Articles(ctx context.Context) ([]db.ListArticlesRow, error) {
	articles, err := s.queries.ListArticles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}

	return articles, nil
}

// PublishedArticles lists public articles, newest first. A nil treatmentID
// lists all.
func (s *Service) PublishedArticles(ctx context.Context, treatmentID *int64) ([]db.ListPublishedArticlesRow, error) {
	articles, err := s.queries.ListPublishedArticles(ctx, treatmentID)
	if err != nil {
		return nil, fmt.Errorf("list published articles: %w", err)
	}

	return articles, nil
}
