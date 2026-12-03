package app

import (
	"testing"
	"time"
)

// ADR-0025 rule 5: 5 s, doubling, at most 10 minutes.
func TestBackoff(t *testing.T) {
	for attempts, want := range map[int]time.Duration{1: 5 * time.Second, 2: 10 * time.Second, 4: 40 * time.Second, 8: 10 * time.Minute, 50: 10 * time.Minute} {
		if got := backoff(attempts); got != want {
			t.Errorf("backoff(%d) = %v, want %v", attempts, got, want)
		}
	}
	e := &SendError{Err: errText("boom")}
	if e.Error() != "boom" || e.Unwrap() == nil {
		t.Fatal("SendError")
	}
}

type errText string

func (e errText) Error() string { return string(e) }
