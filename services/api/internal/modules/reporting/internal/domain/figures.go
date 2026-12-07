// Package domain computes the report figures (SRS-RPT-001..008, budget engine §5) as pure
// functions of budgets and actual spending. Money is integer IDR; percents are integer
// tenths of a percent; nothing here reads the clock or the database.
package domain

import (
	"math/big"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Tenths is a percent with one decimal as an integer: 853 means 85.3%.
type Tenths int64

// divRound returns num ÷ den rounded half away from zero (den > 0). big.Int keeps
// num × 1000 exact for any int64 amount.
func divRound(num *big.Int, den int64) int64 {
	d := big.NewInt(den)
	abs := new(big.Int).Abs(num)
	q := new(big.Int).Add(new(big.Int).Mul(abs, big.NewInt(2)), d)
	q.Quo(q, new(big.Int).Mul(d, big.NewInt(2)))
	if num.Sign() < 0 {
		q.Neg(q)
	}
	return q.Int64()
}

// Percent returns num ÷ den × 100 with one decimal, rounded half away from zero, or nil
// when den is 0 (SRS-RPT-004, 005: "null when the divisor is 0").
func Percent(num, den money.IDR) *Tenths {
	if den == 0 {
		return nil
	}
	t := Tenths(divRound(new(big.Int).Mul(big.NewInt(int64(num)), big.NewInt(1000)), int64(den)))
	return &t
}

// Actuals returns spending from..to inclusive, 0 when from is after to (BR-004).
type Actuals func(from, to calendar.Date) money.IDR

// Status applies BR-005 to a date range: closed before today, current when it contains
// today, planned when it starts after today.
func Status(start, end, today calendar.Date) string {
	switch {
	case end.Before(today):
		return "closed"
	case start.After(today):
		return "planned"
	default:
		return "current"
	}
}

// Segment is one week ∩ period of a period budget, as budgeting returns it.
type Segment struct {
	calendar.Segment
	Period calendar.Period
	Target *money.IDR // nil: untracked
	Status string
}

// Budget is a reconciled period budget with its segments in start order.
type Budget struct {
	Period   calendar.Period
	Amount   money.IDR
	Segments []Segment
}

// WeekSegment is a segment of a week with its actual spending.
type WeekSegment struct {
	Segment
	Actual money.IDR
}

// Week is the week view of budget engine §5 (contract Week).
type Week struct {
	Start, End calendar.Date
	Target     *money.IDR
	Actual     money.IDR
	Difference *money.IDR // target − actual
	Remaining  *money.IDR // max(target − actual, 0)
	Over       bool       // target set and actual > target
	Status     string
	Untracked  bool
	Segments   []WeekSegment
}

// WeekView builds the week starting on Monday ws from the budgets found for the budget
// periods it touches (a period absent from budgets has none) — budget engine §5, §9:
// target = Σ non-null segment targets (nil if none), actual over the whole week,
// untracked when a segment is null or a day of the week is in no budget's period, status
// from the whole week (BR-005, OQ-13). A week spanning two periods has a segment in each.
func WeekView(ws calendar.Date, budgets []Budget, today calendar.Date, actual Actuals) Week {
	we := ws.AddDays(6)
	w := Week{Start: ws, End: we, Actual: actual(ws, we)}
	for d := ws; !d.After(we); d = d.AddDays(1) {
		if !covered(budgets, d) {
			w.Untracked = true
			break
		}
	}
	var target money.IDR
	tracked := false
	for _, b := range budgets {
		if b.Period.End.Before(ws) || b.Period.Start.After(we) {
			continue
		}
		for _, s := range b.Segments {
			if !s.WeekStart.Equal(ws) {
				continue
			}
			w.Segments = append(w.Segments, WeekSegment{Segment: s, Actual: actual(s.Start, s.End)})
			if s.Target == nil {
				w.Untracked = true
				continue
			}
			target += *s.Target
			tracked = true
		}
	}
	w.Status = Status(ws, we, today)
	if tracked {
		diff := target - w.Actual
		rem := max(diff, 0)
		w.Target, w.Difference, w.Remaining = &target, &diff, &rem
		w.Over = w.Actual > target
	}
	return w
}

func covered(budgets []Budget, d calendar.Date) bool {
	for _, b := range budgets {
		if b.Period.Contains(d) {
			return true
		}
	}
	return false
}

// Change is week-over-week change (SRS-RPT-004): amount = current − previous,
// percent = amount ÷ previous × 100 (nil when previous is 0).
type Change struct {
	Amount  money.IDR
	Percent *Tenths
}

// WeekChange compares a week's spending with the week before.
func WeekChange(current, previous money.IDR) Change {
	amount := current - previous
	return Change{Amount: amount, Percent: Percent(amount, previous)}
}

// Month is a period's budget figures as of a date (contract Dashboard.month).
type Month struct {
	Budget      *money.IDR
	Actual      money.IDR
	Remaining   *money.IDR
	Utilization *Tenths
	Over        bool
}

// MonthFigures: remaining = budget − actual, utilization = actual ÷ budget × 100 (nil
// without a budget or when it is 0), over = actual > budget (BR-010: informational).
func MonthFigures(budget *money.IDR, actual money.IDR) Month {
	m := Month{Budget: budget, Actual: actual}
	if budget != nil {
		rem := *budget - actual
		m.Remaining = &rem
		m.Utilization = Percent(actual, *budget)
		m.Over = actual > *budget
	}
	return m
}

// Savings is a period's income against its spending (SRS-INC-006).
type Savings struct {
	Income   money.IDR
	Spending money.IDR
	Net      money.IDR // income − spending; negative when spending is larger
	Rate     *Tenths   // net ÷ income × 100, one decimal; nil when income is 0
}

// SavingsFigures computes SRS-INC-006: net = income − spending, rate = net ÷ income × 100
// rounded half away from zero to one decimal, nil when there is no income.
func SavingsFigures(income, spending money.IDR) Savings {
	net := income - spending
	return Savings{Income: income, Spending: spending, Net: net, Rate: Percent(net, income)}
}

// Share is one category's part of a period's spending (SRS-RPT-005).
type Share[C any] struct {
	Category C
	Amount   money.IDR
	Percent  Tenths
}

// Breakdown gives each category's percent of total; rows are kept in the given order
// (largest first) and zero amounts are dropped.
func Breakdown[C any](rows []Share[C], total money.IDR) []Share[C] {
	out := make([]Share[C], 0, len(rows))
	for _, r := range rows {
		if r.Amount <= 0 {
			continue
		}
		if p := Percent(r.Amount, total); p != nil {
			r.Percent = *p
		}
		out = append(out, r)
	}
	return out
}

// PaceDay is one day of the period on the pace chart.
type PaceDay struct {
	Date       calendar.Date
	Cumulative *money.IDR // nil after the as-of date
	Planned    *money.IDR // nil without a budget
}

// Pace is cumulative spending against the even budget pace (SRS-RPT-008).
type Pace struct {
	DaysInMonth   int
	DaysElapsed   int
	ActualToDate  money.IDR
	PlannedToDate *money.IDR
	Difference    *money.IDR // actual − planned; positive = above the plan
	Days          []PaceDay
}

// planned is round_half_up(budget × day ÷ days_in_month).
func planned(budget money.IDR, day, days int) money.IDR {
	return money.IDR(divRound(new(big.Int).Mul(big.NewInt(int64(budget)), big.NewInt(int64(day))), int64(days)))
}

// PeriodPace builds the pace of budget period p as of asOf (a day of p): for every day the
// planned cumulative, and up to asOf the cumulative actual.
func PeriodPace(p calendar.Period, asOf calendar.Date, budget *money.IDR, actual Actuals) Pace {
	n := p.Days()
	pc := Pace{DaysInMonth: n, DaysElapsed: p.First().DaysUntil(asOf) + 1, Days: make([]PaceDay, 0, n)}
	var cum money.IDR
	for i := 1; i <= n; i++ {
		d := p.First().AddDays(i - 1)
		day := PaceDay{Date: d}
		if !d.After(asOf) {
			cum += actual(d, d)
			v := cum
			day.Cumulative = &v
		}
		if budget != nil {
			v := planned(*budget, i, n)
			day.Planned = &v
		}
		pc.Days = append(pc.Days, day)
	}
	pc.ActualToDate = cum
	if budget != nil {
		pl := planned(*budget, pc.DaysElapsed, n)
		diff := cum - pl
		pc.PlannedToDate, pc.Difference = &pl, &diff
	}
	return pc
}

// MaxWeeks bounds a weekly report (SRS-RPT-002).
const MaxWeeks = 26

// ReportWeek is a week of the weekly report with its change against the week before.
type ReportWeek struct {
	Week
	Change Change
}

// WeeklyReport is the weekly report of SRS-RPT-002 and 004.
type WeeklyReport struct {
	From, To    calendar.Date // Monday of the first week, Sunday of the last
	Weeks       []ReportWeek  // oldest first
	TotalActual money.IDR
	TotalTarget *money.IDR // Σ non-null week targets; nil when no week has one
}

// Weekly builds the report for the weeks from the Monday on or before from to the Sunday
// on or after to. The first week is compared with the week before it.
func Weekly(from, to calendar.Date, budgets []Budget, today calendar.Date, actual Actuals) WeeklyReport {
	ws := calendar.MondayOnOrBefore(from)
	end := calendar.MondayOnOrBefore(to).AddDays(6)
	r := WeeklyReport{From: ws, To: end}
	previous := actual(ws.AddDays(-7), ws.AddDays(-1))
	var target money.IDR
	tracked := false
	for w := ws; !w.After(end); w = w.AddDays(7) {
		wk := WeekView(w, budgets, today, actual)
		r.Weeks = append(r.Weeks, ReportWeek{Week: wk, Change: WeekChange(wk.Actual, previous)})
		previous = wk.Actual
		r.TotalActual += wk.Actual
		if wk.Target != nil {
			target += *wk.Target
			tracked = true
		}
	}
	if tracked {
		r.TotalTarget = &target
	}
	return r
}

// MonthWeeks lists the segments of period p as weeks of the monthly report: each with the
// budget's target for that segment (frozen ones as they were, BR-011), its own spending
// and its status from its own days. budget is nil when the period has none.
func MonthWeeks(p calendar.Period, budget *Budget, today calendar.Date, actual Actuals) []Week {
	segs := calendar.Segments(p)
	out := make([]Week, 0, len(segs))
	for _, cs := range segs {
		s := Segment{Segment: cs, Period: p, Status: Status(cs.Start, cs.End, today)}
		if budget != nil {
			for _, bs := range budget.Segments {
				if bs.Start.Equal(cs.Start) {
					s.Target = bs.Target
				}
			}
		}
		spent := actual(cs.Start, cs.End)
		w := Week{Start: cs.Start, End: cs.End, Actual: spent, Status: s.Status, Untracked: s.Target == nil,
			Segments: []WeekSegment{{Segment: s, Actual: spent}}}
		if s.Target != nil {
			t := *s.Target
			diff := t - spent
			rem := max(diff, 0)
			w.Target, w.Difference, w.Remaining, w.Over = &t, &diff, &rem, spent > t
		}
		out = append(out, w)
	}
	return out
}
