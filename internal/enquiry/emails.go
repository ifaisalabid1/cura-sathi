package enquiry

import (
	"context"
	"fmt"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/email"
)

// queueEmails queues the alert for staff and the patient's acknowledgement.
// Email is not private, so neither one repeats what the patient wrote.
func (s *Service) queueEmails(ctx context.Context, q *db.Queries, enquiry db.Enquiry) error {
	row, err := q.GetEnquiry(ctx, enquiry.ID)
	if err != nil {
		return err
	}

	if err := email.Enqueue(ctx, q, s.staffAlert(row)); err != nil {
		return err
	}

	if enquiry.Email == "" {
		return nil
	}

	return email.Enqueue(ctx, q, acknowledgement(enquiry))
}

func (s *Service) staffAlert(row db.GetEnquiryRow) email.Message {
	var about []string

	for _, name := range []*string{row.TreatmentName, row.HospitalName, row.DoctorName} {
		if name != nil {
			about = append(about, *name)
		}
	}

	if len(about) == 0 {
		about = append(about, "General enquiry")
	}

	return email.Message{
		EnquiryID: &row.Enquiry.ID,
		To:        s.cfg.AlertEmail,
		Subject:   "New enquiry " + row.Enquiry.Reference,
		Body: fmt.Sprintf(`A patient has sent a new enquiry.

Reference: %s
About: %s

Open it here:
%s/admin/enquiries/%d
`, row.Enquiry.Reference, strings.Join(about, ", "), s.cfg.BaseURL, row.Enquiry.ID),
	}
}

// acknowledgement leaves out the name as well. Anyone can type any address into
// the form, so nothing they enter may reach a stranger's inbox.
func acknowledgement(enquiry db.Enquiry) email.Message {
	return email.Message{
		EnquiryID: &enquiry.ID,
		To:        enquiry.Email,
		Subject:   "We have received your enquiry " + enquiry.Reference,
		Body: fmt.Sprintf(`Hello,

Thank you for contacting Cura Sathi. We have received your enquiry, and a care
coordinator will contact you soon.

Your reference is %s. Please mention it when you speak to us.

Email is not private, so please do not send medical reports in reply.

If you did not contact us, you can ignore this email.

Cura Sathi
`, enquiry.Reference),
	}
}
