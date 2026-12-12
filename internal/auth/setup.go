package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

const setupLinkLifetime = 24 * time.Hour

// SetupLink lets one user choose a password and connect an authenticator app.
// The token is shown once and only its hash is stored.
type SetupLink struct {
	Token     string
	ExpiresAt time.Time
}

// Path returns the address of the setup page, relative to the site root.
func (l SetupLink) Path() string {
	return "/admin/setup/" + l.Token
}

// Setup is what the setup page shows.
type Setup struct {
	User   db.User
	Secret string // For typing into an app that cannot scan the QR code.
	QRCode []byte // PNG.
}

// NewSetupLink replaces any open setup link of a user. Their current password
// and authenticator keep working until the new link is used.
func (s *Service) NewSetupLink(ctx context.Context, userID int64) (SetupLink, error) {
	link, err := s.saveSetupLink(ctx, s.queries, userID)
	if err != nil {
		return SetupLink{}, fmt.Errorf("create setup link for user %d: %w", userID, database.TranslateError(err))
	}

	return link, nil
}

func (s *Service) saveSetupLink(ctx context.Context, q *db.Queries, userID int64) (SetupLink, error) {
	link := SetupLink{Token: rand.Text(), ExpiresAt: time.Now().Add(setupLinkLifetime)}

	err := q.SaveUserSetup(ctx, db.SaveUserSetupParams{
		UserID:     userID,
		TokenHash:  hashToken(link.Token),
		TOTPSecret: s.secrets.seal(userID, newTOTPSecret()),
		ExpiresAt:  link.ExpiresAt,
	})

	return link, err
}

// Setup returns the details behind a setup link, or ErrInvalidSetupLink.
func (s *Service) Setup(ctx context.Context, token string) (Setup, error) {
	row, err := s.getSetup(ctx, token)
	if err != nil {
		return Setup{}, err
	}

	secret, err := s.secrets.open(row.User.ID, row.TOTPSecret)
	if err != nil {
		return Setup{}, err
	}

	key, err := newTOTPKey(row.User.Email, secret)
	if err != nil {
		return Setup{}, err
	}

	image, err := qrCode(key)
	if err != nil {
		return Setup{}, err
	}

	return Setup{User: row.User, Secret: key.Secret(), QRCode: image}, nil
}

// CompleteSetup stores the user's password and authenticator, uses up the link,
// signs the user out everywhere and returns new recovery codes. Show the codes
// once; only hashes are stored.
func (s *Service) CompleteSetup(ctx context.Context, token, password, code string) ([]string, error) {
	row, err := s.getSetup(ctx, token)
	if err != nil {
		return nil, err
	}

	step, err := s.checkSetupInput(row, password, code)
	if err != nil {
		return nil, err
	}

	// Hashing is slow on purpose, so it happens before the transaction.
	passwordHash, err := s.passwords.hash(ctx, password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	codes, codeHashes := newRecoveryCodes()

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		used, err := q.ConsumeUserSetup(ctx, hashToken(token))
		if err != nil {
			return err
		}

		if used == 0 {
			return ErrInvalidSetupLink
		}

		if err := q.SaveUserCredentials(ctx, db.SaveUserCredentialsParams{
			UserID:       row.User.ID,
			PasswordHash: passwordHash,
			TOTPSecret:   row.TOTPSecret,
			TOTPLastStep: step,
		}); err != nil {
			return err
		}

		if err := q.ClearRecoveryCodes(ctx, row.User.ID); err != nil {
			return err
		}

		if err := q.ClearSignInAttempts(ctx, hashToken(row.User.Email)); err != nil {
			return err
		}

		if err := endUserSessions(ctx, q, row.User.ID); err != nil {
			return err
		}

		return q.AddRecoveryCodes(ctx, db.AddRecoveryCodesParams{
			UserID:     row.User.ID,
			CodeHashes: codeHashes,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("complete setup of user %d: %w", row.User.ID, err)
	}

	return codes, nil
}

func (s *Service) checkSetupInput(row db.GetUserSetupRow, password, code string) (step int64, err error) {
	secret, err := s.secrets.open(row.User.ID, row.TOTPSecret)
	if err != nil {
		return 0, err
	}

	key, err := newTOTPKey(row.User.Email, secret)
	if err != nil {
		return 0, err
	}

	step, ok, err := matchTOTP(key, strings.ReplaceAll(code, " ", ""), time.Now())
	if err != nil {
		return 0, err
	}

	errs := validation.Errors{}
	validatePassword(password, errs)

	if !ok {
		errs.Add("code", "is not correct; use the newest code in your app")
	}

	return step, errs.Err()
}

func (s *Service) getSetup(ctx context.Context, token string) (db.GetUserSetupRow, error) {
	row, err := s.queries.GetUserSetup(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return db.GetUserSetupRow{}, ErrInvalidSetupLink
	}

	if err != nil {
		return db.GetUserSetupRow{}, fmt.Errorf("get setup: %w", err)
	}

	return row, nil
}

// hashToken is fast because tokens are too long to guess.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}
