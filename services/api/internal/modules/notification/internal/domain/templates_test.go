package domain

import (
	"strings"
	"testing"
	"time"
)

func TestResetLink(t *testing.T) {
	t.Parallel()
	if got := ResetLink("https://lumbung-web.vercel.app/", "abc"); got != "https://lumbung-web.vercel.app/reset-password#t=abc" {
		t.Fatalf("ResetLink = %q", got)
	}
}

// SRS-NTF-002: Indonesian, contains the link and its validity, nothing else secret.
func TestPasswordReset(t *testing.T) {
	t.Parallel()
	wib := time.FixedZone("WIB", 7*3600)
	exp := time.Date(2026, 11, 29, 1, 0, 0, 0, time.UTC)
	m := PasswordReset("ani@mail.com", "Ani Lestari", "http://x/reset-password#t=tok", exp, wib)
	for _, want := range []string{"Halo Ani Lestari", "http://x/reset-password#t=tok", "60 menit", "29/11/2026 08:00 WIB"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body misses %q:\n%s", want, m.Body)
		}
	}
	if m.To != "ani@mail.com" || m.Subject == "" {
		t.Fatalf("message = %+v", m)
	}
	if !strings.Contains(PasswordReset("a@b.co", " ", "l", exp, wib).Body, "Halo kamu") {
		t.Error("empty name must fall back")
	}
}

// US-005, SRS-NTF-002: Indonesian, names the inviter and household, holds the link and
// its validity.
func TestInvitation(t *testing.T) {
	t.Parallel()
	wib := time.FixedZone("WIB", 7*3600)
	exp := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	m := Invitation("budi@mail.com", "Ani Lestari", "Keluarga Ani", "http://x/invite#t=tok", exp, wib)
	for _, want := range []string{"Ani Lestari mengundangmu", `"Keluarga Ani"`, "http://x/invite#t=tok", "03/12/2026 08:00 WIB", "sekali"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body misses %q:\n%s", want, m.Body)
		}
	}
	if m.To != "budi@mail.com" || m.Subject != "Undangan bergabung ke Keluarga Ani di Lumbung" {
		t.Fatalf("message = %+v", m)
	}
	if !strings.Contains(Invitation("a@b.co", " ", "R", "l", exp, wib).Body, "Seseorang mengundangmu") {
		t.Fatal("blank inviter name")
	}
}
