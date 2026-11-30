package household

import "lumbung/services/api/internal/kernel/ids"

// Events published by this module. Each type implements events.Event via EventName().
// Carry IDs and values only; version by name suffix when the shape breaks.

// HouseholdCreated is published inside the create household transaction (domain model
// §3). Ledger subscribes sync-in-tx to seed the default categories (SRS-HH-003, M2), so
// a failing subscriber rolls the household back.
type HouseholdCreated struct {
	HouseholdID ids.ID
	CreatedBy   ids.ID
	Timezone    string
}

// EventName implements events.Event.
func (HouseholdCreated) EventName() string { return "household.HouseholdCreated.v1" }
