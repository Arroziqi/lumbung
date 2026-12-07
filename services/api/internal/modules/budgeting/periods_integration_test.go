package budgeting_test

import (
	"context"
	"strings"
	"testing"

	"lumbung/services/api/internal/platform/contracttest"
)

type periodRange struct {
	Period       string
	Start        string
	End          string
	DayCount     int  `json:"day_count"`
	IsTransition bool `json:"is_transition"`
}

type periodSettings struct {
	StartDay      int         `json:"start_day"`
	CurrentPeriod periodRange `json:"current_period"`
	PendingChange *struct {
		StartDay         int          `json:"start_day"`
		EffectiveFrom    string       `json:"effective_from"`
		TransitionPeriod *periodRange `json:"transition_period"`
		SuggestedAmount  *int64       `json:"suggested_amount"`
	} `json:"pending_change"`
}

// SRS-PER-002, AC-040-3: only the owner changes the start day; any member reads it.
func TestPeriods_Authorization(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/budget-period"
	list := "/households/" + w.hid + "/budget-periods?from=2026-12-01&to=2027-03-31"
	e.clock.day("2026-12-09")
	tests := []struct {
		who, token, method, path string
		body                     any
		want                     int
		code                     string
	}{
		{"owner reads the period", w.ownerTok, "GET", base, nil, 200, ""},
		{"member reads the period", w.memberTok, "GET", base, nil, 200, ""},
		{"non-member reads the period", w.strangers, "GET", base, nil, 404, "not_found"},
		{"anonymous reads the period", "", "GET", base, nil, 401, "unauthenticated"},
		{"member changes the start day (AC-040-3)", w.memberTok, "PUT", base, map[string]any{"start_day": 25}, 403, "forbidden"},
		{"non-member changes the start day", w.strangers, "PUT", base, map[string]any{"start_day": 25}, 404, "not_found"},
		{"anonymous changes the start day", "", "PUT", base, map[string]any{"start_day": 25}, 401, "unauthenticated"},
		{"owner changes the start day", w.ownerTok, "PUT", base, map[string]any{"start_day": 25}, 200, ""},
		{"start day 29", w.ownerTok, "PUT", base, map[string]any{"start_day": 29}, 422, "validation_failed"},
		{"start day 0", w.ownerTok, "PUT", base, map[string]any{"start_day": 0}, 422, "validation_failed"},
		{"no start day", w.ownerTok, "PUT", base, map[string]any{}, 422, "validation_failed"},
		{"member cancels", w.memberTok, "DELETE", base + "/pending-change", nil, 403, "forbidden"},
		{"non-member cancels", w.strangers, "DELETE", base + "/pending-change", nil, 404, "not_found"},
		{"anonymous cancels", "", "DELETE", base + "/pending-change", nil, 401, "unauthenticated"},
		{"owner cancels", w.ownerTok, "DELETE", base + "/pending-change", nil, 200, ""},
		{"owner lists periods", w.ownerTok, "GET", list, nil, 200, ""},
		{"member lists periods", w.memberTok, "GET", list, nil, 200, ""},
		{"non-member lists periods", w.strangers, "GET", list, nil, 404, "not_found"},
		{"anonymous lists periods", "", "GET", list, nil, 401, "unauthenticated"},
		{"periods without from", w.memberTok, "GET", "/households/" + w.hid + "/budget-periods?to=2027-03-31", nil, 422, "validation_failed"},
		{"periods to before from", w.memberTok, "GET", "/households/" + w.hid + "/budget-periods?from=2027-03-31&to=2027-03-01", nil, 422, "validation_failed"},
		{"periods over two years", w.memberTok, "GET", "/households/" + w.hid + "/budget-periods?from=2026-01-01&to=2028-01-03", nil, 422, "validation_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := e.do(tt.method, tt.path, tt.token, tt.body)
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, tt.method, tt.path, tt.who, rec.Code)
		})
	}
}

