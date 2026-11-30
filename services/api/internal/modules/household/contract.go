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
