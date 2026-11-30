package app

import (
	"context"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// Spending serves the ledger SpendingReader contract: actual spending is always read
// from ledger, never stored elsewhere (BR-004, budget engine §1). Deleted transactions
// never count (SRS-TRX-009).
type Spending struct{ *Deps }

// ByDay returns the spending per day in from..to; days without spending are absent.
func (uc Spending) ByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DaySpending, error) {
	if from.After(to) {
		return nil, nil
	}
	return uc.Transactions.SpendingByDay(ctx, householdID, from, to)
}

// Actual returns the total spending in from..to (0 when from is after to).
func (uc Spending) Actual(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	days, err := uc.ByDay(ctx, householdID, from, to)
	if err != nil {
		return 0, err
	}
	var sum money.IDR
	for _, d := range days {
		sum += d.Amount
	}
	return sum, nil
}
