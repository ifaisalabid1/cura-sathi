package content

import (
	"context"
	"fmt"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/richtext"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// FAQOwner is the record a question belongs to. Set one field at most. The zero
// value stands for the general questions of the site.
type FAQOwner struct {
	SpecialtyID *int64
	TreatmentID *int64
	HospitalID  *int64
}

// FAQInput holds the editable fields of a question.
type FAQInput struct {
	Question   string
	AnswerHTML string
}

func (in FAQInput) clean() (FAQInput, error) {
	errs := validation.Errors{}
	in.Question = page.CollapseSpaces(in.Question)
	in.AnswerHTML = richtext.Sanitize(in.AnswerHTML)

	errs.Required("question", in.Question)
	errs.MaxLength("question", in.Question, 200)
	errs.Required("answer_html", in.AnswerHTML)

	return in, errs.Err()
}

// CreateFAQ saves a new draft question at the end of its owner's list.
func (s *Service) CreateFAQ(ctx context.Context, owner FAQOwner, in FAQInput) (db.FAQ, error) {
	in, err := in.clean()
	if err != nil {
		return db.FAQ{}, err
	}

	faq, err := s.queries.CreateFAQ(ctx, db.CreateFAQParams{
		SpecialtyID: owner.SpecialtyID,
		TreatmentID: owner.TreatmentID,
		HospitalID:  owner.HospitalID,
		Question:    in.Question,
		AnswerHTML:  in.AnswerHTML,
	})
	if err != nil {
		return db.FAQ{}, fmt.Errorf("create faq: %w", database.TranslateError(err))
	}

	return faq, nil
}

// UpdateFAQ replaces the question and answer. The owner never changes.
func (s *Service) UpdateFAQ(ctx context.Context, id int64, in FAQInput) (db.FAQ, error) {
	in, err := in.clean()
	if err != nil {
		return db.FAQ{}, err
	}

	faq, err := s.queries.UpdateFAQ(ctx, db.UpdateFAQParams{
		ID:         id,
		Question:   in.Question,
		AnswerHTML: in.AnswerHTML,
	})
	if err != nil {
		return db.FAQ{}, fmt.Errorf("update faq %d: %w", id, database.TranslateError(err))
	}

	return faq, nil
}

// PublishFAQ makes a question public.
func (s *Service) PublishFAQ(ctx context.Context, id int64) (db.FAQ, error) {
	faq, err := s.queries.PublishFAQ(ctx, id)
	if err != nil {
		return db.FAQ{}, fmt.Errorf("publish faq %d: %w", id, database.TranslateError(err))
	}

	return faq, nil
}

// UnpublishFAQ returns a question to draft.
func (s *Service) UnpublishFAQ(ctx context.Context, id int64) (db.FAQ, error) {
	faq, err := s.queries.UnpublishFAQ(ctx, id)
	if err != nil {
		return db.FAQ{}, fmt.Errorf("unpublish faq %d: %w", id, database.TranslateError(err))
	}

	return faq, nil
}

// DeleteFAQ removes a question.
func (s *Service) DeleteFAQ(ctx context.Context, id int64) error {
	if err := database.TranslateDeleteError(s.queries.DeleteFAQ(ctx, id)); err != nil {
		return fmt.Errorf("delete faq %d: %w", id, err)
	}

	return nil
}

// FAQ returns a question by ID, including drafts.
func (s *Service) FAQ(ctx context.Context, id int64) (db.FAQ, error) {
	faq, err := s.queries.GetFAQ(ctx, id)
	if err != nil {
		return db.FAQ{}, fmt.Errorf("get faq %d: %w", id, database.TranslateError(err))
	}

	return faq, nil
}

// FAQs lists the questions of owner in display order, including drafts.
func (s *Service) FAQs(ctx context.Context, owner FAQOwner) ([]db.FAQ, error) {
	return s.listFAQs(ctx, owner, true)
}

// PublishedFAQs lists the public questions of owner in display order.
func (s *Service) PublishedFAQs(ctx context.Context, owner FAQOwner) ([]db.FAQ, error) {
	return s.listFAQs(ctx, owner, false)
}

func (s *Service) listFAQs(ctx context.Context, owner FAQOwner, includeDrafts bool) ([]db.FAQ, error) {
	faqs, err := s.queries.ListFAQs(ctx, db.ListFAQsParams{
		SpecialtyID:   owner.SpecialtyID,
		TreatmentID:   owner.TreatmentID,
		HospitalID:    owner.HospitalID,
		IncludeDrafts: includeDrafts,
	})
	if err != nil {
		return nil, fmt.Errorf("list faqs: %w", err)
	}

	return faqs, nil
}

// ReorderFAQs puts the questions of owner in the order of ids. IDs that belong
// to another owner are ignored.
func (s *Service) ReorderFAQs(ctx context.Context, owner FAQOwner, ids []int64) error {
	err := s.queries.ReorderFAQs(ctx, db.ReorderFAQsParams{
		Ids:         ids,
		SpecialtyID: owner.SpecialtyID,
		TreatmentID: owner.TreatmentID,
		HospitalID:  owner.HospitalID,
	})
	if err != nil {
		return fmt.Errorf("reorder faqs: %w", err)
	}

	return nil
}
