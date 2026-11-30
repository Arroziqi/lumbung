-- household: invitations by link and by email (database schema §4, SRS-HH-006..012, BR-012).
-- +goose Up
CREATE TABLE household.invitations (
    id            UUID PRIMARY KEY,
    household_id  UUID         NOT NULL,
    kind          VARCHAR(10)  NOT NULL,
    email         VARCHAR(254),
    role          VARCHAR(10)  NOT NULL DEFAULT 'member',
    token_hash    CHAR(64)     NOT NULL,
    status        VARCHAR(10)  NOT NULL DEFAULT 'pending',
    invited_by    UUID         NOT NULL,                       -- ref: identity.users
    accepted_by   UUID,                                        -- ref: identity.users
    expires_at    TIMESTAMPTZ  NOT NULL,
    accepted_at   TIMESTAMPTZ,
    revoked_at    TIMESTAMPTZ,
    last_sent_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT fk_invitations_household FOREIGN KEY (household_id) REFERENCES household.households(id),
    CONSTRAINT uq_invitations_token UNIQUE (token_hash),
    CONSTRAINT ck_invitations_kind CHECK (kind IN ('link', 'email')),
    CONSTRAINT ck_invitations_email CHECK ((kind = 'email') = (email IS NOT NULL)),
    CONSTRAINT ck_invitations_role CHECK (role IN ('member')),
    CONSTRAINT ck_invitations_status CHECK (status IN ('pending', 'accepted', 'revoked', 'expired'))
);
CREATE INDEX ix_invitations_household ON household.invitations (household_id, status, created_at DESC);

-- +goose Down
DROP TABLE household.invitations;
