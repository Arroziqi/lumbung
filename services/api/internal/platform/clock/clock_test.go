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

func TestShifted_StartsAtTheGivenInstantAndAdvances(t *testing.T) {
	t.Parallel()
	real := time.Date(2026, time.December, 1, 3, 0, 0, 0, time.UTC)
	start := time.Date(2026, time.November, 18, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	c := startingAt(start, func() time.Time { return real })
	if got := c.Now(); !got.Equal(start) || got.Location() != time.UTC {
		t.Fatalf("Now = %v; want %v in UTC", got, start)
	}
	real = real.Add(90 * time.Second)
	if got := c.Now(); !got.Equal(start.Add(90 * time.Second)) {
		t.Fatalf("after 90s Now = %v; want %v", got, start.Add(90*time.Second))
	}
}

func TestStartingAt_UsesTheRealClock(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, time.November, 18, 3, 0, 0, 0, time.UTC)
	if got := StartingAt(start).Now(); got.Before(start) || got.Sub(start) > time.Minute {
		t.Fatalf("Now = %v; want just after %v", got, start)
	}
}
