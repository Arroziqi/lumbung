package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/budgeting/internal/domain"
)

// CorrectionPeriod decides whether a ledger change touching dates moves budget targets
// (budget engine §4.5, BR-007): only a date in today's period that falls before the
// current segment's start does. Spending in the current segment changes actuals only
// (AC-016-4), and other periods are left alone. Old and new dates of one edit share a
// period at most once, so the answer is one period or none. Periods are the household's
// (SRS-PER-003).
func CorrectionPeriod(tl domain.Timeline, today calendar.Date, dates ...calendar.Date) (calendar.Period, bool) {
	p := tl.PeriodOf(today)
	curStart := calendar.MondayOnOrBefore(today)
	if curStart.Before(p.First()) {
		curStart = p.First()
	}
	for _, d := range dates {
		if p.Contains(d) && d.Before(curStart) {
			return p, true
		}
	}
	return calendar.Period{}, false
}

// CorrectionCmd is a committed ledger change: who made it and which dates it touched
// (the old and new date of an edit, or the one date of a record or delete).
type CorrectionCmd struct {
	HouseholdID ids.ID
	Actor       ids.ID
	Dates       []calendar.Date
}

// RebalanceOnCorrection rebalances the planned segments of the current period after a
// backdated ledger change (SRS-BUD-007, TV-009). It runs after the ledger commit and is
// idempotent: a second run finds no target to change. A budget never blocks a ledger
// write (SRS-BUD-011), so a failure here is only logged by the bus; the next rollover
// redistributes from actual spending anyway (OpenSegment).
type RebalanceOnCorrection struct{ *Deps }

// Execute locks the budget, reconciles it and applies RebalanceFuture(transaction_correction)
// with the event's actor as triggered_by. No budget for the period → nothing.
func (uc RebalanceOnCorrection) Execute(ctx context.Context, cmd CorrectionCmd) error {
	loc, ok, err := uc.Households.Timezone(ctx, cmd.HouseholdID, cmd.Actor)
	if err != nil || !ok {
		return err // !ok: the actor left the household since; the next rollover catches up
	}
	now := uc.Clock.Now().UTC()
	td := calendar.Today(now, loc)
	tl, err := uc.timeline(ctx, cmd.HouseholdID)
	if err != nil {
		return err
	}
	p, ok := CorrectionPeriod(tl, td, cmd.Dates...)
	if !ok {
		return nil
	}
	a := actor.Actor{UserID: cmd.Actor, HouseholdID: cmd.HouseholdID, Timezone: loc}
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		s, actual, err := uc.load(ctx, a, p, now)
		if err != nil {
			return err
		}
		before := snapshot(s.Budget)
		changes := s.Budget.RebalanceFuture(td, actual, domain.ReasonCorrection)
		by := cmd.Actor
		return uc.persist(ctx, &s, before, changes, &by, now)
	})
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}
