// Package subscribers handles other modules' events for the notification module.
package subscribers

import (
	"context"
	"fmt"
	"time"

	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/notification/internal/app"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/logging"
)

// PasswordReset sends the reset email after the token is committed (SRS-NTF-003).
// Sending runs in the background so the HTTP response time does not depend on whether
// the email exists (no account enumeration by timing, SRS-AUTH-009). Up to 3 attempts;
// a final failure is logged without the link.
func PasswordReset(uc app.SendPasswordReset) events.Handler {
	return func(ctx context.Context, e events.Event) error {
		ev, ok := e.(identity.PasswordResetRequested)
		if !ok {
			return fmt.Errorf("unexpected event %T", e)
		}
		bg := context.WithoutCancel(ctx)
		go func() {
			var err error
			for attempt := 1; attempt <= 3; attempt++ {
				sendCtx, cancel := context.WithTimeout(bg, 30*time.Second)
				err = uc.Execute(sendCtx, ev.Email, ev.FullName, ev.Token, ev.ExpiresAt)
				cancel()
				if err == nil {
					return
				}
				time.Sleep(time.Duration(attempt) * time.Second)
			}
			logging.From(bg).Error("password reset email failed", "user_id", ev.UserID.String(), "err", err)
		}()
		return nil
	}
}
