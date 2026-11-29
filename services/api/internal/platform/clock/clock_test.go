package clock

import (
	"testing"
	"time"
)

func TestSystem_NowIsUTC(t *testing.T) {
	t.Parallel()
	if loc := (System{}).Now().Location(); loc != time.UTC {
		t.Fatalf("location = %v; want UTC", loc)
	}
}

func TestFixed_Now(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.November, 29, 8, 0, 0, 0, time.UTC)
	if got := (Fixed{T: at}).Now(); !got.Equal(at) {
		t.Fatalf("Now = %v; want %v", got, at)
	}
}
