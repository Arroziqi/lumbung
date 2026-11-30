package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/domain"
)

// CreateCmd is a create household request (SRS-HH-001).
type CreateCmd struct {
	UserID   ids.ID
	Name     string
	Timezone *string // nil = default Asia/Jakarta (AC-003-4)
}

// CreateHousehold creates a household with the caller as its owner (US-003).
type CreateHousehold struct{ *Deps }

// Execute validates, then stores the household and the owner membership and publishes
// HouseholdCreated in one transaction (SRS-HH-002, SRS-HH-003).
func (uc CreateHousehold) Execute(ctx context.Context, cmd CreateCmd) (domain.Membership, error) {
	name, e1 := domain.NormalizeName("name", cmd.Name)
	tz, e2 := domain.NormalizeTimezone("timezone", cmd.Timezone)
	if err := domain.Collect(e1, e2); err != nil {
		return domain.Membership{}, err
	}
	now := uc.Clock.Now().UTC()
	h := domain.Household{ID: ids.New(), Name: name, Timezone: tz, Currency: domain.Currency, CreatedBy: cmd.UserID, CreatedAt: now}
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		if err := uc.Households.Create(ctx, h); err != nil {
			return fmt.Errorf("create household: %w", err)
		}
		m := NewMember{ID: ids.New(), HouseholdID: h.ID, UserID: cmd.UserID, Role: actor.RoleOwner, JoinedAt: now}
		if err := uc.Households.AddMember(ctx, m); err != nil {
			return fmt.Errorf("add owner: %w", err)
		}
		return uc.Events.HouseholdCreated(ctx, Created{HouseholdID: h.ID, CreatedBy: cmd.UserID, Timezone: tz})
	})
	if err != nil {
		return domain.Membership{}, err
	}
	return domain.Membership{Household: h, Role: actor.RoleOwner}, nil
}

// ListMyHouseholds lists the caller's households, oldest membership first.
type ListMyHouseholds struct{ *Deps }

// Execute returns the active memberships of userID.
func (uc ListMyHouseholds) Execute(ctx context.Context, userID ids.ID) ([]domain.Membership, error) {
	return uc.Households.ListForUser(ctx, userID)
}

// GetHousehold returns the household of the resolved actor (SRS-HH-013).
type GetHousehold struct{ *Deps }

// Execute reads the household; a membership removed since resolution is not_found.
func (uc GetHousehold) Execute(ctx context.Context, a actor.Actor) (domain.Membership, error) {
	m, err := uc.Households.ForMember(ctx, a.HouseholdID, a.UserID)
	if errors.Is(err, ErrNotFound) {
		return domain.Membership{}, apperr.NotFound()
	}
	return m, err
}

// ResolveMembership implements the membership lookup used once per household-scoped
// request (backend architecture §6).
type ResolveMembership struct{ *Deps }

// Execute returns the actor of userID in householdID; ok is false for non-members.
func (uc ResolveMembership) Execute(ctx context.Context, userID, householdID ids.ID) (actor.Actor, bool, error) {
	m, err := uc.Households.ForMember(ctx, householdID, userID)
	if errors.Is(err, ErrNotFound) {
		return actor.Actor{}, false, nil
	}
	if err != nil {
		return actor.Actor{}, false, err
	}
	loc, err := time.LoadLocation(m.Household.Timezone)
	if err != nil {
		return actor.Actor{}, false, fmt.Errorf("household %s timezone %q: %w", householdID, m.Household.Timezone, err)
	}
	return actor.Actor{UserID: userID, HouseholdID: householdID, Role: m.Role, Timezone: loc}, true, nil
}
