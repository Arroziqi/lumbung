package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"lumbung/services/api/internal/kernel/ids"
)

// HashToken returns the hex SHA-256 of an opaque token. Refresh and reset tokens are
// stored only in this form (SRS-AUTH-005, SRS-AUTH-010).
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Session is one refresh token of a login. Rotation creates a new session in the same
// family; reusing a rotated token revokes the whole family (SRS-AUTH-005).
type Session struct {
	ID        ids.ID
	UserID    ids.ID
	FamilyID  ids.ID
	ExpiresAt time.Time
	RotatedAt *time.Time
	RevokedAt *time.Time
}

// RefreshOutcome is the decision for a presented refresh token.
type RefreshOutcome int

const (
	// RefreshOK means the token may be rotated.
	RefreshOK RefreshOutcome = iota
	// RefreshReuse means an already-rotated token was presented: revoke the family.
	RefreshReuse
	// RefreshDenied means the session is revoked or expired.
	RefreshDenied
)

// DecideRefresh applies the rotation rules to a stored session at instant now.
func DecideRefresh(s Session, now time.Time) RefreshOutcome {
	switch {
	case s.RevokedAt != nil:
		return RefreshDenied
	case s.RotatedAt != nil:
		return RefreshReuse
	case !now.Before(s.ExpiresAt):
		return RefreshDenied
	}
	return RefreshOK
}

// PasswordReset is a single-use reset token record.
type PasswordReset struct {
	ID            ids.ID
	UserID        ids.ID
	ExpiresAt     time.Time
	UsedAt        *time.Time
	InvalidatedAt *time.Time
}

// Usable reports whether the reset may still be used at now (SRS-AUTH-010, 011).
func (r PasswordReset) Usable(now time.Time) bool {
	return r.UsedAt == nil && r.InvalidatedAt == nil && now.Before(r.ExpiresAt)
}
