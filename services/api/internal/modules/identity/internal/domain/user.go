// Package domain holds identity rules: credential validation (SRS-AUTH-001..003, 010),
// token hashing and session lifetimes. Pure: no I/O, no clock.
package domain

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

const (
	// RefreshTTL is the sliding lifetime of a refresh session (SRS-AUTH-004).
	RefreshTTL = 30 * 24 * time.Hour
	// ResetTTL is the lifetime of a password reset token (SRS-AUTH-010).
	ResetTTL = 60 * time.Minute

	maxEmail    = 254
	minPassword = 8
	maxPassword = 128
	minName     = 2
	maxName     = 150
)

// User is an account. PasswordHash is an encoded Argon2id hash, never plaintext.
type User struct {
	ID           ids.ID
	Email        string
	PasswordHash string
	FullName     string
	Locale       string
	// AvatarETag identifies the stored profile photo; empty without one (ADR-0016).
	AvatarETag string
}

// NormalizeEmail trims the address and checks its format and length. The stored form
// keeps the user's case; uniqueness and lookups use lower-case (SRS-AUTH-002).
func NormalizeEmail(field, s string) (string, *apperr.FieldError) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", &apperr.FieldError{Field: field, Code: "required"}
	case utf8.RuneCountInString(s) > maxEmail:
		return "", &apperr.FieldError{Field: field, Code: "too_long"}
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || a.Name != "" || !strings.Contains(s[strings.LastIndex(s, "@")+1:], ".") {
		return "", &apperr.FieldError{Field: field, Code: "invalid_format"}
	}
	return s, nil
}

// ValidatePassword checks the 8–128 character rule (SRS-AUTH-003). Characters are
// Unicode code points; the password is not trimmed.
func ValidatePassword(field, p string) *apperr.FieldError {
	n := utf8.RuneCountInString(p)
	switch {
	case n == 0:
		return &apperr.FieldError{Field: field, Code: "required"}
	case n < minPassword:
		return &apperr.FieldError{Field: field, Code: "too_short"}
	case n > maxPassword:
		return &apperr.FieldError{Field: field, Code: "too_long"}
	}
	return nil
}

// NormalizeFullName trims the name and checks 2–150 characters.
func NormalizeFullName(field, s string) (string, *apperr.FieldError) {
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	switch {
	case n == 0:
		return "", &apperr.FieldError{Field: field, Code: "required"}
	case n < minName:
		return "", &apperr.FieldError{Field: field, Code: "too_short"}
	case n > maxName:
		return "", &apperr.FieldError{Field: field, Code: "too_long"}
	}
	return s, nil
}

// Collect turns optional field errors into a validation error, or nil when all are nil.
func Collect(errs ...*apperr.FieldError) error {
	var fields []apperr.FieldError
	for _, e := range errs {
		if e != nil {
			fields = append(fields, *e)
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return apperr.Validation(fields...)
}
