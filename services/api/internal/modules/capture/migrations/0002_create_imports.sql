-- capture: spreadsheet and pasted-table imports in progress (MVP 2, SRS-IMP-001..011,
-- M8.2a). The upload is held only until the import is confirmed or abandoned, at most
-- 24 hours (SRS-IMP-011); expired rows are deleted (database schema §6a).
-- +goose Up
CREATE TABLE capture.imports (
    id             UUID        NOT NULL,
    household_id   UUID        NOT NULL,
    created_by     UUID        NOT NULL,
    kind           TEXT        NOT NULL,
    content        BYTEA       NOT NULL,
    content_sha256 BYTEA       NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    expires_at     TIMESTAMPTZ NOT NULL,
    CONSTRAINT pk_imports PRIMARY KEY (id),
    CONSTRAINT ck_imports_kind CHECK (kind IN ('csv', 'xlsx', 'paste', 'whatsapp')),
    CONSTRAINT ck_imports_content CHECK (octet_length(content) BETWEEN 1 AND 1048576),
    CONSTRAINT ck_imports_sha256 CHECK (octet_length(content_sha256) = 32),
    CONSTRAINT ck_imports_expiry CHECK (expires_at > created_at)
);
CREATE INDEX ix_imports_household_creator ON capture.imports (household_id, created_by);
CREATE INDEX ix_imports_expires ON capture.imports (expires_at);

-- +goose Down
DROP TABLE capture.imports;
