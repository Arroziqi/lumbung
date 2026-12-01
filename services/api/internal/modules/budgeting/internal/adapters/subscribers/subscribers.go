// Package subscribers handles events from other modules by calling use cases.
// Handlers MUST be idempotent.
package subscribers

import (
	"context"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/modules/budgeting/internal/app"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/platform/events"
)

// Corrector applies a committed ledger change to budget targets.
type Corrector interface {
	Execute(ctx context.Context, cmd app.CorrectionCmd) error
}

// Name identifies the handler in bus logs.
const Name = "budgeting.RebalanceOnCorrection"

// Register subscribes the correction handler to ledger's transaction events, after
// commit (ADR-0006): a budget never fails a ledger write (SRS-BUD-011).
func Register(b *events.Bus, c Corrector) {
	h := Handler(c)
	for _, e := range []events.Event{ledger.TransactionRecorded{}, ledger.TransactionChanged{}, ledger.TransactionDeleted{}} {
		b.Subscribe(e.EventName(), Name, events.AfterCommit, h)
	}
}

// Handler maps a ledger event to a correction: both dates of an edit, the one date of a
// record or delete (budget engine §4.5). Other events are ignored.
func Handler(c Corrector) events.Handler {
	return func(ctx context.Context, e events.Event) error {
		var cmd app.CorrectionCmd
		switch ev := e.(type) {
		case ledger.TransactionRecorded:
			cmd = app.CorrectionCmd{HouseholdID: ev.HouseholdID, Actor: ev.Actor, Dates: []calendar.Date{ev.Date}}
		case ledger.TransactionChanged:
			cmd = app.CorrectionCmd{HouseholdID: ev.HouseholdID, Actor: ev.Actor, Dates: []calendar.Date{ev.OldDate, ev.NewDate}}
		case ledger.TransactionDeleted:
			cmd = app.CorrectionCmd{HouseholdID: ev.HouseholdID, Actor: ev.Actor, Dates: []calendar.Date{ev.Date}}
		default:
			return nil
		}
		// The request may end right after the ledger commit; finish the correction anyway.
		return c.Execute(context.WithoutCancel(ctx), cmd)
	}
}
