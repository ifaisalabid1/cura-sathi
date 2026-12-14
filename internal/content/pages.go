package content

import (
	"context"
	"fmt"
	"slices"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// reservedSlugs are top-level paths the application uses itself. A static page
// with one of these slugs could never be reached.
var reservedSlugs = []string{
	"accreditations", "admin", "api", "articles", "assets", "cities", "doctors",
	"enquiry", "guides", "healthz", "hospitals", "login", "logout", "media",
	"readyz", "search", "sitemaps", "specialties", "static", "treatments",
}

func cleanPage(in page.Page) (page.Page, error) {
	errs := validation.Errors{}
	in = in.Clean(errs)

	if slices.Contains(reservedSlugs, in.Slug) {
		errs.Add("slug", "is reserved by the site")
	}

	return in, errs.Err()
}

// CreatePage saves a new draft page.
func (s *Service) CreatePage(ctx context.Context, in page.Page) (db.Page, error) {
	in, err := cleanPage(in)
	if err != nil {
		return db.Page{}, err
	}

	created, err := s.queries.CreatePage(ctx, db.CreatePageParams{
		Slug:           in.Slug,
		Name:           in.Name,
		Summary:        in.Summary,
		BodyHTML:       in.BodyHTML,
		SEOTitle:       in.SEOTitle,
		SEODescription: in.SEODescription,
		ImageID:        in.ImageID,
	})
	if err != nil {
		return db.Page{}, fmt.Errorf("create page: %w", database.TranslateError(err))
	}

	return created, nil
}

// UpdatePage replaces every editable field of a page.
func (s *Service) UpdatePage(ctx context.Context, id int64, in page.Page) (db.Page, error) {
	in, err := cleanPage(in)
	if err != nil {
		return db.Page{}, err
	}

	updated, err := s.queries.UpdatePage(ctx, db.UpdatePageParams{
		ID:             id,
		Slug:           in.Slug,
		Name:           in.Name,
		Summary:        in.Summary,
		BodyHTML:       in.BodyHTML,
		SEOTitle:       in.SEOTitle,
		SEODescription: in.SEODescription,
		ImageID:        in.ImageID,
	})
	if err != nil {
		return db.Page{}, fmt.Errorf("update page %d: %w", id, database.TranslateError(err))
	}

	return updated, nil
}

// PublishPage makes a page public. It needs a summary and page text.
func (s *Service) PublishPage(ctx context.Context, id int64) (db.Page, error) {
	published, err := s.queries.PublishPage(ctx, id)
	if err != nil {
		return db.Page{}, fmt.Errorf("publish page %d: %w", id, database.TranslateError(err))
	}

	return published, nil
}

// UnpublishPage returns a page to draft.
func (s *Service) UnpublishPage(ctx context.Context, id int64) (db.Page, error) {
	unpublished, err := s.queries.UnpublishPage(ctx, id)
	if err != nil {
		return db.Page{}, fmt.Errorf("unpublish page %d: %w", id, database.TranslateError(err))
	}

	return unpublished, nil
}

// DeletePage removes a page.
func (s *Service) DeletePage(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeletePage(ctx, id)); err != nil {
		return fmt.Errorf("delete page %d: %w", id, err)
	}

	return nil
}

// Page returns a page by ID, including drafts.
func (s *Service) Page(ctx context.Context, id int64) (db.Page, error) {
	found, err := s.queries.GetPage(ctx, id)
	if err != nil {
		return db.Page{}, fmt.Errorf("get page %d: %w", id, database.TranslateError(err))
	}

	return found, nil
}

// PublishedPage returns a public page by its current or a former slug. Redirect
// when the returned Slug differs from the one asked for.
func (s *Service) PublishedPage(ctx context.Context, slug string) (db.GetPublishedPageBySlugRow, error) {
	found, err := s.queries.GetPublishedPageBySlug(ctx, slug)
	if err != nil {
		return db.GetPublishedPageBySlugRow{}, fmt.Errorf("get published page %q: %w", slug, database.TranslateError(err))
	}

	return found, nil
}

// Pages lists every page, including drafts.
func (s *Service) Pages(ctx context.Context) ([]db.ListPagesRow, error) {
	pages, err := s.queries.ListPages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list pages: %w", err)
	}

	return pages, nil
}

// PublishedPages lists the public pages.
func (s *Service) PublishedPages(ctx context.Context) ([]db.ListPublishedPagesRow, error) {
	pages, err := s.queries.ListPublishedPages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list published pages: %w", err)
	}

	return pages, nil
}
