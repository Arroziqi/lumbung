package budgeting_test

import (
	"context"
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger"
)

type tx struct {
	ID      string
	Version int
}

func (w world) record(t *testing.T, date string, amount int) tx {
	t.Helper()
	rec := w.e.req("POST", "/households/"+w.hid+"/transactions", w.memberTok, map[string]any{
		"category_id": w.makan, "transaction_date": date, "items": []any{map[string]any{"name": "Belanja", "quantity": "1", "line_total": amount}},
	}, false)
	status(t, rec, 201, "")
	return decode[tx](t, rec)
}

func (w world) moveTo(t *testing.T, x tx, date string) tx {
	t.Helper()
	rec := w.e.req("PATCH", "/households/"+w.hid+"/transactions/"+x.ID, w.memberTok, map[string]any{"version": x.Version, "transaction_date": date}, false)
	status(t, rec, 200, "")
	return decode[tx](t, rec)
}

func (w world) targetsOf(t *testing.T, period string) ([]int64, string) {
	t.Helper()
	return targets(decode[detail](t, w.e.do("GET", "/households/"+w.hid+"/budgets/"+period, w.ownerTok, nil)))
}

// corrections counts transaction_correction revisions of a period, and those whose
// triggered_by is not want.
func (w world) corrections(t *testing.T, period string, want string) (n, otherAuthor int) {
	t.Helper()
	p, _ := calendar.ParsePeriod(period)
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*), count(*) FILTER (WHERE r.triggered_by IS DISTINCT FROM $3::uuid)
		FROM budgeting.weekly_allocation_revisions r
		JOIN budgeting.weekly_allocations a ON a.id = r.allocation_id
		JOIN budgeting.monthly_budgets b ON b.id = a.monthly_budget_id
		WHERE b.household_id = $1 AND b.period_year = $2 AND b.period_month = $4 AND r.reason = 'transaction_correction'`,
		w.hid, p.Year, want, int(p.Month)).Scan(&n, &otherAuthor); err != nil {
		t.Fatal(err)
	}
	return n, otherAuthor
}

// SRS-BUD-007, BR-007, AC-011-4 and golden vector TV-009 through HTTP and PostgreSQL:
// a backdated ledger change rebalances only the planned weeks of the current month,
// after the ledger commit, with the ledger actor as the revision author.
func TestBudgeting_CorrectionsRebalanceFuture(t *testing.T) {
	w := newWorld(t)
	e := w.e
	var memberID string
	if err := e.pool.QueryRow(context.Background(), `SELECT user_id FROM household.members WHERE household_id = $1 AND role = 'member'`, w.hid).Scan(&memberID); err != nil {
		t.Fatal(err)
	}
	// Setup of TV-004 (TV-001 → TV-003 first half), today 2027-01-20.
	for _, p := range []string{"2027-01", "2027-02", "2027-03"} {
		status(t, e.do("PUT", "/households/"+w.hid+"/budgets/"+p, w.ownerTok, map[string]any{"amount": 2_000_000}), 201, "")
	}
	mar, _ := w.targetsOf(t, "2027-03")
	e.clock.day("2027-02-03")
	w.record(t, "2027-02-03", 450_000)
	e.clock.day("2027-02-10")
	w.record(t, "2027-02-10", 550_000)
	e.clock.day("2027-02-16")
	w.record(t, "2027-02-16", 200_000) // current week: no correction (AC-016-4)
	e.clock.day("2027-02-17")
	if tg, st := w.targetsOf(t, "2027-02"); !eq(tg, []int64{500000, 516667, 500000, 500000}) || st != "cccp" {
		t.Fatalf("TV-004 setup: %v %s", tg, st)
	}
	jan, _ := w.targetsOf(t, "2027-01") // past and fully rolled over by this read
	if n, _ := w.corrections(t, "2027-02", memberID); n != 0 {
		t.Fatalf("current-week spending wrote %d corrections", n)
	}

	// TV-009: add 100.000 dated 2027-02-05 on 2027-02-17.
	x := w.record(t, "2027-02-05", 100_000)
	d := decode[detail](t, e.do("GET", "/households/"+w.hid+"/budgets/2027-02", w.memberTok, nil))
	if tg, st := targets(d); !eq(tg, []int64{500000, 516667, 500000, 400000}) || st != "cccp" || d.Segments[0].ActualAmount != 550_000 {
		t.Fatalf("TV-009: %v %s W1 actual %d", tg, st, d.Segments[0].ActualAmount)
	}
	if n, other := w.corrections(t, "2027-02", memberID); n != 1 || other != 0 {
		t.Fatalf("TV-009 revisions: %d corrections, %d without the ledger actor", n, other)
	}

	// The same event again (at-most-once retries, ADR-0006) changes nothing: idempotent.
	hid, _ := ids.Parse(w.hid)
	who, _ := ids.Parse(memberID)
	day, _ := calendar.ParseDate("2027-02-05")
	if err := e.bus.Publish(context.Background(), ledger.TransactionRecorded{HouseholdID: hid, Actor: who, Date: day}); err != nil {
		t.Fatal(err)
	}
	if n, _ := w.corrections(t, "2027-02", memberID); n != 1 {
		t.Fatalf("replayed event wrote a revision: %d", n)
	}

	steps := []struct {
		name string
		do   func()
		want int64 // W4 target; W1..W3 stay 500.000, 516.667, 500.000
		revs int
	}{
		{"edit: earlier week → current week", func() { x = w.moveTo(t, x, "2027-02-16") }, 500000, 2},
		{"edit: current week → earlier week", func() { x = w.moveTo(t, x, "2027-02-09") }, 400000, 3},
		{"edit: earlier week → earlier week (same total)", func() { x = w.moveTo(t, x, "2027-02-01") }, 400000, 3},
		{"delete a backdated expense", func() {
			status(t, e.req("DELETE", "/households/"+w.hid+"/transactions/"+x.ID, w.memberTok, nil, false), 204, "")
		}, 500000, 4},
		// W3 actual becomes 600.000 > its target: a rebalance would make W4 400.000.
		{"current-week expense moves no target", func() { w.record(t, "2027-02-17", 400_000) }, 500000, 4},
		{"expense in a past month", func() { w.record(t, "2027-01-05", 300_000) }, 500000, 4},
	}
	for _, s := range steps {
		s.do()
		tg, st := w.targetsOf(t, "2027-02")
		if !eq(tg, []int64{500000, 516667, 500000, s.want}) || st != "cccp" {
			t.Fatalf("%s: %v %s; want W4 %d", s.name, tg, st, s.want)
		}
		if n, other := w.corrections(t, "2027-02", memberID); n != s.revs || other != 0 {
			t.Fatalf("%s: %d corrections (%d by someone else); want %d", s.name, n, other, s.revs)
		}
	}

	// Past and future months never move (budget engine §4.3, §4.5).
	if tg, _ := w.targetsOf(t, "2027-01"); !eq(tg, jan) {
		t.Fatalf("January moved: %v → %v", jan, tg)
	}
	if tg, _ := w.targetsOf(t, "2027-03"); !eq(tg, mar) {
		t.Fatalf("March moved: %v → %v", mar, tg)
	}
	for _, p := range []string{"2027-01", "2027-03"} {
		if n, _ := w.corrections(t, p, memberID); n != 0 {
			t.Fatalf("%s got %d corrections", p, n)
		}
	}
}

// A ledger write never fails because of budgets (SRS-BUD-011): no budget, a month
// without a budget, and a household whose budgets exist only in other months.
func TestBudgeting_CorrectionWithoutBudget(t *testing.T) {
	w := newWorld(t)
	w.e.clock.day("2027-02-17")
	x := w.record(t, "2027-02-05", 100_000)
	x = w.moveTo(t, x, "2027-02-02")
	status(t, w.e.req("DELETE", "/households/"+w.hid+"/transactions/"+x.ID, w.memberTok, nil, false), 204, "")
	var n int
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM budgeting.monthly_budgets`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("budgets = %d, %v", n, err)
	}
}
