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
