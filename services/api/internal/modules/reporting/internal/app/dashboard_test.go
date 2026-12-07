package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

type fixed time.Time

func (f fixed) Now() time.Time { return time.Time(f) }

type fakeSpending struct {
	days       map[string]money.IDR
	from, to   calendar.Date
	catRange   [2]calendar.Date
	topLimit   int
	err        error
	priceRange [2]calendar.Date
	changes    []PriceChange
}

func (f *fakeSpending) ByDay(_ context.Context, _ ids.ID, from, to calendar.Date) (map[string]money.IDR, error) {
	f.from, f.to = from, to
	out := map[string]money.IDR{}
	for k, v := range f.days {
		if d, _ := calendar.ParseDate(k); !d.Before(from) && !d.After(to) {
			out[k] = v
		}
	}
	return out, f.err
}

func (f *fakeSpending) ByCategory(_ context.Context, _ ids.ID, from, to calendar.Date) ([]domain.Share[CategoryRef], error) {
	f.catRange = [2]calendar.Date{from, to}
	return []domain.Share[CategoryRef]{{Category: CategoryRef{Name: "Makan"}, Amount: 400}, {Category: CategoryRef{Name: "Dapur"}, Amount: 70}}, nil
}

func (f *fakeSpending) PriceChanges(_ context.Context, _ ids.ID, from, to calendar.Date) ([]PriceChange, error) {
	f.priceRange = [2]calendar.Date{from, to}
	return f.changes, f.err
}

func (f *fakeSpending) TopItems(_ context.Context, _ ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error) {
	f.catRange = [2]calendar.Date{from, to}
	f.topLimit = limit
	return []ItemSpending{{Name: "Beras", Amount: 300, Times: 2}}, nil
}

type fakeIncome struct{ v money.IDR }

func (f fakeIncome) Income(context.Context, ids.ID, calendar.Date, calendar.Date) (money.IDR, error) {
	return f.v, nil
}

type fakeTx struct {
	upTo  calendar.Date
	limit int
}

func (f *fakeTx) Recent(_ context.Context, _ ids.ID, upTo calendar.Date, limit int) ([]TransactionSummary, error) {
	f.upTo, f.limit = upTo, limit
	return []TransactionSummary{{Title: "Teh"}}, nil
}

type fakeBudgets struct {
	have  map[calendar.Period]domain.Budget
	asked []calendar.Period
	err   error
}

func (f *fakeBudgets) Budget(_ context.Context, _ actor.Actor, p calendar.Period) (domain.Budget, bool, error) {
	f.asked = append(f.asked, p)
	b, ok := f.have[p]
	return b, ok, f.err
}

// fakePeriods derives regular periods with one start day (calendar months by default).
type fakePeriods struct{ day int }

func (f fakePeriods) start() int { return max(f.day, 1) }

func (f fakePeriods) PeriodOf(_ context.Context, _ ids.ID, d calendar.Date) (PeriodInfo, error) {
	return PeriodInfo{Period: calendar.PeriodOf(d, f.start())}, nil
}

func (f fakePeriods) Periods(ctx context.Context, h ids.ID, from, to calendar.Date) ([]PeriodInfo, error) {
	var out []PeriodInfo
	for d := from; !d.After(to); {
		p, _ := f.PeriodOf(ctx, h, d)
		out = append(out, p)
		d = p.End.AddDays(1)
	}
	return out, nil
}

func (f fakePeriods) Resolve(ctx context.Context, h ids.ID, field, raw string) (PeriodInfo, error) {
	d, err := calendar.ParseDate(raw)
	if err != nil {
		m, err := calendar.ParsePeriod(raw)
		if err != nil {
			return PeriodInfo{}, apperr.Validation(apperr.FieldError{Field: field, Code: "invalid_format"})
		}
		d = m.Start
	}
	if d.Year() < 2000 {
		return PeriodInfo{}, apperr.Validation(apperr.FieldError{Field: field, Code: "invalid_format"})
	}
	p, _ := f.PeriodOf(ctx, h, d)
	if p.Start != d {
		return PeriodInfo{}, apperr.Validation(apperr.FieldError{Field: field, Code: "not_period_start"})
	}
	return p, nil
}

func date(s string) calendar.Date {
	d, err := calendar.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

func setup(now string) (GetDashboard, *fakeSpending, *fakeTx, *fakeBudgets, actor.Actor) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	t, _ := time.Parse(time.RFC3339, now)
	sp := &fakeSpending{days: map[string]money.IDR{"2026-11-09": 70, "2026-11-16": 100, "2026-11-18": 300, "2026-11-30": 5}}
	tx := &fakeTx{}
	bud := &fakeBudgets{have: map[calendar.Period]domain.Budget{}}
	a := actor.Actor{UserID: ids.New(), HouseholdID: ids.New(), Role: actor.RoleMember, Timezone: jkt}
	return GetDashboard{Deps: &Deps{Spending: sp, Income: fakeIncome{}, Transactions: tx, Budgets: bud, Periods: fakePeriods{}, Clock: fixed(t)}}, sp, tx, bud, a
}

