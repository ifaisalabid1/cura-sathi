package auth

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// UserInput holds the editable fields of a user.
type UserInput struct {
	Email string
	Name  string
	Role  db.UserRole
}

func (in UserInput) clean() (UserInput, error) {
	errs := validation.Errors{}
	in.Email = normaliseEmail(in.Email)
	in.Name = page.CollapseSpaces(in.Name)

	errs.Required("email", in.Email)
	errs.MaxLength("email", in.Email, 254)
	errs.Required("name", in.Name)
	errs.MaxLength("name", in.Name, 100)

	if address, err := mail.ParseAddress(in.Email); err != nil || address.Address != in.Email {
		errs.Add("email", "is not a valid email address")
	}

	if in.Role != db.UserRoleAdmin && in.Role != db.UserRoleCoordinator {
		errs.Add("role", "must be admin or coordinator")
	}

	return in, errs.Err()
}

func normaliseEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// CreateUser saves a new user and returns the link they need to set up their
// account.
func (s *Service) CreateUser(ctx context.Context, in UserInput) (db.User, SetupLink, error) {
	in, err := in.clean()
	if err != nil {
		return db.User{}, SetupLink{}, err
	}

	var (
		user db.User
		link SetupLink
	)

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		created, err := q.CreateUser(ctx, db.CreateUserParams{
			Email: in.Email,
			Name:  in.Name,
			Role:  in.Role,
		})
		if err != nil {
			return err
		}

		user = created
		link, err = s.saveSetupLink(ctx, q, created.ID)

		return err
	})
	if err != nil {
		return db.User{}, SetupLink{}, fmt.Errorf("create user: %w", database.TranslateError(err))
	}

	return user, link, nil
}

// UpdateUser replaces every editable field of a user. It returns ErrLastAdmin
// rather than demote the only enabled admin.
func (s *Service) UpdateUser(ctx context.Context, id int64, in UserInput) (db.User, error) {
	in, err := in.clean()
	if err != nil {
		return db.User{}, err
	}

	user, err := s.keepingAnAdmin(ctx, func(q *db.Queries) (db.User, error) {
		return q.UpdateUser(ctx, db.UpdateUserParams{
			ID:    id,
			Email: in.Email,
			Name:  in.Name,
			Role:  in.Role,
		})
	})
	if err != nil {
		return db.User{}, fmt.Errorf("update user %d: %w", id, database.TranslateError(err))
	}

	return user, nil
}

// DisableUser signs a user out everywhere and blocks them from signing in. It
// returns ErrLastAdmin rather than disable the only enabled admin.
func (s *Service) DisableUser(ctx context.Context, id int64) (db.User, error) {
	user, err := s.keepingAnAdmin(ctx, func(q *db.Queries) (db.User, error) {
		if err := endUserSessions(ctx, q, id); err != nil {
			return db.User{}, err
		}

		return q.DisableUser(ctx, id)
	})
	if err != nil {
		return db.User{}, fmt.Errorf("disable user %d: %w", id, database.TranslateError(err))
	}

	return user, nil
}

// keepingAnAdmin runs change and rolls it back if no enabled admin is left.
func (s *Service) keepingAnAdmin(
	ctx context.Context, change func(q *db.Queries) (db.User, error),
) (db.User, error) {
	var user db.User

	err := database.InTx(ctx, s.pool, func(q *db.Queries) error {
		if _, err := q.LockEnabledAdmins(ctx); err != nil {
			return err
		}

		changed, err := change(q)
		if err != nil {
			return err
		}

		admins, err := q.CountEnabledAdmins(ctx)
		if err != nil {
			return err
		}

		if admins == 0 {
			return ErrLastAdmin
		}

		user = changed

		return nil
	})

	return user, err
}

// EnableUser lets a disabled user sign in again.
func (s *Service) EnableUser(ctx context.Context, id int64) (db.User, error) {
	user, err := s.queries.EnableUser(ctx, id)
	if err != nil {
		return db.User{}, fmt.Errorf("enable user %d: %w", id, database.TranslateError(err))
	}

	return user, nil
}

// User returns a user by ID.
func (s *Service) User(ctx context.Context, id int64) (db.User, error) {
	user, err := s.queries.GetUser(ctx, id)
	if err != nil {
		return db.User{}, fmt.Errorf("get user %d: %w", id, database.TranslateError(err))
	}

	return user, nil
}

// UserByEmail returns a user by email address.
func (s *Service) UserByEmail(ctx context.Context, email string) (db.User, error) {
	user, err := s.queries.GetUserByEmail(ctx, normaliseEmail(email))
	if err != nil {
		return db.User{}, fmt.Errorf("get user by email: %w", database.TranslateError(err))
	}

	return user, nil
}

// Users lists every user and whether they have finished setting up.
func (s *Service) Users(ctx context.Context) ([]db.ListUsersRow, error) {
	users, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}
