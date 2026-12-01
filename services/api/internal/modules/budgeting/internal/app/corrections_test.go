package app

import (
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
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
			p, ok := CorrectionPeriod(date(tt.today), ds...)
			if ok != tt.want {
				t.Fatalf("ok = %v; want %v", ok, tt.want)
			}
			if ok && p != date(tt.today).Period() {
				t.Fatalf("period = %s", p)
			}
		})
	}
}
