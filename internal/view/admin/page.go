// Package admin renders the pages of the staff area.
package admin

import "github.com/ifaisalabid1/cura-sathi/internal/database/db"

// Page holds what every admin page needs.
type Page struct {
	Title string
	Staff db.User
	CSS   string // Address of the built stylesheet.
	JS    string // Address of the built script.
}
