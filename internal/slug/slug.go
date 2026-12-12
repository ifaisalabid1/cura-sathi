// Package slug turns names into URL path segments.
package slug

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Make returns a lowercase ASCII slug, so "Ménière's Disease" becomes
// "menieres-disease". It returns an empty string if nothing usable remains.
func Make(s string) string {
	var b strings.Builder

	pendingHyphen := false

	write := func(part string) {
		if pendingHyphen && b.Len() > 0 {
			b.WriteByte('-')
		}

		pendingHyphen = false

		b.WriteString(part)
	}

	// NFKD splits accented letters into a base letter and a combining mark.
	for _, r := range norm.NFKD.String(strings.ToLower(s)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			write(string(r))
		case r == '&':
			pendingHyphen = true
			write("and")
			pendingHyphen = true
		case r == '\'', r == '’', unicode.Is(unicode.Mn, r):
			// Dropped without splitting the word.
		default:
			pendingHyphen = true
		}
	}

	return b.String()
}
