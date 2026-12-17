// Package apperr defines typed application errors with stable codes
// (docs/06-api/api-guidelines.md §4.1). The HTTP layer maps Kind to a status.
package apperr

import (
	"errors"
	"fmt"
	"time"
)

// Kind classifies an error for transport mapping.
type Kind int

const (
	KindInternal Kind = iota
	KindValidation
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindConflict
	KindBadRequest
	KindRateLimited
	// KindUnavailable is a dependency that is off or not answering (503).
	KindUnavailable
)

// FieldError describes one invalid field.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}

// Error is an application error with a stable machine-readable code.
type Error struct {
	Kind    Kind
	Code    string
	Message string
	Fields  []FieldError
	Err     error // wrapped cause (never shown to clients)
	// RetryAfter, when > 0, is sent as the Retry-After header (rate limits).
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Err }

// As extracts an *Error from err.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}

func newErr(k Kind, code, msg string) *Error { return &Error{Kind: k, Code: code, Message: msg} }

// Validation returns a validation_failed error with field errors.
func Validation(fields ...FieldError) *Error {
	e := newErr(KindValidation, "validation_failed", "validation failed")
	e.Fields = fields
	return e
}

func NotFound() *Error  { return newErr(KindNotFound, "not_found", "resource not found") }
func Forbidden() *Error { return newErr(KindForbidden, "forbidden", "not allowed") }
func Unauthenticated(code string) *Error {
	if code == "" {
		code = "unauthenticated"
	}
	return newErr(KindUnauthenticated, code, "authentication required")
}
func Conflict(code, msg string) *Error   { return newErr(KindConflict, code, msg) }
func BadRequest(code, msg string) *Error { return newErr(KindBadRequest, code, msg) }
func RateLimited() *Error                { return newErr(KindRateLimited, "rate_limited", "too many requests") }

// Unavailable is a dependency that is off, failing or too slow (503, e.g.
// ocr_unavailable, ADR-0035); the cause is logged, never returned to clients.
func Unavailable(code string, cause error) *Error {
	e := newErr(KindUnavailable, code, "service unavailable")
	e.Err = cause
	return e
}

// RateLimitedFor returns rate_limited with a Retry-After hint.
func RateLimitedFor(d time.Duration) *Error {
	e := RateLimited()
	e.RetryAfter = d
	return e
}

// Internal wraps an unexpected error; details are logged, never returned to clients.
func Internal(err error) *Error {
	e := newErr(KindInternal, "internal_error", "internal error")
	e.Err = err
	return e
}
