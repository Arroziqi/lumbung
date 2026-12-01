package subscribers

import (
	"context"
	"errors"
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/budgeting/internal/app"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/platform/events"
)

type recorder struct {
	cmds []app.CorrectionCmd
	err  error
}

func (r *recorder) Execute(ctx context.Context, cmd app.CorrectionCmd) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.cmds = append(r.cmds, cmd)
	return r.err
}

type other struct{}

func (other) EventName() string { return "test.Other" }

func d(s string) calendar.Date {
	v, err := calendar.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return v
}

func TestHandlerMapsLedgerEvents(t *testing.T) {
	t.Parallel()
	hid, who := ids.New(), ids.New()
	tests := []struct {
		name  string
		event events.Event
		dates []string
	}{
		{"recorded", ledger.TransactionRecorded{HouseholdID: hid, Actor: who, Date: d("2027-02-05")}, []string{"2027-02-05"}},
		{"changed: old and new date", ledger.TransactionChanged{HouseholdID: hid, Actor: who, OldDate: d("2027-02-16"), NewDate: d("2027-02-02")}, []string{"2027-02-16", "2027-02-02"}},
		{"deleted", ledger.TransactionDeleted{HouseholdID: hid, Actor: who, Date: d("2027-02-03")}, []string{"2027-02-03"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := &recorder{}
			if err := Handler(r)(context.Background(), tt.event); err != nil {
				t.Fatal(err)
			}
			if len(r.cmds) != 1 || r.cmds[0].HouseholdID != hid || r.cmds[0].Actor != who || len(r.cmds[0].Dates) != len(tt.dates) {
				t.Fatalf("cmds = %+v", r.cmds)
			}
			for i, s := range tt.dates {
				if r.cmds[0].Dates[i].String() != s {
					t.Fatalf("dates = %v; want %v", r.cmds[0].Dates, tt.dates)
				}
			}
		})
	}
}

func TestHandlerIgnoresOtherEventsAndSurvivesCancel(t *testing.T) {
	t.Parallel()
	r := &recorder{}
	if err := Handler(r)(context.Background(), other{}); err != nil || len(r.cmds) != 0 {
		t.Fatalf("other event: %v %v", err, r.cmds)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the HTTP request ended right after the ledger commit
	if err := Handler(r)(ctx, ledger.TransactionDeleted{Date: d("2027-02-03")}); err != nil || len(r.cmds) != 1 {
		t.Fatalf("cancelled request: %v %v", err, r.cmds)
	}
}

// After commit, retried by the bus, and never an error for the ledger request.
func TestRegisterSubscribesAfterCommit(t *testing.T) {
	t.Parallel()
	b := events.NewBus()
	r := &recorder{err: errors.New("db down")}
	Register(b, r)
	for _, e := range []events.Event{ledger.TransactionRecorded{}, ledger.TransactionChanged{}, ledger.TransactionDeleted{}} {
		if err := b.Publish(context.Background(), e); err != nil {
			t.Fatalf("%s: publish must not fail: %v", e.EventName(), err)
		}
	}
	if len(r.cmds) != 9 { // 3 events × 3 attempts
		t.Fatalf("attempts = %d; want 9", len(r.cmds))
	}
}
