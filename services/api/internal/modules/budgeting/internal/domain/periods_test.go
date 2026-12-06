package domain

import (
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

func rng(from, to string) calendar.Period { return calendar.Period{Start: day(from), End: day(to)} }

func segDays(p calendar.Period) []int {
	var out []int
	for _, s := range calendar.Segments(p) {
		out = append(out, s.Days)
	}
	return out
}

func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// start25 is a household whose periods start on the 25th since before November 2026.
func start25() Timeline {
	return NewTimeline([]PeriodChange{{EffectiveFrom: day("2026-01-25"), StartDay: 25, TransitionEnd: nil}})
}

// TV-013 (BR-032): start day 25 → 25 Nov – 24 Des 2026 has segments [5,7,7,7,4].
func TestTV013_Segments(t *testing.T) {
	t.Parallel()
	p := start25().PeriodOf(day("2026-12-09"))
	if p != rng("2026-11-25", "2026-12-24") {
		t.Fatalf("period = %+v", p)
	}
	segs := calendar.Segments(p)
	if got := segDays(p); !sameInts(got, []int{5, 7, 7, 7, 4}) || p.Days() != 30 {
		t.Fatalf("segments %v, days %d", got, p.Days())
	}
	wantStarts := []string{"2026-11-25", "2026-11-30", "2026-12-07", "2026-12-14", "2026-12-21"}
	for i, s := range segs {
		if s.Start.String() != wantStarts[i] {
			t.Errorf("segment %d starts %s; want %s", i, s.Start, wantStarts[i])
		}
	}
	if p.String() != "2026-11-25" || p.Key() != "2026-11-25" {
		t.Fatalf("String %q Key %q", p.String(), p.Key())
	}
}

// TV-014 (BR-006, BR-009): a future 30-day period, 3.000.000 and 2.000.000.
func TestTV014_InitialAllocation(t *testing.T) {
	t.Parallel()
	p := rng("2026-11-25", "2026-12-24")
	a, _ := InitialAllocation(p, 3_000_000, day("2026-11-20"), spending{}.actual)
	expect(t, "TV-014a", a, []int64{500000, 700000, 700000, 700000, 400000}, "ppppp")
	b, _ := InitialAllocation(p, 2_000_000, day("2026-11-20"), spending{}.actual)
	expect(t, "TV-014b", b, []int64{333333, 466667, 466667, 466667, 266666}, "ppppp")
}

// TV-015 (BR-005): the week of 2026-12-21 spans two periods; its target is the sum of
// its segments.
func TestTV015_WeekAcrossPeriods(t *testing.T) {
	t.Parallel()
	tl := start25()
	first := tl.PeriodOf(day("2026-12-21"))
	next := tl.PeriodOf(day("2026-12-25"))
	if next != rng("2026-12-25", "2027-01-24") || !sameInts(segDays(next), []int{3, 7, 7, 7, 7}) {
		t.Fatalf("next period %+v %v", next, segDays(next))
	}
	a, _ := InitialAllocation(first, 3_000_000, day("2026-11-20"), spending{}.actual)
	b, _ := InitialAllocation(next, 3_100_000, day("2026-11-20"), spending{}.actual)
	expect(t, "TV-015 next", b, []int64{300000, 700000, 700000, 700000, 700000}, "ppppp")
	week := calendar.MondayOnOrBefore(day("2026-12-21"))
	var sum money.IDR
	for _, bud := range []Budget{a, b} {
		for _, s := range bud.Segments {
			if s.WeekStart == week {
				sum += *s.Target
			}
		}
	}
	if sum != 700_000 {
		t.Fatalf("week target = %d; want 700000 (400.000 + 300.000)", sum)
	}
	if ps := tl.Periods(week, week.AddDays(6)); len(ps) != 2 || ps[0] != first || ps[1] != next {
		t.Fatalf("periods of the week = %+v", ps)
	}
}

// TV-016 (BR-033): start day 1, on 2026-12-09 change to 25.
func TestTV016_ChangeTo25(t *testing.T) {
	t.Parallel()
	before := NewTimeline(nil)
	tl, c := before.ChangeStartDay(day("2026-12-09"), 25)
	if c == nil || c.EffectiveFrom != day("2027-01-01") || c.TransitionEnd == nil || *c.TransitionEnd != day("2027-01-24") {
		t.Fatalf("change = %+v", c)
	}
	if p := tl.PeriodOf(day("2026-12-31")); p != calendar.Month(2026, 12) {
		t.Fatalf("December changed: %+v", p)
	}
	tp := tl.PeriodOf(day("2027-01-05"))
	if tp != rng("2027-01-01", "2027-01-24") || !tl.IsTransition(tp) || !sameInts(segDays(tp), []int{3, 7, 7, 7}) {
		t.Fatalf("transition %+v %v", tp, segDays(tp))
	}
	if got := SuggestedBudget(3_000_000, tp.Days()); got != 2_400_000 {
		t.Fatalf("suggested = %d", got)
	}
	b, _ := InitialAllocation(tp, 2_400_000, day("2026-12-09"), spending{}.actual)
	expect(t, "TV-016", b, []int64{300000, 700000, 700000, 700000}, "pppp")
	if p := tl.PeriodOf(day("2027-02-01")); p != rng("2027-01-25", "2027-02-24") {
		t.Fatalf("next period %+v", p)
	}
	if pc, ok := tl.Pending(day("2026-12-09")); !ok || pc.StartDay != 25 {
		t.Fatalf("pending = %+v %v", pc, ok)
	}
	if _, ok := tl.Pending(day("2027-01-01")); ok {
		t.Fatal("still pending after it took effect")
	}
}

// TV-017 (BR-033 rule 4): back to 1 before the change takes effect.
func TestTV017_ChangeBack(t *testing.T) {
	t.Parallel()
	tl, _ := NewTimeline(nil).ChangeStartDay(day("2026-12-09"), 25)
	tl, c := tl.ChangeStartDay(day("2026-12-20"), 1)
	if c != nil || len(tl.Changes) != 0 {
		t.Fatalf("change = %+v, changes %+v", c, tl.Changes)
	}
	if p := tl.PeriodOf(day("2027-01-05")); p != calendar.Month(2027, 1) || tl.IsTransition(p) {
		t.Fatalf("January = %+v", p)
	}
	if _, ok := tl.Pending(day("2026-12-20")); ok {
		t.Fatal("a change is still pending")
	}
}

// TV-018 (BR-033): start day 25, on 2026-12-09 change to 1.
func TestTV018_ChangeTo1(t *testing.T) {
	t.Parallel()
	tl, c := start25().ChangeStartDay(day("2026-12-09"), 1)
	if c == nil || c.EffectiveFrom != day("2026-12-25") || *c.TransitionEnd != day("2026-12-31") {
		t.Fatalf("change = %+v", c)
	}
	if p := tl.PeriodOf(day("2026-12-24")); p != rng("2026-11-25", "2026-12-24") {
		t.Fatalf("current period changed: %+v", p)
	}
	tp := tl.PeriodOf(day("2026-12-25"))
	if tp != rng("2026-12-25", "2026-12-31") || !sameInts(segDays(tp), []int{3, 4}) {
		t.Fatalf("transition %+v %v", tp, segDays(tp))
	}
	if got := SuggestedBudget(3_000_000, tp.Days()); got != 700_000 {
		t.Fatalf("suggested = %d", got)
	}
	b, _ := InitialAllocation(tp, 700_000, day("2026-12-09"), spending{}.actual)
	expect(t, "TV-018", b, []int64{300000, 400000}, "pp")
	if p := tl.PeriodOf(day("2027-01-10")); p != calendar.Month(2027, 1) || p.String() != "2027-01" {
		t.Fatalf("next period %+v", p)
	}
}

// BR-033 rule 2: no transition period when the next period already starts on the new day.
func TestChangeStartDay_NoTransition(t *testing.T) {
	t.Parallel()
	if _, c := start25().ChangeStartDay(day("2026-12-09"), 25); c != nil {
		t.Fatalf("same day created %+v", c)
	}
	// A change made during a transition period takes effect after it.
	tl, _ := NewTimeline(nil).ChangeStartDay(day("2026-12-09"), 25)
	tl, c := tl.ChangeStartDay(day("2027-01-10"), 10)
	if c == nil || c.EffectiveFrom != day("2027-01-25") || *c.TransitionEnd != day("2027-02-09") {
		t.Fatalf("change in a transition = %+v", c)
	}
	if p := tl.PeriodOf(day("2027-01-10")); p != rng("2027-01-01", "2027-01-24") {
		t.Fatalf("running transition changed: %+v", p)
	}
	if p := tl.PeriodOf(day("2027-02-15")); p != rng("2027-02-10", "2027-03-09") {
		t.Fatalf("after = %+v", p)
	}
}

// BR-032 rule 3: every date belongs to exactly one period; periods are contiguous.
func TestTimeline_Contiguous(t *testing.T) {
	t.Parallel()
	tl, _ := NewTimeline(nil).ChangeStartDay(day("2026-12-09"), 25)
	tl, _ = tl.ChangeStartDay(day("2027-03-01"), 1)
	tl, _ = tl.ChangeStartDay(day("2027-06-03"), 28)
	ps := tl.Periods(day("2026-10-01"), day("2028-12-31"))
	for i, p := range ps {
		if p.Days() < 1 || p.Days() > 31 {
			t.Fatalf("period %+v has %d days", p, p.Days())
		}
		if i > 0 && ps[i-1].End.AddDays(1) != p.Start {
			t.Fatalf("gap between %+v and %+v", ps[i-1], p)
		}
		for d := p.Start; !d.After(p.End); d = d.AddDays(1) {
			if tl.PeriodOf(d) != p {
				t.Fatalf("%s not in %+v", d, p)
			}
		}
	}
}

// SuggestedBudget rounds half up to Rp1.000 with integers only.
func TestSuggestedBudget(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		last money.IDR
		days int
		want money.IDR
	}{{3_000_000, 24, 2_400_000}, {3_000_000, 7, 700_000}, {1_000_000, 1, 33_000}, {15_000, 1, 1_000}, {14_999, 1, 0}, {0, 31, 0}, {1_000_000_000_000, 31, 1_033_333_333_000}} {
		if got := SuggestedBudget(tt.last, tt.days); got != tt.want {
			t.Errorf("SuggestedBudget(%d, %d) = %d; want %d", tt.last, tt.days, got, tt.want)
		}
	}
}
