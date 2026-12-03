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
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// HistoryWindowDays is the window of the history snapshot (SRS-PRS-009, as SRS-TRX-014).
const HistoryWindowDays = 180

// Histories reads the household history snapshot (ledger.HistoryReader, adapted in
// module.go).
type Histories interface {
	Snapshot(ctx context.Context, householdID, userID ids.ID, since calendar.Date) (parser.History, error)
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
	loc := a.Timezone
	if loc == nil {
		loc = time.UTC
	}
	today := calendar.Today(uc.Clock.Now(), loc)
	h, err := uc.History.Snapshot(ctx, a.HouseholdID, a.UserID, today.AddDays(-HistoryWindowDays))
	if err != nil {
		return nil, err
	}
	return parser.Parse(parser.Input{Text: text, Ref: today, History: h}), nil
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
