package enquiry

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

const (
	pageSize     = 50
	maxPage      = 10_000
	erasedReason = "Personal details erased"
)

// Filter narrows a list of enquiries. Zero fields are ignored.
type Filter struct {
	Status         *db.EnquiryStatus
	AssignedTo     *int64
	UnassignedOnly bool
	Search         string // Matches name, email, phone and reference.
	Page           int    // Starts at 1.
}

// List is one page of enquiries, newest first.
type List struct {
	Enquiries []db.ListEnquiriesRow
	Total     int64 // Across all pages. Zero when the page is past the end.
	Page      int
	PageSize  int
}

// Detail is everything staff see about one enquiry.
type Detail struct {
	db.GetEnquiryRow

	Notes   []db.ListEnquiryNotesRow
	Events  []db.ListEnquiryEventsRow
	Reports []db.ListEnquiryReportsRow
}

// List returns one page of the enquiries that match filter.
func (s *Service) List(ctx context.Context, filter Filter) (List, error) {
	search := strings.TrimSpace(filter.Search)
	page := min(max(filter.Page, 1), maxPage)

	rows, err := s.queries.ListEnquiries(ctx, db.ListEnquiriesParams{
		Status:         filter.Status,
		AssignedTo:     filter.AssignedTo,
		UnassignedOnly: filter.UnassignedOnly,
		Search:         search,
		PhoneSearch:    phoneSearch(search),
		PageSize:       pageSize,
		PageOffset:     int32((page - 1) * pageSize),
	})
	if err != nil {
		return List{}, fmt.Errorf("list enquiries: %w", err)
	}

	list := List{Enquiries: rows, Page: page, PageSize: pageSize}
	if len(rows) > 0 {
		list.Total = rows[0].Total
	}

	return list, nil
}

// phoneSearch returns the digits of search if it looks like part of a phone
// number, however it is spaced.
func phoneSearch(search string) string {
	phone := strings.TrimLeft(phoneNoise.Replace(search), "+0")
	if len(phone) < 3 || strings.Trim(phone, "0123456789") != "" {
		return ""
	}

	return phone
}

// CountByStatus returns how many enquiries there are in each status. A status
// without enquiries is missing from the map.
func (s *Service) CountByStatus(ctx context.Context) (map[db.EnquiryStatus]int64, error) {
	rows, err := s.queries.CountEnquiriesByStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("count enquiries: %w", err)
	}

	counts := make(map[db.EnquiryStatus]int64, len(rows))
	for _, row := range rows {
		counts[row.Status] = row.Total
	}

	return counts, nil
}

// Open returns an enquiry and records that actorID looked at it.
func (s *Service) Open(ctx context.Context, actorID, id int64) (Detail, error) {
	row, err := s.queries.GetEnquiry(ctx, id)
	if err != nil {
		return Detail{}, fmt.Errorf("get enquiry %d: %w", id, database.TranslateError(err))
	}

	// Recorded first, so nobody sees the details without leaving a trace.
	if err := s.queries.RecordEnquiryView(ctx, db.RecordEnquiryViewParams{
		EnquiryID: id,
		ActorID:   actorID,
	}); err != nil {
		return Detail{}, fmt.Errorf("record view of enquiry %d: %w", id, err)
	}

	notes, err := s.queries.ListEnquiryNotes(ctx, id)
	if err != nil {
		return Detail{}, fmt.Errorf("list notes of enquiry %d: %w", id, err)
	}

	events, err := s.queries.ListEnquiryEvents(ctx, id)
	if err != nil {
		return Detail{}, fmt.Errorf("list events of enquiry %d: %w", id, err)
	}

	reports, err := s.queries.ListEnquiryReports(ctx, id)
	if err != nil {
		return Detail{}, fmt.Errorf("list reports of enquiry %d: %w", id, err)
	}

	return Detail{GetEnquiryRow: row, Notes: notes, Events: events, Reports: reports}, nil
}

// SetStatus moves an enquiry to any other status. Closing it needs a reason.
func (s *Service) SetStatus(
	ctx context.Context, actorID, id int64, status db.EnquiryStatus, closeReason string,
) error {
	errs := validation.Errors{}
	closeReason = strings.TrimSpace(closeReason)

	if !status.Valid() {
		errs.Add("status", "is not a valid status")
	}

	if status == db.EnquiryStatusClosed {
		errs.Required("close_reason", closeReason)
		errs.MaxLength("close_reason", closeReason, 300)
	} else {
		closeReason = ""
	}

	if err := errs.Err(); err != nil {
		return err
	}

	err := s.change(ctx, id, func(q *db.Queries, current db.Enquiry) error {
		if current.Status == status && current.CloseReason == closeReason {
			return nil
		}

		if err := q.SetEnquiryStatus(ctx, db.SetEnquiryStatusParams{
			ID:          id,
			Status:      status,
			CloseReason: closeReason,
		}); err != nil {
			return err
		}

		return recordEvent(ctx, q, actorID, id, db.EnquiryEventKindStatusChanged,
			string(current.Status)+" to "+string(status))
	})
	if err != nil {
		return fmt.Errorf("set status of enquiry %d: %w", id, err)
	}

	return nil
}

