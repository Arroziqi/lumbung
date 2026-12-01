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

var (
	// ErrNotFound is returned by repositories when no row matches.
	ErrNotFound = errors.New("household: not found")
	// ErrAlreadyMember is returned by AddMember when the user is already an active member.
	ErrAlreadyMember = errors.New("household: already member")
)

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
	// ShareHousehold reports whether a and b are active members of a common household.
	ShareHousehold(ctx context.Context, a, b ids.ID) (bool, error)
}

// NewInvitation is an invitation to store; TokenHash is the SHA-256 of the token.
type NewInvitation struct {
	domain.Invitation
	TokenHash string
}

// InvitationRepo stores invitations (SRS-HH-006..012).
type InvitationRepo interface {
	Create(ctx context.Context, inv NewInvitation) error
	// List returns all invitations of a household, newest first.
	List(ctx context.Context, householdID ids.ID) ([]domain.Invitation, error)
	// ForUpdate locks one invitation of the household, or ErrNotFound.
	ForUpdate(ctx context.Context, householdID, invitationID ids.ID) (domain.Invitation, error)
	// ByTokenHash returns the invitation and its household's name, or ErrNotFound.
	ByTokenHash(ctx context.Context, tokenHash string) (domain.Invitation, string, error)
	// ByTokenHashForUpdate locks the invitation with this token, or ErrNotFound.
	ByTokenHashForUpdate(ctx context.Context, tokenHash string) (domain.Invitation, error)
	Revoke(ctx context.Context, householdID, invitationID ids.ID, now time.Time) error
	MarkAccepted(ctx context.Context, invitationID, userID ids.ID, now time.Time) error
	// IsActiveMember reports whether userID is an active member of householdID.
	IsActiveMember(ctx context.Context, householdID, userID ids.ID) (bool, error)
	// CountPendingLocked locks the household row, then counts pending unexpired
	// invitations (SRS-HH-015). Must run inside a transaction.
	CountPendingLocked(ctx context.Context, householdID ids.ID, now time.Time) (int, error)
	// Get returns one invitation of the household, or ErrNotFound.
	Get(ctx context.Context, householdID, invitationID ids.ID) (domain.Invitation, error)
	// Reissue replaces the token hash and expiry of a pending invitation (SRS-HH-016).
	Reissue(ctx context.Context, householdID, invitationID ids.ID, tokenHash string, expiresAt time.Time) error
	// MarkSent records that the invitation email was accepted by the mail server.
	MarkSent(ctx context.Context, invitationID ids.ID, at time.Time) error
}

// Issued is an invitation link to email (domain model §3 InvitationCreated). URL holds
// the plaintext token: in memory only, never stored or logged.
type Issued struct {
	InvitationID, HouseholdID         ids.ID
	Email, InviterName, HouseholdName string
	URL                               string
	ExpiresAt                         time.Time
}

// Limiter is a rate limiter (cross-cutting concerns §8).
type Limiter interface {
	Allow(key string, limit int, period time.Duration) (bool, time.Duration)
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
	// MemberJoined is delivered after commit (domain model §3; no consumer in MVP 1).
	MemberJoined(ctx context.Context, householdID, userID ids.ID, role actor.Role) error
	// InvitationIssued asks for the invitation email; delivered after commit (SRS-HH-011).
	InvitationIssued(ctx context.Context, e Issued) error
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW         UnitOfWork
	Households  HouseholdRepo
	Events      Publisher
	Users       Users
	Clock       Clock
	Invitations InvitationRepo
	Limiter     Limiter
	// NewToken returns a fresh invitation token: 32 random bytes, base64url (SRS-HH-007).
	NewToken func() string
	// WebBaseURL builds invitation links: {WebBaseURL}/invite#t=<token>.
	WebBaseURL string
}
