package app

import (
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/modules/budgeting/internal/domain"
)

func date(s string) calendar.Date {
	d, err := calendar.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

// Budget engine §4.5: which ledger dates rebalance the current period's planned targets.
func TestCorrectionPeriod(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, today string
		dates       []string
		want        bool
	}{
		{"TV-009: earlier week of this month", "2027-02-17", []string{"2027-02-05"}, true},
		{"the day before the current week", "2027-02-17", []string{"2027-02-14"}, true},
		{"current week (AC-016-4)", "2027-02-17", []string{"2027-02-15"}, false},
		{"today", "2027-02-17", []string{"2027-02-17"}, false},
		{"previous month", "2027-02-17", []string{"2027-01-31"}, false},
		{"next month", "2027-02-17", []string{"2027-03-01"}, false},
		{"first week of the month: nothing earlier", "2027-02-03", []string{"2027-02-01"}, false},
		{"week straddling the month: current segment starts on the 1st", "2026-12-03", []string{"2026-11-30"}, false},
		{"edit moved from current week to an earlier one", "2027-02-17", []string{"2027-02-16", "2027-02-02"}, true},
		{"edit moved from an earlier week to the current one", "2027-02-17", []string{"2027-02-02", "2027-02-16"}, true},
		{"edit within the current week", "2027-02-17", []string{"2027-02-15", "2027-02-16"}, false},
		{"edit from last month into the current week", "2027-02-17", []string{"2027-01-20", "2027-02-16"}, false},
		{"no dates", "2027-02-17", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var ds []calendar.Date
			for _, s := range tt.dates {
				ds = append(ds, date(s))
			}
			p, ok := CorrectionPeriod(domain.Timeline{}, date(tt.today), ds...)
			if ok != tt.want {
				t.Fatalf("ok = %v; want %v", ok, tt.want)
			}
			if ok && p != date(tt.today).Period() {
				t.Fatalf("period = %s", p)
			}
		})
	}
}

// SRS-PER-003: with periods starting on the 25th, the current period is 25 Jan – 24 Feb.
func TestCorrectionPeriod_StartDay25(t *testing.T) {
	t.Parallel()
	tl := domain.NewTimeline([]domain.PeriodChange{{EffectiveFrom: date("2026-01-25"), StartDay: 25}})
	p, ok := CorrectionPeriod(tl, date("2027-02-17"), date("2027-01-28"))
	if !ok || p != (calendar.Period{Start: date("2027-01-25"), End: date("2027-02-24")}) {
		t.Fatalf("period = %+v, %v", p, ok)
	}
	if _, ok := CorrectionPeriod(tl, date("2027-02-17"), date("2027-01-24")); ok {
		t.Fatal("a date of the previous period moved targets")
	}
}
