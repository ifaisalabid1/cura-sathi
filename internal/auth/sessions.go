package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

const (
	sessionLifetime = 7 * 24 * time.Hour
	sessionIdleTime = 12 * time.Hour
	// sessionTouchInterval avoids a database write on every request.
	sessionTouchInterval = 5 * time.Minute
)

// ErrNotSignedIn means a session is unknown, ended or expired.
var ErrNotSignedIn = errors.New("not signed in")

// Authenticate returns the user a session belongs to, or ErrNotSignedIn.
func (s *Service) Authenticate(ctx context.Context, sessionToken string) (db.User, error) {
	row, err := s.queries.GetSessionUser(ctx, db.GetSessionUserParams{
		TokenHash:   hashToken(sessionToken),
		ActiveSince: time.Now().Add(-sessionIdleTime),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrNotSignedIn
	}

	if err != nil {
		return db.User{}, fmt.Errorf("get session: %w", err)
	}

	if time.Since(row.LastSeenAt) > sessionTouchInterval {
		if err := s.queries.TouchSession(ctx, hashToken(sessionToken)); err != nil {
			return db.User{}, fmt.Errorf("touch session: %w", err)
		}
	}

	return row.User, nil
}

// SignOut ends one session. Ending an unknown session is not an error.
func (s *Service) SignOut(ctx context.Context, sessionToken string) error {
	if err := s.queries.DeleteSession(ctx, hashToken(sessionToken)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// endUserSessions signs a user out everywhere, including half-finished sign-ins.
func endUserSessions(ctx context.Context, q *db.Queries, userID int64) error {
	if err := q.DeleteUserSessions(ctx, userID); err != nil {
		return err
	}

	return q.DeleteUserSignInChallenges(ctx, userID)
}

// DeleteExpired removes sessions, sign-ins, attempts and setup links that no
// longer have any effect.
func (s *Service) DeleteExpired(ctx context.Context) error {
	_, sessionsErr := s.queries.DeleteStaleSessions(ctx, time.Now().Add(-sessionIdleTime))
	_, challengesErr := s.queries.DeleteStaleSignInChallenges(ctx)
	_, attemptsErr := s.queries.DeleteStaleSignInAttempts(ctx)
	_, setupsErr := s.queries.DeleteStaleUserSetups(ctx)

	if err := errors.Join(sessionsErr, challengesErr, attemptsErr, setupsErr); err != nil {
		return fmt.Errorf("delete expired auth records: %w", err)
	}

	return nil
}