func TestGetDashboard_TodayInTheHouseholdTimezone(t *testing.T) {
	// 17:30 UTC on the 17th is already the 18th in Jakarta (BR-005).
	uc, sp, tx, bud, a := setup("2026-11-17T17:30:00Z")
	nov := calendar.Month(2026, time.November)
	amt := money.IDR(1_000)
	bud.have[nov] = domain.Budget{Period: nov, Amount: amt}
	d, err := uc.Execute(context.Background(), a, "")
	if err != nil {
		t.Fatal(err)
	}
	if d.AsOf != date("2026-11-18") || tx.upTo != date("2026-11-18") || tx.limit != 5 || len(d.Recent) != 1 {
		t.Fatalf("as of %s, recent up to %s limit %d", d.AsOf, tx.upTo, tx.limit)
	}
	if sp.from != date("2026-11-01") || sp.to != date("2026-11-30") || sp.catRange != [2]calendar.Date{date("2026-11-01"), date("2026-11-18")} {
		t.Fatalf("ranges %s..%s, categories %v", sp.from, sp.to, sp.catRange)
	}
	if d.Month.Actual != 470 || *d.Month.Budget != 1_000 || *d.Month.Remaining != 530 { // the 30th is after as-of
		t.Fatalf("month %+v", d.Month)
	}
	if d.CurrentWeek.Actual != 400 || d.PreviousWeek != 70 || d.WeekChange.Amount != 330 || len(bud.asked) != 1 {
		t.Fatalf("week %d prev %d change %+v asked %v", d.CurrentWeek.Actual, d.PreviousWeek, d.WeekChange, bud.asked)
	}
	if len(d.Categories) != 2 || d.Categories[0].Percent != 851 || d.Categories[1].Percent != 149 {
		t.Fatalf("categories %+v", d.Categories)
	}
}

// A week across two months reads both budgets; the previous week may start in the month before.
func TestGetDashboard_ReadsEveryTouchedMonth(t *testing.T) {
	uc, sp, _, bud, a := setup("2026-12-02T03:00:00Z")
	d, err := uc.Execute(context.Background(), a, "2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(bud.asked) != 2 || bud.asked[0].Start.Month() != time.December || bud.asked[1].Start.Month() != time.November {
		t.Fatalf("asked %v", bud.asked)
	}
	if sp.from != date("2026-11-23") || sp.to != date("2026-12-31") || d.Month.Budget != nil || d.CurrentWeek.Actual != 5 {
		t.Fatalf("range %s..%s month %+v", sp.from, sp.to, d.Month)
	}
}

func TestAsOf_Validation(t *testing.T) {
	today := date("2026-11-18")
	for _, tt := range []struct{ in, code string }{
		{"2026-11-19", "date_in_future"},
		{"1999-12-31", "date_too_old"},
		{"18-11-2026", "invalid_format"},
		{"2026-02-30", "invalid_format"},
	} {
		_, err := AsOf(tt.in, today)
		var e *apperr.Error
		if !errors.As(err, &e) || len(e.Fields) != 1 || e.Fields[0].Code != tt.code {
			t.Errorf("%s: %v; want %s", tt.in, err, tt.code)
		}
	}
	for _, in := range []string{"", "2026-11-18", "2000-01-01"} {
		if _, err := AsOf(in, today); err != nil {
			t.Errorf("%q: %v", in, err)
		}
	}
}

func TestGetDashboard_PropagatesErrors(t *testing.T) {
	boom := errors.New("boom")
	uc, sp, _, _, a := setup("2026-11-18T03:00:00Z")
	sp.err = boom
	if _, err := uc.Execute(context.Background(), a, ""); !errors.Is(err, boom) {
		t.Fatalf("spending: %v", err)
	}
	uc, _, _, bud, a := setup("2026-11-18T03:00:00Z")
	bud.err = boom
	if _, err := uc.Execute(context.Background(), a, ""); !errors.Is(err, boom) {
		t.Fatalf("budgets: %v", err)
	}
	uc, _, _, _, a = setup("2026-11-18T03:00:00Z")
	if _, err := uc.Execute(context.Background(), a, "2027-01-01"); err == nil {
		t.Fatal("future date accepted")
	}
}
