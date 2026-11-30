-- budgeting: monthly budgets, allocations and their append-only revisions
-- (database schema §6, SRS-BUD-001..011, budget engine).
-- +goose Up
CREATE TABLE budgeting.monthly_budgets (
    id                UUID PRIMARY KEY,
    household_id      UUID        NOT NULL,                    -- ref: household.households
    period_year       SMALLINT    NOT NULL,
    period_month      SMALLINT    NOT NULL,
    amount            BIGINT      NOT NULL,
    currency          CHAR(3)     NOT NULL DEFAULT 'IDR',
    current_revision  INTEGER     NOT NULL DEFAULT 1,
    created_by        UUID        NOT NULL,                    -- ref: identity.users
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_monthly_budgets_period UNIQUE (household_id, period_year, period_month),
    CONSTRAINT ck_monthly_budgets_year   CHECK (period_year BETWEEN 2000 AND 9999),
    CONSTRAINT ck_monthly_budgets_month  CHECK (period_month BETWEEN 1 AND 12),
    CONSTRAINT ck_monthly_budgets_amount CHECK (amount BETWEEN 0 AND 1000000000000),
    CONSTRAINT ck_monthly_budgets_currency CHECK (currency = 'IDR')
);

CREATE TABLE budgeting.monthly_budget_revisions (
    id                 UUID PRIMARY KEY,
    monthly_budget_id  UUID         NOT NULL REFERENCES budgeting.monthly_budgets(id),
    revision_number    INTEGER      NOT NULL,
    amount             BIGINT       NOT NULL,
    reason             VARCHAR(500),
    changed_by         UUID         NOT NULL,                  -- ref: identity.users
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_budget_revisions UNIQUE (monthly_budget_id, revision_number),
    CONSTRAINT ck_budget_revisions_amount CHECK (amount BETWEEN 0 AND 1000000000000)
);

CREATE TABLE budgeting.weekly_allocations (
    id                 UUID PRIMARY KEY,
    monthly_budget_id  UUID        NOT NULL REFERENCES budgeting.monthly_budgets(id),
    household_id       UUID        NOT NULL,                   -- denormalized for range queries
    week_start         DATE        NOT NULL,
    segment_start      DATE        NOT NULL,
    segment_end        DATE        NOT NULL,
    day_count          SMALLINT    NOT NULL,
    target_amount      BIGINT,                                 -- NULL = untracked
    status             VARCHAR(10) NOT NULL,
    revision_number    INTEGER     NOT NULL DEFAULT 1,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_allocations_segment UNIQUE (monthly_budget_id, segment_start),
    CONSTRAINT ck_allocations_target  CHECK (target_amount IS NULL OR target_amount >= 0),
    CONSTRAINT ck_allocations_status  CHECK (status IN ('planned', 'current', 'closed')),
    CONSTRAINT ck_allocations_segment CHECK (
        EXTRACT(ISODOW FROM week_start) = 1
        AND segment_start >= week_start
        AND segment_end <= week_start + 6
        AND segment_start <= segment_end
        AND day_count = segment_end - segment_start + 1)
);
CREATE INDEX ix_allocations_household_range ON budgeting.weekly_allocations
    (household_id, segment_start, segment_end);

CREATE TABLE budgeting.weekly_allocation_revisions (
    id               UUID PRIMARY KEY,
    allocation_id    UUID        NOT NULL REFERENCES budgeting.weekly_allocations(id),
    revision_number  INTEGER     NOT NULL,
    target_amount    BIGINT,
    reason           VARCHAR(30) NOT NULL,
    triggered_by     UUID,                                     -- ref: identity.users; NULL for rollover
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_allocation_revisions UNIQUE (allocation_id, revision_number),
    CONSTRAINT ck_allocation_revisions_target CHECK (target_amount IS NULL OR target_amount >= 0),
    CONSTRAINT ck_allocation_revisions_reason CHECK (reason IN
        ('initial_allocation', 'week_rollover', 'budget_changed', 'transaction_correction'))
);

-- +goose Down
DROP TABLE budgeting.weekly_allocation_revisions;
DROP TABLE budgeting.weekly_allocations;
DROP TABLE budgeting.monthly_budget_revisions;
DROP TABLE budgeting.monthly_budgets;
