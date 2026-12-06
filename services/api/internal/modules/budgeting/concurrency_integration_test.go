package budgeting_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// state is everything budgeting stored for one household, without IDs and timestamps,
// so two worlds can be compared row by row.
func (w world) state(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	var out []string
	rows, err := w.e.pool.Query(ctx, `
		SELECT EXTRACT(YEAR FROM b.period_start)::int, EXTRACT(MONTH FROM b.period_start)::int, b.amount, b.current_revision, r.revision_number, r.amount
		FROM budgeting.monthly_budgets b JOIN budgeting.monthly_budget_revisions r ON r.monthly_budget_id = b.id
		WHERE b.household_id = $1 ORDER BY 1, 2, 5`, w.hid)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var y, m, rev, n int
		var amt, ramt int64
		if err := rows.Scan(&y, &m, &amt, &rev, &n, &ramt); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("budget %d-%02d amount=%d current=%d | revision %d amount=%d", y, m, amt, rev, n, ramt))
	}
	rows.Close()
	rows, err = w.e.pool.Query(ctx, `
		SELECT a.segment_start::text, coalesce(a.target_amount, -1), a.status, a.revision_number,
		       r.revision_number, coalesce(r.target_amount, -1), r.reason
		FROM budgeting.weekly_allocations a JOIN budgeting.weekly_allocation_revisions r ON r.allocation_id = a.id
		WHERE a.household_id = $1 ORDER BY 1, 5`, w.hid)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var start, status, reason string
		var target, rtarget int64
		var rev, n int
		if err := rows.Scan(&start, &target, &status, &rev, &n, &rtarget, &reason); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("segment %s target=%d %s current=%d | revision %d target=%d %s", start, target, status, rev, n, rtarget, reason))
	}
	rows.Close()
	return strings.Join(out, "\n")
}

// concurrently runs every request at once (after a common start signal) and returns the
// status codes in request order.
func concurrently(w world, reqs []func() int) []int {
	codes := make([]int, len(reqs))
	var start, done sync.WaitGroup
	start.Add(1)
	for i, r := range reqs {
		done.Add(1)
		go func() {
			defer done.Done()
			start.Wait()
			codes[i] = r()
		}()
	}
	start.Done()
	done.Wait()
	return codes
}

// Testing strategy §5: two concurrent budget changes → the final allocations equal one
// sequential order of the same changes, and revision numbers are not duplicated
// (SRS-BUD-010, BR-008, budget engine §4.5).
func TestBudgeting_ConcurrentChanges(t *testing.T) {
	amounts := []int64{2_400_000, 1_800_000, 2_100_000}
	setup := func(t *testing.T) world {
		w := newWorld(t)
		w.e.clock.day("2027-02-03")
		status(t, w.e.do("PUT", "/households/"+w.hid+"/budgets/2027-02", w.ownerTok, map[string]any{"amount": 2_000_000}), 201, "")
		w.spend(t, "2027-02-03", 450_000)
		w.e.clock.day("2027-02-10")
		w.spend(t, "2027-02-10", 300_000)
		return w
	}
	for round := range 3 {
		t.Run(fmt.Sprint("round ", round), func(t *testing.T) {
			w := setup(t)
			path := "/households/" + w.hid + "/budgets/2027-02"
			var reqs []func() int
			for _, a := range amounts {
				reqs = append(reqs, func() int {
					return w.e.req("PUT", path, w.ownerTok, map[string]any{"amount": a}, false).Code
				})
			}
			if codes := concurrently(w, reqs); slices.ContainsFunc(codes, func(c int) bool { return c != 200 }) {
				t.Fatalf("codes = %v; want all 200", codes)
			}

			// The order the database serialized them in is the revision order.
			var order []int64
			rows, err := w.e.pool.Query(context.Background(), `SELECT r.amount FROM budgeting.monthly_budget_revisions r
				JOIN budgeting.monthly_budgets b ON b.id = r.monthly_budget_id WHERE b.household_id = $1 ORDER BY r.revision_number`, w.hid)
			if err != nil {
				t.Fatal(err)
			}
			for rows.Next() {
				var a int64
				_ = rows.Scan(&a)
				order = append(order, a)
			}
			rows.Close()
			if len(order) != 1+len(amounts) {
				t.Fatalf("budget revisions = %v; want one per change", order)
			}

			ref := setup(t)
			for _, a := range order[1:] {
				status(t, ref.e.do("PUT", "/households/"+ref.hid+"/budgets/2027-02", ref.ownerTok, map[string]any{"amount": a}), 200, "")
			}
			if got, want := w.state(t), ref.state(t); got != want {
				t.Fatalf("concurrent changes differ from the sequential order %v\n--- concurrent\n%s\n--- sequential\n%s", order[1:], got, want)
			}
		})
	}
}

// Testing strategy §5: concurrent reconcile calls (reads after weeks have passed) →
// identical results and no duplicate rollover revisions (budget engine §4.5, ADR-0007).
func TestBudgeting_ConcurrentReconcile(t *testing.T) {
	setup := func(t *testing.T) world {
		w := newWorld(t)
		w.e.clock.day("2027-02-03")
		status(t, w.e.do("PUT", "/households/"+w.hid+"/budgets/2027-02", w.ownerTok, map[string]any{"amount": 2_000_000}), 201, "")
		w.spend(t, "2027-02-03", 450_000)
		w.e.clock.day("2027-02-09") // no read in between: the rollovers wait for the next reconcile
		w.spend(t, "2027-02-09", 700_000)
		w.e.clock.day("2027-02-16")
		w.spend(t, "2027-02-16", 100_000)
		w.e.clock.day("2027-02-24") // three weeks to roll over at once
		return w
	}
	for round := range 3 {
		t.Run(fmt.Sprint("round ", round), func(t *testing.T) {
			w := setup(t)
			base := "/households/" + w.hid + "/budgets"
			bodies := make([]string, 24)
			var reqs []func() int
			for i := range bodies {
				path := base + "/2027-02"
				if i%2 == 1 {
					path = base + "?year=2027" // listBudgets reconciles every budget it returns
				}
				reqs = append(reqs, func() int {
					rec := w.e.req("GET", path, w.memberTok, nil, false)
					if i%2 == 0 {
						bodies[i] = rec.Body.String()
					}
					return rec.Code
				})
			}
			if codes := concurrently(w, reqs); slices.ContainsFunc(codes, func(c int) bool { return c != 200 }) {
				t.Fatalf("codes = %v; want all 200", codes)
			}
			for i := 2; i < len(bodies); i += 2 {
				if bodies[i] != bodies[0] {
					t.Fatalf("reads differ:\n%s\n%s", bodies[0], bodies[i])
				}
			}

			ref := setup(t)
			status(t, ref.e.do("GET", "/households/"+ref.hid+"/budgets/2027-02", ref.memberTok, nil), 200, "")
			if got, want := w.state(t), ref.state(t); got != want {
				t.Fatalf("concurrent reconciles differ from one reconcile\n--- concurrent\n%s\n--- one\n%s", got, want)
			}
			var rollovers int
			_ = w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM budgeting.weekly_allocation_revisions r
				JOIN budgeting.weekly_allocations a ON a.id = r.allocation_id WHERE a.household_id = $1 AND r.reason = 'week_rollover'`, w.hid).Scan(&rollovers)
			if rollovers == 0 {
				t.Fatal("expected rollover revisions; the scenario does not exercise reconcile")
			}
		})
	}
}
