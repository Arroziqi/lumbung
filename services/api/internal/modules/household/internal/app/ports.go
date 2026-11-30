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
	// Update changes name and/or timezone (nil keeps the value).
	Update(ctx context.Context, householdID ids.ID, name, timezone *string, now time.Time) error

	// LockOwners locks the active owner rows (BR-013, SELECT … FOR UPDATE) and returns
	// their user IDs. Must run inside a transaction, before MemberForUpdate.
	LockOwners(ctx context.Context, householdID ids.ID) ([]ids.ID, error)
	// MemberForUpdate locks one active member of the household, or ErrNotFound.
	MemberForUpdate(ctx context.Context, householdID, memberID ids.ID) (domain.Member, error)
	SetRole(ctx context.Context, householdID, memberID ids.ID, role actor.Role) error
	Remove(ctx context.Context, householdID, memberID, by ids.ID, now time.Time) error
	// Members lists active members, oldest first.
	Members(ctx context.Context, householdID ids.ID) ([]domain.Member, error)
}

// UserInfo is what members may see of each other (from identity.UserDirectory).
type UserInfo struct {
	FullName, Email string
	AvatarURL       *string
}

// Users looks up user details by ID (identity.UserDirectory, ADR-0006).
type Users interface {
	Users(ctx context.Context, userIDs []ids.ID) (map[ids.ID]UserInfo, error)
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
	// MemberRemoved is delivered after commit (domain model §3; no consumer in MVP 1).
	MemberRemoved(ctx context.Context, householdID, userID ids.ID) error
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW        UnitOfWork
	Households HouseholdRepo
	Events     Publisher
	Users      Users
	Clock      Clock
}
