package ledger

// Public contract: interfaces and DTOs other modules may depend on (ADR-0006).
// Use kernel types (ids, money, calendar) and plain DTOs, never domain entities.

import (
	"context"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/app"
)

// DailySpending is the actual spending of one day.
type DailySpending struct {
	Date   calendar.Date
	Amount money.IDR
}

// SpendingReader is the only way other modules read spending (backend architecture
// §4.1): Σ total_amount of non-deleted expenses with from ≤ date ≤ to.
type SpendingReader interface {
	Actual(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error)
	// ActualByDay lists days with spending in from..to, in date order.
	ActualByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DailySpending, error)
}

type spending struct{ uc app.Spending }

func (s spending) Actual(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	return s.uc.Actual(ctx, householdID, from, to)
}

func (s spending) ActualByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DailySpending, error) {
	days, err := s.uc.ByDay(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]DailySpending, 0, len(days))
	for _, d := range days {
		out = append(out, DailySpending{Date: d.Date, Amount: d.Amount})
	}
	return out, nil
}
