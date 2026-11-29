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

// Fixed is a clock frozen at T (tests, APP_ENV=test fixtures).
type Fixed struct{ T time.Time }

// Now returns T.
func (f Fixed) Now() time.Time { return f.T }
