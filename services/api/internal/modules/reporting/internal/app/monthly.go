package app

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

// topCount is the length of "Barang terbesar" (SRS-RPT-003, contract maxItems).
const topCount = 10

// MonthlyReport is the report of one period (contract MonthlyReport).
type MonthlyReport struct {
	Period     calendar.Period
	Month      domain.Month
	Categories []domain.Share[CategoryRef]
	Weeks      []domain.Week
	TopItems   []ItemSpending
	// PriceChanges is "Harga berubah bulan ini" (SRS-PRC-004, BR-031 rule 5).
	PriceChanges []PriceChange
}

// GetMonthlyReport builds the monthly report (any member; US-020, US-021).
type GetMonthlyReport struct{ *Deps }

// ParseReportPeriod reads "YYYY-MM" (years 2000–9999).
func ParseReportPeriod(raw string) (calendar.Period, error) {
	p, err := calendar.ParsePeriod(raw)
	if err != nil || p.Start.Year() < 2000 || p.Start.Year() > 9999 {
		return calendar.Period{}, apperr.Validation(apperr.FieldError{Field: "period", Code: "invalid_format"})
	}
	return p, nil
}

// Execute reads the period's daily spending, categories and items once, and its budget
// (reconciled first), then computes every figure in the domain.
func (uc GetMonthlyReport) Execute(ctx context.Context, a actor.Actor, period string) (MonthlyReport, error) {
	p, err := ParseReportPeriod(period)
	if err != nil {
		return MonthlyReport{}, err
	}
	byDay, err := uc.Spending.ByDay(ctx, a.HouseholdID, p.First(), p.Last())
	if err != nil {
		return MonthlyReport{}, err
	}
	b, found, err := uc.Budgets.Budget(ctx, a, p)
	if err != nil {
		return MonthlyReport{}, err
	}
	cats, err := uc.Spending.ByCategory(ctx, a.HouseholdID, p.First(), p.Last())
	if err != nil {
		return MonthlyReport{}, err
	}
	items, err := uc.Spending.TopItems(ctx, a.HouseholdID, p.First(), p.Last(), topCount)
	if err != nil {
		return MonthlyReport{}, err
	}
	changes, err := uc.Spending.PriceChanges(ctx, a.HouseholdID, p.First(), p.Last())
	if err != nil {
		return MonthlyReport{}, err
	}
	actual := actuals(byDay)
	total := actual(p.First(), p.Last())
	var budget *domain.Budget
	var amount *money.IDR
	if found {
		budget = &b
		v := b.Amount
		amount = &v
	}
	return MonthlyReport{
		Period:       p,
		Month:        domain.MonthFigures(amount, total),
		Categories:   domain.Breakdown(cats, total),
		Weeks:        domain.MonthWeeks(p, budget, today(a, uc.Clock.Now()), actual),
		TopItems:     items,
		PriceChanges: changes,
	}, nil
}
