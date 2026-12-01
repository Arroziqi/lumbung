package domain

import (
	"math/rand/v2"
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// spending is a ledger stand-in: amounts per day; A(a,b) sums the days in range.
type spending map[string]money.IDR

func (s spending) actual(from, to calendar.Date) money.IDR {
	var sum money.IDR
	for d := from; !d.After(to); d = d.AddDays(1) {
		sum += s[d.String()]
	}
	return sum
}

func day(s string) calendar.Date {
	d, err := calendar.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

func period(s string) calendar.Period {
	p, err := calendar.ParsePeriod(s)
	if err != nil {
		panic(err)
	}
	return p
}

// expect compares targets (nil = untracked, written as -1) and statuses.
func expect(t *testing.T, name string, b Budget, targets []int64, statuses string) {
	t.Helper()
	if len(b.Segments) != len(targets) {
		t.Fatalf("%s: %d segments; want %d", name, len(b.Segments), len(targets))
	}
	for i, s := range b.Segments {
		got := int64(-1)
		if s.Target != nil {
			got = int64(*s.Target)
		}
		if got != targets[i] {
			t.Errorf("%s: segment %d (%s) target %d; want %d", name, i+1, s.Start, got, targets[i])
		}
		if statuses != "" && string(s.Status[0]) != string(statuses[i]) {
			t.Errorf("%s: segment %d status %s; want %c", name, i+1, s.Status, statuses[i])
		}
	}
}

func reasons(changes []Change) map[Reason]int {
	m := map[Reason]int{}
	for _, c := range changes {
		m[c.Reason]++
	}
	return m
}

// TV-001 (SRS-BUD-004, BR-006): today 2027-01-20, create Feb 2027 = 2.000.000 → 4 × 500.000, all planned.
func TestTV001_FutureBudget(t *testing.T) {
	t.Parallel()
	b, ch := InitialAllocation(period("2027-02"), 2_000_000, day("2027-01-20"), spending{}.actual)
	expect(t, "TV-001", b, []int64{500000, 500000, 500000, 500000}, "pppp")
	if len(ch) != 4 || reasons(ch)[ReasonInitial] != 4 {
		t.Fatalf("changes = %+v", ch)
	}
}

// feb is the TV-001..TV-005, TV-009..TV-011 setup.
func feb() Budget {
	b, _ := InitialAllocation(period("2027-02"), 2_000_000, day("2027-01-20"), spending{}.actual)
	return b
}

// TV-002, TV-003, TV-004 in sequence.
func TestTV002_TV003_TV004_RolloverAndChange(t *testing.T) {
	t.Parallel()
	b := feb()
	s := spending{"2027-02-03": 450_000}
	ch := b.Reconcile(day("2027-02-08"), s.actual) // TV-002
	expect(t, "TV-002", b, []int64{500000, 516667, 516667, 516666}, "ccpp")
	if reasons(ch)[ReasonRollover] != 3 {
		t.Fatalf("TV-002 changes = %+v (W2..W4 retargeted)", ch)
	}
	s["2027-02-10"] = 550_000
	b.Reconcile(day("2027-02-15"), s.actual) // TV-003, first half
	expect(t, "TV-003 15th", b, []int64{500000, 516667, 500000, 500000}, "cccp")

	// TV-004 branches from here: today 2027-02-17, W3 actual-to-date 200.000.
	b4 := clone(b)
	s4 := copySpending(s)
	s4["2027-02-16"] = 200_000
	b4.Reconcile(day("2027-02-17"), s4.actual)
	b4.Amount = 2_400_000
	ch = b4.RebalanceFuture(day("2027-02-17"), s4.actual, ReasonBudget)
	expect(t, "TV-004", b4, []int64{500000, 516667, 500000, 900000}, "cccp")
	if len(ch) != 1 || ch[0].Reason != ReasonBudget || ch[0].Index != 3 {
		t.Fatalf("TV-004 changes = %+v", ch)
	}
	s4["2027-02-19"] = 500_000 // W3 actual 700.000
	b4.Reconcile(day("2027-02-22"), s4.actual)
	expect(t, "TV-004 22nd", b4, []int64{500000, 516667, 500000, 700000}, "cccc")

	s["2027-02-17"] = 700_000 // TV-003, second half: W3 actual 700.000
	b.Reconcile(day("2027-02-22"), s.actual)
	expect(t, "TV-003 22nd", b, []int64{500000, 516667, 500000, 300000}, "cccc")
}

func clone(b Budget) Budget {
	c := b
	c.Segments = append([]Segment(nil), b.Segments...)
	for i := range c.Segments {
		if t := c.Segments[i].Target; t != nil {
			c.Segments[i].Target = amount(*t)
		}
	}
	return c
}

func copySpending(s spending) spending {
	c := spending{}
	for k, v := range s {
		c[k] = v
	}
	return c
}

// TV-005: W1..W3 already spent 2.100.000 → W4 target 0 (never negative, SRS-BUD-009).
func TestTV005_Overspent(t *testing.T) {
	t.Parallel()
	b := feb()
	s := spending{"2027-02-02": 600_000, "2027-02-09": 700_000, "2027-02-16": 800_000}
	b.Reconcile(day("2027-02-22"), s.actual)
	if w4 := *b.Segments[3].Target; w4 != 0 || b.Segments[3].Status != Current {
		t.Fatalf("W4 = %d %s; want 0 current", w4, b.Segments[3].Status)
	}
	if remaining := b.Amount - s.actual(day("2027-02-01"), day("2027-02-28")); remaining != -100_000 {
		t.Fatalf("month remaining = %d; want -100.000", remaining)
	}
}

// TV-006: created mid-month (today 2026-11-18, Nov 1–15 spent 900.000).
func TestTV006_MidMonth(t *testing.T) {
	t.Parallel()
	s := spending{"2026-11-01": 100_000, "2026-11-10": 800_000}
	b, ch := InitialAllocation(period("2026-11"), 2_000_000, day("2026-11-18"), s.actual)
	expect(t, "TV-006", b, []int64{-1, -1, -1, 513334, 513333, 73333}, "ccccpp")
	if b.Segments[3].Status != Current || len(ch) != 6 {
		t.Fatalf("status %s, changes %d", b.Segments[3].Status, len(ch))
	}
	if b.Reconcile(day("2026-11-18"), s.actual) != nil {
		t.Fatal("reconcile right after creation is a no-op")
	}
}

// TV-007: Nov and Dec 2026 created on 2026-10-20; week of 2026-11-30 spans both.
func TestTV007_TwoMonths(t *testing.T) {
	t.Parallel()
	today := day("2026-10-20")
	nov, _ := InitialAllocation(period("2026-11"), 2_000_000, today, spending{}.actual)
	dec, _ := InitialAllocation(period("2026-12"), 3_100_000, today, spending{}.actual)
	expect(t, "TV-007 Nov", nov, []int64{66667, 466667, 466667, 466667, 466666, 66666}, "pppppp")
	expect(t, "TV-007 Dec", dec, []int64{600000, 700000, 700000, 700000, 400000}, "ppppp")
	if week := *nov.Segments[5].Target + *dec.Segments[0].Target; week != 666666 || !nov.Segments[5].WeekStart.Equal(dec.Segments[0].WeekStart) {
		t.Fatalf("week of 2026-11-30 = %d", week)
	}
}

// TV-008: pure distribute.
func TestTV008_Distribute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		alloc money.IDR
		days  []int
		want  []money.IDR
	}{
		{"a", 100, []int{7, 7, 7}, []money.IDR{34, 33, 33}},
		{"b", 10, []int{1, 7, 7}, []money.IDR{1, 5, 4}},
		{"c largest remainder beats order", 1000, []int{1, 6}, []money.IDR{143, 857}},
		{"d negative", -5, []int{7, 7}, []money.IDR{0, 0}},
		{"e zero", 0, []int{7}, []money.IDR{0}},
		{"empty", 100, nil, []money.IDR{}},
	}
	for _, tt := range tests {
		got := Distribute(tt.alloc, tt.days)
		if len(got) != len(tt.want) {
			t.Fatalf("%s: %v", tt.name, got)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("TV-008 %s: %v; want %v", tt.name, got, tt.want)
				break
			}
		}
	}
}

