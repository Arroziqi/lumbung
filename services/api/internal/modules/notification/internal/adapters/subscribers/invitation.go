package subscribers

import (
	"context"
	"fmt"
	"time"

	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/notification/internal/app"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/logging"
)

// InvitationSendTimeout bounds the one send attempt. The invitation is already committed
// and the owner waits for the result (email_delivery), so a slow mail server must not
// hold the request; a failure is logged and the owner may resend (SRS-HH-011, AC-005-2).
const InvitationSendTimeout = 5 * time.Second

// Invitation sends the invitation email after the invitation is committed, once, and
// records success through household's InvitationDelivery contract. It never returns an
// error, so the bus does not retry and the HTTP response is not delayed further.
func Invitation(uc app.SendInvitation, delivery household.InvitationDelivery) events.Handler {
	return func(ctx context.Context, e events.Event) error {
		ev, ok := e.(household.InvitationCreated)
		if !ok {
			return fmt.Errorf("unexpected event %T", e)
		}
		log := logging.From(ctx)
		sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), InvitationSendTimeout)
		defer cancel()
		if err := uc.Execute(sendCtx, ev.Email, ev.InviterName, ev.HouseholdName, ev.URL, ev.ExpiresAt); err != nil {
			// No link, no full address in logs (SRS-HH-007, cross-cutting concerns §8).
			log.Error("invitation email failed", "invitation_id", ev.InvitationID.String(), "household_id", ev.HouseholdID.String(), "err", err)
			return nil
		}
		if err := delivery.InvitationSent(context.WithoutCancel(ctx), ev.InvitationID); err != nil {
			log.Error("invitation email sent but not recorded", "invitation_id", ev.InvitationID.String(), "err", err)
		}
		return nil
	}
}
