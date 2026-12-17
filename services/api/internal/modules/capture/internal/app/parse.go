// Package app holds the capture use cases (ADR-0025). Infrastructure and other modules
// are reached only through the ports below.
package app

import (
	"context"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// HistoryWindowDays is the window of the history snapshot (SRS-PRS-009, as SRS-TRX-014).
const HistoryWindowDays = 180

// Histories reads the household history snapshot (ledger.HistoryReader, adapted in
// module.go).
type Histories interface {
	Snapshot(ctx context.Context, householdID, userID ids.ID, since calendar.Date) (parser.History, error)
	// Duplicate finds a live transaction on day with the same total and item names
	// (BR-021 possible_duplicate); nil when none.
	Duplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (*parser.DuplicateRef, error)
	// Income gives the income categories and the member's last used one (BR-036 rule 1).
	Income(ctx context.Context, householdID, userID ids.ID) (parser.IncomeHistory, error)
}

// markDuplicate adds BR-021's possible_duplicate warning to a draft that has items and a
// total, when the household already has the same expense that day.
func markDuplicate(ctx context.Context, h Histories, householdID ids.ID, d *parser.Draft) error {
	if len(d.Items) == 0 || d.Total <= 0 {
		return nil
	}
	ref, err := h.Duplicate(ctx, householdID, d.Date, d.Total, d.Names())
	if err != nil || ref == nil {
		return err
	}
	d.Warnings = append(d.Warnings, parser.Warning{Code: parser.WarningPossibleDuplicate, Total: d.Total, Duplicate: ref})
	return nil
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// ParseEntry reads entry text into drafts without saving (SRS-PRS-001..010,
// SRS-PRC-001). Any member.
type ParseEntry struct {
	History Histories
	Clock   Clock
}

// Execute validates the text (1..8000 characters, SRS-PRS-004), loads the snapshot and
// parses against today in the household timezone.
func (uc ParseEntry) Execute(ctx context.Context, a actor.Actor, text string) ([]parser.Draft, error) {
	n := utf8.RuneCountInString(text)
	switch {
	case n == 0 || len(trimmed(text)) == 0:
		return nil, apperr.Validation(apperr.FieldError{Field: "text", Code: "required"})
	case n > parser.MaxTextLen:
		return nil, apperr.Validation(apperr.FieldError{Field: "text", Code: "too_long"})
	}
	return uc.parse(ctx, a, text, uc.today(a))
}

// today is today in the actor's household timezone.
func (uc ParseEntry) today(a actor.Actor) calendar.Date {
	loc := a.Timezone
	if loc == nil {
		loc = time.UTC
	}
	return calendar.Today(uc.Clock.Now(), loc)
}

// parse loads the snapshot and parses valid text against today (also used by
// ParsePhoto).
func (uc ParseEntry) parse(ctx context.Context, a actor.Actor, text string, today calendar.Date) ([]parser.Draft, error) {
	h, err := uc.History.Snapshot(ctx, a.HouseholdID, a.UserID, today.AddDays(-HistoryWindowDays))
	if err != nil {
		return nil, err
	}
	drafts := parser.Parse(parser.Input{Text: text, Ref: today, History: h})
	for i := range drafts {
		if err := markDuplicate(ctx, uc.History, a.HouseholdID, &drafts[i]); err != nil {
			return nil, err
		}
	}
	return drafts, nil
}

func trimmed(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\n' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\n' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
