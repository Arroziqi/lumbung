package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

func TestGetMonthlyReport(t *testing.T) {
	dash, sp, _, bud, a := setup("2026-11-18T03:00:00Z")
	uc := GetMonthlyReport(dash)
	nov := calendar.Period{Year: 2026, Month: time.November}
	target := money.IDR(200)
	bud.have[nov] = domain.Budget{Period: nov, Amount: 1_000, Segments: []domain.Segment{{Segment: calendar.Segments(nov)[2], Period: nov, Target: &target}}}
	r, err := uc.Execute(context.Background(), a, "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	if sp.from != date("2026-11-01") || sp.to != date("2026-11-30") || sp.catRange != [2]calendar.Date{date("2026-11-01"), date("2026-11-30")} || sp.topLimit != 10 {
		t.Fatalf("ranges %s..%s %v limit %d", sp.from, sp.to, sp.catRange, sp.topLimit)
	}
	// The whole month counts (the 30th too); remaining and utilization from the budget.
	if r.Month.Actual != 475 || *r.Month.Remaining != 525 || *r.Month.Utilization != 475 || len(r.Weeks) != 6 || len(r.TopItems) != 1 {
		t.Fatalf("report %+v", r)
	}
	if *r.Weeks[2].Target != 200 || r.Weeks[2].Actual != 70 || r.Weeks[1].Target != nil {
		t.Fatalf("weeks %+v / %+v", r.Weeks[2], r.Weeks[1])
	}
	// SRS-PRC-004: price changes of the month, in ledger's order
	sp.changes = []PriceChange{{Name: "Le Mineral", Unit: "pcs", Previous: 25000, Current: 26000, Change: 1000}}
	r, err = uc.Execute(context.Background(), a, "2026-11")
	if err != nil || len(r.PriceChanges) != 1 || sp.priceRange != [2]calendar.Date{date("2026-11-01"), date("2026-11-30")} {
		t.Fatalf("price changes %+v %v %v", r.PriceChanges, sp.priceRange, err)
	}
	sp.changes = nil

	// No budget for the period.
	r, err = uc.Execute(context.Background(), a, "2026-10")
	if err != nil || r.Month.Budget != nil || r.Weeks[0].Target != nil {
		t.Fatalf("no budget: %+v %v", r.Month, err)
	}
	for _, bad := range []string{"", "2026-13", "1999-12", "2026-1"} {
		var e *apperr.Error
		if _, err := uc.Execute(context.Background(), a, bad); !errors.As(err, &e) || e.Fields[0].Code != "invalid_format" {
			t.Errorf("%q: %v", bad, err)
		}
	}
	boom := errors.New("boom")
	bud.err = boom
	if _, err := uc.Execute(context.Background(), a, "2026-11"); !errors.Is(err, boom) {
		t.Fatalf("budget error: %v", err)
	}
	bud.err, sp.err = nil, boom
	if _, err := uc.Execute(context.Background(), a, "2026-11"); !errors.Is(err, boom) {
		t.Fatalf("spending error: %v", err)
	}
}
