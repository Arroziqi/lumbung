package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
)

func TestWeekRange_Validation(t *testing.T) {
	for _, tt := range []struct {
		from, to string
		codes    []string
	}{
		{"", "", []string{"from:required", "to:required"}},
		{"2026-13-01", "2026-11-30", []string{"from:invalid_format"}},
		{"1999-12-30", "2026-11-30", []string{"from:date_too_old"}},
		{"2026-11-20", "2026-11-19", []string{"to:out_of_range"}},
		{"2026-06-01", "2026-11-30", []string{"to:out_of_range"}}, // 27 weeks
	} {
		_, _, err := WeekRange(tt.from, tt.to)
		var e *apperr.Error
		if !errors.As(err, &e) || len(e.Fields) != len(tt.codes) {
			t.Fatalf("%s..%s: %v", tt.from, tt.to, err)
		}
		for i, f := range e.Fields {
			if f.Field+":"+f.Code != tt.codes[i] {
				t.Errorf("%s..%s: %s:%s; want %s", tt.from, tt.to, f.Field, f.Code, tt.codes[i])
			}
		}
	}
	// 26 weeks exactly (Mon 8 Jun .. Sun 6 Dec 2026), and a one-day range.
	for _, r := range [][2]string{{"2026-06-08", "2026-12-06"}, {"2026-11-18", "2026-11-18"}} {
		if _, _, err := WeekRange(r[0], r[1]); err != nil {
			t.Errorf("%v: %v", r, err)
		}
	}
}

func TestGetWeeklyReport_ReadsTheWeekBeforeAndEveryMonth(t *testing.T) {
	dash, sp, _, bud, a := setup("2026-11-18T03:00:00Z")
	uc := GetWeeklyReport(dash)
	r, err := uc.Execute(context.Background(), a, "2026-10-28", "2026-11-18")
	if err != nil {
		t.Fatal(err)
	}
	if sp.from != date("2026-10-19") || sp.to != date("2026-11-22") || len(r.Weeks) != 4 {
		t.Fatalf("read %s..%s, %d weeks", sp.from, sp.to, len(r.Weeks))
	}
	if len(bud.asked) != 2 || bud.asked[0] != (calendar.Period{Year: 2026, Month: time.October}) || bud.asked[1].Month != time.November {
		t.Fatalf("asked %v", bud.asked)
	}
	if r.TotalActual != 470 || r.Weeks[3].Change.Amount != 330 {
		t.Fatalf("totals %d, last change %+v", r.TotalActual, r.Weeks[3].Change)
	}
	boom := errors.New("boom")
	sp.err = boom
	if _, err := uc.Execute(context.Background(), a, "2026-11-01", "2026-11-18"); !errors.Is(err, boom) {
		t.Fatalf("spending error: %v", err)
	}
	sp.err, bud.err = nil, boom
	if _, err := uc.Execute(context.Background(), a, "2026-11-01", "2026-11-18"); !errors.Is(err, boom) {
		t.Fatalf("budget error: %v", err)
	}
	if _, err := uc.Execute(context.Background(), a, "", ""); err == nil {
		t.Fatal("missing dates accepted")
	}
}
