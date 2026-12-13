package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

const (
	// MaxReportBytes is the largest report file accepted.
	MaxReportBytes = 10 << 20

	reportLinkLifetime = 5 * time.Minute
	reportCacheControl = "private, no-store"
	maxReportNameRunes = 100
)

// Report is a medical report that passed every check, ready to store.
type Report struct {
	Name        string // The patient's file name, made safe and given the right extension.
	ContentType string
	data        []byte
}

// Size returns the stored size in bytes.
func (r Report) Size() int {
	return len(r.data)
}

// CheckReport accepts a PDF, JPEG or PNG judged by its content, not its name,
// and removes metadata from images. Problems are recorded in errs under field.
func CheckReport(name string, data []byte, field string, errs validation.Errors) Report {
	name = cleanFileName(name)

	switch {
	case len(data) == 0:
		errs.Add(field, name+" is empty")
		return Report{}
	case len(data) > MaxReportBytes:
		errs.Add(field, name+" must be 10 MB or smaller")
		return Report{}
	}

	var (
		report = Report{ContentType: http.DetectContentType(data)}
		ext    string
		err    error
	)

	switch report.ContentType {
	case "application/pdf":
		// A PDF ends with %%EOF, so an upload cut short is caught here.
		if !bytes.Contains(data[max(0, len(data)-1024):], []byte("%%EOF")) {
			errs.Add(field, name+" is damaged or incomplete")
			return Report{}
		}

		report.data, ext = data, ".pdf"
	case "image/jpeg":
		var file imageFile
		file, err = readJPEG(data)
		report.data, ext = file.data, ".jpg"
	case "image/png":
		var file imageFile
		file, err = readPNG(data)
		report.data, ext = file.data, ".png"
	default:
		errs.Add(field, name+" must be a PDF, JPEG or PNG file")
		return Report{}
	}

	if err != nil {
		errs.Add(field, name+" is damaged or incomplete")
		return Report{}
	}

	report.Name = strings.TrimSuffix(name, path.Ext(name)) + ext

	return report
}

// cleanFileName keeps the last part of a path, without control characters, and
// shortens it.
func cleanFileName(name string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}

		return r
	}, name)
	name = strings.Join(strings.Fields(name), " ")

	if name == "" || name == "." || name == "/" {
		return "report"
	}

	if runes := []rune(name); len(runes) > maxReportNameRunes {
		name = string(runes[:maxReportNameRunes])
	}

	return name
}

// StoreReport saves a report in the private bucket under a new random key and
// returns the key.
func (s *Service) StoreReport(ctx context.Context, report Report) (string, error) {
	key := rand.Text() + path.Ext(report.Name)

	// Always downloaded, never shown in the browser, so a crafted file cannot
	// act as a web page.
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": report.Name})

	if err := s.putObject(ctx, s.cfg.ReportsBucket, key, report.data, objectHeaders{
		ContentType:        report.ContentType,
		CacheControl:       reportCacheControl,
		ContentDisposition: disposition,
	}); err != nil {
		return "", fmt.Errorf("store report: %w", err)
	}

	return key, nil
}

// DeleteReport removes a report file. A missing file is not an error.
func (s *Service) DeleteReport(ctx context.Context, key string) error {
	return s.deleteObject(ctx, s.cfg.ReportsBucket, key)
}

// ReportLink returns an address that downloads a report for the next few
// minutes. Anyone holding it can use it until then, so give it only to staff.
func (s *Service) ReportLink(ctx context.Context, key string) (string, error) {
	return s.objectLink(ctx, s.cfg.ReportsBucket, key, reportLinkLifetime)
}