// BR-009 properties: Σ = allocatable, every target ≥ 0, shares differ from the exact
// proportion by less than 1 rupiah.
func TestDistribute_Properties(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(2027, 2))
	for n := 0; n < 5000; n++ {
		k := 1 + r.IntN(6)
		days := make([]int, k)
		total := 0
		for i := range days {
			days[i] = 1 + r.IntN(7)
			total += days[i]
		}
		alloc := money.IDR(r.Int64N(1_000_000_000_001))
		got := Distribute(alloc, days)
		var sum money.IDR
		for i, v := range got {
			if v < 0 {
				t.Fatalf("negative share %v for %d over %v", got, alloc, days)
			}
			exact := float64(alloc) * float64(days[i]) / float64(total) // test-only check, never used for money
			if d := float64(v) - exact; d <= -1 || d >= 1 {
				t.Fatalf("share %d far from %f", v, exact)
			}
			sum += v
		}
		if sum != alloc {
			t.Fatalf("Σ %d ≠ %d for %v", sum, alloc, days)
		}
	}
}

// TV-009: a backdated expense (dated W1) on 2027-02-17 only moves W4.
func TestTV009_BackdatedCorrection(t *testing.T) {
	t.Parallel()
	b := feb()
	s := spending{"2027-02-03": 450_000, "2027-02-10": 550_000, "2027-02-16": 200_000}
	b.Reconcile(day("2027-02-17"), s.actual)
	s["2027-02-05"] = 100_000
	ch := b.RebalanceFuture(day("2027-02-17"), s.actual, ReasonCorrection)
	expect(t, "TV-009", b, []int64{500000, 516667, 500000, 400000}, "cccp")
	if len(ch) != 1 || ch[0].Reason != ReasonCorrection {
		t.Fatalf("changes = %+v", ch)
	}
}

