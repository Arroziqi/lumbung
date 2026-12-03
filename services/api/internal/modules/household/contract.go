package household

// Public contract: interfaces and DTOs other modules may depend on (ADR-0006).
// Use kernel types (ids, money, calendar) and plain DTOs, never domain entities.

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/app"
	"lumbung/services/api/internal/platform/auth"
)

// Resolver resolves the caller's active membership in a household (domain model §3
// MembershipResolver). Other modules pass it to auth.RequireMember for their
// /households/{householdId}/… routes (SRS-HH-013).
type Resolver interface {
	auth.MembershipResolver
}

type resolver struct{ uc app.ResolveMembership }

func (r resolver) Resolve(ctx context.Context, userID, householdID ids.ID) (actor.Actor, bool, error) {
	return r.uc.Execute(ctx, userID, householdID)
}

// InvitationDelivery lets notification record that an invitation email was accepted by
// the mail server (sets last_sent_at; SRS-HH-011, AC-005-2).
type InvitationDelivery interface {
	InvitationSent(ctx context.Context, invitationID ids.ID) error
}

type delivery struct{ uc app.RecordInvitationSent }

func (d delivery) InvitationSent(ctx context.Context, invitationID ids.ID) error {
	return d.uc.Execute(ctx, invitationID)
}

// Peers tells whether two users are active members of a common household. Identity
// uses it to serve profile photos only to household peers (SRS-PRF-004, ADR-0023).
type Peers interface {
	ShareHousehold(ctx context.Context, a, b ids.ID) (bool, error)
}

type peers struct{ uc app.SharesHousehold }

func (p peers) ShareHousehold(ctx context.Context, a, b ids.ID) (bool, error) {
	return p.uc.Execute(ctx, a, b)
}

// HouseholdRef is a household as another module needs it.
type HouseholdRef struct {
	ID       ids.ID
	Name     string
	Timezone string
}

// Primary gives the household a user acts in outside the web app: the one the web opens
// first, the oldest active membership (D2-10, OQ-11). Capture uses it for chat
// (SRS-CHN-009); ok is false for a user without a household.
type Primary interface {
	PrimaryHousehold(ctx context.Context, userID ids.ID) (h HouseholdRef, role actor.Role, ok bool, err error)
}

type primary struct{ uc app.ListMyHouseholds }

func (p primary) PrimaryHousehold(ctx context.Context, userID ids.ID) (HouseholdRef, actor.Role, bool, error) {
	ms, err := p.uc.Execute(ctx, userID)
	if err != nil || len(ms) == 0 {
		return HouseholdRef{}, "", false, err
	}
	h := ms[0].Household
	return HouseholdRef{ID: h.ID, Name: h.Name, Timezone: h.Timezone}, ms[0].Role, true, nil
}
