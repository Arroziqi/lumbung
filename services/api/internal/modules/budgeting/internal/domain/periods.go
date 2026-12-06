package domain

import (
	"sort"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// PeriodChange is a start-day change (BR-033): from EffectiveFrom on, periods start on
// StartDay, after the transition period [EffectiveFrom, TransitionEnd] when there is one.
type PeriodChange struct {
	EffectiveFrom calendar.Date
	StartDay      int
	TransitionEnd *calendar.Date
}

// Transition returns the change's transition period, if any.
func (c PeriodChange) Transition() (calendar.Period, bool) {
	if c.TransitionEnd == nil {
		return calendar.Period{}, false
	}
	return calendar.Period{Start: c.EffectiveFrom, End: *c.TransitionEnd}, true
}

// Timeline is a household's budget periods (budget engine §9): start day 1 until the
// first change, then each change in EffectiveFrom order. Regular periods are derived;
// only transition periods are stored.
type Timeline struct {
	Changes []PeriodChange
}

// NewTimeline sorts the changes by EffectiveFrom.
func NewTimeline(changes []PeriodChange) Timeline {
	cs := append([]PeriodChange(nil), changes...)
	sort.Slice(cs, func(i, j int) bool { return cs[i].EffectiveFrom.Before(cs[j].EffectiveFrom) })
	return Timeline{Changes: cs}
}

// last returns the index of the last change in effect on d, or -1.
func (t Timeline) last(d calendar.Date) int {
	i := -1
	for k, c := range t.Changes {
		if c.EffectiveFrom.After(d) {
			break
		}
		i = k
	}
	return i
}

// StartDayOn is the start day of the regular periods in effect on d (1 before any change).
func (t Timeline) StartDayOn(d calendar.Date) int {
	if i := t.last(d); i >= 0 {
		return t.Changes[i].StartDay
	}
	return 1
}

// PeriodOf returns the period containing d (BR-032 rule 3: exactly one).
func (t Timeline) PeriodOf(d calendar.Date) calendar.Period {
	i := t.last(d)
	if i < 0 {
		return calendar.PeriodOf(d, 1)
	}
	c := t.Changes[i]
	if tp, ok := c.Transition(); ok && tp.Contains(d) {
		return tp
	}
	return calendar.PeriodOf(d, c.StartDay)
}

// Periods returns the periods overlapping [from, to], in order.
func (t Timeline) Periods(from, to calendar.Date) []calendar.Period {
	var out []calendar.Period
	for d := from; !d.After(to); {
		p := t.PeriodOf(d)
		out = append(out, p)
		d = p.End.AddDays(1)
	}
	return out
}

// IsTransition reports whether p is a stored transition period.
func (t Timeline) IsTransition(p calendar.Period) bool {
	for _, c := range t.Changes {
		if tp, ok := c.Transition(); ok && tp == p {
			return true
		}
	}
	return false
}

// Pending returns the change that has not taken effect on today (at most one, BR-033
// rule 4).
func (t Timeline) Pending(today calendar.Date) (PeriodChange, bool) {
	for _, c := range t.Changes {
		if c.EffectiveFrom.After(today) {
			return c, true
		}
	}
	return PeriodChange{}, false
}

// Applied returns the timeline without changes that take effect after today.
func (t Timeline) Applied(today calendar.Date) Timeline {
	var out []PeriodChange
	for _, c := range t.Changes {
		if !c.EffectiveFrom.After(today) {
			out = append(out, c)
		}
	}
	return Timeline{Changes: out}
}

// ChangeStartDay applies a start-day change to s made on today (BR-033): any pending
// change is dropped (rule 4); the period containing today runs to its end; when the day
// after it is not an s date, a transition period bridges the gap up to the next s date
// (rules 1–2). Changing to the start day already in effect leaves only the dropped
// pending change. It returns the new timeline and the new change, if one is needed.
func (t Timeline) ChangeStartDay(today calendar.Date, s int) (Timeline, *PeriodChange) {
	base := t.Applied(today)
	cur := base.PeriodOf(today)
	from := cur.End.AddDays(1)
	if base.StartDayOn(from) == s {
		return base, nil
	}
	c := PeriodChange{EffectiveFrom: from, StartDay: s}
	if from.Day() != s {
		end := calendar.NextDayOn(from, s).AddDays(-1)
		c.TransitionEnd = &end
	}
	return Timeline{Changes: append(append([]PeriodChange(nil), base.Changes...), c)}, &c
}

// SuggestedBudget is the transition period's suggested amount (BR-033 rule 3): the last
// budget × its days ÷ 30, rounded half up to Rp1.000.
func SuggestedBudget(last money.IDR, days int) money.IDR {
	n := int64(last) * int64(days)
	const unit = 30 * 1000
	return money.IDR((2*n + unit) / (2 * unit) * 1000)
}
