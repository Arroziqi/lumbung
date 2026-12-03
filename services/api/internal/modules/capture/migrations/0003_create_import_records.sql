-- capture: summaries of confirmed imports (MVP 2, M8.2b): the content hash for the
-- duplicate warning (SRS-IMP-008), the idempotency key of the confirmation (BR-024) and
-- the counts. The upload itself is deleted on confirmation (SRS-IMP-011).
-- +goose Up
CREATE TABLE capture.import_records (
    id                UUID        NOT NULL,
    household_id      UUID        NOT NULL,
    created_by        UUID        NOT NULL,
    import_id         UUID        NOT NULL,
    content_sha256    BYTEA       NOT NULL,
    idempotency_key   UUID        NOT NULL,
    row_count         INTEGER     NOT NULL,
    skipped_count     INTEGER     NOT NULL,
    transaction_count INTEGER     NOT NULL,
    total_amount      BIGINT      NOT NULL,
    date_from         DATE        NOT NULL,
    date_to           DATE        NOT NULL,
    confirmed_at      TIMESTAMPTZ NOT NULL,
    CONSTRAINT pk_import_records PRIMARY KEY (id),
    CONSTRAINT uq_import_records_key UNIQUE (household_id, created_by, idempotency_key),
    CONSTRAINT ck_import_records_sha256 CHECK (octet_length(content_sha256) = 32),
    CONSTRAINT ck_import_records_counts CHECK (row_count >= 1 AND skipped_count >= 0 AND transaction_count BETWEEN 1 AND row_count),
    CONSTRAINT ck_import_records_total CHECK (total_amount BETWEEN 0 AND 1000000000000000),
    CONSTRAINT ck_import_records_dates CHECK (date_from <= date_to)
);
CREATE INDEX ix_import_records_sha256 ON capture.import_records (household_id, content_sha256, confirmed_at DESC);

-- +goose Down
DROP TABLE capture.import_records;
