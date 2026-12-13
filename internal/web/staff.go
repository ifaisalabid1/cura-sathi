package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

// Every staff route is for admins only; web.go wraps them in requireAdmin.

func (s *server) handleStaff(w http.ResponseWriter, r *http.Request) {
	users, err := s.services.Auth.Users(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.StaffList(s.adminPage(r, "Staff"), users))
}

func (s *server) handleNewStaff(w http.ResponseWriter, r *http.Request) {
	form := admin.StaffForm{Role: db.UserRoleCoordinator}
	s.render(w, r, http.StatusOK, admin.StaffFormPage(s.adminPage(r, "Add someone"), form))
}

// handleCreateStaff adds someone and shows their setup link straight away,
// not after a redirect: the link exists only in this response.
func (s *server) handleCreateStaff(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}

	in := staffInput(r)

	user, link, err := s.services.Auth.CreateUser(r.Context(), in)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		form := admin.StaffForm{Name: in.Name, Email: in.Email, Role: in.Role, Errors: problems}
		s.render(w, r, http.StatusUnprocessableEntity, admin.StaffFormPage(s.adminPage(r, "Add someone"), form))

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.renderSetupLink(w, r, user, link, true)
}

func (s *server) handleStaffMember(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	user, err := s.services.Auth.User(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := staffForm(user)
	form.Saved = r.URL.Query().Has("saved")

	s.renderStaffForm(w, r, http.StatusOK, form)
}

func (s *server) handleUpdateStaff(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	in := staffInput(r)

	var problems validation.Errors

	_, err := s.services.Auth.UpdateUser(r.Context(), id, in)

	switch invalid, isInvalid := errors.AsType[validation.Errors](err); {
	case err == nil:
		http.Redirect(w, r, staffURL(id)+"?saved=1", http.StatusSeeOther)
		return
	case isInvalid:
		problems = invalid
	case errors.Is(err, auth.ErrLastAdmin):
		problems = validation.Errors{"role": "must stay admin, as nobody else is an enabled admin"}
	default:
		s.failed(w, r, err)
		return
	}

	// The form shows what was typed, beside whether the account is disabled.
	user, err := s.services.Auth.User(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form := staffForm(user)
	form.Name, form.Email, form.Role, form.Errors = in.Name, in.Email, in.Role, problems

	s.renderStaffForm(w, r, http.StatusUnprocessableEntity, form)
}

func (s *server) handleDisableStaff(w http.ResponseWriter, r *http.Request) {
	s.setStaffEnabled(w, r, false)
}

func (s *server) handleEnableStaff(w http.ResponseWriter, r *http.Request) {
	s.setStaffEnabled(w, r, true)
}

// setStaffEnabled enables or disables an account. Disabling the only enabled
// admin is refused, so someone can always manage staff.
func (s *server) setStaffEnabled(w http.ResponseWriter, r *http.Request, enable bool) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	var err error
	if enable {
		_, err = s.services.Auth.EnableUser(r.Context(), id)
	} else {
		_, err = s.services.Auth.DisableUser(r.Context(), id)
	}

	if errors.Is(err, auth.ErrLastAdmin) {
		user, err := s.services.Auth.User(r.Context(), id)
		if err != nil {
			s.failed(w, r, err)
			return
		}

		form := staffForm(user)
		form.Problem = "This is the only enabled admin, so it cannot be disabled. Make someone else an admin first."

		s.renderStaffForm(w, r, http.StatusUnprocessableEntity, form)

		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, staffURL(id), http.StatusSeeOther)
}

// handleStaffSetupLink makes a new setup link and shows it once. A disabled
// account cannot use one, so it gets none.
func (s *server) handleStaffSetupLink(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	user, err := s.services.Auth.User(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	if user.DisabledAt != nil {
		s.errorPage(w, r, http.StatusConflict, "This account is disabled. Enable it before making a setup link.")
		return
	}

	link, err := s.services.Auth.NewSetupLink(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.renderSetupLink(w, r, user, link, false)
}

func (s *server) renderStaffForm(w http.ResponseWriter, r *http.Request, status int, form admin.StaffForm) {
	s.render(w, r, status, admin.StaffFormPage(s.adminPage(r, "Edit staff member"), form))
}

// renderSetupLink shows a setup link. It is a secret until used, so it is
// never logged, and admin pages are never cached.
func (s *server) renderSetupLink(w http.ResponseWriter, r *http.Request, user db.User, link auth.SetupLink, isNew bool) {
	s.render(w, r, http.StatusOK, admin.StaffLinkPage(s.adminPage(r, "Setup link for "+user.Name), admin.StaffLink{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		URL:       s.cfg.BaseURL + link.Path(),
		ExpiresAt: link.ExpiresAt,
		New:       isNew,
	}))
}

func staffForm(user db.User) admin.StaffForm {
	return admin.StaffForm{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		Role:       user.Role,
		DisabledAt: user.DisabledAt,
	}
}

func staffInput(r *http.Request) auth.UserInput {
	return auth.UserInput{
		Name:  r.PostFormValue("name"),
		Email: r.PostFormValue("email"),
		Role:  db.UserRole(r.PostFormValue("role")),
	}
}

func staffURL(id int64) string {
	return "/admin/staff/" + strconv.FormatInt(id, 10)
}
