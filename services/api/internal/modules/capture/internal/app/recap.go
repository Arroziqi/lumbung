package app

import (
	"context"
	"log/slog"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// Weekly recap (M10.2a; SRS-RCP-001..005, BR-027, D2-11, ADR-0027 rule 3).

// RecapHour is when the recap is due on Monday, household time (SRS-RCP-002).
const RecapHour = 7

// RecapLink is a member with the recap on.
type RecapLink struct {
	UserID         ids.ID
	TelegramUserID int64
	LastWeek       *calendar.Date // Monday of the week of the last recap sent
}

// RecapRepo lists recap members and claims weeks (capture.channel_links).
type RecapRepo interface {
	RecapLinks(ctx context.Context) ([]RecapLink, error)
	// ClaimRecapWeek records week as sent; false when it already was (SRS-RCP-003).
	ClaimRecapWeek(ctx context.Context, userID ids.ID, week calendar.Date) (bool, error)
}

// Recaps computes a week's recap from reporting (reporting.RecapReader, adapted in
// module.go; SRS-RCP-005).
type Recaps interface {
	WeekRecap(ctx context.Context, a actor.Actor, weekStart calendar.Date) (chat.Recap, error)
}

// SendRecaps is the job `capture.weekly-recap` (every 5 minutes while chat runs): each
// member with the recap on gets the recap of the week before the current one once the
// current week's Monday 07:00 has passed in the household timezone, at most once per
// week. A week whose recap was missed (the API was off) is caught up later in the same
// week and skipped after that (D2-11): only the current week can be claimed.
type SendRecaps struct {
	Links      RecapRepo
	Households Households
	Recaps     Recaps
	Repo       ChatRepo
	Clock      Clock
	NewID      func() ids.ID
	Log        *slog.Logger
}

// Execute queues the due recaps in the caller's transaction and reports how many.
func (uc SendRecaps) Execute(ctx context.Context) (int, error) { return uc.run(ctx, 0) }

// ExecuteFor runs the job for one Telegram user only (the fake Bot API's control
// endpoint in tests, so parallel E2E tests do not get each other's recaps).
func (uc SendRecaps) ExecuteFor(ctx context.Context, telegramUserID int64) (int, error) {
	return uc.run(ctx, telegramUserID)
}

func (uc SendRecaps) run(ctx context.Context, only int64) (int, error) {
	now := uc.Clock.Now()
	links, err := uc.Links.RecapLinks(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, l := range links {
		if only != 0 && l.TelegramUserID != only {
			continue
		}
		h, ok, err := uc.Households.Primary(ctx, l.UserID)
		if err != nil {
			return sent, err
		}
		if !ok {
			continue // no household: nothing to recap
		}
		loc, err := time.LoadLocation(h.Timezone)
		if err != nil || h.Timezone == "" {
			loc = time.UTC
		}
		monday := calendar.MondayOnOrBefore(calendar.Today(now, loc))
		t := monday.Time()
		if now.Before(time.Date(t.Year(), t.Month(), t.Day(), RecapHour, 0, 0, 0, loc)) {
			continue
		}
		if l.LastWeek != nil && !l.LastWeek.Before(monday) {
			continue
		}
		claimed, err := uc.Links.ClaimRecapWeek(ctx, l.UserID, monday)
		if err != nil {
			return sent, err
		}
		if !claimed {
			continue
		}
		a := actor.Actor{UserID: l.UserID, HouseholdID: h.ID, Role: h.Role, Timezone: loc}
		r, err := uc.Recaps.WeekRecap(ctx, a, monday.AddDays(-7))
		if err != nil {
			return sent, err
		}
		reply := Reply{Method: MethodSend, ChatID: l.TelegramUserID, Text: chat.RecapText(r)}
		if err := uc.Repo.Enqueue(ctx, uc.NewID(), 0, reply, now); err != nil {
			return sent, err
		}
		sent++
	}
	if sent > 0 {
		uc.Log.Info("weekly recaps queued", "count", sent)
	}
	return sent, nil
}
