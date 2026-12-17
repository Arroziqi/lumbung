package apperr

import (
	"errors"
	"fmt"
	"testing"
)

func TestAsThroughWrapping(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("record transaction: %w", Conflict("version_conflict", "stale version"))
	e, ok := As(err)
	if !ok || e.Code != "version_conflict" || e.Kind != KindConflict {
		t.Fatalf("As = %+v, %v", e, ok)
	}
	if _, ok := As(errors.New("plain")); ok {
		t.Fatal("plain error must not match")
	}
	in := Internal(errors.New("db down"))
	if !errors.Is(in, in.Err) || in.Code != "internal_error" {
		t.Fatal("Internal must wrap the cause")
	}
}

func TestConstructors_KindsAndCodes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  *Error
		kind Kind
		code string
	}{
		{"validation", Validation(FieldError{Field: "amount", Code: "too_large"}), KindValidation, "validation_failed"},
		{"not found", NotFound(), KindNotFound, "not_found"},
		{"forbidden", Forbidden(), KindForbidden, "forbidden"},
		{"unauthenticated default", Unauthenticated(""), KindUnauthenticated, "unauthenticated"},
		{"unauthenticated custom", Unauthenticated("token_expired"), KindUnauthenticated, "token_expired"},
		{"bad request", BadRequest("bad_json", "malformed body"), KindBadRequest, "bad_json"},
		{"rate limited", RateLimited(), KindRateLimited, "rate_limited"},
		{"unavailable", Unavailable("ocr_unavailable", nil), KindUnavailable, "ocr_unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.err.Kind != tc.kind || tc.err.Code != tc.code {
				t.Fatalf("got kind=%v code=%q; want kind=%v code=%q", tc.err.Kind, tc.err.Code, tc.kind, tc.code)
			}
		})
	}
	if f := Validation(FieldError{Field: "amount"}).Fields; len(f) != 1 || f[0].Field != "amount" {
		t.Fatalf("Validation fields = %+v", f)
	}
}

func TestError_Message(t *testing.T) {
	t.Parallel()
	if got := NotFound().Error(); got != "not_found: resource not found" {
		t.Errorf("Error() = %q", got)
	}
	if got := Internal(errors.New("db down")).Error(); got != "internal_error: internal error: db down" {
		t.Errorf("Error() with cause = %q", got)
	}
}
