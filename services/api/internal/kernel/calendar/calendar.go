// Package calendar provides calendar dates, periods (months), ISO weeks (Monday start)
// and week∩month segments (BR-005, docs/04-domain/budget-engine.md §1–2).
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

func (d Date) String() string               { return d.t.Format(time.DateOnly) }
func (d Date) Time() time.Time              { return d.t }
func (d Date) IsZero() bool                 { return d.t.IsZero() }
func (d Date) AddDays(n int) Date           { return Date{d.t.AddDate(0, 0, n)} }
func (d Date) Before(o Date) bool           { return d.t.Before(o.t) }
func (d Date) After(o Date) bool            { return d.t.After(o.t) }
func (d Date) Equal(o Date) bool            { return d.t.Equal(o.t) }
func (d Date) Weekday() time.Weekday        { return d.t.Weekday() }
func (d Date) Period() Period               { return Period{Year: d.t.Year(), Month: d.t.Month()} }
func (d Date) DaysUntil(o Date) int         { return int(o.t.Sub(d.t).Hours() / 24) }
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

// Period is a calendar month.
type Period struct {
	Year  int
	Month time.Month
}

// ParsePeriod parses YYYY-MM.
func ParsePeriod(s string) (Period, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Period{}, fmt.Errorf("%w: period %q", ErrDate, s)
	}
	return Period{Year: t.Year(), Month: t.Month()}, nil
}

func (p Period) String() string   { return fmt.Sprintf("%04d-%02d", p.Year, int(p.Month)) }
func (p Period) First() Date      { return NewDate(p.Year, p.Month, 1) }
func (p Period) Last() Date       { return NewDate(p.Year, p.Month+1, 0) }
func (p Period) Days() int        { return p.First().DaysUntil(p.Last()) + 1 }
func (p Period) Add(n int) Period { return NewDate(p.Year, p.Month+time.Month(n), 1).Period() }
func (p Period) Contains(d Date) bool {
	return !d.Before(p.First()) && !d.After(p.Last())
}

// Segment is the intersection of one calendar week with one period.
type Segment struct {
	WeekStart Date
	Start     Date
	End       Date
	Days      int
}

// Segments returns the contiguous week∩month segments covering period p (4–6 items).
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
