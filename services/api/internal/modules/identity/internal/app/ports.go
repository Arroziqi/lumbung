// Package app holds the identity use cases (SRS-AUTH-001..012). Each use case owns its
// transaction through UnitOfWork; infrastructure is reached only through these ports.
package app

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

var (
	// ErrNotFound is returned by repositories when no row matches.
	ErrNotFound = errors.New("identity: not found")
	// ErrEmailTaken is returned by UserRepo.Create on a duplicate email.
	ErrEmailTaken = errors.New("identity: email taken")
)

// UserRepo stores users.
type UserRepo interface {
	Create(ctx context.Context, u domain.User, now time.Time) error
	ByEmail(ctx context.Context, email string) (domain.User, error)
	ByID(ctx context.Context, id ids.ID) (domain.User, error)
	SetPassword(ctx context.Context, id ids.ID, hash string, now time.Time) error
	// SetFullName changes the user's name; ErrNotFound when the user does not exist.
	SetFullName(ctx context.Context, id ids.ID, name string, now time.Time) error
	// Summaries returns the users with the given IDs (ID, email, name only); unknown IDs are skipped.
	Summaries(ctx context.Context, ids []ids.ID) ([]domain.User, error)
}

// NewSession is a refresh session to store.
type NewSession struct {
	ID, UserID, FamilyID ids.ID
	TokenHash            string
	UserAgent            string
	IP                   netip.Addr
	ExpiresAt, Now       time.Time
}

// SessionRepo stores refresh sessions.
type SessionRepo interface {
	Create(ctx context.Context, s NewSession) error
	ByTokenHash(ctx context.Context, hash string) (domain.Session, error)
	// Rotate marks an active session rotated; false when it was already rotated/revoked.
	Rotate(ctx context.Context, id ids.ID, now time.Time) (bool, error)
	RevokeFamily(ctx context.Context, familyID ids.ID, now time.Time) error
	RevokeUser(ctx context.Context, userID ids.ID, now time.Time) error
}

// NewReset is a password reset to store.
type NewReset struct {
	ID, UserID     ids.ID
	TokenHash      string
	IP             netip.Addr
	ExpiresAt, Now time.Time
}

// ResetRepo stores password reset tokens.
type ResetRepo interface {
	InvalidateUnused(ctx context.Context, userID ids.ID, now time.Time) error
	Create(ctx context.Context, r NewReset) error
	ByTokenHash(ctx context.Context, hash string) (domain.PasswordReset, error)
	// MarkUsed marks a usable reset used; false when it was used or invalidated meanwhile.
	MarkUsed(ctx context.Context, id ids.ID, now time.Time) (bool, error)
}

// Hasher hashes and verifies passwords (Argon2id, cross-cutting concerns §1).
type Hasher interface {
	Hash(password string) (string, error)
	Verify(encoded, password string) (bool, error)
}

// AccessTokens issues access tokens.
type AccessTokens interface {
	Issue(userID, sessionID ids.ID) (string, time.Duration, error)
}

// Limiter is a rate limiter (cross-cutting concerns §8).
type Limiter interface {
	Allow(key string, limit int, period time.Duration) (bool, time.Duration)
}

// UnitOfWork runs fn in one database transaction.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// ResetRequested is what the notifier needs to send a reset email.
type ResetRequested struct {
	UserID    ids.ID
	Email     string
	FullName  string
	Token     string
	ExpiresAt time.Time
}

// Notifier publishes identity events (after commit; module.go maps them to events.go).
type Notifier interface {
	PasswordResetRequested(ctx context.Context, e ResetRequested) error
}

// Avatar is a stored profile photo (ADR-0016).
type Avatar struct {
	Bytes []byte
	ETag  string
}

// AvatarRepo stores one profile photo per user.
type AvatarRepo interface {
	// Put inserts or replaces the user's photo.
	Put(ctx context.Context, userID ids.ID, b []byte, etag string, now time.Time) error
	Delete(ctx context.Context, userID ids.ID) error
	// Get returns ErrNotFound when the user has no photo.
	Get(ctx context.Context, userID ids.ID) (Avatar, error)
}

// ImageNormalizer checks an uploaded photo and re-encodes it without metadata
// (SRS-PRF-003, ADR-0023). It returns a validation error for bad input.
type ImageNormalizer interface {
	Normalize(b []byte) ([]byte, error)
}

// HouseholdPeers answers whether two users are active members of a common household
// (SRS-PRF-004). Served by the household module, wired in bootstrap (ADR-0023).
type HouseholdPeers interface {
	ShareHousehold(ctx context.Context, a, b ids.ID) (bool, error)
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW      UnitOfWork
	Users    UserRepo
	Sessions SessionRepo
	Resets   ResetRepo
	Hasher   Hasher
	Tokens   AccessTokens
	Limiter  Limiter
	Notifier Notifier
	Clock    Clock
	Avatars  AvatarRepo
	Images   ImageNormalizer
	Peers    HouseholdPeers
	// NewToken returns a fresh opaque token: 32 random bytes, base64url (SRS-AUTH-010).
	NewToken func() string
}
