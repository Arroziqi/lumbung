-- name: GetBudgetForUpdate :one
-- Budget engine §4: every operation locks the monthly budget row (SRS-BUD-010).
SELECT id, amount, current_revision, created_at, updated_at
FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_year = @period_year AND period_month = @period_month
FOR UPDATE;

-- name: GetBudget :one
SELECT id, amount, current_revision, created_at, updated_at
FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_year = @period_year AND period_month = @period_month;

-- name: ListBudgetPeriods :many
SELECT period_month FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_year = @period_year
ORDER BY period_month;

-- name: InsertBudget :exec
INSERT INTO budgeting.monthly_budgets (id, household_id, period_year, period_month, amount, current_revision, created_by, created_at, updated_at)
VALUES (@id, @household_id, @period_year, @period_month, @amount, 1, @created_by, @created_at, @created_at);

-- name: UpdateBudgetAmount :exec
UPDATE budgeting.monthly_budgets SET amount = @amount, current_revision = @current_revision, updated_at = @updated_at
WHERE id = @id AND household_id = @household_id;

-- name: InsertBudgetRevision :exec
INSERT INTO budgeting.monthly_budget_revisions (id, monthly_budget_id, revision_number, amount, reason, changed_by, created_at)
VALUES (@id, @monthly_budget_id, @revision_number, @amount, @reason, @changed_by, @created_at);

-- name: ListBudgetRevisions :many
SELECT revision_number, amount, reason, changed_by, created_at
FROM budgeting.monthly_budget_revisions
WHERE monthly_budget_id = @monthly_budget_id
ORDER BY revision_number DESC;

-- name: ListAllocations :many
SELECT id, week_start, segment_start, segment_end, day_count, target_amount, status, revision_number
FROM budgeting.weekly_allocations
WHERE monthly_budget_id = @monthly_budget_id
ORDER BY segment_start;

-- name: InsertAllocation :exec
INSERT INTO budgeting.weekly_allocations (id, monthly_budget_id, household_id, week_start, segment_start, segment_end, day_count,
    target_amount, status, revision_number, created_at, updated_at)
VALUES (@id, @monthly_budget_id, @household_id, @week_start, @segment_start, @segment_end, @day_count,
    @target_amount, @status, @revision_number, @created_at, @created_at);

-- name: UpdateAllocation :exec
UPDATE budgeting.weekly_allocations
SET target_amount = @target_amount, status = @status, revision_number = @revision_number, updated_at = @updated_at
WHERE id = @id;

-- name: InsertAllocationRevision :exec
-- Append-only (database schema §6): the application never updates or deletes these rows.
INSERT INTO budgeting.weekly_allocation_revisions (id, allocation_id, revision_number, target_amount, reason, triggered_by, created_at)
VALUES (@id, @allocation_id, @revision_number, @target_amount, @reason, @triggered_by, @created_at);
