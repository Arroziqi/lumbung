package app

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

// topCount is the length of "Barang terbesar" (SRS-RPT-003, contract maxItems).
const topCount = 10

// MonthlyReport is the report of one budget period (contract MonthlyReport).
type MonthlyReport struct {
	Period     PeriodInfo
	Month      domain.Month
	Categories []domain.Share[CategoryRef]
	Weeks      []domain.Week
	TopItems   []ItemSpending
	// PriceChanges is "Harga berubah bulan ini" (SRS-PRC-004, BR-031 rule 5).
	PriceChanges []PriceChange
}

// GetMonthlyReport builds the report of a budget period (any member; US-020, US-021,
// SRS-PER-005).
type GetMonthlyReport struct{ *Deps }

// Execute reads the period's daily spending, categories and items once, and its budget
// (reconciled first), then computes every figure in the domain.
func (uc GetMonthlyReport) Execute(ctx context.Context, a actor.Actor, period string) (MonthlyReport, error) {
	info, err := uc.Periods.Resolve(ctx, a.HouseholdID, "period", period)
	if err != nil {
		return MonthlyReport{}, err
	}
	p := info.Period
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
		Period:       info,
		Month:        domain.MonthFigures(amount, total),
		Categories:   domain.Breakdown(cats, total),
		Weeks:        domain.MonthWeeks(p, budget, today(a, uc.Clock.Now()), actual),
		TopItems:     items,
		PriceChanges: changes,
	}, nil
}
