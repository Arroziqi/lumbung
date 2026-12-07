package reporting_test

import (
	"testing"
)

type periodFields struct {
	Period       string
	PeriodStart  string `json:"period_start"`
	PeriodEnd    string `json:"period_end"`
	IsTransition bool   `json:"is_transition"`
	Month        struct {
		BudgetAmount *int64 `json:"budget_amount"`
		ActualAmount int64  `json:"actual_amount"`
	}
	BudgetAmount *int64 `json:"budget_amount"`
	ActualAmount int64  `json:"actual_amount"`
	Pace         struct {
		DaysInMonth int `json:"days_in_month"`
		DaysElapsed int `json:"days_elapsed"`
	}
	Savings struct {
		SpendingAmount int64 `json:"spending_amount"`
	}
	Weeks []week
}

// SRS-PER-003, SRS-PER-005, AC-040-2, AC-040-4 through HTTP and PostgreSQL: with periods
// starting on the 25th (after a transition period 1–24 Nov), the dashboard, the period
// report and the weekly report use the household's periods; a week spanning two periods
// has one segment in each and its target is their sum.
func TestReporting_BudgetPeriods(t *testing.T) {
	w := newWorld(t)
	e := w.e
	base := "/households/" + w.hid
	get := func(path string) periodFields {
		t.Helper()
		rec := e.req("GET", base+path, w.member, nil, true)
		status(t, rec, 200, "")
		return decode[periodFields](t, rec)
	}

	e.clock.day("2026-10-10")
	status(t, e.req("PUT", base+"/budget-period", w.owner, map[string]any{"start_day": 25}, true), 200, "")
	e.clock.day("2026-11-22")
	for period, amount := range map[string]int{"2026-11-01": 2_400_000, "2026-11-25": 3_000_000, "2026-12-25": 3_100_000} {
		status(t, e.req("PUT", base+"/budgets/"+period, w.owner, map[string]any{"amount": amount}, true), 201, "")
	}
	w.spend(t, "Makan & Minum", "2026-11-21", "Beras", 50_000, "")
	e.clock.day("2026-12-09")
	w.spend(t, "Makan & Minum", "2026-12-02", "Sayur", 100_000, "")

	d := get("/dashboard")
	if d.Period != "2026-11-25" || d.PeriodStart != "2026-11-25" || d.PeriodEnd != "2026-12-24" || d.IsTransition ||
		v(d.Month.BudgetAmount) != 3_000_000 || d.Month.ActualAmount != 100_000 || d.Pace.DaysInMonth != 30 || d.Pace.DaysElapsed != 15 ||
		d.Savings.SpendingAmount != 100_000 {
		t.Fatalf("dashboard %+v", d)
	}
	d = get("/dashboard?date=2026-11-24")
	if d.Period != "2026-11-01" || !d.IsTransition || d.PeriodEnd != "2026-11-24" || v(d.Month.BudgetAmount) != 2_400_000 || d.Month.ActualAmount != 50_000 || d.Pace.DaysInMonth != 24 {
		t.Fatalf("transition dashboard %+v", d)
	}

	r := get("/reports/monthly?period=2026-11-25")
	if r.Period != "2026-11-25" || r.PeriodEnd != "2026-12-24" || v(r.BudgetAmount) != 3_000_000 || r.ActualAmount != 100_000 || len(r.Weeks) != 5 ||
		r.Weeks[0].WeekStart != "2026-11-25" || r.Weeks[4].WeekEnd != "2026-12-24" {
		t.Fatalf("period report %+v", r)
	}
	r = get("/reports/monthly?period=2026-11-01")
	if !r.IsTransition || r.PeriodEnd != "2026-11-24" || r.ActualAmount != 50_000 || len(r.Weeks) != 5 {
		t.Fatalf("transition report %+v", r)
	}
	r = get("/reports/monthly?period=2026-10")
	if r.Period != "2026-10" || r.IsTransition || r.PeriodEnd != "2026-10-31" {
		t.Fatalf("October %+v", r)
	}
	status(t, e.req("GET", base+"/reports/monthly?period=2026-12", w.member, nil, false), 422, "validation_failed")
	if body := e.req("GET", base+"/reports/monthly?period=2026-12-01", w.member, nil, false).Body.String(); !contains(body, "not_period_start") {
		t.Fatalf("not_period_start: %s", body)
	}

	// AC-040-4: the week of 21 Dec has Dec 21–24 of one period and Dec 25–27 of the next.
	rec := e.req("GET", base+"/reports/weekly?from=2026-12-21&to=2026-12-27", w.member, nil, true)
	status(t, rec, 200, "")
	wk := decode[struct{ Weeks []week }](t, rec).Weeks
	if len(wk) != 1 || len(wk[0].Segments) != 2 || wk[0].HasUntrackedSegments {
		t.Fatalf("week %+v", wk)
	}
	s := wk[0].Segments
	if s[0].Period != "2026-11-25" || s[0].SegmentStart != "2026-12-21" || s[1].Period != "2026-12-25" || s[1].SegmentStart != "2026-12-25" ||
		v(wk[0].TargetAmount) != v(s[0].TargetAmount)+v(s[1].TargetAmount) || v(s[1].TargetAmount) != 300_000 {
		t.Fatalf("segments %+v target %d", s, v(wk[0].TargetAmount))
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
