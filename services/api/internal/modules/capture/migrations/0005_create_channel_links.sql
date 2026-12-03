-- capture: Telegram channel links (MVP 2, M9.3; SRS-CHN-001..006, BR-028). A link code is
-- stored only as its SHA-256 hash, valid 10 minutes, single use; creating a code revokes
-- the user's unused ones (kept, so the 5-per-hour limit counts them). A Telegram user links to at most one user and a user to at
-- most one Telegram user.
-- +goose Up
CREATE TABLE capture.link_codes (
    code_sha256 BYTEA       NOT NULL,
    user_id     UUID        NOT NULL,   -- identity user; no cross-schema FK (ADR-0005)
    created_at  TIMESTAMPTZ NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ,
    revoked_at  TIMESTAMPTZ,            -- replaced by a newer code (SRS-CHN-001)
    CONSTRAINT pk_link_codes PRIMARY KEY (code_sha256),
    CONSTRAINT ck_link_codes_sha256 CHECK (octet_length(code_sha256) = 32),
    CONSTRAINT ck_link_codes_expiry CHECK (expires_at > created_at)
);
CREATE INDEX ix_link_codes_user_created ON capture.link_codes (user_id, created_at);

CREATE TABLE capture.channel_links (
    user_id           UUID        NOT NULL,
    telegram_user_id  BIGINT      NOT NULL,
    telegram_name     TEXT        NOT NULL,
    telegram_username TEXT,
    linked_at         TIMESTAMPTZ NOT NULL,
    CONSTRAINT pk_channel_links PRIMARY KEY (user_id),
    CONSTRAINT uq_channel_links_telegram UNIQUE (telegram_user_id)
);

ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received'));

-- +goose Down
DELETE FROM capture.telegram_updates WHERE outcome NOT IN ('unlinked', 'private_only', 'ignored');
ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN ('unlinked', 'private_only', 'ignored'));
DROP TABLE capture.channel_links;
DROP TABLE capture.link_codes;
