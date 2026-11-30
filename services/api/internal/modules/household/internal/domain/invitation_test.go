package domain

import (
	"strings"
	"testing"
	"time"
)

func intp(i int) *int { return &i }

// SRS-HH-008: default 72 h, 1–168 h.
func TestInvitationTTL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   *int
		want time.Duration
		code string
	}{
		{nil, 72 * time.Hour, ""},
		{intp(1), time.Hour, ""},
		{intp(168), 168 * time.Hour, ""},
		{intp(0), 0, "out_of_range"},
		{intp(169), 0, "out_of_range"},
		{intp(-5), 0, "out_of_range"},
	}
	for _, tt := range tests {
		got, err := InvitationTTL("expires_in_hours", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("InvitationTTL(%v) = %v, %q; want %v, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

// BR-012: expired pending invitations count as expired; others keep their status.
func TestEffectiveStatus(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		status  string
		expires time.Time
		want    string
		usable  bool
	}{
		{StatusPending, now.Add(time.Minute), StatusPending, true},
		{StatusPending, now, StatusExpired, false},
		{StatusPending, now.Add(-time.Hour), StatusExpired, false},
		{StatusAccepted, now.Add(time.Hour), StatusAccepted, false},
		{StatusRevoked, now.Add(time.Hour), StatusRevoked, false},
	}
	for _, tt := range tests {
		i := Invitation{Status: tt.status, ExpiresAt: tt.expires}
		if got := i.EffectiveStatus(now); got != tt.want || i.Usable(now) != tt.usable {
			t.Errorf("%s expiring %v: %s/%v; want %s/%v", tt.status, tt.expires, got, i.Usable(now), tt.want, tt.usable)
		}
	}
}

// SRS-HH-007: hex SHA-256, 64 characters, deterministic.
func TestHashToken(t *testing.T) {
	t.Parallel()
	h := HashToken("abc")
	if len(h) != 64 || h != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" || HashToken("abd") == h {
		t.Fatalf("HashToken = %s", h)
	}
	if e := InvitationInvalid(); errCode(e) != "invitation_invalid" {
		t.Fatalf("InvitationInvalid code = %s", errCode(e))
	}
}

func TestNormalizeInviteEmail(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want, code string }{
		{" Budi@Mail.com ", "Budi@Mail.com", ""},
		{"", "", "required"},
		{"budi", "", "invalid_format"},
		{"budi@mail", "", "invalid_format"},
		{"Budi <budi@mail.com>", "", "invalid_format"},
		{strings.Repeat("b", 250) + "@m.com", "", "too_long"},
	}
	for _, tt := range tests {
		got, err := NormalizeEmail("email", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("NormalizeEmail(%q) = %q, %q; want %q, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

// SRS-HH-009, AC-005-3.
func TestEmailMatches(t *testing.T) {
	t.Parallel()
	e := "Budi@Mail.com"
	email := Invitation{Kind: KindEmail, Email: &e}
	if !email.EmailMatches("budi@mail.com") || !email.EmailMatches(" BUDI@MAIL.COM ") || email.EmailMatches("cici@mail.com") {
		t.Fatal("email invitations match their address only, case-insensitively")
	}
	if !(Invitation{Kind: KindLink}).EmailMatches("anyone@mail.com") || (Invitation{Kind: KindEmail}).EmailMatches("x@mail.com") {
		t.Fatal("links match anyone; an email invitation without email matches nobody")
	}
}

func TestMaskEmail(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"budi@mail.com": "b***@mail.com", "élan@x.id": "é***@x.id", "nope": "***", "@x.id": "***"} {
		if got := MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q; want %q", in, got, want)
		}
	}
	if errCode(InvitationLimit()) != "invitation_limit" {
		t.Fatal("limit code")
	}
}
