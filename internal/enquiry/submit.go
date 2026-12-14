package enquiry

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// ConsentText is shown next to the form's checkbox and stored with every
// enquiry. Changing it does not change what earlier patients agreed to.
const ConsentText = "I agree that Cura Sathi may store the details I enter here, contact me about " +
	"my enquiry, and share them with hospitals and doctors to get treatment options for me. " +
	"I can ask for my details to be erased at any time."

var (
	countryPattern   = regexp.MustCompile(`^[A-Z]{2}$`)
	referencePattern = regexp.MustCompile(`^CS-[0-9A-Z]{4}-[0-9A-Z]{4}$`)
	phonePattern     = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
	phoneNoise       = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "", "\u00a0", "")
)

// Submission is what a patient sends with the enquiry form.
type Submission struct {
	Name        string
	Phone       string
	Email       string // Optional.
	Country     string // Optional ISO 3166 code, such as "IN".
	Message     string
	TreatmentID *int64
	HospitalID  *int64
	DoctorID    *int64
	SourcePath  string
	Consent     bool
	Reports     []Upload // Optional medical reports.
}

func (in Submission) clean() (Submission, []media.Report, error) {
	errs := validation.Errors{}
	in.Name = page.CollapseSpaces(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	in.Country = strings.ToUpper(strings.TrimSpace(in.Country))
	in.Phone = normalisePhone(in.Phone, in.Country)
	in.Message = strings.TrimSpace(in.Message)

	errs.Required("name", in.Name)
	errs.MaxLength("name", in.Name, 100)
	errs.Required("phone", in.Phone)
	errs.Required("message", in.Message)
	errs.MaxLength("message", in.Message, 4000)

	if !phonePattern.MatchString(in.Phone) {
		errs.Add("phone", "must be a full number with its country code, such as +91 98765 43210")
	}

	if in.Email != "" {
		errs.Email("email", in.Email)
	}

	if in.Country != "" && !countryPattern.MatchString(in.Country) {
		errs.Add("country", "is not a valid country")
	}

	if !in.Consent {
		errs.Add("consent", "is needed before we can help you")
	}

	// The patient cannot correct this one, so a bad value is dropped.
	if !strings.HasPrefix(in.SourcePath, "/") || len(in.SourcePath) > 300 {
		in.SourcePath = ""
	}

	reports, err := checkReports(in.Reports, errs)
	if err != nil {
		return in, nil, err
	}

	return in, reports, errs.Err()
}

// normalisePhone returns "+" and digits where it can. A number without a
// country code is completed only for patients who said they are in India.
func normalisePhone(phone, country string) string {
	phone = phoneNoise.Replace(phone)

	if rest, found := strings.CutPrefix(phone, "00"); found {
		return "+" + rest
	}

	if country == "IN" {
		switch local := strings.TrimPrefix(phone, "0"); {
		case len(local) == 10:
			return "+91" + local
		case len(local) == 12 && strings.HasPrefix(local, "91"):
			return "+" + local
		}
	}

	return phone
}

// Submit saves a patient's enquiry with its reports and queues the emails
// about it.
func (s *Service) Submit(ctx context.Context, in Submission) (db.Enquiry, error) {
	in, reports, err := in.clean()
	if err != nil {
		return db.Enquiry{}, err
	}

	// Files are stored before the transaction, so that it stays short. If
	// anything fails, the ones already stored are deleted again.
	keys := make([]string, 0, len(reports))

	for _, report := range reports {
		key, err := s.files.StoreReport(ctx, report)
		if err != nil {
			return db.Enquiry{}, fmt.Errorf("submit enquiry: %w", errors.Join(err, s.deleteFiles(ctx, keys)))
		}

		keys = append(keys, key)
	}

	var enquiry db.Enquiry

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		created, err := create(ctx, q, in)
		if err != nil {
			return err
		}

		enquiry = created

		for i, report := range reports {
			if err := q.CreateEnquiryReport(ctx, db.CreateEnquiryReportParams{
				EnquiryID:   created.ID,
				Key:         keys[i],
				Name:        report.Name,
				ContentType: report.ContentType,
				SizeBytes:   int32(report.Size()),
			}); err != nil {
				return err
			}
		}

		if err := q.CreateEnquiryEvent(ctx, db.CreateEnquiryEventParams{
			EnquiryID: created.ID,
			Kind:      db.EnquiryEventKindCreated,
			Detail:    attachedDetail(len(reports)),
		}); err != nil {
			return err
		}

		return s.queueEmails(ctx, q, created)
	})
	if err != nil {
		return db.Enquiry{}, fmt.Errorf("submit enquiry: %w", errors.Join(err, s.deleteFiles(ctx, keys)))
	}

	return enquiry, nil
}

// create tries again in the unlikely case that a reference is taken.
func create(ctx context.Context, q *db.Queries, in Submission) (db.Enquiry, error) {
	const attempts = 3

	for range attempts {
		enquiry, err := q.CreateEnquiry(ctx, db.CreateEnquiryParams{
			Reference:   newReference(),
			Name:        in.Name,
			Phone:       in.Phone,
			Email:       in.Email,
			Country:     in.Country,
			Message:     in.Message,
			TreatmentID: in.TreatmentID,
			HospitalID:  in.HospitalID,
			DoctorID:    in.DoctorID,
			SourcePath:  in.SourcePath,
			ConsentText: ConsentText,
		})
		if !errors.Is(err, pgx.ErrNoRows) {
			return enquiry, err
		}
	}

	return db.Enquiry{}, errors.New("no free reference found")
}

// IsReference reports whether s has the form of an enquiry reference. It says
// nothing about whether such an enquiry exists.
func IsReference(s string) bool {
	return referencePattern.MatchString(s)
}

// newReference returns a code such as "CS-7K4M-9QXT". The alphabet leaves out
// I, L, O and U, which are easy to misread or mishear.
func newReference() string {
	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

	var code [8]byte
	_, _ = rand.Read(code[:]) // Never fails, see crypto/rand.

	for i, b := range code {
		code[i] = alphabet[int(b)%len(alphabet)]
	}

	return "CS-" + string(code[:4]) + "-" + string(code[4:])
}
