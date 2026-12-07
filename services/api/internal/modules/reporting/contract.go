package reporting

// Public contract: interfaces and DTOs other modules may depend on (ADR-0006).
// Reporting is downstream and read-only (domain model §6); capture reads the overview to
// answer chat questions (BR-026, SRS-CHT-007).

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/app"
)

// Overview is the dashboard as of today in the household timezone (US-018), as the chat
// answers need it. Figures are the dashboard's, computed by the same use case.
type Overview struct {
	AsOf  calendar.Date
	Today money.IDR // spending dated today
	Month OverviewMonth
	Week  OverviewWeek
	// Categories this month, largest first (dashboard order), at most 5.
	Categories []CategoryAmount
	// Recent are the latest transactions dated today or earlier, at most 5.
	Recent []RecentTransaction
	// Savings is the period's income against spending to today (SRS-INC-006).
	Savings OverviewSavings
}

// OverviewSavings is a period's income, spending, net and savings rate (SRS-INC-006).
type OverviewSavings struct {
	Income, Spending money.IDR
	Net              money.IDR // income − spending
	// RateTenths is the savings rate in tenths of a percent (740 = 74,0%); nil when
	// there is no income.
	RateTenths *int64
}

// OverviewMonth is the current budget period's figures (SRS-PER-005).
type OverviewMonth struct {
	Period     calendar.Period
	Transition bool       // a transition period (BR-033)
	Budget     *money.IDR // nil when the period has no budget
	Actual     money.IDR
	Remaining  *money.IDR // budget − actual; negative when over
	Over       bool
}

// OverviewWeek is the current week's figures (budget engine §5).
type OverviewWeek struct {
	Start, End calendar.Date
	Target     *money.IDR // nil when no day of the week has a budget
	Actual     money.IDR
	Remaining  *money.IDR // max(target − actual, 0)
	Over       bool
}

// CategoryAmount is one category's spending.
type CategoryAmount struct {
	Name   string
	Amount money.IDR
}

// RecentTransaction is one row of the recent list.
type RecentTransaction struct {
	Date      calendar.Date
	Title     string
	Category  string
	Total     money.IDR
	CreatedBy ids.ID
}

// OverviewReader reads the overview for a member (any member, as GET /dashboard).
type OverviewReader interface {
	Overview(ctx context.Context, a actor.Actor) (Overview, error)
}

// maxChatRows caps categories and recent rows in chat answers (BR-026).
const maxChatRows = 5

type overview struct{ uc app.GetDashboard }

func (o overview) Overview(ctx context.Context, a actor.Actor) (Overview, error) {
	d, err := o.uc.Execute(ctx, a, "")
	if err != nil {
		return Overview{}, err
	}
	out := Overview{
		AsOf: d.AsOf,
		Month: OverviewMonth{
			Period: d.Period.Period, Transition: d.Period.Transition, Budget: d.Month.Budget, Actual: d.Month.Actual, Remaining: d.Month.Remaining, Over: d.Month.Over,
		},
		Week: OverviewWeek{
			Start: d.CurrentWeek.Start, End: d.CurrentWeek.End, Target: d.CurrentWeek.Target, Actual: d.CurrentWeek.Actual,
			Remaining: d.CurrentWeek.Remaining, Over: d.CurrentWeek.Over,
		},
	}
	out.Savings = OverviewSavings{Income: d.Savings.Income, Spending: d.Savings.Spending, Net: d.Savings.Net}
	if d.Savings.Rate != nil {
		r := int64(*d.Savings.Rate)
		out.Savings.RateTenths = &r
	}
	var before money.IDR
	for _, day := range d.Pace.Days {
		if day.Cumulative == nil {
			break
		}
		if day.Date.Equal(d.AsOf) {
			out.Today = *day.Cumulative - before
		}
		before = *day.Cumulative
	}
	for i, c := range d.Categories {
		if i == maxChatRows {
			break
		}
		out.Categories = append(out.Categories, CategoryAmount{Name: c.Category.Name, Amount: c.Amount})
	}
	for i, t := range d.Recent {
		if i == maxChatRows {
			break
		}
		out.Recent = append(out.Recent, RecentTransaction{Date: t.Date, Title: t.Title, Category: t.Category.Name, Total: t.Total, CreatedBy: t.CreatedBy})
	}
	return out, nil
}

// WeekRecap is the weekly recap of a member's household (BR-027, SRS-RCP-005).
type WeekRecap struct {
	Start, End calendar.Date
	Actual     money.IDR
	Target     *money.IDR // nil: the week is not tracked (no budget)
	Difference *money.IDR // target − actual
	Over       bool
	// Categories are the week's top 3 categories.
	Categories []CategoryAmount
	// NextTarget is the target of the week after (the current week); nil when untracked.
	NextTarget *money.IDR
	// PriceRises are up to 3 items whose price rose most in the week (SRS-PRC-005).
	PriceRises []PriceRise
}

// PriceRise is an item whose unit price rose (BR-031).
type PriceRise struct {
	Name   string
	Change money.IDR
}

// RecapReader computes a week's recap for a member.
type RecapReader interface {
	WeekRecap(ctx context.Context, a actor.Actor, weekStart calendar.Date) (WeekRecap, error)
}

type recap struct{ uc app.GetWeekRecap }

func (r recap) WeekRecap(ctx context.Context, a actor.Actor, weekStart calendar.Date) (WeekRecap, error) {
	x, err := r.uc.Execute(ctx, a, weekStart)
	if err != nil {
		return WeekRecap{}, err
	}
	out := WeekRecap{
		Start: x.Week.Start, End: x.Week.End, Actual: x.Week.Actual, Target: x.Week.Target,
		Difference: x.Week.Difference, Over: x.Week.Over, NextTarget: x.Next.Target,
	}
	for _, c := range x.Categories {
		out.Categories = append(out.Categories, CategoryAmount{Name: c.Category.Name, Amount: c.Amount})
	}
	for _, c := range x.Rises {
		out.PriceRises = append(out.PriceRises, PriceRise{Name: c.Name, Change: c.Change})
	}
	return out, nil
}
