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
