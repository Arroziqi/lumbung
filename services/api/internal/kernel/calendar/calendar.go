// Package calendar provides calendar dates, budget periods (date ranges, ADR-0031), ISO
// weeks (Monday start) and week∩period segments (BR-005, BR-032,
// docs/04-domain/budget-engine.md §1–2, §9).
// Business code MUST obtain "today" via Today(clock.Now(), householdTZ), never time.Now().
package calendar

import (
	"errors"
	"fmt"
	"time"
)

// Date is a calendar date without time or zone (stored as midnight UTC).
type Date struct{ t time.Time }

// NewDate returns the date y-m-d (normalized like time.Date).
func NewDate(y int, m time.Month, d int) Date { return Date{time.Date(y, m, d, 0, 0, 0, 0, time.UTC)} }

// ErrDate is returned for malformed dates or periods.
var ErrDate = errors.New("calendar: invalid date")

// ParseDate parses YYYY-MM-DD.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return Date{}, fmt.Errorf("%w: %q", ErrDate, s)
	}
	return Date{t}, nil
}

// Today returns the calendar date of instant now in location loc.
func Today(now time.Time, loc *time.Location) Date {
	y, m, d := now.In(loc).Date()
	return NewDate(y, m, d)
}

func (d Date) String() string        { return d.t.Format(time.DateOnly) }
func (d Date) Time() time.Time       { return d.t }
func (d Date) IsZero() bool          { return d.t.IsZero() }
func (d Date) AddDays(n int) Date    { return Date{d.t.AddDate(0, 0, n)} }
func (d Date) Before(o Date) bool    { return d.t.Before(o.t) }
func (d Date) After(o Date) bool     { return d.t.After(o.t) }
func (d Date) Equal(o Date) bool     { return d.t.Equal(o.t) }
func (d Date) Weekday() time.Weekday { return d.t.Weekday() }
func (d Date) Year() int             { return d.t.Year() }
func (d Date) Month() time.Month     { return d.t.Month() }
func (d Date) Day() int              { return d.t.Day() }
func (d Date) DaysUntil(o Date) int  { return int(o.t.Sub(d.t).Hours() / 24) }

// Period returns the calendar month of d: the budget period with start day 1. Code that
// knows the household's start day uses PeriodOf (BR-032).
func (d Date) Period() Period               { return MonthOf(d) }
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler (YYYY-MM-DD).
func (d *Date) UnmarshalText(b []byte) error {
	v, err := ParseDate(string(b))
	if err != nil {
		return err
	}
	*d = v
	return nil
}

// MondayOnOrBefore returns the Monday that starts d's calendar week.
func MondayOnOrBefore(d Date) Date {
	offset := (int(d.Weekday()) + 6) % 7 // Monday=0 … Sunday=6
	return d.AddDays(-offset)
}

// Period is a budget period: the date range [Start, End] (ADR-0031, BR-032). Its key is
// Start. A calendar month is the period with start day 1.
type Period struct {
	Start Date
	End   Date
}

// MinStartDay and MaxStartDay bound a household's period start day (SRS-PER-001).
const (
	MinStartDay = 1
	MaxStartDay = 28
)

// Month returns the calendar month y-m as a period.
func Month(y int, m time.Month) Period {
	return Period{Start: NewDate(y, m, 1), End: NewDate(y, m+1, 0)}
}

// MonthOf returns the calendar month containing d.
func MonthOf(d Date) Period { return Month(d.Year(), d.Month()) }

// PeriodOf returns the regular period with start day s (1–28) that contains d
// (budget engine §9): [s of M, (s − 1) of M+1].
func PeriodOf(d Date, s int) Period {
	start := NewDate(d.Year(), d.Month(), s)
	if d.Day() < s {
		start = NewDate(d.Year(), d.Month()-1, s)
	}
	return Period{Start: start, End: NewDate(start.Year(), start.Month()+1, s-1)}
}

// NextDayOn returns the first date on or after d whose day of the month is s (1–28).
func NextDayOn(d Date, s int) Date {
	if d.Day() <= s {
		return NewDate(d.Year(), d.Month(), s)
	}
	return NewDate(d.Year(), d.Month()+1, s)
}

// ParsePeriod parses YYYY-MM as a calendar month.
func ParsePeriod(s string) (Period, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Period{}, fmt.Errorf("%w: period %q", ErrDate, s)
	}
	return Month(t.Year(), t.Month()), nil
}

// IsMonth reports whether p is exactly one calendar month.
func (p Period) IsMonth() bool { return p == MonthOf(p.Start) }

// Key is the period's start date, YYYY-MM-DD (BR-032 rule 2).
func (p Period) Key() string { return p.Start.String() }

// String is the period's API form: YYYY-MM for a calendar month (unchanged from MVP 1),
// otherwise the start date (ADR-0031 decision 4).
func (p Period) String() string {
	if p.IsMonth() {
		return fmt.Sprintf("%04d-%02d", p.Start.Year(), int(p.Start.Month()))
	}
	return p.Key()
}

func (p Period) First() Date { return p.Start }
func (p Period) Last() Date  { return p.End }
func (p Period) Days() int   { return p.Start.DaysUntil(p.End) + 1 }

// Add returns the calendar month n months after the month p starts in. It is meant for
// calendar months (start day 1).
func (p Period) Add(n int) Period { return Month(p.Start.Year(), p.Start.Month()+time.Month(n)) }
func (p Period) Contains(d Date) bool {
	return !d.Before(p.Start) && !d.After(p.End)
}

// Segment is the intersection of one calendar week with one period.
type Segment struct {
	WeekStart Date
	Start     Date
	End       Date
	Days      int
}

// Segments returns the contiguous week∩period segments covering period p, in order
// (4–6 items for a regular period; 1–6 for a transition period).
func Segments(p Period) []Segment {
	last := p.Last()
	var out []Segment
	for d := p.First(); !d.After(last); {
		ws := MondayOnOrBefore(d)
		end := ws.AddDays(6)
		if end.After(last) {
			end = last
		}
		out = append(out, Segment{WeekStart: ws, Start: d, End: end, Days: d.DaysUntil(end) + 1})
		d = end.AddDays(1)
	}
	return out
}
