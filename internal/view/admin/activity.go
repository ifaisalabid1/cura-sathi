package admin

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
)

// ActivityFilter is the activity log's filter as it appears in the address.
type ActivityFilter struct {
	ActorID int64               // Zero for anyone.
	Kind    db.EnquiryEventKind // Empty for anything.
	Page    int
}

// URL returns the activity log address that shows this filter.
func (f ActivityFilter) URL() string {
	query := url.Values{}

	if f.ActorID != 0 {
		query.Set("who", strconv.FormatInt(f.ActorID, 10))
	}

	if f.Kind != "" {
		query.Set("what", string(f.Kind))
	}

	if f.Page > 1 {
		query.Set("page", strconv.Itoa(f.Page))
	}

	if len(query) == 0 {
		return "/admin/activity"
	}

	return "/admin/activity?" + query.Encode()
}

func (f ActivityFilter) pageURL(page int) string {
	f.Page = page
	return f.URL()
}

// ActivityLog is what the activity log page shows.
type ActivityLog struct {
	Filter   ActivityFilter
	Activity enquiry.Activity
	Staff    []Option // The "who" menu.
}

func (l ActivityLog) lastPage() int {
	return pageCount(l.Activity.Total, l.Activity.PageSize)
}

// showing describes which events are on the page, such as "51–100 of 230".
func (l ActivityLog) showing() string {
	first := (l.Activity.Page-1)*l.Activity.PageSize + 1
	last := first + len(l.Activity.Events) - 1

	return fmt.Sprintf("%d–%d of %d", first, last, l.Activity.Total)
}

// eventKindLabel names a kind of event in the "what" menu.
func eventKindLabel(kind db.EnquiryEventKind) string {
	switch kind {
	case db.EnquiryEventKindCreated:
		return "Enquiry received"
	case db.EnquiryEventKindViewed:
		return "Enquiry opened"
	case db.EnquiryEventKindStatusChanged:
		return "Status changed"
	case db.EnquiryEventKindAssigned:
		return "Assigned"
	case db.EnquiryEventKindNoteAdded:
		return "Note added"
	case db.EnquiryEventKindErased:
		return "Personal details erased"
	case db.EnquiryEventKindReportOpened:
		return "Report opened"
	case db.EnquiryEventKindReportDeleted:
		return "Report deleted"
	default:
		return string(kind)
	}
}
