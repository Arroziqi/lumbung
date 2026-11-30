package ledger

import (
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// Events published by this module. Each type implements events.Event via EventName().
// Carry IDs and values only; version by name suffix when the shape breaks.

// TransactionRecorded is published after a transaction is committed (SRS-TRX-013).
// Budgeting reconciles targets from it (M3).
type TransactionRecorded struct {
	HouseholdID   ids.ID
	TransactionID ids.ID
	CategoryID    ids.ID
	Date          calendar.Date
	TotalAmount   money.IDR
	Actor         ids.ID
}

// EventName implements events.Event.
func (TransactionRecorded) EventName() string { return "ledger.TransactionRecorded.v1" }
