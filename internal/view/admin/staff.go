package admin

import (
	"strconv"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// StaffForm is what the form for a staff member shows.
type StaffForm struct {
	ID         int64 // Zero for someone new.
	Name       string
	Email      string
	Role       db.UserRole
	DisabledAt *time.Time
	Saved      bool
	Problem    string // Why the account could not be disabled.
	Errors     validation.Errors
}

// StaffLink is a setup link, shown once.
type StaffLink struct {
	ID        int64
	Name      string
	Email     string
	URL       string
	ExpiresAt time.Time
	New       bool // The account was just added.
}

// roles are the choices of role, with what each may do.
var roles = []struct {
	Value       db.UserRole
	Label       string
	Description string
}{
	{db.UserRoleCoordinator, "Coordinator", "Handles enquiries and edits the catalog, content and images."},
	{db.UserRoleAdmin, "Admin", "Can also manage staff, delete records, and erase enquiries and reports."},
}

func staffPath(id int64) string {
	return "/admin/staff/" + strconv.FormatInt(id, 10)
}

func roleLabel(role db.UserRole) string {
	for _, r := range roles {
		if r.Value == role {
			return r.Label
		}
	}

	return string(role)
}
