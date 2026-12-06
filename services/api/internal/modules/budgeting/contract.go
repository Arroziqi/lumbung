package budgeting

// Public contract: interfaces and DTOs other modules may depend on (ADR-0006).
// Use kernel types (ids, money, calendar) and plain DTOs, never domain entities.

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting/internal/app"
)

// SegmentView is one week ∩ month segment of a reconciled budget (budget engine §1).
type SegmentView struct {
	WeekStart calendar.Date
	Start     calendar.Date
	End       calendar.Date
	Days      int
	// Target is nil when the segment is untracked (SRS-BUD-009).
	Target *money.IDR
	// Status is "closed", "current" or "planned" (BR-005).
	Status string
}

// BudgetView is a reconciled period budget with its segments in start order.
type BudgetView struct {
	Period   calendar.Period
	Amount   money.IDR
	Segments []SegmentView
}

// BudgetReader is how reporting reads budgets (domain model §5). Every read reconciles
// the budget under its row lock first (ADR-0007), with "today" in the actor's household
// timezone.
type BudgetReader interface {
	// Budget returns the budget of period p; found is false when the period has none (a
	// budget stored for other dates of the same start is not p's).
	Budget(ctx context.Context, a actor.Actor, p calendar.Period) (b BudgetView, found bool, err error)
}

// PeriodReader gives other modules the household's budget periods (ADR-0031 decision 2,
// BR-032, BR-033): regular periods from the start day and stored transition periods.
type PeriodReader interface {
	// PeriodOf returns the household's period containing d.
	PeriodOf(ctx context.Context, householdID ids.ID, d calendar.Date) (calendar.Period, error)
	// Periods returns the household's periods overlapping [from, to], in order.
	Periods(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]calendar.Period, error)
}

type periods struct{ d *app.Deps }

func (p periods) PeriodOf(ctx context.Context, householdID ids.ID, d calendar.Date) (calendar.Period, error) {
	return p.d.PeriodOf(ctx, householdID, d)
}

func (p periods) Periods(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]calendar.Period, error) {
	return p.d.PeriodsBetween(ctx, householdID, from, to)
}

type reader struct{ uc app.ReadBudget }

func (r reader) Budget(ctx context.Context, a actor.Actor, p calendar.Period) (BudgetView, bool, error) {
	s, err := r.uc.Execute(ctx, a, p)
	if errors.Is(err, app.ErrNotFound) {
		return BudgetView{}, false, nil
	}
	if err != nil {
		return BudgetView{}, false, err
	}
	out := BudgetView{Period: s.Budget.Period, Amount: s.Budget.Amount, Segments: make([]SegmentView, 0, len(s.Budget.Segments))}
	for _, seg := range s.Budget.Segments {
		var t *money.IDR
		if seg.Target != nil {
			v := *seg.Target
			t = &v
		}
		out.Segments = append(out.Segments, SegmentView{WeekStart: seg.WeekStart, Start: seg.Start, End: seg.End, Days: seg.Days, Target: t, Status: string(seg.Status)})
	}
	return out, true, nil
}
