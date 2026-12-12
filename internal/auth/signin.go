package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

const challengeLifetime = 5 * time.Minute

var (
	// ErrInvalidCredentials covers a wrong password, an unknown email and an
	// account that is disabled or not set up, so that none can be told apart.
	ErrInvalidCredentials = errors.New("email or password is not correct")
	// ErrInvalidCode means a code is wrong or was used before.
	ErrInvalidCode = errors.New("code is not correct")
	// ErrChallengeExpired means signing in has to start again.
	ErrChallengeExpired = errors.New("sign-in took too long")
)

// LockedError means there were too many failed attempts.
type LockedError struct {
	RetryAfter time.Duration
}

// Error implements the error interface.
func (e *LockedError) Error() string {
	return fmt.Sprintf("too many failed attempts, try again in %s", e.RetryAfter)
}

// Token is a secret for a cookie. Only its hash is stored.
type Token struct {
	Value     string
	ExpiresAt time.Time
}

func newToken(lifetime time.Duration) Token {
	return Token{Value: rand.Text(), ExpiresAt: time.Now().Add(lifetime)}
}

// StartSignIn checks a password. The returned challenge is not a session; it
// only allows FinishSignIn to be called.
func (s *Service) StartSignIn(ctx context.Context, email, password string) (Token, error) {
	email = normaliseEmail(email)

	if err := s.reserveAttempt(ctx, email); err != nil {
		return Token{}, err
	}

	userID, err := s.checkCredentials(ctx, email, password)
	if errors.Is(err, ErrInvalidCredentials) {
		return Token{}, err
	}

	// Anything else was not a wrong guess. Failures are forgotten only after the
	// second step, so a known password does not allow endless code guesses.
	if refundErr := s.queries.RefundSignInAttempt(ctx, hashToken(email)); refundErr != nil {
		return Token{}, fmt.Errorf("refund sign-in attempt: %w", errors.Join(err, refundErr))
	}

	if err != nil {
		return Token{}, err
	}

	challenge := newToken(challengeLifetime)

	if err := s.queries.CreateSignInChallenge(ctx, db.CreateSignInChallengeParams{
		TokenHash: hashToken(challenge.Value),
		UserID:    userID,
		ExpiresAt: challenge.ExpiresAt,
	}); err != nil {
		return Token{}, fmt.Errorf("create sign-in challenge: %w", err)
	}

	return challenge, nil
}

func (s *Service) checkCredentials(ctx context.Context, email, password string) (userID int64, err error) {
	row, err := s.queries.GetPasswordHash(ctx, email)

	unknown := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !unknown {
		return 0, fmt.Errorf("get password hash: %w", err)
	}

	// An unknown email costs as much time as a known one.
	hash := row.PasswordHash
	if unknown {
		hash = s.decoyHash
	}

	ok, err := s.passwords.verify(ctx, password, hash)
	if err != nil {
		return 0, fmt.Errorf("verify password: %w", err)
	}

	if unknown || !ok {
		return 0, ErrInvalidCredentials
	}

	return row.UserID, nil
}

// FinishSignIn checks a code from the authenticator app, or a recovery code,
// and starts a session.
func (s *Service) FinishSignIn(ctx context.Context, challenge, code string) (Token, error) {
	row, err := s.queries.GetSignInChallenge(ctx, hashToken(challenge))
	if errors.Is(err, pgx.ErrNoRows) {
		return Token{}, ErrChallengeExpired
	}

	if err != nil {
		return Token{}, fmt.Errorf("get sign-in challenge: %w", err)
	}

	if err := s.reserveAttempt(ctx, row.User.Email); err != nil {
		return Token{}, err
	}

	session := newToken(sessionLifetime)

	err = database.InTx(ctx, s.pool, func(q *db.Queries) error {
		if err := s.useCode(ctx, q, row, code); err != nil {
			return err
		}

		used, err := q.ConsumeSignInChallenge(ctx, hashToken(challenge))
		if err != nil {
			return err
		}

		if used == 0 {
			return ErrChallengeExpired
		}

		if err := q.ClearSignInAttempts(ctx, hashToken(row.User.Email)); err != nil {
			return err
		}

		return q.CreateSession(ctx, db.CreateSessionParams{
			TokenHash: hashToken(session.Value),
			UserID:    row.User.ID,
			ExpiresAt: session.ExpiresAt,
		})
	})
	if err != nil {
		return Token{}, fmt.Errorf("finish sign-in of user %d: %w", row.User.ID, err)
	}

	return session, nil
}

// useCode marks code as used, or returns ErrInvalidCode.
func (s *Service) useCode(ctx context.Context, q *db.Queries, row db.GetSignInChallengeRow, code string) error {
	code = strings.ReplaceAll(code, " ", "")

	var used int64

	if len(code) == totpDigits {
		secret, err := s.secrets.open(row.User.ID, row.TOTPSecret)
		if err != nil {
			return err
		}

		key, err := newTOTPKey(row.User.Email, secret)
		if err != nil {
			return err
		}

		step, ok, err := matchTOTP(key, code, time.Now())
		if err != nil {
			return err
		}

		if !ok {
			return ErrInvalidCode
		}

		used, err = q.UseTOTPStep(ctx, db.UseTOTPStepParams{Step: step, UserID: row.User.ID})
		if err != nil {
			return err
		}
	} else {
		var err error

		used, err = q.UseRecoveryCode(ctx, db.UseRecoveryCodeParams{
			UserID:   row.User.ID,
			CodeHash: hashRecoveryCode(code),
		})
		if err != nil {
			return err
		}
	}

	if used == 0 {
		return ErrInvalidCode
	}

	return nil
}

// reserveAttempt counts an attempt for email, or returns a LockedError.
func (s *Service) reserveAttempt(ctx context.Context, email string) error {
	reserved, err := s.queries.ReserveSignInAttempt(ctx, hashToken(email))
	if err != nil {
		return fmt.Errorf("reserve sign-in attempt: %w", err)
	}

	if reserved > 0 {
		return nil
	}

	lockedUntil, err := s.queries.GetSignInLock(ctx, hashToken(email))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("get sign-in lock: %w", err)
	}

	locked := &LockedError{RetryAfter: time.Second}
	if lockedUntil != nil {
		locked.RetryAfter = max(time.Until(*lockedUntil).Round(time.Second), time.Second)
	}

	return locked
}
