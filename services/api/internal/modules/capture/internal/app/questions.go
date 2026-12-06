package app

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// Chat questions (M10.1; BR-026, SRS-CHT-007, US-035): answered from reporting's
// public contract only, as of today in the household timezone.

// Overview is reporting's overview as the answers need it (reporting.OverviewReader,
// adapted in module.go).
type Overview struct {
	Today       money.IDR
	MonthPeriod calendar.Period
	MonthBudget *money.IDR
	MonthActual money.IDR
	Week        chat.WeekFigures
	Categories  []chat.NamedAmount
	Recent      []RecentTx
	// Savings are the period's income figures to today (SRS-INC-006).
	Savings chat.Savings
}

// RecentTx is one recent transaction with its recorder.
type RecentTx struct {
	Date      calendar.Date
	Title     string
	Total     money.IDR
	CreatedBy ids.ID
}

// Overviews reads the overview for a member.
type Overviews interface {
	Overview(ctx context.Context, a actor.Actor) (Overview, error)
}

// answer replies to a recognized question.
func (c *convo) answer(ctx context.Context, ask string) (result, error) {
	if c.uc.Overview == nil {
		return c.text(OutcomeAnswered, chat.UnknownQuestion), nil
	}
	ov, err := c.uc.Overview.Overview(ctx, c.a)
	if err != nil {
		return result{}, err
	}
	var text string
	switch ask {
	case chat.AskWeek:
		w := ov.Week
		w.Month = ov.MonthPeriod
		text = chat.WeekAnswer(w)
	case chat.AskToday:
		text = chat.TodayAnswer(ov.Today)
	case chat.AskIncome:
		text = chat.SavingsAnswer(ov.Savings)
	case chat.AskMonth:
		text = chat.MonthAnswer(ov.MonthPeriod, ov.MonthBudget, ov.MonthActual)
	case chat.AskCategories:
		text = chat.CategoriesAnswer(ov.MonthPeriod, ov.Categories)
	case chat.AskRecent:
		names := map[ids.ID]string{}
		rows := make([]chat.RecentRow, 0, len(ov.Recent))
		for _, r := range ov.Recent {
			name, ok := names[r.CreatedBy]
			if !ok {
				if name, err = c.uc.Users.Name(ctx, r.CreatedBy); err != nil {
					return result{}, err
				}
				names[r.CreatedBy] = name
			}
			rows = append(rows, chat.RecentRow{Date: r.Date, Title: r.Title, Total: r.Total, By: name})
		}
		text = chat.RecentAnswer(rows)
	default:
		text = chat.UnknownQuestion
	}
	return c.text(OutcomeAnswered, text), nil
}
