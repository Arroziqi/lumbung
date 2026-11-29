// Package app holds the notification use cases. Mail goes through the Mailer port
// (SRS-NTF-001): SMTP locally (Mailpit) and in production (Gmail SMTP, ADR-0013).
package app

import (
	"context"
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