// US-040 through HTTP and PostgreSQL with TV-016, TV-017 and OQ-30: a change to 25
// leaves December as it is, announces the transition period with its suggested budget,
// refits a future January budget, and a change back before 1 January drops it all.
func TestPeriods_US040(t *testing.T) {
	w := newWorld(t)
	e := w.e
	bud, per := "/households/"+w.hid+"/budgets", "/households/"+w.hid+"/budget-period"
	ctx := context.Background()

	e.clock.day("2026-12-09")
	s := decode[periodSettings](t, e.do("GET", per, w.memberTok, nil))
	if s.StartDay != 1 || s.CurrentPeriod.Period != "2026-12" || s.CurrentPeriod.DayCount != 31 || s.PendingChange != nil {
		t.Fatalf("default = %+v (SRS-PER-001)", s)
	}
	status(t, e.do("PUT", bud+"/2026-12", w.ownerTok, map[string]any{"amount": 3_000_000}), 201, "")
	w.spend(t, "2026-12-02", 400_000)
	status(t, e.do("PUT", bud+"/2027-01", w.ownerTok, map[string]any{"amount": 3_000_000}), 201, "")
	decBefore := e.do("GET", bud+"/2026-12", w.memberTok, nil).Body.String()

	// AC-040-1, TV-016.
	s = decode[periodSettings](t, e.do("PUT", per, w.ownerTok, map[string]any{"start_day": 25}))
	pc := s.PendingChange
	if s.CurrentPeriod.Period != "2026-12" || pc == nil || pc.StartDay != 25 || pc.EffectiveFrom != "2027-01-01" || pc.TransitionPeriod == nil ||
		*pc.TransitionPeriod != (periodRange{Period: "2027-01-01", Start: "2027-01-01", End: "2027-01-24", DayCount: 24, IsTransition: true}) ||
		pc.SuggestedAmount == nil || *pc.SuggestedAmount != 2_400_000 {
		t.Fatalf("AC-040-1: %+v %+v", s, pc)
	}
	if got := e.do("GET", bud+"/2026-12", w.memberTok, nil).Body.String(); got != decBefore {
		t.Fatalf("AC-040-6: December changed\n%s\n%s", decBefore, got)
	}

	// OQ-30: the January budget keeps its amount over the transition period; YYYY-MM still
	// names a period that starts on the 1st.
	jan := decode[detail](t, e.do("GET", bud+"/2027-01", w.memberTok, nil))
	if tg, st := targets(jan); jan.Budget.Period != "2027-01-01" || jan.Budget.Amount != 3_000_000 || !eq(tg, []int64{375000, 875000, 875000, 875000}) || st != "pppp" {
		t.Fatalf("refit January: %+v %v %s", jan.Budget, tg, st)
	}
	var superseded int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.weekly_allocations WHERE monthly_budget_id = $1 AND superseded_at IS NOT NULL`, jan.Budget.ID).Scan(&superseded); err != nil {
		t.Fatal(err)
	}
	if superseded != 5 {
		t.Fatalf("superseded allocations = %d; want 5", superseded)
	}

	// The next regular period by its start date; other dates are not periods.
	next := decode[detail](t, e.do("PUT", bud+"/2027-01-25", w.ownerTok, map[string]any{"amount": 3_100_000}))
	if tg, _ := targets(next); next.Budget.Period != "2027-01-25" || !eq(tg, []int64{700000, 700000, 700000, 700000, 300000}) {
		t.Fatalf("25 Jan – 24 Feb: %+v %v", next.Budget, tg)
	}
	status(t, e.req("GET", bud+"/2027-01-10", w.memberTok, nil, false), 422, "validation_failed")
	if !strings.Contains(e.req("GET", bud+"/2027-01-10", w.memberTok, nil, false).Body.String(), "not_period_start") {
		t.Fatal("not_period_start")
	}
	status(t, e.req("GET", bud+"/2027-02", w.memberTok, nil, false), 422, "validation_failed")

	// AC-040-5, TV-017: back to 1 before 1 January.
	e.clock.day("2026-12-20")
	s = decode[periodSettings](t, e.do("PUT", per, w.ownerTok, map[string]any{"start_day": 1}))
	if s.StartDay != 1 || s.PendingChange != nil {
		t.Fatalf("AC-040-5: %+v", s)
	}
	jan = decode[detail](t, e.do("GET", bud+"/2027-01", w.memberTok, nil))
	if tg, _ := targets(jan); jan.Budget.Period != "2027-01" || len(tg) != 5 || jan.Budget.Amount != 3_000_000 {
		t.Fatalf("January refitted back: %+v %v", jan.Budget, tg)
	}
	status(t, e.req("GET", bud+"/2027-01-25", w.memberTok, nil, false), 422, "validation_failed")
	list := decode[struct{ Data []struct{ Period string } }](t, e.do("GET", bud+"?year=2027", w.memberTok, nil)).Data
	if len(list) != 1 || list[0].Period != "2027-01" {
		t.Fatalf("list 2027 = %+v (orphan hidden)", list)
	}

	// Cancel a pending change (S-22).
	status(t, e.do("PUT", per, w.ownerTok, map[string]any{"start_day": 25}), 200, "")
	s = decode[periodSettings](t, e.do("DELETE", per+"/pending-change", w.ownerTok, nil))
	if s.PendingChange != nil || s.StartDay != 1 {
		t.Fatalf("cancel: %+v", s)
	}

	// AC-040-2: the change takes effect; the transition period has its own budget and weeks.
	status(t, e.do("PUT", per, w.ownerTok, map[string]any{"start_day": 25}), 200, "")
	e.clock.day("2027-01-05")
	s = decode[periodSettings](t, e.do("GET", per, w.memberTok, nil))
	if s.StartDay != 25 || !s.CurrentPeriod.IsTransition || s.CurrentPeriod.End != "2027-01-24" || s.PendingChange != nil {
		t.Fatalf("AC-040-2: %+v", s)
	}
	jan = decode[detail](t, e.do("GET", bud+"/2027-01-01", w.memberTok, nil))
	if tg, st := targets(jan); !eq(tg, []int64{375000, 1000000, 1000000, 1000000}) || st != "ccpp" {
		t.Fatalf("transition budget (week 1 frozen, BR-008 rollover): %v %s", tg, st)
	}
	// A change now waits for the transition period to end (BR-033 rule 1).
	s = decode[periodSettings](t, e.do("PUT", per, w.ownerTok, map[string]any{"start_day": 1}))
	if s.PendingChange == nil || s.PendingChange.EffectiveFrom != "2027-01-25" || s.PendingChange.TransitionPeriod.End != "2027-01-31" {
		t.Fatalf("change during a transition: %+v", s.PendingChange)
	}
	ps := decode[struct{ Data []periodRange }](t, e.do("GET", "/households/"+w.hid+"/budget-periods?from=2026-12-15&to=2027-03-05", w.memberTok, nil)).Data
	wantPeriods := []periodRange{
		{Period: "2026-12", Start: "2026-12-01", End: "2026-12-31", DayCount: 31},
		{Period: "2027-01-01", Start: "2027-01-01", End: "2027-01-24", DayCount: 24, IsTransition: true},
		{Period: "2027-01-25", Start: "2027-01-25", End: "2027-01-31", DayCount: 7, IsTransition: true},
		{Period: "2027-02", Start: "2027-02-01", End: "2027-02-28", DayCount: 28},
		{Period: "2027-03", Start: "2027-03-01", End: "2027-03-31", DayCount: 31},
	}
	if len(ps) != len(wantPeriods) {
		t.Fatalf("periods %+v", ps)
	}
	for i := range wantPeriods {
		if ps[i] != wantPeriods[i] {
			t.Fatalf("period %d = %+v; want %+v", i, ps[i], wantPeriods[i])
		}
	}
	if s.PendingChange.SuggestedAmount == nil || *s.PendingChange.SuggestedAmount != 700_000 {
		t.Fatalf("suggested = %v; want 3.000.000 × 7 ÷ 30", s.PendingChange.SuggestedAmount)
	}

	// AC-040-6: December ends exactly as in a household that never changed its start day.
	twin := newWorld(t)
	twin.e.clock.day("2026-12-09")
	status(t, twin.e.do("PUT", "/households/"+twin.hid+"/budgets/2026-12", twin.ownerTok, map[string]any{"amount": 3_000_000}), 201, "")
	twin.spend(t, "2026-12-02", 400_000)
	twin.e.clock.day("2027-01-05")
	want := decode[detail](t, twin.e.do("GET", "/households/"+twin.hid+"/budgets/2026-12", twin.memberTok, nil))
	dec := decode[detail](t, e.do("GET", bud+"/2026-12", w.memberTok, nil))
	wt, ws := targets(want)
	if gt, gs := targets(dec); !eq(gt, wt) || gs != ws || dec.Budget.Period != "2026-12" || dec.Budget.CurrentRevision != 1 {
		t.Fatalf("AC-040-6: December %v %s; want %v %s", gt, gs, wt, ws)
	}
	var revs int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.monthly_budget_revisions r JOIN budgeting.monthly_budgets b ON b.id = r.monthly_budget_id
		WHERE b.household_id = $1 AND b.period_start = '2026-12-01'`, w.hid).Scan(&revs); err != nil || revs != 1 {
		t.Fatalf("December revisions = %d (%v)", revs, err)
	}
}
