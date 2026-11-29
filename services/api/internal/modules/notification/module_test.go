package notification_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/notification"
	"lumbung/services/api/internal/platform/events"
)

func TestModule_SubscribesToPasswordReset(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := notification.New(notification.Deps{SMTPURL: "bad", Log: log}); err == nil {
		t.Fatal("invalid SMTP_URL must fail")
	}
	m, err := notification.New(notification.Deps{Log: log, WebBaseURL: "http://localhost:3000"})
	if err != nil {
		t.Fatal(err)
	}
	b := events.NewBus()
	m.Subscribe(b)
	// Outside a transaction after-commit handlers run immediately; Disabled mailer logs only.
	if err := b.Publish(context.Background(), identity.PasswordResetRequested{UserID: ids.New(), Email: "a@b.co", Token: "t", ExpiresAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond) // let the background send finish
	m.Routes(nil)
}
