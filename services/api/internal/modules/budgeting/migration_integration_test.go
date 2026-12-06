package budgeting_test

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/budgeting"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/database/dbtest"
)

// upTo returns the budgeting migrations up to and including version prefix last.
func upTo(t *testing.T, last string) database.MigrationSet {
	t.Helper()
	set := budgeting.Migrations()
	out := fstest.MapFS{}
	entries, err := fs.ReadDir(set.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() <= last || strings.HasPrefix(e.Name(), last) {
			b, err := fs.ReadFile(set.FS, e.Name())
			if err != nil {
				t.Fatal(err)
			}
			out[e.Name()] = &fstest.MapFile{Data: b}
		}
	}
	return database.MigrationSet{Schema: set.Schema, FS: out}
}

// ADR-0031 decision 3, SRS-PER-004: migration 0003 keys MVP 2 budgets by their period's
// start date and keeps every row, amount, revision and target as it was.
func TestMigration0003_PeriodKeys(t *testing.T) {
	pool := dbtest.New(t, upTo(t, "0002"))
	ctx := context.Background()
	hid, user := ids.New(), ids.New()
	type budget struct {
		id    ids.ID
		y, m  int
		start string
		end   string
	}
	budgets := []budget{{ids.New(), 2026, 11, "2026-11-01", "2026-11-30"}, {ids.New(), 2026, 12, "2026-12-01", "2026-12-31"}, {ids.New(), 2024, 2, "2024-02-01", "2024-02-29"}}
	for _, b := range budgets {
		if _, err := pool.Exec(ctx, `INSERT INTO budgeting.monthly_budgets (id, household_id, period_year, period_month, amount, current_revision, created_by)
			VALUES ($1, $2, $3, $4, 3000000, 2, $5)`, b.id, hid, b.y, b.m, user); err != nil {
			t.Fatal(err)
		}
		for n, amt := range []int64{2_000_000, 3_000_000} {
			if _, err := pool.Exec(ctx, `INSERT INTO budgeting.monthly_budget_revisions (id, monthly_budget_id, revision_number, amount, changed_by)
				VALUES ($1, $2, $3, $4, $5)`, ids.New(), b.id, n+1, amt, user); err != nil {
				t.Fatal(err)
			}
		}
		aid := ids.New()
		if _, err := pool.Exec(ctx, `INSERT INTO budgeting.weekly_allocations (id, monthly_budget_id, household_id, week_start, segment_start, segment_end, day_count, target_amount, status, revision_number)
			VALUES ($1, $2, $3, date_trunc('week', $4::date)::date, $4::date, LEAST(date_trunc('week', $4::date)::date + 6, $4::date + 6), LEAST(date_trunc('week', $4::date)::date + 6, $4::date + 6) - $4::date + 1, 500000, 'closed', 1)`,
			aid, b.id, hid, b.start); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO budgeting.weekly_allocation_revisions (id, allocation_id, revision_number, target_amount, reason, triggered_by)
			VALUES ($1, $2, 1, 500000, 'initial_allocation', $3)`, ids.New(), aid, user); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func() string {
		var s string
		if err := pool.QueryRow(ctx, `SELECT string_agg(x, ';' ORDER BY x) FROM (
			SELECT r.monthly_budget_id::text || ':' || r.revision_number || ':' || r.amount AS x FROM budgeting.monthly_budget_revisions r
			UNION ALL SELECT a.id::text || ':' || a.segment_start || ':' || a.target_amount || ':' || a.status FROM budgeting.weekly_allocations a
			UNION ALL SELECT r.allocation_id::text || ':' || r.revision_number || ':' || r.target_amount FROM budgeting.weekly_allocation_revisions r) t`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := snapshot()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := database.Migrate(ctx, pool.Config().ConnString(), []database.MigrationSet{budgeting.Migrations()}, log); err != nil {
		t.Fatal(err)
	}
	for _, b := range budgets {
		var start, end string
		var amount int64
		var rev int
		if err := pool.QueryRow(ctx, `SELECT period_start::text, period_end::text, amount, current_revision FROM budgeting.monthly_budgets WHERE id = $1`, b.id).
			Scan(&start, &end, &amount, &rev); err != nil {
			t.Fatal(err)
		}
		if start != b.start || end != b.end || amount != 3_000_000 || rev != 2 {
			t.Fatalf("%d-%02d → %s..%s amount %d rev %d", b.y, b.m, start, end, amount, rev)
		}
	}
	if after := snapshot(); after != before {
		t.Fatalf("history changed:\n%s\n%s", before, after)
	}
	var changes int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.period_changes`).Scan(&changes); err != nil || changes != 0 {
		t.Fatalf("period_changes = %d (%v); every household starts on day 1", changes, err)
	}
	// The key stays unique per household.
	if _, err := pool.Exec(ctx, `INSERT INTO budgeting.monthly_budgets (id, household_id, period_start, period_end, amount, created_by)
		VALUES ($1, $2, '2026-12-01', '2026-12-31', 1, $3)`, ids.New(), hid, user); err == nil || !strings.Contains(err.Error(), "uq_monthly_budgets_period") {
		t.Fatalf("duplicate period: %v", err)
	}
}
