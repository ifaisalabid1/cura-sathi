package enquiry

import (
	"context"
	"fmt"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

// ActivityFilter narrows the activity log. Nil fields are ignored.
type ActivityFilter struct {
	ActorID *int64
	Kind    *db.EnquiryEventKind
	Page    int // Starts at 1.
}

// Activity is one page of what happened to enquiries, newest first.
type Activity struct {
	Events   []db.ListActivityRow
	Total    int64 // Across all pages. Zero when the page is past the end.
	Page     int
	PageSize int
}

// Activity returns one page of the events that match filter, across every
// enquiry. It shows who looked at or changed patient details, and when.
func (s *Service) Activity(ctx context.Context, filter ActivityFilter) (Activity, error) {
	page := min(max(filter.Page, 1), maxPage)

	rows, err := s.queries.ListActivity(ctx, db.ListActivityParams{
		ActorID:    filter.ActorID,
		Kind:       filter.Kind,
		PageSize:   pageSize,
		PageOffset: int32((page - 1) * pageSize),
	})
	if err != nil {
		return Activity{}, fmt.Errorf("list activity: %w", err)
	}

	activity := Activity{Events: rows, Page: page, PageSize: pageSize}
	if len(rows) > 0 {
		activity.Total = rows[0].Total
	}

	return activity, nil
}
