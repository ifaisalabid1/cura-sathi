package enquiry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

const (
	maxReports = 5

	// Reports are deleted this many days after an enquiry is completed or closed.
	reportRetentionDays = 180
)

// Upload is a file a patient attached to the form.
type Upload struct {
	Name string // The name on the patient's device.
	File io.Reader
}

// checkReports reads and checks the files a patient attached. Problems are
// recorded in errs under "reports".
func checkReports(uploads []Upload, errs validation.Errors) ([]media.Report, error) {
	if len(uploads) > maxReports {
		errs.Add("reports", fmt.Sprintf("No more than %d files can be attached", maxReports))
		return nil, nil
	}

	reports := make([]media.Report, 0, len(uploads))

	for _, upload := range uploads {
		// One byte over the limit is enough to know the file is too large.
		data, err := io.ReadAll(io.LimitReader(upload.File, media.MaxReportBytes+1))
		if err != nil {
			return nil, fmt.Errorf("read report: %w", err)
		}

		reports = append(reports, media.CheckReport(upload.Name, data, "reports", errs))
	}

	return reports, nil
}

// OpenReport records that actorID opened a report and returns an address that
// downloads it for the next few minutes.
func (s *Service) OpenReport(ctx context.Context, actorID, id, reportID int64) (string, error) {
	var key string

	// Recorded first, so nobody sees a report without leaving a trace.
	err := s.change(ctx, id, func(q *db.Queries, _ db.Enquiry) error {
		var err error

		key, err = q.GetEnquiryReportKey(ctx, db.GetEnquiryReportKeyParams{ID: reportID, EnquiryID: id})
		if err != nil {
			return err
		}

		return recordEvent(ctx, q, actorID, id, db.EnquiryEventKindReportOpened, reportDetail(reportID))
	})
	if err != nil {
		return "", fmt.Errorf("open report %d of enquiry %d: %w", reportID, id, err)
	}

	link, err := s.files.ReportLink(ctx, key)
	if err != nil {
		return "", fmt.Errorf("open report %d of enquiry %d: %w", reportID, id, err)
	}

	return link, nil
}

// DeleteReport removes a report from an enquiry, such as a file sent by mistake.
func (s *Service) DeleteReport(ctx context.Context, actorID, id, reportID int64) error {
	err := s.change(ctx, id, func(q *db.Queries, _ db.Enquiry) error {
		key, err := q.DeleteEnquiryReport(ctx, db.DeleteEnquiryReportParams{ID: reportID, EnquiryID: id})
		if err != nil {
			return err
		}

		// Deleted before the transaction commits, so a failure keeps the record
		// and the delete can be tried again.
		if err := s.files.DeleteReport(ctx, key); err != nil {
			return err
		}

		return recordEvent(ctx, q, actorID, id, db.EnquiryEventKindReportDeleted, reportDetail(reportID))
	})
	if err != nil {
		return fmt.Errorf("delete report %d of enquiry %d: %w", reportID, id, err)
	}

	return nil
}

// DeleteExpiredReports deletes the reports of enquiries that were completed or
// closed more than reportRetentionDays ago.
func (s *Service) DeleteExpiredReports(ctx context.Context) error {
	cutoff := time.Now().AddDate(0, 0, -reportRetentionDays)

	for ctx.Err() == nil {
		expired, err := s.queries.ListExpiredReports(ctx, cutoff)
		if err != nil {
			return fmt.Errorf("list expired reports: %w", err)
		}

		if len(expired) == 0 {
			return nil
		}

		for _, report := range expired {
			if err := s.deleteExpired(ctx, report); err != nil {
				return fmt.Errorf("delete expired report %d: %w", report.ID, err)
			}
		}
	}

	return nil
}

// deleteExpired removes the file first. If that fails, the record stays and
// the next run tries again.
func (s *Service) deleteExpired(ctx context.Context, report db.ListExpiredReportsRow) error {
	if err := s.files.DeleteReport(ctx, report.Key); err != nil {
		return err
	}

	return database.InTx(ctx, s.pool, func(q *db.Queries) error {
		_, err := q.DeleteEnquiryReport(ctx, db.DeleteEnquiryReportParams{
			ID:        report.ID,
			EnquiryID: report.EnquiryID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // Staff deleted it in the meantime.
		}

		if err != nil {
			return err
		}

		return q.CreateEnquiryEvent(ctx, db.CreateEnquiryEventParams{
			EnquiryID: report.EnquiryID,
			Kind:      db.EnquiryEventKindReportDeleted,
			Detail:    fmt.Sprintf("%s, %d days after the enquiry finished", reportDetail(report.ID), reportRetentionDays),
		})
	})
}

// deleteFiles removes report files, carrying on past failures. It runs even
// when the request has been cancelled, so no file is left behind.
func (s *Service) deleteFiles(ctx context.Context, keys []string) error {
	ctx = context.WithoutCancel(ctx)

	var errs []error

	for _, key := range keys {
		if err := s.files.DeleteReport(ctx, key); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// reportDetail names a report in the history by number, because its file name
// may contain personal details and the history outlives erasure.
func reportDetail(reportID int64) string {
	return fmt.Sprintf("report %d", reportID)
}

func attachedDetail(count int) string {
	switch count {
	case 0:
		return ""
	case 1:
		return "1 report attached"
	default:
		return fmt.Sprintf("%d reports attached", count)
	}
}
