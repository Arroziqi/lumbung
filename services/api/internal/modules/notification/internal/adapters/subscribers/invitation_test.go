package subscribers

import (
	"context"
	"errors"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/notification/internal/app"
	"lumbung/services/api/internal/modules/notification/internal/domain"
)

type mailer struct {
	sent []domain.Message
	err  error
}

func (m *mailer) Send(_ context.Context, msg domain.Message) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, msg)
	return nil
}

type recorder struct{ ids []ids.ID }

func (r *recorder) InvitationSent(_ context.Context, id ids.ID) error {
	r.ids = append(r.ids, id)
	return nil
}

// SRS-NTF-001, SRS-HH-011, AC-005-1, AC-005-2: one send through the Mailer port; success is recorded, failure is not and
// never fails the handler (no retry, the invitation stays).
func TestInvitation(t *testing.T) {
	t.Parallel()
	ev := household.InvitationCreated{InvitationID: ids.New(), HouseholdID: ids.New(), Email: "budi@mail.com", InviterName: "Ani", HouseholdName: "Keluarga Ani", URL: "http://x/invite#t=tok", ExpiresAt: time.Now()}
	tests := []struct {
		name     string
		m        *mailer
		enabled  bool
		recorded int
	}{
		{"sent", &mailer{}, true, 1},
		{"provider fails", &mailer{err: errors.New("smtp down")}, true, 0},
		{"email disabled", &mailer{}, false, 0},
	}
	for _, tt := range tests {
		rec := &recorder{}
		h := Invitation(app.SendInvitation{Mailer: tt.m, Location: time.UTC, Enabled: tt.enabled}, rec)
		if err := h(context.Background(), ev); err != nil {
			t.Fatalf("%s: handler error %v", tt.name, err)
		}
		if len(rec.ids) != tt.recorded {
			t.Fatalf("%s: recorded %v", tt.name, rec.ids)
		}
		if tt.recorded == 1 && (len(tt.m.sent) != 1 || tt.m.sent[0].To != "budi@mail.com") {
			t.Fatalf("%s: sent %+v", tt.name, tt.m.sent)
		}
	}
	if err := Invitation(app.SendInvitation{}, &recorder{})(context.Background(), household.MemberJoined{}); err == nil {
		t.Fatal("a foreign event must be an error")
	}
}
