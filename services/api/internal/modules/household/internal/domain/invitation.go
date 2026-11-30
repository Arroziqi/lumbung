package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

// Invitation kinds and statuses (SRS-HH-006, database schema §4).
const (
	KindLink  = "link"
	KindEmail = "email"

	StatusPending  = "pending"
	StatusAccepted = "accepted"
	StatusRevoked  = "revoked"
	StatusExpired  = "expired"

	// DefaultInvitationTTL and the 1–168 h range are SRS-HH-008.
	DefaultInvitationTTL = 72 * time.Hour
	minTTLHours          = 1
	maxTTLHours          = 168
)

// Invitation lets someone join a household (SRS-HH-006..012). The token itself is
// never stored: only its SHA-256 (SRS-HH-007).
type Invitation struct {
	ID          ids.ID
	HouseholdID ids.ID
	Kind        string
	Email       *string
	Role        actor.Role
	Status      string // as stored; see EffectiveStatus
	InvitedBy   ids.ID
	ExpiresAt   time.Time
	LastSentAt  *time.Time
	CreatedAt   time.Time
}

// EffectiveStatus reports an expired pending invitation as expired: the stored status
// is updated lazily (BR-012).
func (i Invitation) EffectiveStatus(now time.Time) string {
	if i.Status == StatusPending && !i.ExpiresAt.After(now) {
		return StatusExpired
	}
	return i.Status
}

// Usable is BR-012 without the email check: pending and not expired.
func (i Invitation) Usable(now time.Time) bool { return i.EffectiveStatus(now) == StatusPending }

// InvitationTTL returns the lifetime for expires_in_hours: default 72 h, 1–168 h.
func InvitationTTL(field string, hours *int) (time.Duration, *apperr.FieldError) {
	if hours == nil {
		return DefaultInvitationTTL, nil
	}
	if *hours < minTTLHours || *hours > maxTTLHours {
		return 0, &apperr.FieldError{Field: field, Code: "out_of_range"}
	}
	return time.Duration(*hours) * time.Hour, nil
}

// HashToken returns the hex SHA-256 of an invitation token (SRS-HH-007).
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// InvitationInvalid is the single answer for unknown, used, revoked and expired tokens
// (BR-012), so a token's history is not revealed.
func InvitationInvalid() error {
	return apperr.BadRequest("invitation_invalid", "invitation is not valid")
}
