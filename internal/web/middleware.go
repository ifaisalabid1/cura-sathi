package web

import (
	"log/slog"
	"net/http"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

const (
	maxBodyBytes       = 1 << 20
	maxUploadBodyBytes = 55 << 20 // Five 10 MB reports and the form fields.
	uploadTimeout      = 5 * time.Minute
)

// uploadPaths are the form addresses that accept files.
var uploadPaths = []string{"/enquiry", "/admin/images"}

// logRequests logs one line per request. It leaves out query strings, form
// contents and the token in setup links.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		level := slog.LevelInfo

		switch {
		case recorder.status >= http.StatusInternalServerError:
			level = slog.LevelError
		case r.URL.Path == "/healthz" || r.URL.Path == "/readyz":
			level = slog.LevelDebug // Uptime checks would drown everything else.
		}

		logger.LogAttrs(r.Context(), level, "request",
			slog.String("method", r.Method),
			slog.String("path", logPath(r.URL.Path)),
			slog.Int("status", recorder.status),
			slog.Duration("duration", time.Since(start)),
			slog.String("ip", infoFrom(r.Context()).IP.String()),
		)
	})
}

// logPath hides the secret part of a setup link.
func logPath(path string) string {
	if strings.HasPrefix(path, "/admin/setup/") {
		return "/admin/setup/…"
	}

	return path
}

// statusRecorder remembers the status code a handler sent.
type statusRecorder struct {
	http.ResponseWriter

	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.wroteHeader {
		r.status, r.wroteHeader = status, true
	}

	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.wroteHeader = true
	return r.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the real connection.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// recoverPanics turns a panic in a handler into a 500 response and an error in
// the log, instead of a dropped connection.
func (s *server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}

			if v == http.ErrAbortHandler { // Used on purpose to abort a response.
				panic(v)
			}

			s.logger.ErrorContext(r.Context(), "handler panicked", "panic", v, "stack", string(debug.Stack()))

			w.Header().Set("Connection", "close")
			s.errorPage(w, r, http.StatusInternalServerError, "The server could not finish this request. Please try again.")
		}()

		next.ServeHTTP(w, r)
	})
}

// secureHeaders tells browsers to load scripts, styles and fonts only from this
// site, never to frame it and never to guess a content type. Public pages may
// also load Cloudflare Turnstile, the enquiry form's bot check; admin pages,
// which show patient details, load nothing from elsewhere.
func secureHeaders(cfg Config, next http.Handler) http.Handler {
	policy := []string{
		"default-src 'self'",
		"img-src 'self' data: " + origin(cfg.ImagesURL),
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}

	const turnstile = "https://challenges.cloudflare.com"

	adminCSP := strings.Join(policy, "; ")
	publicCSP := strings.Join(append(policy,
		"script-src 'self' "+turnstile,
		"frame-src "+turnstile,
	), "; ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")

		// Only over HTTPS, so development on plain HTTP keeps working.
		if cfg.Production {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}

		if isAdminPath(r.URL.Path) {
			h.Set("Content-Security-Policy", adminCSP)

			// Admin pages show patient details, so no browser or proxy may keep them.
			h.Set("Cache-Control", "no-store")
		} else {
			h.Set("Content-Security-Policy", publicCSP)
		}

		next.ServeHTTP(w, r)
	})
}

// origin returns the scheme and host of a URL, which is what a
// Content-Security-Policy source needs.
func origin(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	return u.Scheme + "://" + u.Host
}

// limitBody caps the size of every request body before anything reads it.
// Upload forms get a larger cap and more time, for patients on slow
// connections.
func (s *server) limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(maxBodyBytes)

		if r.Method == http.MethodPost && slices.Contains(uploadPaths, r.URL.Path) {
			limit = maxUploadBodyBytes

			// The server's own 30-second timeouts would cut a large upload short.
			deadline := time.Now().Add(uploadTimeout)
			rc := http.NewResponseController(w)

			if err := rc.SetReadDeadline(deadline); err != nil {
				s.logger.WarnContext(r.Context(), "could not extend upload time", "error", err)
			}

			if err := rc.SetWriteDeadline(deadline); err != nil {
				s.logger.WarnContext(r.Context(), "could not extend upload time", "error", err)
			}
		}

		if r.ContentLength > limit {
			s.errorPage(w, r, http.StatusRequestEntityTooLarge, "What you sent is larger than this form accepts.")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, limit)

		next.ServeHTTP(w, r)
	})
}

// isAdminPath reports whether path is in the staff area.
func isAdminPath(path string) bool {
	return path == "/admin" || strings.HasPrefix(path, "/admin/")
}
