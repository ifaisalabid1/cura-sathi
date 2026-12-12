-- name: CreateUser :one
INSERT INTO users (email, name, role)
VALUES (@email, @name, @role)
RETURNING *;

-- name: UpdateUser :one
UPDATE users
SET email = @email, name = @name, role = @role
WHERE id = @id
RETURNING *;

-- name: DisableUser :one
UPDATE users
SET disabled_at = coalesce(disabled_at, now())
WHERE id = @id
RETURNING *;

-- name: EnableUser :one
UPDATE users
SET disabled_at = NULL
WHERE id = @id
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = @id;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = @email;

-- name: ListUsers :many
SELECT sqlc.embed(u), (c.user_id IS NOT NULL)::boolean AS is_set_up
FROM users u
LEFT JOIN user_credentials c ON c.user_id = u.id
ORDER BY u.name, u.id;

-- Locks the enabled admins so that two changes at once cannot remove them all.

-- name: LockEnabledAdmins :many
SELECT id FROM users
WHERE role = 'admin' AND disabled_at IS NULL
ORDER BY id
FOR UPDATE;

-- name: CountEnabledAdmins :one
SELECT count(*) FROM users
WHERE role = 'admin' AND disabled_at IS NULL;

-- name: SaveUserSetup :exec
INSERT INTO user_setups (user_id, token_hash, totp_secret, expires_at)
VALUES (@user_id, @token_hash, @totp_secret, @expires_at)
ON CONFLICT (user_id) DO UPDATE
SET token_hash = excluded.token_hash,
    totp_secret = excluded.totp_secret,
    expires_at = excluded.expires_at;

-- name: GetUserSetup :one
SELECT sqlc.embed(u), st.totp_secret
FROM user_setups st
JOIN users u ON u.id = st.user_id
WHERE st.token_hash = @token_hash
  AND st.expires_at > now()
  AND u.disabled_at IS NULL;

-- name: ConsumeUserSetup :execrows
DELETE FROM user_setups
WHERE token_hash = @token_hash AND expires_at > now();

-- name: SaveUserCredentials :exec
INSERT INTO user_credentials (user_id, password_hash, totp_secret, totp_last_step)
VALUES (@user_id, @password_hash, @totp_secret, @totp_last_step)
ON CONFLICT (user_id) DO UPDATE
SET password_hash = excluded.password_hash,
    totp_secret = excluded.totp_secret,
    totp_last_step = excluded.totp_last_step;

-- name: ClearRecoveryCodes :exec
DELETE FROM user_recovery_codes
WHERE user_id = @user_id;

-- name: AddRecoveryCodes :exec
INSERT INTO user_recovery_codes (user_id, code_hash)
SELECT @user_id::bigint, unnest(@code_hashes::bytea[]);