// TV-010: the reserve is the current spending when it exceeds the current target.
func TestTV010_ReserveIsActual(t *testing.T) {
	t.Parallel()
	b := feb()
	s := spending{"2027-02-03": 450_000, "2027-02-10": 550_000, "2027-02-16": 650_000}
	b.Reconcile(day("2027-02-17"), s.actual)
	b.Amount = 2_200_000
	b.RebalanceFuture(day("2027-02-17"), s.actual, ReasonBudget)
	expect(t, "TV-010", b, []int64{500000, 516667, 500000, 550000}, "cccp")
}

// TV-011 (SRS-BUD-006, BR-008): no reads from 2027-01-20 to 2027-02-24; one reconcile runs the rollovers in
// order. W1 is opened too, but its target does not change (2.000.000 over the same four
// weeks), so per §4 it writes no revision: 4 rollovers, 3 revision batches (OQ-12).
func TestTV011_LazyRollovers(t *testing.T) {
	t.Parallel()
	b := feb()
	s := spending{"2027-02-03": 450_000, "2027-02-10": 550_000, "2027-02-17": 700_000}
	ch := b.Reconcile(day("2027-02-24"), s.actual)
	expect(t, "TV-011", b, []int64{500000, 516667, 500000, 300000}, "cccc")
	for _, c := range ch {
		if c.Reason != ReasonRollover {
			t.Fatalf("reason %s", c.Reason)
		}
	}
	if len(ch) != 3+2+1 { // W2 opening retargets W2..W4, W3 opening W3..W4, W4 opening W4
		t.Fatalf("changes = %d (%+v)", len(ch), ch)
	}
	if b.Segments[3].Status != Current {
		t.Fatalf("W4 status %s", b.Segments[3].Status)
	}
	if again := b.Reconcile(day("2027-02-24"), s.actual); again != nil {
		t.Fatalf("second reconcile changed %+v", again)
	}
}

// TV-012: (a) a past budget is all closed and untracked; (b) a future budget change
// redistributes every segment.
func TestTV012_PastAndFutureChange(t *testing.T) {
	t.Parallel()
	today := day("2026-11-24")
	oct, ch := InitialAllocation(period("2026-10"), 1_500_000, today, spending{}.actual)
	expect(t, "TV-012a", oct, []int64{-1, -1, -1, -1, -1}, "ccccc")
	if len(ch) != 5 || ch[0].Target != nil {
		t.Fatalf("past changes = %+v", ch)
	}
	if oct.Reconcile(today, spending{}.actual) != nil || oct.RebalanceFuture(today, spending{}.actual, ReasonBudget) != nil {
		t.Fatal("a past budget never changes targets (AC-017-4)")
	}
	dec, _ := InitialAllocation(period("2026-12"), 3_100_000, day("2026-10-20"), spending{}.actual)
	dec.Amount = 3_720_000
	ch = dec.RebalanceFuture(today, spending{}.actual, ReasonBudget)
	expect(t, "TV-012b", dec, []int64{720000, 840000, 840000, 840000, 480000}, "ppppp")
	if len(ch) != 5 || ch[0].Reason != ReasonBudget {
		t.Fatalf("future changes = %+v", ch)
	}
}

// AC-016-4: spending during the current week never moves its target; with no planned
// segment left a rebalance changes nothing.
func TestCurrentWeekSpendingKeepsTarget(t *testing.T) {
	t.Parallel()
	b := feb()
	s := spending{}
	b.Reconcile(day("2027-02-23"), s.actual) // W4 current
	before := *b.Segments[3].Target
	s["2027-02-23"] = 900_000
	if ch := b.Reconcile(day("2027-02-24"), s.actual); ch != nil || *b.Segments[3].Target != before {
		t.Fatalf("current target moved: %+v", ch)
	}
	if ch := b.RebalanceFuture(day("2027-02-24"), s.actual, ReasonCorrection); ch != nil {
		t.Fatalf("no planned segment, but %+v", ch)
	}
}
