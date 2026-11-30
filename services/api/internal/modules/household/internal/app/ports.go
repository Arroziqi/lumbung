// Package app holds the household use cases (SRS-HH-001..005, 013, 014). Each use case
// owns its transaction through UnitOfWork; infrastructure is reached only through ports.
package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/domain"
)

// ErrNotFound is returned by repositories when no row matches.
var ErrNotFound = errors.New("household: not found")

// NewMember is a membership to store.
type NewMember struct {
	ID, HouseholdID, UserID ids.ID
	Role                    actor.Role
	JoinedAt                time.Time
}

// HouseholdRepo stores households and their members.
type HouseholdRepo interface {
	Create(ctx context.Context, h domain.Household) error
	AddMember(ctx context.Context, m NewMember) error
	// ForMember returns the household as seen by an active member, or ErrNotFound.
	ForMember(ctx context.Context, householdID, userID ids.ID) (domain.Membership, error)
	// ListForUser returns the user's active memberships, oldest first (OQ-11).
	ListForUser(ctx context.Context, userID ids.ID) ([]domain.Membership, error)
}

// UnitOfWork runs fn in one database transaction.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// Created is what subscribers of HouseholdCreated need.
type Created struct {
	HouseholdID, CreatedBy ids.ID
	Timezone               string
}

// Publisher publishes household events (module.go maps them to events.go). It is
// called inside the transaction so that sync-in-tx subscribers (ledger seeding default
// categories, SRS-HH-003) commit or roll back with the household.
type Publisher interface {
	HouseholdCreated(ctx context.Context, e Created) error
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW        UnitOfWork
	Households HouseholdRepo
	Events     Publisher
	Clock      Clock
}
