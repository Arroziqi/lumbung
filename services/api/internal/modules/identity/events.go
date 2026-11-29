package identity

import (
	"time"

	"lumbung/services/api/internal/kernel/ids"
)

// Events published by this module. Each type implements events.Event via EventName().
// Carry IDs and values only; version by name suffix when the shape breaks.

// PasswordResetRequested is published after a reset token is committed (SRS-NTF-003).
// Token is the plaintext reset token: it exists only in memory, is put in the reset link
// and MUST NOT be logged or persisted by subscribers (SRS-AUTH-012).
type PasswordResetRequested struct {
	UserID    ids.ID
	Email     string
	FullName  string
	Token     string
	ExpiresAt time.Time
}

// EventName implements events.Event.
func (PasswordResetRequested) EventName() string { return "identity.PasswordResetRequested.v1" }
