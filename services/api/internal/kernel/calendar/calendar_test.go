package calendar

import (
	"testing"
	"time"
)

func days(segs []Segment) []int {
	out := make([]int, len(segs))
	for i, s := range segs {
		out[i] = s.Days
	}
	return out
}

func equal(a, b []int) bool {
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

// Calendar golden vectors TV-C1..TV-C4 (docs/04-domain/budget-engine.md §7.1).
func TestSegments_TVC1toC4(t *testing.T) {
	t.Parallel()
	tests := []struct {
		id     string
		period string
		want   []int
	}{
		{"TV-C1", "2027-02", []int{7, 7, 7, 7}},
		{"TV-C2", "2026-11", []int{1, 7, 7, 7, 7, 1}},
		{"TV-C3", "2026-12", []int{6, 7, 7, 7, 4}},
		{"TV-C4", "2024-02", []int{4, 7, 7, 7, 4}},
	}
	for _, tt := range tests {
		p, err := ParsePeriod(tt.period)
		if err != nil {
			t.Fatal(err)
		}
		segs := Segments(p)
		if got := days(segs); !equal(got, tt.want) {
			t.Errorf("%s segments(%s) days = %v; want %v", tt.id, tt.period, got, tt.want)
		}
		// invariants: contiguous, cover the period, each within one week
		total := 0
		for i, s := range segs {
			total += s.Days
			if s.WeekStart.Weekday() != time.Monday || s.Start.Before(s.WeekStart) || s.End.After(s.WeekStart.AddDays(6)) {
				t.Errorf("%s segment %d outside its week: %+v", tt.id, i, s)
			}
			if i > 0 && !segs[i-1].End.AddDays(1).Equal(s.Start) {
				t.Errorf("%s segments %d and %d not contiguous", tt.id, i-1, i)
			}
		}
		if total != p.Days() || !segs[0].Start.Equal(p.First()) || !segs[len(segs)-1].End.Equal(p.Last()) {
			t.Errorf("%s segments do not cover the period", tt.id)
		}
	}
}

func TestToday_TVC5(t *testing.T) {
	t.Parallel()
	jkt, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Skip("tzdata not available")
	}
	now := time.Date(2026, 11, 30, 17, 30, 0, 0, time.UTC)
	if got := Today(now, jkt).String(); got != "2026-12-01" {
		t.Fatalf("Today = %s; want 2026-12-01", got)
	}
}

func TestMondayOnOrBefore_TVC6(t *testing.T) {
	t.Parallel()
	if got := MondayOnOrBefore(NewDate(2027, 1, 3)).String(); got != "2026-12-28" {
		t.Fatalf("MondayOnOrBefore(2027-01-03) = %s; want 2026-12-28", got)
	}
	if got := MondayOnOrBefore(NewDate(2026, 11, 23)).String(); got != "2026-11-23" {
		t.Fatalf("Monday maps to itself, got %s", got)
	}
}

func TestPeriod(t *testing.T) {
	t.Parallel()
	p, _ := ParsePeriod("2026-12")
	if p.Add(1).String() != "2027-01" || p.Add(-12).String() != "2025-12" {
		t.Fatalf("Period.Add wrong: %s %s", p.Add(1), p.Add(-12))
	}
	if p.Days() != 31 || !p.Contains(NewDate(2026, 12, 31)) || p.Contains(NewDate(2027, 1, 1)) {
		t.Fatal("Period bounds wrong")
	}
	if _, err := ParsePeriod("2026-13"); err == nil {
		t.Fatal("expected error for month 13")
	}
	if _, err := ParseDate("2026-02-30"); err == nil {
		t.Fatal("expected error for 2026-02-30")
	}
}

// Testing strategy §3 property: for every month 2000-01..2100-12 the segments are
// contiguous, cover the month (Σ days = days in month), each lies inside one
// Monday–Sunday week, and there are 4–6 of them (BR-005, budget engine §2).
func TestSegments_PropertiesEveryMonth(t *testing.T) {
	t.Parallel()
	for p := Month(2000, time.January); p.Start.Year() <= 2100; p = p.Add(1) {
		segs := Segments(p)
		if n := len(segs); n < 4 || n > 6 {
			t.Fatalf("%s: %d segments", p, n)
		}
		next, sum := p.First(), 0
		for i, s := range segs {
			switch {
			case !s.Start.Equal(next):
				t.Fatalf("%s segment %d starts %s; want %s (contiguous)", p, i, s.Start, next)
			case s.End.Before(s.Start) || s.Days != s.Start.DaysUntil(s.End)+1:
				t.Fatalf("%s segment %d: %s..%s has %d days", p, i, s.Start, s.End, s.Days)
			case !s.WeekStart.Equal(MondayOnOrBefore(s.Start)) || s.End.After(s.WeekStart.AddDays(6)):
				t.Fatalf("%s segment %d: %s..%s is not inside the week of %s", p, i, s.Start, s.End, s.WeekStart)
			case i < len(segs)-1 && s.End.Weekday() != time.Sunday:
				t.Fatalf("%s segment %d ends on %s, not at the week's end", p, i, s.End.Weekday())
			}
			sum += s.Days
			next = s.End.AddDays(1)
		}
		if !segs[len(segs)-1].End.Equal(p.Last()) || sum != p.Days() {
			t.Fatalf("%s: segments end %s, Σ days %d; want %s, %d", p, segs[len(segs)-1].End, sum, p.Last(), p.Days())
		}
	}
}

// BR-032: regular periods by start day, keys and API forms (ADR-0031).
func TestPeriodOf_BR032(t *testing.T) {
	t.Parallel()
	d := func(s string) Date {
		v, err := ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	tests := []struct {
		date       string
		s          int
		start, end string
		str        string
	}{
		{"2026-12-09", 1, "2026-12-01", "2026-12-31", "2026-12"},
		{"2026-12-09", 25, "2026-11-25", "2026-12-24", "2026-11-25"},
		{"2026-12-25", 25, "2026-12-25", "2027-01-24", "2026-12-25"},
		{"2026-01-10", 28, "2025-12-28", "2026-01-27", "2025-12-28"},
		{"2024-02-29", 28, "2024-02-28", "2024-03-27", "2024-02-28"},
		{"2027-03-01", 2, "2027-02-02", "2027-03-01", "2027-02-02"},
	}
	for _, tt := range tests {
		p := PeriodOf(d(tt.date), tt.s)
		if p.Start.String() != tt.start || p.End.String() != tt.end || p.String() != tt.str || p.Key() != tt.start || !p.Contains(d(tt.date)) {
			t.Errorf("PeriodOf(%s, %d) = %s..%s %q", tt.date, tt.s, p.Start, p.End, p.String())
		}
	}
	if NextDayOn(d("2026-12-25"), 1) != d("2027-01-01") || NextDayOn(d("2027-01-01"), 25) != d("2027-01-25") || NextDayOn(d("2027-01-25"), 25) != d("2027-01-25") {
		t.Fatal("NextDayOn")
	}
	if p, _ := ParsePeriod("2026-11"); p != Month(2026, time.November) || !p.IsMonth() || p.Days() != 30 || p.Add(2) != Month(2027, time.January) {
		t.Fatalf("Month: %+v", p)
	}
}