// Assign gives an enquiry to a user, or to nobody when assigneeID is nil.
func (s *Service) Assign(ctx context.Context, actorID, id int64, assigneeID *int64) error {
	err := s.change(ctx, id, func(q *db.Queries, current db.Enquiry) error {
		if equal(current.AssignedTo, assigneeID) {
			return nil
		}

		detail := "nobody"

		if assigneeID != nil {
			assignee, err := q.GetUser(ctx, *assigneeID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && assignee.DisabledAt != nil) {
				return validation.Errors{"assigned_to": "is not an active user"}
			}

			if err != nil {
				return err
			}

			detail = assignee.Name
		}

		if err := q.AssignEnquiry(ctx, db.AssignEnquiryParams{ID: id, AssignedTo: assigneeID}); err != nil {
			return err
		}

		return recordEvent(ctx, q, actorID, id, db.EnquiryEventKindAssigned, detail)
	})
	if err != nil {
		return fmt.Errorf("assign enquiry %d: %w", id, err)
	}

	return nil
}

func equal(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

// AddNote adds an internal note that the patient never sees.
func (s *Service) AddNote(ctx context.Context, actorID, id int64, body string) (db.EnquiryNote, error) {
	errs := validation.Errors{}
	body = strings.TrimSpace(body)

	errs.Required("body", body)
	errs.MaxLength("body", body, 4000)

	if err := errs.Err(); err != nil {
		return db.EnquiryNote{}, err
	}

	var note db.EnquiryNote

	err := s.change(ctx, id, func(q *db.Queries, _ db.Enquiry) error {
		created, err := q.CreateEnquiryNote(ctx, db.CreateEnquiryNoteParams{
			EnquiryID: id,
			AuthorID:  actorID,
			Body:      body,
		})
		if err != nil {
			return err
		}

		note = created

		return recordEvent(ctx, q, actorID, id, db.EnquiryEventKindNoteAdded, "")
	})
	if err != nil {
		return db.EnquiryNote{}, fmt.Errorf("add note to enquiry %d: %w", id, err)
	}

	return note, nil
}

// Erase permanently removes the patient's details, notes, emails and reports.
// The status, country and links stay for statistics. An unfinished enquiry is
// closed.
func (s *Service) Erase(ctx context.Context, actorID, id int64) error {
	err := s.change(ctx, id, func(q *db.Queries, current db.Enquiry) error {
		status, closeReason := db.EnquiryStatusClosed, erasedReason
		if current.Status == db.EnquiryStatusCompleted {
			status, closeReason = current.Status, ""
		}

		if err := q.EraseEnquiry(ctx, db.EraseEnquiryParams{
			ID:          id,
			Status:      status,
			CloseReason: closeReason,
		}); err != nil {
			return err
		}

		if err := q.DeleteEnquiryNotes(ctx, id); err != nil {
			return err
		}

		if err := q.DeleteEnquiryEmails(ctx, &id); err != nil {
			return err
		}

		keys, err := q.DeleteEnquiryReports(ctx, id)
		if err != nil {
			return err
		}

		// Deleted before the transaction commits: if a file cannot be deleted,
		// nothing is erased and the erasure can be tried again.
		if err := s.deleteFiles(ctx, keys); err != nil {
			return err
		}

		return recordEvent(ctx, q, actorID, id, db.EnquiryEventKindErased, "")
	})
	if err != nil {
		return fmt.Errorf("erase enquiry %d: %w", id, err)
	}

	return nil
}

// change locks an enquiry and runs fn in the same transaction. An erased
// enquiry cannot be changed.
func (s *Service) change(
	ctx context.Context, id int64, fn func(q *db.Queries, current db.Enquiry) error,
) error {
	err := database.InTx(ctx, s.pool, func(q *db.Queries) error {
		current, err := q.LockEnquiry(ctx, id)
		if err != nil {
			return err
		}

		if current.ErasedAt != nil {
			return ErrErased
		}

		return fn(q, current)
	})

	return database.TranslateError(err)
}

func recordEvent(
	ctx context.Context, q *db.Queries, actorID, id int64, kind db.EnquiryEventKind, detail string,
) error {
	return q.CreateEnquiryEvent(ctx, db.CreateEnquiryEventParams{
		EnquiryID: id,
		ActorID:   &actorID,
		Kind:      kind,
		Detail:    detail,
	})
}
