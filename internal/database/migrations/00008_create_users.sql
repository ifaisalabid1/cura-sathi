-- +goose Up

CREATE TYPE user_role AS ENUM ('admin', 'coordinator');

-- Secrets live in their own tables, so selecting a user never returns them.
CREATE TABLE users (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email       text NOT NULL UNIQUE CHECK (email <> '' AND email = lower(email)),
    name        text NOT NULL CHECK (name <> ''),
    role        user_role NOT NULL,
    disabled_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A user without a row here has not finished setting up their account.
CREATE TABLE user_credentials (
    user_id        bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    password_hash  text NOT NULL,
    totp_secret    bytea NOT NULL,  -- Encrypted.
    totp_last_step bigint NOT NULL, -- The newest code used, so none works twice.
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER user_credentials_set_updated_at
    BEFORE UPDATE ON user_credentials
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE user_recovery_codes (
    user_id   bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code_hash bytea NOT NULL,
    PRIMARY KEY (user_id, code_hash)
);

-- The one setup link a user can have open at a time.
CREATE TABLE user_setups (
    user_id     bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    token_hash  bytea NOT NULL UNIQUE,
    totp_secret bytea NOT NULL, -- Encrypted.
    expires_at  timestamptz NOT NULL
);

-- +goose Down

DROP TABLE user_setups;
DROP TABLE user_recovery_codes;
DROP TABLE user_credentials;
DROP TABLE users;
DROP TYPE user_role;
