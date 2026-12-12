// Package validation collects problems with user input, keyed by field.
package validation

import (
	"fmt"
	"maps"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"
)

// Errors maps a field name to a message that is safe to show to the user.
type Errors map[string]string

// Error implements the error interface.
func (e Errors) Error() string {
	parts := make([]string, 0, len(e))
	for _, field := range slices.Sorted(maps.Keys(e)) {
		parts = append(parts, field+" "+e[field])
	}

	return "invalid input: " + strings.Join(parts, "; ")
}

// Add records a message for field unless it already has one.
func (e Errors) Add(field, message string) {
	if _, exists := e[field]; !exists {
		e[field] = message
	}
}

// Required reports an empty value.
func (e Errors) Required(field, value string) {
	if value == "" {
		e.Add(field, "is required")
	}
}

// MinLength reports a value shorter than limit characters.
func (e Errors) MinLength(field, value string, limit int) {
	if utf8.RuneCountInString(value) < limit {
		e.Add(field, fmt.Sprintf("must be at least %d characters", limit))
	}
}

// MaxLength reports a value longer than limit characters.
func (e Errors) MaxLength(field, value string, limit int) {
	if utf8.RuneCountInString(value) > limit {
		e.Add(field, fmt.Sprintf("must be at most %d characters", limit))
	}
}

// Email reports a value that is not a plain email address.
func (e Errors) Email(field, value string) {
	e.MaxLength(field, value, 254)

	if address, err := mail.ParseAddress(value); err != nil || address.Address != value {
		e.Add(field, "is not a valid email address")
	}
}

// Err returns nil when no problems were recorded.
func (e Errors) Err() error {
	if len(e) == 0 {
		return nil
	}

	return e
}
