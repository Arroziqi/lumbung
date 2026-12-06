-- budgeting: household budget periods (MVP 3 M12.3, ADR-0031, BR-032, BR-033,
-- SRS-PER-001..005, database schema §6).
-- 1. Budgets are keyed by their period's start date and keep the period's end, so a past
--    period is never recomputed (SRS-PER-004). Data only: 2026-12 → 2026-12-01..2026-12-31.
-- 2. period_changes holds the start-day changes (start day 1 until the first one) with the
--    transition period each may create; regular periods are derived from them.
-- 3. A future budget whose period dates change with a start-day change gets new
--    allocation rows; the old rows stay, marked superseded (append-only history, OQ-30).
-- +goose Up
ALTER TABLE budgeting.monthly_budgets
    ADD COLUMN period_start DATE,
    ADD COLUMN period_end   DATE;

UPDATE budgeting.monthly_budgets
SET period_start = make_date(period_year, period_month, 1),
    period_end   = (make_date(period_year, period_month, 1) + INTERVAL '1 month' - INTERVAL '1 day')::date;

ALTER TABLE budgeting.monthly_budgets
    ALTER COLUMN period_start SET NOT NULL,
    ALTER COLUMN period_end   SET NOT NULL,
    DROP CONSTRAINT uq_monthly_budgets_period,
    DROP CONSTRAINT ck_monthly_budgets_year,
    DROP CONSTRAINT ck_monthly_budgets_month,
    DROP COLUMN period_year,
    DROP COLUMN period_month,
    ADD CONSTRAINT uq_monthly_budgets_period UNIQUE (household_id, period_start),
    ADD CONSTRAINT ck_monthly_budgets_period CHECK (
        period_start >= DATE '2000-01-01' AND period_start < DATE '10000-01-01'
        AND period_end >= period_start AND period_end - period_start <= 30);

ALTER TABLE budgeting.weekly_allocations
    ADD COLUMN superseded_at TIMESTAMPTZ,
    DROP CONSTRAINT uq_allocations_segment;
CREATE UNIQUE INDEX uq_allocations_segment ON budgeting.weekly_allocations
    (monthly_budget_id, segment_start) WHERE superseded_at IS NULL;

CREATE TABLE budgeting.period_changes (
    id              UUID        PRIMARY KEY,
    household_id    UUID        NOT NULL,                     -- ref: household.households
    effective_from  DATE        NOT NULL,                     -- the day after the period it was made in
    start_day       SMALLINT    NOT NULL,
    transition_end  DATE,                                     -- NULL: no transition period (BR-033 rule 2)
    created_by      UUID        NOT NULL,                     -- ref: identity.users
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_period_changes_from UNIQUE (household_id, effective_from),
    CONSTRAINT ck_period_changes_day  CHECK (start_day BETWEEN 1 AND 28),
    CONSTRAINT ck_period_changes_transition CHECK (
        transition_end IS NULL
        OR (transition_end >= effective_from AND transition_end - effective_from <= 30))
);

-- +goose Down
DROP TABLE budgeting.period_changes;

DROP INDEX budgeting.uq_allocations_segment;
DELETE FROM budgeting.weekly_allocation_revisions
WHERE allocation_id IN (SELECT id FROM budgeting.weekly_allocations WHERE superseded_at IS NOT NULL);
DELETE FROM budgeting.weekly_allocations WHERE superseded_at IS NOT NULL;
ALTER TABLE budgeting.weekly_allocations
    DROP COLUMN superseded_at,
    ADD CONSTRAINT uq_allocations_segment UNIQUE (monthly_budget_id, segment_start);

-- Down is lossless only for calendar-month budgets (start day 1).
ALTER TABLE budgeting.monthly_budgets
    ADD COLUMN period_year  SMALLINT,
    ADD COLUMN period_month SMALLINT;
UPDATE budgeting.monthly_budgets
SET period_year = EXTRACT(YEAR FROM period_start), period_month = EXTRACT(MONTH FROM period_start);
ALTER TABLE budgeting.monthly_budgets
    ALTER COLUMN period_year  SET NOT NULL,
    ALTER COLUMN period_month SET NOT NULL,
    DROP CONSTRAINT uq_monthly_budgets_period,
    DROP CONSTRAINT ck_monthly_budgets_period,
    DROP COLUMN period_start,
    DROP COLUMN period_end,
    ADD CONSTRAINT uq_monthly_budgets_period UNIQUE (household_id, period_year, period_month),
    ADD CONSTRAINT ck_monthly_budgets_year   CHECK (period_year BETWEEN 2000 AND 9999),
    ADD CONSTRAINT ck_monthly_budgets_month  CHECK (period_month BETWEEN 1 AND 12);
