package database

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

var (
	// ErrNotFound means the record does not exist or is not visible.
	ErrNotFound = errors.New("not found")
	// ErrInUse means other records still depend on the one being deleted.
	ErrInUse = errors.New("still in use")
)

// TranslateError turns database errors into errors callers can act on.
func TranslateError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return err
	}

	constraint := pgErr.ConstraintName

	switch {
	case strings.HasSuffix(constraint, "_slug_key"):
		return validation.Errors{"slug": "is already in use"}
	case strings.HasSuffix(constraint, "_publishable"):
		return validation.Errors{"published": "needs a summary and page text"}
	case constraint == "cities_name_state_key":
		return validation.Errors{"name": "already exists in this state"}
	case constraint == "images_key_key":
		return validation.Errors{"file": "is already in the library"}
	case constraint == "users_email_key":
		return validation.Errors{"email": "is already in use"}
	case constraint == "user_setups_user_id_fkey":
		return ErrNotFound
	case constraint == "hospitals_city_id_name_key":
		return validation.Errors{"name": "already exists in this city"}
	case strings.HasSuffix(constraint, "_name_key"):
		return validation.Errors{"name": "is already in use"}
	case constraint == "faqs_treatment_id_fkey":
		return validation.Errors{"treatment_id": "does not exist"}
	case constraint == "faqs_hospital_id_fkey":
		return validation.Errors{"hospital_id": "does not exist"}
	case strings.HasSuffix(constraint, "_image_id_fkey"):
		return validation.Errors{"image_id": "does not exist"}
	case strings.HasSuffix(constraint, "_specialty_id_fkey"):
		return validation.Errors{"specialty_id": "does not exist"}
	case constraint == "hospitals_city_id_fkey":
		return validation.Errors{"city_id": "does not exist"}
	case constraint == "articles_reviewer_id_fkey":
		return validation.Errors{"reviewer_id": "does not exist"}
	case constraint == "hospital_accreditations_accreditation_id_fkey":
		return validation.Errors{"accreditation_ids": "include one that does not exist"}
	case constraint == "doctor_hospitals_hospital_id_fkey":
		return validation.Errors{"hospital_ids": "include one that does not exist"}
	case strings.HasSuffix(constraint, "_treatment_id_fkey"):
		return validation.Errors{"treatment_ids": "include one that does not exist"}
	default:
		return err
	}
}

// TranslateDeleteError is TranslateError for deletes, where a foreign key
// failure means the record is still referenced.
func TranslateDeleteError(rows int64, err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		// 23001 restrict_violation, 23503 foreign_key_violation.
		if pgErr.Code == "23001" || pgErr.Code == "23503" {
			return ErrInUse
		}
	}

	if err == nil && rows == 0 {
		return ErrNotFound
	}

	return err
}
