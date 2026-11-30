package household

import (
	"time"

	"lumbung/services/api/internal/kernel/ids"
)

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

// MemberRemoved is published after commit when a member is removed or leaves
// (domain model §3). No consumer in MVP 1.
type MemberRemoved struct {
	HouseholdID ids.ID
	UserID      ids.ID
}

// EventName implements events.Event.
func (MemberRemoved) EventName() string { return "household.MemberRemoved.v1" }

// MemberJoined is published after commit when someone accepts an invitation (domain
// model §3). No consumer in MVP 1.
type MemberJoined struct {
	HouseholdID ids.ID
	UserID      ids.ID
	Role        string
}

// EventName implements events.Event.
func (MemberJoined) EventName() string { return "household.MemberJoined.v1" }

// InvitationCreated asks notification to email an invitation link (domain model §3,
// SRS-HH-011). It is published for email invitations, on create and on resend, inside
// the transaction and delivered after commit. URL carries the plaintext token: it exists
// only in memory and MUST NOT be logged or stored by subscribers (SRS-HH-007).
type InvitationCreated struct {
	InvitationID  ids.ID
	HouseholdID   ids.ID
	Email         string
	InviterName   string
	HouseholdName string
	URL           string
	ExpiresAt     time.Time
}

// EventName implements events.Event.
func (InvitationCreated) EventName() string { return "household.InvitationCreated.v1" }
