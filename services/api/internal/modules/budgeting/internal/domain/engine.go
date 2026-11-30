package domain

import (
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Status of a segment relative to "today" (BR-005).
type Status string

const (
	Planned Status = "planned"
	Current Status = "current"
	Closed  Status = "closed"
)

// Reason of an allocation revision (database schema §6).
type Reason string

const (
	ReasonInitial    Reason = "initial_allocation"
	ReasonRollover   Reason = "week_rollover"
	ReasonBudget     Reason = "budget_changed"
	ReasonCorrection Reason = "transaction_correction"
)

// Segment is one week ∩ month with its stored status and target. A nil target is
// "untracked": the segment ended before the budget existed (SRS-BUD-009).
type Segment struct {
	calendar.Segment
	Status Status
	Target *money.IDR
}

// Budget is a monthly budget and its segments in start order (budget engine §1).
type Budget struct {
	Period   calendar.Period
	Amount   money.IDR
	Segments []Segment
}

// Actuals returns spending from..to inclusive, 0 when from is after to (A(a,b) in §4).
// The use case reads it from ledger (SpendingReader); tests pass a table.
type Actuals func(from, to calendar.Date) money.IDR

// Change is one segment whose target changed; each becomes an allocation revision
// (SRS-BUD-008). Initial allocation records every segment, untracked ones too.
type Change struct {
	Index  int
	Target *money.IDR
	Reason Reason
}

func amount(v money.IDR) *money.IDR { return &v }

func sameTarget(a, b *money.IDR) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// actual is A(a,b), 0 when a > b.
func (f Actuals) between(from, to calendar.Date) money.IDR {
	if from.After(to) {
		return 0
	}
	return f(from, to)
}

func (b *Budget) currentIndex() int {
	for i, s := range b.Segments {
		if s.Status == Current {
			return i
		}
	}
	return -1
}

// assign distributes allocatable over the segments at idx and records the changed ones.
func (b *Budget) assign(allocatable money.IDR, idx []int, reason Reason) []Change {
	days := make([]int, len(idx))
	for k, i := range idx {
		days[k] = b.Segments[i].Days
	}
	var changes []Change
	for k, t := range Distribute(allocatable, days) {
		i := idx[k]
		if sameTarget(b.Segments[i].Target, &t) {
			continue
		}
		b.Segments[i].Target = amount(t)
		changes = append(changes, Change{Index: i, Target: amount(t), Reason: reason})
	}
	return changes
}

// relation of the period to today: -1 past, 0 current, 1 future.
func relation(p calendar.Period, today calendar.Date) int {
	switch {
	case p.First().After(today):
		return 1
	case p.Last().Before(today):
		return -1
	}
	return 0
}

// InitialAllocation creates the budget of period p with amount on today (BR-006,
// budget engine §4.1). Every segment is reported as an initial revision.
func InitialAllocation(p calendar.Period, amt money.IDR, today calendar.Date, actual Actuals) (Budget, []Change) {
	b := Budget{Period: p, Amount: amt}
	for _, s := range calendar.Segments(p) {
		b.Segments = append(b.Segments, Segment{Segment: s, Status: Planned})
	}
	all := make([]int, len(b.Segments))
	for i := range all {
		all[i] = i
	}
	switch relation(p, today) {
	case 1: // future: all planned
		for i, t := range Distribute(amt, days(b.Segments, all)) {
			b.Segments[i].Target = amount(t)
		}
	case -1: // past: all closed, untracked
		for i := range b.Segments {
			b.Segments[i].Status = Closed
		}
	default:
		cur := 0
		for i, s := range b.Segments {
			if !s.Start.After(today) && !s.End.Before(today) {
				cur = i
			}
		}
		for i := 0; i < cur; i++ {
			b.Segments[i].Status = Closed // untracked: target stays nil
		}
		b.Segments[cur].Status = Current
		rest := all[cur:]
		spent := actual.between(p.First(), b.Segments[cur].Start.AddDays(-1))
		for k, t := range Distribute(amt-spent, days(b.Segments, rest)) {
			b.Segments[rest[k]].Target = amount(t)
		}
	}
	changes := make([]Change, 0, len(b.Segments))
	for i, s := range b.Segments {
		changes = append(changes, Change{Index: i, Target: s.Target, Reason: ReasonInitial})
	}
	return b, changes
}

func days(segs []Segment, idx []int) []int {
	out := make([]int, len(idx))
	for k, i := range idx {
		out[k] = segs[i].Days
	}
	return out
}

// OpenSegment rolls over to segment i (BR-008, budget engine §4.2): earlier open
// segments close with their targets frozen; i becomes current; amount minus spending
// before i is distributed over i and the segments after it.
func (b *Budget) OpenSegment(i int, actual Actuals) []Change {
	for j := 0; j < i; j++ {
		if b.Segments[j].Status != Closed {
			b.Segments[j].Status = Closed
		}
	}
	b.Segments[i].Status = Current
	rest := make([]int, 0, len(b.Segments)-i)
	for j := i; j < len(b.Segments); j++ {
		rest = append(rest, j)
	}
	spent := actual.between(b.Period.First(), b.Segments[i].Start.AddDays(-1))
	return b.assign(b.Amount-spent, rest, ReasonRollover)
}

// Reconcile is the idempotent catch-up before every budget read or write (ADR-0007,
// budget engine §4.4): pending rollovers run in order; a current segment that ended
// closes. Running it twice changes nothing the second time.
func (b *Budget) Reconcile(today calendar.Date, actual Actuals) []Change {
	var changes []Change
	for i := range b.Segments {
		s := &b.Segments[i]
		if s.Status == Planned && !s.Start.After(today) {
			changes = append(changes, b.OpenSegment(i, actual)...)
		}
		if s.Status == Current && s.End.Before(today) {
			s.Status = Closed
		}
	}
	return changes
}

// RebalanceFuture redistributes what is left over the planned segments (BR-007,
// budget engine §4.3) after a budget change or a backdated correction. Current and
// closed targets never change (SRS-BUD-005). Call Reconcile first.
func (b *Budget) RebalanceFuture(today calendar.Date, actual Actuals, reason Reason) []Change {
	switch relation(b.Period, today) {
	case 1:
		all := make([]int, len(b.Segments))
		for i := range all {
			all[i] = i
		}
		return b.assign(b.Amount-actual.between(b.Period.First(), b.Period.Last()), all, reason)
	case -1:
		return nil
	}
	cur := b.currentIndex()
	if cur < 0 {
		return nil
	}
	c := b.Segments[cur]
	reserve := actual.between(c.Start, today)
	if c.Target != nil && *c.Target > reserve {
		reserve = *c.Target
	}
	var planned []int
	for i, s := range b.Segments {
		if s.Status == Planned {
			planned = append(planned, i)
		}
	}
	spent := actual.between(b.Period.First(), c.Start.AddDays(-1))
	return b.assign(b.Amount-spent-reserve, planned, reason)
}
