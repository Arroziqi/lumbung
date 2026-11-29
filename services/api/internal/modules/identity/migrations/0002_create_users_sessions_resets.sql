-- identity: users, refresh sessions, password resets (database schema §3, SRS-AUTH-*).
-- +goose Up
CREATE TABLE identity.users (
    id                 UUID PRIMARY KEY,
    email              VARCHAR(254) NOT NULL,
    password_hash      TEXT         NOT NULL,
    full_name          VARCHAR(150) NOT NULL,
    locale             VARCHAR(10)  NOT NULL DEFAULT 'id-ID',
    email_verified_at  TIMESTAMPTZ,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_users_full_name CHECK (char_length(full_name) BETWEEN 2 AND 150)
);
CREATE UNIQUE INDEX uq_users_email_lower ON identity.users (lower(email));

CREATE TABLE identity.sessions (
    id                  UUID PRIMARY KEY,
    user_id             UUID        NOT NULL REFERENCES identity.users(id),
    family_id           UUID        NOT NULL,
    refresh_token_hash  CHAR(64)    NOT NULL,
    user_agent          VARCHAR(255),
    ip                  INET,
    expires_at          TIMESTAMPTZ NOT NULL,
    last_used_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    rotated_at          TIMESTAMPTZ,
    revoked_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_sessions_token UNIQUE (refresh_token_hash)
);
CREATE INDEX ix_sessions_user   ON identity.sessions (user_id) WHERE revoked_at IS NULL;
CREATE INDEX ix_sessions_family ON identity.sessions (family_id);

CREATE TABLE identity.password_resets (
    id              UUID PRIMARY KEY,
    user_id         UUID        NOT NULL REFERENCES identity.users(id),
    token_hash      CHAR(64)    NOT NULL,
    requested_ip    INET,
    expires_at      TIMESTAMPTZ NOT NULL,
    used_at         TIMESTAMPTZ,
    invalidated_at  TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_password_resets_token UNIQUE (token_hash)
);
CREATE INDEX ix_password_resets_user_valid ON identity.password_resets (user_id)
    WHERE used_at IS NULL AND invalidated_at IS NULL;

-- +goose Down
DROP TABLE identity.password_resets;
DROP TABLE identity.sessions;
DROP TABLE identity.users;
