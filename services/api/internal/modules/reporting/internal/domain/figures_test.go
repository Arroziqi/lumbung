package domain

import (
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

func d(s string) calendar.Date {
	v, err := calendar.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return v
}

func idr(v int64) *money.IDR { x := money.IDR(v); return &x }

// table returns Actuals over a map of day → amount.
func table(days map[string]int64) Actuals {
	return func(from, to calendar.Date) money.IDR {
		var sum money.IDR
		for k, v := range days {
			if day := d(k); !day.Before(from) && !day.After(to) {
				sum += money.IDR(v)
			}
		}
		return sum
	}
}

func tenths(p *Tenths) any {
	if p == nil {
		return nil
	}
	return int64(*p)
}

func TestPercent_RoundsHalfAwayFromZero_SRS_RPT_004(t *testing.T) {
	tests := []struct {
		num, den int64
		want     any
	}{
		{-50_000, 500_000, int64(-100)}, // AC-019-3: −10,0%
		{1, 16, int64(63)},              // 6.25% → 6.3
		{-1, 16, int64(-63)},            // −6.25% → −6.3
		{1, 3, int64(333)},
		{2, 3, int64(667)},
		{1_845_000, 2_000_000, int64(923)}, // 92.25% → 92.3 (AC-018-4)
		{5, 0, nil},                        // AC-019-2: previous 0 → "—"
		{1_000_000_000_000_000, 3, int64(333_333_333_333_333_333)},
	}
	for _, tt := range tests {
		if got := tenths(Percent(money.IDR(tt.num), money.IDR(tt.den))); got != tt.want {
			t.Errorf("Percent(%d, %d) = %v; want %v", tt.num, tt.den, got, tt.want)
		}
	}
}

func TestWeekChange_AC_019(t *testing.T) {
	c := WeekChange(450_000, 500_000)
	if c.Amount != -50_000 || tenths(c.Percent) != int64(-100) {
		t.Fatalf("AC-019-3: %+v", c)
	}
	if c := WeekChange(120_000, 0); c.Amount != 120_000 || c.Percent != nil {
		t.Fatalf("AC-019-2: %+v", c)
	}
	if c := WeekChange(600, 400); c.Amount != 200 || tenths(c.Percent) != int64(500) {
		t.Fatalf("up: %+v", c)
	}
}

func TestMonthFigures(t *testing.T) {
	m := MonthFigures(idr(2_000_000), 1_845_000)
	if *m.Remaining != 155_000 || tenths(m.Utilization) != int64(923) || m.Over {
		t.Fatalf("under: %+v", m)
	}
	m = MonthFigures(idr(1_000_000), 1_250_000) // AC-018-3: negative remaining
	if *m.Remaining != -250_000 || tenths(m.Utilization) != int64(1250) || !m.Over {
		t.Fatalf("over: %+v", m)
	}
	m = MonthFigures(nil, 300_000) // AC-018-2: no budget
	if m.Budget != nil || m.Remaining != nil || m.Utilization != nil || m.Over || m.Actual != 300_000 {
		t.Fatalf("no budget: %+v", m)
	}
	m = MonthFigures(idr(0), 10) // budget 0: utilization null, every rupiah is over
	if m.Utilization != nil || !m.Over || *m.Remaining != -10 {
		t.Fatalf("zero budget: %+v", m)
	}
}

func TestBreakdown_SRS_RPT_005(t *testing.T) {
	rows := []Share[string]{{Category: "Makan", Amount: 200}, {Category: "Dapur", Amount: 100}, {Category: "Hiburan", Amount: 0}}
	got := Breakdown(rows, 300)
	if len(got) != 2 || got[0].Category != "Makan" || got[0].Percent != 667 || got[1].Percent != 333 {
		t.Fatalf("got %+v", got)
	}
	var sum money.IDR
	for _, r := range got {
		sum += r.Amount
	}
	if sum != 300 { // AC-020-3: category totals sum to the period actual
		t.Fatalf("Σ = %d", sum)
	}
	if got := Breakdown[string](nil, 0); len(got) != 0 {
		t.Fatalf("empty: %+v", got)
	}
}

// AC-018-4: budget Rp2.000.000, 25 of 30 days, Rp1.845.000 spent → Rp178.333 above plan.
func TestMonthPace_AC_018_4(t *testing.T) {
	p := PeriodPace(calendar.Month(2026, time.November), d("2026-11-25"), idr(2_000_000), table(map[string]int64{"2026-11-03": 845_000, "2026-11-25": 1_000_000, "2026-11-26": 7, "2026-10-31": 9}))
	if p.DaysInMonth != 30 || p.DaysElapsed != 25 || p.ActualToDate != 1_845_000 {
		t.Fatalf("pace: %+v", p)
	}
	if *p.PlannedToDate != 1_666_667 || *p.Difference != 178_333 {
		t.Fatalf("planned %d, difference %d", *p.PlannedToDate, *p.Difference)
	}
	if len(p.Days) != 30 || *p.Days[0].Cumulative != 0 || *p.Days[0].Planned != 66_667 || *p.Days[2].Cumulative != 845_000 {
		t.Fatalf("days: %+v %+v", p.Days[0], p.Days[2])
	}
	if p.Days[24].Cumulative == nil || p.Days[25].Cumulative != nil || *p.Days[29].Planned != 2_000_000 {
		t.Fatalf("after as-of: %+v %+v", p.Days[24], p.Days[25])
	}
}

func TestMonthPace_NoBudget(t *testing.T) {
	p := PeriodPace(calendar.Month(2027, time.February), d("2027-02-28"), nil, table(map[string]int64{"2027-02-01": 5}))
	if p.DaysInMonth != 28 || p.DaysElapsed != 28 || p.PlannedToDate != nil || p.Difference != nil || p.ActualToDate != 5 {
		t.Fatalf("pace: %+v", p)
	}
	for _, day := range p.Days {
		if day.Planned != nil || day.Cumulative == nil {
			t.Fatalf("day %+v", day)
		}
	}
}

func budget(p calendar.Period, amount int64, targets []*money.IDR, today calendar.Date) Budget {
	b := Budget{Period: p, Amount: money.IDR(amount)}
	for i, s := range calendar.Segments(p) {
		b.Segments = append(b.Segments, Segment{Segment: s, Period: p, Target: targets[i], Status: Status(s.Start, s.End, today)})
	}
	return b
}

// Budget engine §5 and AC-016-5 / TV-007: the week of 30 Nov – 6 Dec 2026 sums the
// November and December segments; actual covers the whole week.
func TestWeekView_AcrossTwoMonths(t *testing.T) {
	today := d("2026-12-02")
	nov := budget(calendar.Month(2026, time.November), 3_000_000, []*money.IDR{idr(100_000), idr(700_000), idr(700_000), idr(700_000), idr(700_000), idr(100_000)}, today)
	dec := budget(calendar.Month(2026, time.December), 3_100_000, []*money.IDR{idr(600_000), idr(700_000), idr(700_000), idr(700_000), idr(400_000)}, today)
	spent := table(map[string]int64{"2026-11-29": 1, "2026-11-30": 50_000, "2026-12-01": 600_000, "2026-12-06": 160_000, "2026-12-07": 3})
	w := WeekView(d("2026-11-30"), []Budget{nov, dec}, today, spent)
	if *w.Target != 700_000 || w.Actual != 810_000 || *w.Difference != -110_000 || *w.Remaining != 0 || !w.Over {
		t.Fatalf("figures: target %v actual %d diff %v rem %v over %v", *w.Target, w.Actual, *w.Difference, *w.Remaining, w.Over)
	}
	if w.Untracked || w.Status != "current" || len(w.Segments) != 2 || w.Segments[0].Actual != 50_000 || w.Segments[1].Actual != 760_000 {
		t.Fatalf("week: %+v", w)
	}
	if !w.Start.Equal(d("2026-11-30")) || !w.End.Equal(d("2026-12-06")) {
		t.Fatalf("range %s..%s", w.Start, w.End)
	}

	// December without a budget: only the November day has a target; untracked.
	w = WeekView(d("2026-11-30"), []Budget{nov}, today, spent)
	if *w.Target != 100_000 || !w.Untracked || len(w.Segments) != 1 {
		t.Fatalf("one month: %+v", w)
	}
	// No budget at all (AC-018-2): spending only.
	w = WeekView(d("2026-11-30"), nil, today, spent)
	if w.Target != nil || w.Difference != nil || w.Remaining != nil || w.Over || !w.Untracked || w.Actual != 810_000 {
		t.Fatalf("no budget: %+v", w)
	}
}

// Budget engine §5 (OQ-13 resolved b): BR-005 on the whole week, so the week containing
// today is current even while its December part has not started.
func TestWeekView_StatusOfTheWholeWeek_OQ13(t *testing.T) {
	for _, tt := range []struct{ today, want string }{
		{"2026-11-30", "current"}, // OQ-13: the 1–6 Dec segment has not started, the week has
		{"2026-12-01", "current"},
		{"2026-12-06", "current"},
		{"2026-12-07", "closed"},
		{"2026-11-29", "planned"},
	} {
		if got := WeekView(d("2026-11-30"), nil, d(tt.today), table(nil)).Status; got != tt.want {
			t.Errorf("today %s: status %s; want %s", tt.today, got, tt.want)
		}
	}
	if got := WeekView(d("2026-11-16"), nil, d("2026-11-18"), table(nil)).Status; got != "current" {
		t.Errorf("inside one month: %s", got)
	}
}

// An untracked segment (ended before the budget existed) contributes no target.
func TestWeekView_UntrackedSegment(t *testing.T) {
	today := d("2026-11-18")
	nov := budget(calendar.Month(2026, time.November), 1_000_000, []*money.IDR{nil, nil, nil, idr(250_000), idr(250_000), idr(500_000)}, today)
	w := WeekView(d("2026-11-09"), []Budget{nov}, today, table(map[string]int64{"2026-11-10": 40}))
	if w.Target != nil || !w.Untracked || w.Status != "closed" || w.Actual != 40 || len(w.Segments) != 1 {
		t.Fatalf("untracked: %+v", w)
	}
	w = WeekView(d("2026-11-16"), []Budget{nov}, today, table(map[string]int64{"2026-11-17": 100_000}))
	if *w.Target != 250_000 || *w.Remaining != 150_000 || *w.Difference != 150_000 || w.Over || w.Untracked || w.Status != "current" {
		t.Fatalf("tracked: %+v", w)
	}
}

// US-019 / SRS-RPT-002, 004: weeks oldest first, each compared with the week before
// (the first with the week before the range); totals over the weeks.
func TestWeekly_AC_019(t *testing.T) {
	today := d("2026-11-18")
	nov := budget(calendar.Month(2026, time.November), 3_000_000, []*money.IDR{nil, nil, nil, idr(500_000), idr(500_000), idr(100_000)}, today)
	spent := table(map[string]int64{"2026-11-01": 7, "2026-11-04": 500_000, "2026-11-11": 0, "2026-11-17": 450_000})
	r := Weekly(d("2026-11-05"), d("2026-11-30"), []Budget{nov}, today, spent)
	if !r.From.Equal(d("2026-11-02")) || !r.To.Equal(d("2026-12-06")) || len(r.Weeks) != 5 {
		t.Fatalf("range %s..%s, %d weeks", r.From, r.To, len(r.Weeks))
	}
	w := r.Weeks
	if w[0].Actual != 500_000 || w[0].Change.Amount != 499_993 || tenths(w[0].Change.Percent) != int64(71_427_571) {
		t.Fatalf("first week vs the week before the range: %+v", w[0])
	}
	if w[1].Actual != 0 || w[1].Change.Amount != -500_000 || tenths(w[1].Change.Percent) != int64(-1000) {
		t.Fatalf("week 2: %+v", w[1].Change)
	}
	if w[2].Actual != 450_000 || w[2].Change.Percent != nil { // AC-019-2: previous week 0 → "—"
		t.Fatalf("AC-019-2: %+v", w[2].Change)
	}
	if w[1].Target != nil || !w[1].Untracked || *w[2].Target != 500_000 || *w[2].Difference != 50_000 || w[2].Status != "current" || w[3].Status != "planned" {
		t.Fatalf("weeks: %+v / %+v", w[1].Week, w[2].Week)
	}
	if *w[4].Target != 100_000 || !w[4].Untracked { // 30 Nov – 6 Dec: December has no budget
		t.Fatalf("split week: %+v", w[4].Week)
	}
	if r.TotalActual != 950_000 || *r.TotalTarget != 1_100_000 {
		t.Fatalf("totals %d %v", r.TotalActual, *r.TotalTarget)
	}
	// AC-019-3: this week 450.000, previous 500.000 → −50.000 (−10,0%).
	r = Weekly(d("2026-11-16"), d("2026-11-22"), nil, today, table(map[string]int64{"2026-11-10": 500_000, "2026-11-20": 450_000}))
	if len(r.Weeks) != 1 || r.Weeks[0].Change.Amount != -50_000 || tenths(r.Weeks[0].Change.Percent) != int64(-100) || r.TotalTarget != nil {
		t.Fatalf("AC-019-3: %+v", r)
	}
}

// US-020 / US-021: one entry per segment of the month, with the budget's (frozen) targets.
func TestMonthWeeks(t *testing.T) {
	p := calendar.Month(2026, time.November)
	today := d("2026-11-18")
	b := budget(p, 1_000_000, []*money.IDR{nil, idr(300_000), idr(250_000), idr(250_000), idr(150_000), idr(50_000)}, today)
	spent := table(map[string]int64{"2026-10-31": 9, "2026-11-01": 20_000, "2026-11-03": 350_000, "2026-11-17": 100_000, "2026-12-01": 9})
	ws := MonthWeeks(p, &b, today, spent)
	if len(ws) != 6 || !ws[0].Start.Equal(d("2026-11-01")) || !ws[0].End.Equal(d("2026-11-01")) || !ws[5].End.Equal(d("2026-11-30")) {
		t.Fatalf("segments: %+v", ws)
	}
	if ws[0].Target != nil || !ws[0].Untracked || ws[0].Actual != 20_000 || ws[0].Status != "closed" {
		t.Fatalf("untracked first day: %+v", ws[0])
	}
	if *ws[1].Target != 300_000 || ws[1].Actual != 350_000 || !ws[1].Over || *ws[1].Difference != -50_000 || *ws[1].Remaining != 0 {
		t.Fatalf("over target: %+v", ws[1])
	}
	if ws[3].Status != "current" || ws[4].Status != "planned" || *ws[3].Remaining != 150_000 || len(ws[3].Segments) != 1 {
		t.Fatalf("statuses: %+v %+v", ws[3], ws[4])
	}
	// No budget: every segment untracked, spending still counted.
	ws = MonthWeeks(p, nil, today, spent)
	if ws[1].Target != nil || !ws[1].Untracked || ws[1].Actual != 350_000 {
		t.Fatalf("no budget: %+v", ws[1])
	}
}
