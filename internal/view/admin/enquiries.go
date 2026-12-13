package admin

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// The team works from India, which has one time zone and no daylight saving.
var india = time.FixedZone("IST", 5*60*60+30*60)

// InboxFilter is the inbox's filter as it appears in the address, so a view
// can be bookmarked or shared.
type InboxFilter struct {
	Status   db.EnquiryStatus // Empty for every status.
	Assigned string           // "me", "none", or empty for everyone.
	Search   string
	Page     int
}

// URL returns the inbox address that shows this filter.
func (f InboxFilter) URL() string {
	query := url.Values{}

	if f.Status != "" {
		query.Set("status", string(f.Status))
	}

	if f.Assigned != "" {
		query.Set("assigned", f.Assigned)
	}

	if f.Search != "" {
		query.Set("q", f.Search)
	}

	if f.Page > 1 {
		query.Set("page", strconv.Itoa(f.Page))
	}

	if len(query) == 0 {
		return "/admin/enquiries"
	}

	return "/admin/enquiries?" + query.Encode()
}

// withStatus returns the filter for a status tab, starting at the first page.
func (f InboxFilter) withStatus(status db.EnquiryStatus) InboxFilter {
	f.Status, f.Page = status, 1
	return f
}

func (f InboxFilter) withPage(page int) InboxFilter {
	f.Page = page
	return f
}

func (f InboxFilter) pageURL(page int) string {
	return f.withPage(page).URL()
}

// Inbox is what the inbox page shows.
type Inbox struct {
	Filter InboxFilter
	List   enquiry.List
}

// lastPage is the number of the last page with enquiries on it.
func (in Inbox) lastPage() int {
	return pageCount(in.List.Total, in.List.PageSize)
}

// showing describes which enquiries are on the page, such as "51–100 of 230".
func (in Inbox) showing() string {
	first := (in.List.Page-1)*in.List.PageSize + 1
	last := first + len(in.List.Enquiries) - 1

	return fmt.Sprintf("%d–%d of %d", first, last, in.List.Total)
}

func statusLabel(status db.EnquiryStatus) string {
	switch status {
	case db.EnquiryStatusNew:
		return "New"
	case db.EnquiryStatusContacted:
		return "Contacted"
	case db.EnquiryStatusOptionsSent:
		return "Options sent"
	case db.EnquiryStatusConfirmed:
		return "Confirmed"
	case db.EnquiryStatusCompleted:
		return "Completed"
	case db.EnquiryStatusClosed:
		return "Closed"
	default:
		return string(status)
	}
}

func statusClass(status db.EnquiryStatus) string {
	switch status {
	case db.EnquiryStatusNew:
		return "badge badge-primary"
	case db.EnquiryStatusContacted, db.EnquiryStatusOptionsSent:
		return "badge badge-info"
	case db.EnquiryStatusConfirmed:
		return "badge badge-success"
	default:
		return "badge badge-ghost"
	}
}

// about names what the patient asked about.
func about(treatment, hospital, doctor *string) string {
	var names []string

	for _, name := range []*string{treatment, hospital, doctor} {
		if name != nil {
			names = append(names, *name)
		}
	}

	if len(names) == 0 {
		return "General enquiry"
	}

	return strings.Join(names, ", ")
}

func formatTime(t time.Time) string {
	return t.In(india).Format("2 Jan 2006, 3:04 pm")
}

func machineTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

func formatSize(bytes int32) string {
	if bytes < 1<<20 {
		return fmt.Sprintf("%d KB", max(bytes>>10, 1))
	}

	return fmt.Sprintf("%.1f MB", float64(bytes)/(1<<20))
}

// whatsApp returns a link that opens a chat with a phone number in WhatsApp.
func whatsApp(phone string) string {
	return "https://wa.me/" + strings.TrimPrefix(phone, "+")
}

// eventText describes an entry in an enquiry's history.
func eventText(kind db.EnquiryEventKind, detail string) string {
	switch kind {
	case db.EnquiryEventKindCreated:
		return joinDetail("Enquiry received", detail)
	case db.EnquiryEventKindViewed:
		return "Opened the enquiry"
	case db.EnquiryEventKindStatusChanged:
		from, to, found := strings.Cut(detail, " to ")
		if !found {
			return joinDetail("Changed the status", detail)
		}

		return "Changed the status from " + statusLabel(db.EnquiryStatus(from)) +
			" to " + statusLabel(db.EnquiryStatus(to))
	case db.EnquiryEventKindAssigned:
		return "Assigned to " + detail
	case db.EnquiryEventKindNoteAdded:
		return "Added a note"
	case db.EnquiryEventKindErased:
		return "Erased the personal details"
	case db.EnquiryEventKindReportOpened:
		return "Opened " + detail
	case db.EnquiryEventKindReportDeleted:
		return "Deleted " + detail
	default:
		return joinDetail(string(kind), detail)
	}
}

func joinDetail(text, detail string) string {
	if detail == "" {
		return text
	}

	return text + ", " + detail
}

// actorName names who caused an event. Nobody did for the patient's own
// enquiry or for automatic clean-ups.
func actorName(kind db.EnquiryEventKind, name *string) string {
	switch {
	case name != nil:
		return *name
	case kind == db.EnquiryEventKindCreated:
		return "Patient"
	default:
		return "Cura Sathi"
	}
}

// EnquiryForm holds the forms on an enquiry page, with what was entered into
// the one that had a problem.
type EnquiryForm struct {
	Staff       []db.User // Who the enquiry can be assigned to.
	Status      db.EnquiryStatus
	CloseReason string
	Note        string
	Errors      validation.Errors
}

func enquiryPath(id int64) string {
	return "/admin/enquiries/" + strconv.FormatInt(id, 10)
}

func isAssignedTo(assignedTo *int64, userID int64) bool {
	return assignedTo != nil && *assignedTo == userID
}

func reportPath(enquiryID, reportID int64) string {
	return enquiryPath(enquiryID) + "/reports/" + strconv.FormatInt(reportID, 10)
}

// EraseForm is what the page that confirms erasing an enquiry shows.
type EraseForm struct {
	Confirm string // The reference as typed.
	Error   string
}
