-- identity: profile photos (database schema §3, ADR-0016, ADR-0023, SRS-PRF-003).
-- +goose Up
CREATE TABLE identity.user_avatars (
    user_id       UUID PRIMARY KEY REFERENCES identity.users(id),
    content_type  VARCHAR(20) NOT NULL DEFAULT 'image/webp',
    bytes         BYTEA       NOT NULL,
    etag          CHAR(16)    NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT ck_user_avatars_type CHECK (content_type = 'image/webp'),
    CONSTRAINT ck_user_avatars_size CHECK (octet_length(bytes) <= 204800)
);

-- +goose Down
DROP TABLE identity.user_avatars;
