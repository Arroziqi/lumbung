// Package notification sends outgoing email (module map: notification, no schema).
// Only this root package is public; everything under internal/ is private.
package notification

import (
	"log/slog"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/notification/internal/adapters/smtp"
	"lumbung/services/api/internal/modules/notification/internal/adapters/subscribers"
	"lumbung/services/api/internal/modules/notification/internal/app"
	"lumbung/services/api/internal/platform/events"
)

// Deps are the settings this module needs.
type Deps struct {
	SMTPURL    string // empty: email is disabled and only logged
	MailFrom   string
	WebBaseURL string
	Log        *slog.Logger
	// Invitations records sent invitation emails (household contract).
	Invitations household.InvitationDelivery
}

// Module wires the notification use cases.
type Module struct {
	reset       app.SendPasswordReset
	invite      app.SendInvitation
	invitations household.InvitationDelivery
}

// New constructs the module; it fails on an invalid SMTP_URL.
func New(d Deps) (*Module, error) {
	var mailer app.Mailer = smtp.Disabled{Log: d.Log}
	if d.SMTPURL != "" {
		m, err := smtp.New(d.SMTPURL, d.MailFrom)
		if err != nil {
			return nil, err
		}
		mailer = m
	}
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return &Module{
		reset:       app.SendPasswordReset{Mailer: mailer, WebBaseURL: d.WebBaseURL, Location: loc},
		invite:      app.SendInvitation{Mailer: mailer, Location: loc, Enabled: d.SMTPURL != ""},
		invitations: d.Invitations,
	}, nil
}

// Routes: the module has no HTTP endpoints.
func (m *Module) Routes(chi.Router) {}

// Subscribe registers email senders for other modules' events (after commit).
func (m *Module) Subscribe(b *events.Bus) {
	b.Subscribe(identity.PasswordResetRequested{}.EventName(), "notification.SendPasswordReset", events.AfterCommit, subscribers.PasswordReset(m.reset))
	if m.invitations != nil {
		b.Subscribe(household.InvitationCreated{}.EventName(), "notification.SendInvitation", events.AfterCommit, subscribers.Invitation(m.invite, m.invitations))
	}
}
