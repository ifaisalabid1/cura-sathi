// Package turnstile checks the token that Cloudflare Turnstile adds to a form,
// which tells people from bots.
package turnstile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const verifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// ErrFailed means the visitor did not pass the check, or sent a token that is
// missing, expired or already used. They may try again.
var ErrFailed = errors.New("turnstile check failed")

// Config holds what the verifier needs.
type Config struct {
	SecretKey string
	Hostname  string // The site's own host, where every widget is shown.

	// AllowTestKeys accepts answers to Cloudflare's test keys, which carry no
	// hostname or action to check. Only for development.
	AllowTestKeys bool
}

// Verifier asks Cloudflare about tokens. It is safe for concurrent use.
type Verifier struct {
	cfg    Config
	client *http.Client
}

// New returns a Verifier that gives up on Cloudflare after ten seconds.
func New(cfg Config) *Verifier {
	return &Verifier{cfg: cfg, client: &http.Client{Timeout: 10 * time.Second}}
}

// answer is the part of Siteverify's reply that matters here.
type answer struct {
	Success    bool     `json:"success"`
	Hostname   string   `json:"hostname"`
	Action     string   `json:"action"`
	ErrorCodes []string `json:"error-codes"`
	Metadata   struct {
		Testing bool `json:"result_with_testing_key"`
	} `json:"metadata"`
}

// Verify reports whether token was issued on this site for action. It returns
// ErrFailed when the visitor should try again, and any other error when the
// check itself could not be made; callers should refuse the request either
// way. Each token can be verified only once.
func (v *Verifier) Verify(ctx context.Context, token, action string, visitor netip.Addr) error {
	// Cloudflare's tokens are at most 2048 characters.
	if token == "" || len(token) > 2048 {
		return ErrFailed
	}

	form := url.Values{"secret": {v.cfg.SecretKey}, "response": {token}}
	if visitor.IsValid() {
		form.Set("remoteip", visitor.String())
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("turnstile siteverify: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("turnstile siteverify: %s", resp.Status)
	}

	var a answer
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&a); err != nil {
		return fmt.Errorf("turnstile siteverify: %w", err)
	}

	return v.judge(a, action)
}

func (v *Verifier) judge(a answer, action string) error {
	if !a.Success {
		for _, code := range a.ErrorCodes {
			switch code {
			// The site's key or Cloudflare is at fault, not the visitor.
			case "missing-input-secret", "invalid-input-secret", "bad-request", "internal-error":
				return fmt.Errorf("turnstile siteverify refused: %v", a.ErrorCodes)
			}
		}

		return fmt.Errorf("%w: %v", ErrFailed, a.ErrorCodes)
	}

	if a.Metadata.Testing {
		if v.cfg.AllowTestKeys {
			return nil
		}

		return errors.New("turnstile siteverify answered for a test key in production")
	}

	// A token made on another site, or for another form, is not accepted.
	if a.Hostname != v.cfg.Hostname || a.Action != action {
		return fmt.Errorf("%w: token for %q on %q", ErrFailed, a.Action, a.Hostname)
	}

	return nil
}
