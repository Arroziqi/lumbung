// Package app holds the notification use cases. Mail goes through the Mailer port
// (SRS-NTF-001): SMTP locally (Mailpit) and in production (Gmail SMTP, ADR-0013).
package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/modules/notification/internal/domain"
)

// Mailer sends one message.
type Mailer interface {
	Send(ctx context.Context, m domain.Message) error
}

// SendPasswordReset emails the reset link (SRS-NTF-003).
type SendPasswordReset struct {
	Mailer     Mailer
	WebBaseURL string
	Location   *time.Location
}

// Execute builds and sends the email. Errors never include the link.
func (uc SendPasswordReset) Execute(ctx context.Context, to, fullName, token string, expires time.Time) error {
	link := domain.ResetLink(uc.WebBaseURL, token)
	return uc.Mailer.Send(ctx, domain.PasswordReset(to, fullName, link, expires, uc.Location))
}

// SendInvitation emails an invitation link (US-005, SRS-NTF-001..002).
type SendInvitation struct {
	Mailer   Mailer
	Location *time.Location
	// Enabled is false when SMTP_URL is empty: nothing is sent, so nothing is recorded.
	Enabled bool
}

// Execute builds and sends the email. Errors never include the link.
func (uc SendInvitation) Execute(ctx context.Context, to, inviterName, householdName, link string, expires time.Time) error {
	if !uc.Enabled {
		return ErrDisabled
	}
	return uc.Mailer.Send(ctx, domain.Invitation(to, inviterName, householdName, link, expires, uc.Location))
}

// ErrDisabled reports that email is not configured (SMTP_URL empty).
var ErrDisabled = errors.New("email is disabled: SMTP_URL is not set")
