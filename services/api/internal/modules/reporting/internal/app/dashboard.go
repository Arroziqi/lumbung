package app

import (
	"context"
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
	AsOf         calendar.Date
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

// Execute reads ledger once per kind of figure and the budgets of the months the as-of
// month and its week touch, then computes every figure in the domain.
func (uc GetDashboard) Execute(ctx context.Context, a actor.Actor, date string) (Dashboard, error) {
	td := today(a, uc.Clock.Now())
	asOf, err := AsOf(date, td)
	if err != nil {
		return Dashboard{}, err
	}
	p := asOf.Period()
	ws := calendar.MondayOnOrBefore(asOf)
	prev := ws.AddDays(-7)
	from, to := minOf(p.First(), prev), maxOf(p.Last(), ws.AddDays(6))
	byDay, err := uc.Spending.ByDay(ctx, a.HouseholdID, from, to)
	if err != nil {
		return Dashboard{}, err
	}
	actual := actuals(byDay)

	var budgets []domain.Budget
	var month *money.IDR
	for _, q := range periods(p, ws.Period(), ws.AddDays(6).Period()) {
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
	week := domain.WeekView(ws, budgets, td, actual)
	previous := actual(prev, ws.AddDays(-1))
	return Dashboard{
		AsOf:         asOf,
		Month:        domain.MonthFigures(month, monthActual),
		Pace:         domain.MonthPace(asOf, month, actual),
		CurrentWeek:  week,
		PreviousWeek: previous,
		WeekChange:   domain.WeekChange(week.Actual, previous),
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

// periods lists distinct periods in order.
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
