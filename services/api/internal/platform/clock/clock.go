// Package clock abstracts the current time so business code is testable.
// Domain and app code MUST use a Clock, never time.Now().
package clock

import "time"

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// System is the real clock.
type System struct{}

// Now returns time.Now() in UTC.
func (System) Now() time.Time { return time.Now().UTC() }

// Fixed is a clock frozen at T (unit and integration tests).
type Fixed struct{ T time.Time }

// Now returns T.
func (f Fixed) Now() time.Time { return f.T }

// Shifted is the real clock moved by a constant offset: it reads start at the moment it
// is made and then advances in real time, so token expiry and rate-limit windows behave
// as with System. Used only for TEST_CLOCK in APP_ENV=test (ADR-0022).
type Shifted struct {
	offset time.Duration
	now    func() time.Time
}

// StartingAt returns a Shifted clock whose Now() equals start at this moment.
func StartingAt(start time.Time) Shifted { return startingAt(start, time.Now) }

func startingAt(start time.Time, now func() time.Time) Shifted {
	return Shifted{offset: start.Sub(now()), now: now}
}

// Now returns the real time plus the offset, in UTC.
func (s Shifted) Now() time.Time { return s.now().Add(s.offset).UTC() }
