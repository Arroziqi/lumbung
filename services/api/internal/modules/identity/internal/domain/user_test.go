package domain

import (
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
)

func code(e *apperr.FieldError) string {
	if e == nil {
		return ""
	}
	return e.Code
}

// SRS-AUTH-002: trimmed, case kept, format checked.
func TestNormalizeEmail(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want, code string }{
		{"  Ani@Mail.com ", "Ani@Mail.com", ""},
		{"budi.santoso+rumah@mail.co.id", "budi.santoso+rumah@mail.co.id", ""},
		{"", "", "required"},
		{"ani", "", "invalid_format"},
		{"ani@mail", "", "invalid_format"},
		{"Ani <ani@mail.com>", "", "invalid_format"},
		{strings.Repeat("a", 250) + "@m.com", "", "too_long"},
	}
	for _, tt := range tests {
		got, err := NormalizeEmail("email", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("NormalizeEmail(%q) = %q, %q; want %q, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

// SRS-AUTH-003 / AC-001-3: 8–128 characters, counted as code points.
func TestValidatePassword(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, code string }{
		{"", "required"},
		{"1234567", "too_short"},
		{"12345678", ""},
		{"rahasiaé", ""},
		{strings.Repeat("x", 128), ""},
		{strings.Repeat("x", 129), "too_long"},
	}
	for _, tt := range tests {
		if got := code(ValidatePassword("password", tt.in)); got != tt.code {
			t.Errorf("ValidatePassword(len %d) = %q; want %q", len(tt.in), got, tt.code)
		}
	}
}

func TestNormalizeFullName(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want, code string }{
		{"  Ani   Lestari ", "Ani Lestari", ""},
		{"", "", "required"},
		{"A", "", "too_short"},
		{strings.Repeat("a", 151), "", "too_long"},
	}
	for _, tt := range tests {
		got, err := NormalizeFullName("full_name", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("NormalizeFullName(%q) = %q, %q; want %q, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()
	if Collect(nil, nil) != nil {
		t.Fatal("no errors must give nil")
	}
	err := Collect(&apperr.FieldError{Field: "email", Code: "required"}, nil, &apperr.FieldError{Field: "password", Code: "too_short"})
	e, ok := apperr.As(err)
	if !ok || e.Kind != apperr.KindValidation || len(e.Fields) != 2 {
		t.Fatalf("Collect = %+v", err)
	}
}

func TestHashToken(t *testing.T) {
	t.Parallel()
	h := HashToken("abc")
	if len(h) != 64 || h != HashToken("abc") || h == HashToken("abd") {
		t.Fatalf("HashToken = %q", h)
	}
}

// SRS-AUTH-005: rotation, reuse detection, expiry.
func TestDecideRefresh(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	past := now.Add(-time.Minute)
	tests := []struct {
		name string
		s    Session
		want RefreshOutcome
	}{
		{"active", Session{ExpiresAt: now.Add(time.Hour)}, RefreshOK},
		{"rotated → reuse", Session{ExpiresAt: now.Add(time.Hour), RotatedAt: &past}, RefreshReuse},
		{"revoked", Session{ExpiresAt: now.Add(time.Hour), RevokedAt: &past, RotatedAt: &past}, RefreshDenied},
		{"expired", Session{ExpiresAt: now}, RefreshDenied},
	}
	for _, tt := range tests {
		if got := DecideRefresh(tt.s, now); got != tt.want {
			t.Errorf("%s: DecideRefresh = %v; want %v", tt.name, got, tt.want)
		}
	}
}

// SRS-AUTH-010/011: single use, superseded, 60-minute expiry.
func TestPasswordReset_Usable(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	past := now.Add(-time.Minute)
	if !(PasswordReset{ExpiresAt: now.Add(time.Minute)}).Usable(now) {
		t.Error("fresh reset must be usable")
	}
	for name, r := range map[string]PasswordReset{
		"used":       {ExpiresAt: now.Add(time.Minute), UsedAt: &past},
		"superseded": {ExpiresAt: now.Add(time.Minute), InvalidatedAt: &past},
		"expired":    {ExpiresAt: now},
	} {
		if r.Usable(now) {
			t.Errorf("%s reset must not be usable", name)
		}
	}
}
