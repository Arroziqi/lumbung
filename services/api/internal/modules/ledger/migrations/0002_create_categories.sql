-- ledger: categories (database schema §5, SRS-CAT-001..005). Transactions follow.
-- +goose Up
CREATE TABLE ledger.categories (
    id            UUID PRIMARY KEY,
    household_id  UUID         NOT NULL,                       -- ref: household.households
    name          VARCHAR(100) NOT NULL,
    icon          VARCHAR(50),
    color         VARCHAR(20),
    sort_order    SMALLINT     NOT NULL DEFAULT 0,
    is_default    BOOLEAN      NOT NULL DEFAULT false,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    archived_at   TIMESTAMPTZ,
    CONSTRAINT uq_categories_identity UNIQUE (id, household_id),
    CONSTRAINT ck_categories_name CHECK (char_length(name) BETWEEN 1 AND 100)
);
CREATE UNIQUE INDEX uq_categories_active_name ON ledger.categories (household_id, lower(name))
    WHERE archived_at IS NULL;
CREATE INDEX ix_categories_household ON ledger.categories (household_id, sort_order);

-- +goose Down
DROP TABLE ledger.categories;
