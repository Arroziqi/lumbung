package domain

import (
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
)

func code(e *apperr.FieldError) string {
	if e == nil {
		return ""
	}
	return e.Code
}

func ptr(s string) *string { return &s }

// SRS-HH-001 / AC-003-3: 2–150 characters after collapsing whitespace.
func TestNormalizeName(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want, code string }{
		{"  Keluarga   Ani ", "Keluarga Ani", ""},
		{"Ab", "Ab", ""},
		{"", "", "required"},
		{"   ", "", "required"},
		{"A", "", "too_short"},
		{"é", "", "too_short"},
		{strings.Repeat("é", 150), strings.Repeat("é", 150), ""},
		{strings.Repeat("x", 151), "", "too_long"},
	}
	for _, tt := range tests {
		got, err := NormalizeName("name", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("NormalizeName(%q) = %q, %q; want %q, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

// SRS-HH-001 / AC-003-4: default Asia/Jakarta; otherwise a valid IANA zone.
func TestNormalizeTimezone(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in         *string
		want, code string
	}{
		{nil, "Asia/Jakarta", ""},
		{ptr("Asia/Makassar"), "Asia/Makassar", ""},
		{ptr(" Asia/Jayapura "), "Asia/Jayapura", ""},
		{ptr("UTC"), "UTC", ""},
		{ptr(""), "", "invalid_timezone"},
		{ptr("Local"), "", "invalid_timezone"},
		{ptr("Mars/Olympus"), "", "invalid_timezone"},
		{ptr("../etc/passwd"), "", "invalid_timezone"},
		{ptr(strings.Repeat("A", 65)), "", "invalid_timezone"},
	}
	for _, tt := range tests {
		got, err := NormalizeTimezone("timezone", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("NormalizeTimezone(%v) = %q, %q; want %q, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()
	if Collect(nil, nil) != nil {
		t.Fatal("no field errors must give nil")
	}
	err := Collect(&apperr.FieldError{Field: "name", Code: "required"}, nil, &apperr.FieldError{Field: "timezone", Code: "invalid_timezone"})
	e, ok := apperr.As(err)
	if !ok || e.Kind != apperr.KindValidation || len(e.Fields) != 2 {
		t.Fatalf("Collect = %v; want validation error with 2 fields", err)
	}
}

// SRS §4: only owners manage the household.
func TestCanManage(t *testing.T) {
	t.Parallel()
	if !CanManage(actor.Actor{Role: actor.RoleOwner}) || CanManage(actor.Actor{Role: actor.RoleMember}) {
		t.Fatal("CanManage must be true for owner only")
	}
}
