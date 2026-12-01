package subscribers

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/notification/internal/app"
	"lumbung/services/api/internal/modules/notification/internal/domain"
	"lumbung/services/api/internal/platform/logging"
)

// syncMailer is safe for the subscriber's background goroutine.
type syncMailer struct {
	mu       sync.Mutex
	sent     []domain.Message
	attempts int
	fail     bool
	done     chan struct{} // closed after the third attempt when failing
}

func (m *syncMailer) Send(_ context.Context, msg domain.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts++
	if m.fail {
		if m.attempts == 3 {
			close(m.done)
		}
		return errors.New("smtp down")
	}
	m.sent = append(m.sent, msg)
	close(m.done)
	return nil
}

// syncBuffer is a log sink read while the goroutine may still write.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// SRS-NTF-003, SRS-AUTH-009: the reset email goes to the user with the link, outside
// the request; a provider that keeps failing gets 3 attempts and the failure is logged
// without the token (found untested by the M5.5 release traceability audit).
func TestPasswordReset(t *testing.T) {
	t.Parallel()
	ev := identity.PasswordResetRequested{UserID: ids.New(), Email: "ani@mail.com", FullName: "Ani", Token: "rahasia-token-123", ExpiresAt: time.Now().Add(time.Hour)}
	uc := func(m app.Mailer) app.SendPasswordReset {
		return app.SendPasswordReset{Mailer: m, WebBaseURL: "http://localhost:3000", Location: time.UTC}
	}
	wait := func(t *testing.T, done chan struct{}) {
		t.Helper()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("the background send did not finish")
		}
	}

	t.Run("sent", func(t *testing.T) {
		t.Parallel()
		m := &syncMailer{done: make(chan struct{})}
		ctx, cancel := context.WithCancel(context.Background())
		if err := PasswordReset(uc(m))(ctx, ev); err != nil {
			t.Fatal(err)
		}
		cancel() // the request is over; the send must not depend on its context
		wait(t, m.done)
		m.mu.Lock()
		defer m.mu.Unlock()
		if len(m.sent) != 1 || m.sent[0].To != "ani@mail.com" || !strings.Contains(m.sent[0].Body, "rahasia-token-123") {
			t.Fatalf("sent %+v", m.sent)
		}
	})

	t.Run("provider keeps failing", func(t *testing.T) {
		t.Parallel()
		m := &syncMailer{fail: true, done: make(chan struct{})}
		var logs syncBuffer
		ctx := logging.With(context.Background(), slog.New(slog.NewTextHandler(&logs, nil)))
		if err := PasswordReset(uc(m))(ctx, ev); err != nil {
			t.Fatalf("a send failure must not fail the handler: %v", err)
		}
		wait(t, m.done)
		deadline := time.Now().Add(10 * time.Second)
		for !strings.Contains(logs.String(), "password reset email failed") {
			if time.Now().After(deadline) {
				t.Fatalf("no failure log; got %q", logs.String())
			}
			time.Sleep(50 * time.Millisecond)
		}
		if out := logs.String(); strings.Contains(out, ev.Token) || strings.Contains(out, ev.Email) {
			t.Fatalf("log leaks the link or email: %s", out)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.attempts != 3 {
			t.Fatalf("attempts = %d; want 3", m.attempts)
		}
	})

	if err := PasswordReset(uc(&syncMailer{}))(context.Background(), household.MemberJoined{}); err == nil {
		t.Fatal("a foreign event must be an error")
	}
}
