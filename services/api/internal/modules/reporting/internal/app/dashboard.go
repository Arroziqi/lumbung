package app

import (
	"context"
	"sort"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

// recentCount is the length of "Transaksi terakhir" (AC-018-1, contract maxItems).
const recentCount = 5

// minDate is the earliest transaction date (SRS-TRX-003).
var minDate = calendar.NewDate(2000, time.January, 1)

// Dashboard is the overview as of a date (contract Dashboard, SRS-RPT-001).
type Dashboard struct {
	AsOf calendar.Date
	// Period is the household's budget period containing AsOf (SRS-PER-005).
	Period       PeriodInfo
	Month        domain.Month
	Pace         domain.Pace
	CurrentWeek  domain.Week
	PreviousWeek money.IDR
	WeekChange   domain.Change
	Categories   []domain.Share[CategoryRef]
	Recent       []TransactionSummary
	// Savings is the period's income and spending to as_of (SRS-INC-006).
	Savings domain.Savings
}

// GetDashboard composes the overview (any member; US-018).
type GetDashboard struct{ *Deps }

func today(a actor.Actor, now time.Time) calendar.Date {
	loc := a.Timezone
	if loc == nil {
		loc = time.UTC
	}
	return calendar.Today(now, loc)
}

// AsOf parses the optional as-of date: default today in the household timezone; not in
// the future, not before 2000-01-01.
func AsOf(raw string, today calendar.Date) (calendar.Date, error) {
	if raw == "" {
		return today, nil
	}
	d, err := calendar.ParseDate(raw)
	switch {
	case err != nil:
		return calendar.Date{}, apperr.Validation(apperr.FieldError{Field: "date", Code: "invalid_format"})
	case d.After(today):
		return calendar.Date{}, apperr.Validation(apperr.FieldError{Field: "date", Code: "date_in_future"})
	case d.Before(minDate):
		return calendar.Date{}, apperr.Validation(apperr.FieldError{Field: "date", Code: "date_too_old"})
	}
	return d, nil
}

// Execute reads ledger once per kind of figure and the budgets of the budget periods the
// as-of period and its week touch, then computes every figure in the domain. "Month"
// figures are the household's budget period's (SRS-PER-005).
func (uc GetDashboard) Execute(ctx context.Context, a actor.Actor, date string) (Dashboard, error) {
	td := today(a, uc.Clock.Now())
	asOf, err := AsOf(date, td)
	if err != nil {
		return Dashboard{}, err
	}
	cur, err := uc.Periods.PeriodOf(ctx, a.HouseholdID, asOf)
	if err != nil {
		return Dashboard{}, err
	}
	p := cur.Period
	ws := calendar.MondayOnOrBefore(asOf)
	prev := ws.AddDays(-7)
	from, to := minOf(p.First(), prev), maxOf(p.Last(), ws.AddDays(6))
	byDay, err := uc.Spending.ByDay(ctx, a.HouseholdID, from, to)
	if err != nil {
		return Dashboard{}, err
	}
	actual := actuals(byDay)

	week, err := uc.Periods.Periods(ctx, a.HouseholdID, ws, ws.AddDays(6))
	if err != nil {
		return Dashboard{}, err
	}
	var budgets []domain.Budget
	var month *money.IDR
	for _, q := range periods(append([]calendar.Period{p}, plain(week)...)...) {
		b, found, err := uc.Budgets.Budget(ctx, a, q)
		if err != nil {
			return Dashboard{}, err
		}
		if !found {
			continue
		}
		budgets = append(budgets, b)
		if q == p {
			amt := b.Amount
			month = &amt
		}
	}

	cats, err := uc.Spending.ByCategory(ctx, a.HouseholdID, p.First(), asOf)
	if err != nil {
		return Dashboard{}, err
	}
	recent, err := uc.Transactions.Recent(ctx, a.HouseholdID, asOf, recentCount)
	if err != nil {
		return Dashboard{}, err
	}

	monthActual := actual(p.First(), asOf)
	income, err := uc.Income.Income(ctx, a.HouseholdID, p.First(), asOf)
	if err != nil {
		return Dashboard{}, err
	}
	wk := domain.WeekView(ws, sorted(budgets), td, actual)
	previous := actual(prev, ws.AddDays(-1))
	return Dashboard{
		AsOf:         asOf,
		Period:       cur,
		Month:        domain.MonthFigures(month, monthActual),
		Pace:         domain.PeriodPace(p, asOf, month, actual),
		CurrentWeek:  wk,
		PreviousWeek: previous,
		WeekChange:   domain.WeekChange(wk.Actual, previous),
		Categories:   domain.Breakdown(cats, monthActual),
		Recent:       recent,
		Savings:      domain.SavingsFigures(income, monthActual),
	}, nil
}

// actuals answers A(from, to) from one read of daily spending.
func actuals(byDay map[string]money.IDR) domain.Actuals {
	return func(from, to calendar.Date) money.IDR {
		var sum money.IDR
		for d := from; !d.After(to); d = d.AddDays(1) {
			sum += byDay[d.String()]
		}
		return sum
	}
}

func plain(ps []PeriodInfo) []calendar.Period {
	out := make([]calendar.Period, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Period)
	}
	return out
}

// sorted orders budgets by period start (week segments in date order).
func sorted(bs []domain.Budget) []domain.Budget {
	out := append([]domain.Budget(nil), bs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Period.Start.Before(out[j].Period.Start) })
	return out
}

// periods lists distinct periods in order of first appearance.
func periods(ps ...calendar.Period) []calendar.Period {
	var out []calendar.Period
	for _, p := range ps {
		dup := false
		for _, q := range out {
			dup = dup || q == p
		}
		if !dup {
			out = append(out, p)
		}
	}
	return out
}

func minOf(a, b calendar.Date) calendar.Date {
	if a.Before(b) {
		return a
	}
	return b
}

func maxOf(a, b calendar.Date) calendar.Date {
	if a.After(b) {
		return a
	}
	return b
}
