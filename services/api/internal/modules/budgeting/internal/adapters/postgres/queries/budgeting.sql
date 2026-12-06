-- name: GetBudgetForUpdate :one
-- Budget engine §4: every operation locks the monthly budget row (SRS-BUD-010).
SELECT id, period_end, amount, current_revision, created_at, updated_at
FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_start = @period_start
FOR UPDATE;

-- name: GetBudget :one
SELECT id, period_end, amount, current_revision, created_at, updated_at
FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_start = @period_start;

-- name: ListBudgetPeriods :many
-- Budgets whose period starts in [from, to).
SELECT period_start, period_end, amount FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_start >= @from_date AND period_start < @to_date
ORDER BY period_start;

-- name: LastBudgetBefore :one
SELECT period_start, period_end, amount FROM budgeting.monthly_budgets
WHERE household_id = @household_id AND period_start < @before
ORDER BY period_start DESC
LIMIT 1;

-- name: UpdateBudgetPeriodEnd :exec
UPDATE budgeting.monthly_budgets SET period_end = @period_end, updated_at = @updated_at
WHERE id = @id AND household_id = @household_id;

-- name: SupersedeAllocations :exec
-- OQ-30: a future budget refitted to new period dates keeps its old rows, marked.
UPDATE budgeting.weekly_allocations SET superseded_at = @superseded_at, updated_at = @superseded_at
WHERE monthly_budget_id = @monthly_budget_id AND superseded_at IS NULL;

-- name: ListPeriodChanges :many
SELECT effective_from, start_day, transition_end
FROM budgeting.period_changes
WHERE household_id = @household_id
ORDER BY effective_from;

-- name: LockPeriodChanges :exec
-- Serializes start-day changes of one household (BR-033 rule 4).
SELECT pg_advisory_xact_lock(hashtextextended('budgeting.period_changes:' || @household_id::text, 0));

-- name: DeletePendingPeriodChanges :exec
-- A change that has not taken effect is replaced, never history (BR-033 rule 4).
DELETE FROM budgeting.period_changes
WHERE household_id = @household_id AND effective_from > @today;

-- name: InsertPeriodChange :exec
INSERT INTO budgeting.period_changes (id, household_id, effective_from, start_day, transition_end, created_by, created_at)
VALUES (@id, @household_id, @effective_from, @start_day, @transition_end, @created_by, @created_at);

-- name: InsertBudget :exec
INSERT INTO budgeting.monthly_budgets (id, household_id, period_start, period_end, amount, current_revision, created_by, created_at, updated_at)
VALUES (@id, @household_id, @period_start, @period_end, @amount, 1, @created_by, @created_at, @created_at);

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
WHERE monthly_budget_id = @monthly_budget_id AND superseded_at IS NULL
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
