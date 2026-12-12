-- name: GetPasswordHash :one
SELECT u.id AS user_id, c.password_hash
FROM users u
JOIN user_credentials c ON c.user_id = u.id
WHERE u.email = @email AND u.disabled_at IS NULL;

-- Counts an attempt before it is checked, so that many at once cannot slip
-- through. It changes nothing while the email is locked. From the fifth failure
-- the wait is 1, 2, 4, 8 and then 15 minutes.

-- name: ReserveSignInAttempt :execrows
INSERT INTO sign_in_attempts AS a (email_hash, failures)
VALUES (@email_hash, 1)
ON CONFLICT (email_hash) DO UPDATE
SET failures = a.failures + 1,
    locked_until = CASE WHEN a.failures + 1 >= 5 THEN
        now() + least(
            interval '1 minute' * power(2, least(a.failures + 1 - 5, 4)),
            interval '15 minutes'
        )
    END,
    updated_at = now()
WHERE a.locked_until IS NULL OR a.locked_until <= now();

-- name: GetSignInLock :one
SELECT locked_until FROM sign_in_attempts
WHERE email_hash = @email_hash;

-- Takes back an attempt that turned out not to be a failure.

-- name: RefundSignInAttempt :exec
UPDATE sign_in_attempts
SET failures = greatest(failures - 1, 0), locked_until = NULL
WHERE email_hash = @email_hash;

-- name: ClearSignInAttempts :exec
DELETE FROM sign_in_attempts
WHERE email_hash = @email_hash;

-- name: CreateSignInChallenge :exec
INSERT INTO sign_in_challenges (token_hash, user_id, expires_at)
VALUES (@token_hash, @user_id, @expires_at);

-- name: GetSignInChallenge :one
SELECT sqlc.embed(u), c.totp_secret
FROM sign_in_challenges ch
JOIN users u ON u.id = ch.user_id
JOIN user_credentials c ON c.user_id = u.id
WHERE ch.token_hash = @token_hash
  AND ch.expires_at > now()
  AND u.disabled_at IS NULL;

-- name: ConsumeSignInChallenge :execrows
DELETE FROM sign_in_challenges
WHERE token_hash = @token_hash AND expires_at > now();

-- name: UseTOTPStep :execrows
UPDATE user_credentials
SET totp_last_step = @step
WHERE user_id = @user_id AND totp_last_step < @step;

-- name: UseRecoveryCode :execrows
DELETE FROM user_recovery_codes
WHERE user_id = @user_id AND code_hash = @code_hash;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES (@token_hash, @user_id, @expires_at);

-- name: GetSessionUser :one
SELECT sqlc.embed(u), s.last_seen_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = @token_hash
  AND s.expires_at > now()
  AND s.last_seen_at > @active_since
  AND u.disabled_at IS NULL;

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = now()
WHERE token_hash = @token_hash;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token_hash = @token_hash;

-- name: DeleteUserSessions :exec
DELETE FROM sessions
WHERE user_id = @user_id;

-- name: DeleteUserSignInChallenges :exec
DELETE FROM sign_in_challenges
WHERE user_id = @user_id;

-- name: DeleteStaleSessions :execrows
DELETE FROM sessions
WHERE expires_at <= now() OR last_seen_at <= @active_since;

-- name: DeleteStaleSignInChallenges :execrows
DELETE FROM sign_in_challenges
WHERE expires_at <= now();

-- name: DeleteStaleSignInAttempts :execrows
DELETE FROM sign_in_attempts
WHERE updated_at <= now() - interval '24 hours';

-- name: DeleteStaleUserSetups :execrows
DELETE FROM user_setups
WHERE expires_at <= now();
