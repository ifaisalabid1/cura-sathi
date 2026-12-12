-- +goose Up

CREATE TABLE sessions (
    token_hash   bytea PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- Someone who gave the right password and still has to enter a code.
CREATE TABLE sign_in_challenges (
    token_hash bytea PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

CREATE INDEX sign_in_challenges_user_id_idx ON sign_in_challenges (user_id);

-- Keyed by a hash of whatever was typed as the email, so unknown addresses are
-- slowed down exactly like real ones.
CREATE TABLE sign_in_attempts (
    email_hash   bytea PRIMARY KEY,
    failures     integer NOT NULL,
    locked_until timestamptz,
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE sign_in_attempts;
DROP TABLE sign_in_challenges;
DROP TABLE sessions;
