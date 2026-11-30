// Package domain holds household rules: name and timezone validation (SRS-HH-001),
// roles (SRS-HH-004) and the owner policy. Pure: no I/O, no clock.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

const (
	// DefaultTimezone is used when a household is created without one (AC-003-4).
	DefaultTimezone = "Asia/Jakarta"
	// Currency is the only currency of MVP 1 (ADR-0004).
	Currency = "IDR"

	minName = 2
	maxName = 150
	maxTZ   = 64
)

// Household is the aggregate root. Members are loaded only where a rule needs them.
type Household struct {
	ID        ids.ID
	Name      string
	Timezone  string
	Currency  string
	CreatedBy ids.ID
	CreatedAt time.Time
}

// Membership is a household seen by one of its active members.
type Membership struct {
	Household Household
	Role      actor.Role
}

// NormalizeName collapses whitespace and checks 2–150 characters (SRS-HH-001).
func NormalizeName(field, s string) (string, *apperr.FieldError) {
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

// NormalizeTimezone returns the default for nil (AC-003-4) and otherwise requires a
// valid IANA zone name. "Local" and "" are not IANA names and are rejected.
func NormalizeTimezone(field string, s *string) (string, *apperr.FieldError) {
	if s == nil {
		return DefaultTimezone, nil
	}
	tz := strings.TrimSpace(*s)
	if tz == "" || tz == "Local" || len(tz) > maxTZ {
		return "", &apperr.FieldError{Field: field, Code: "invalid_timezone"}
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return "", &apperr.FieldError{Field: field, Code: "invalid_timezone"}
	}
	return tz, nil
}

// Collect turns field errors into one validation error, or nil when there are none.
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

// CanManage reports whether the actor may change the household, its members and its
// invitations (SRS §4 authorization matrix; domain model §3 CanManageHousehold).
func CanManage(a actor.Actor) bool { return a.IsOwner() }
