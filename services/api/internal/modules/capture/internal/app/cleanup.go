package app

import (
	"context"
	"log/slog"
	"time"
)

// Retention of capture's data (SRS-CHT-010, SRS-IMP-011; database schema §6a).
const (
	// TextRetention: message texts in the update log and bot replies in the outbox are
	// kept at most 30 days (SRS-CHT-010).
	TextRetention = 30 * 24 * time.Hour
	// DraftRetention: chat drafts (with their text) are deleted a week after the
	// question; they expire after 24 h (SRS-DRF-006) and answer "kedaluwarsa" until then.
	DraftRetention = 7 * 24 * time.Hour
	// EntryRetention: chat entries (the target of `batal` without a reply) last 30 days.
	EntryRetention = 30 * 24 * time.Hour
	// LinkCodeRetention: link codes outlive the 1-hour limit window of BR-028.
	LinkCodeRetention = 24 * time.Hour
)

// CleanupRepo deletes capture data past its retention, across households.
type CleanupRepo interface {
	ClearUpdateTexts(ctx context.Context, before time.Time) (int64, error)
	DeleteOldOutbox(ctx context.Context, before time.Time) (int64, error)
	DeleteOldChatDrafts(ctx context.Context, before time.Time) (int64, error)
	DeleteOldChatEntries(ctx context.Context, before time.Time) (int64, error)
	DeleteOldLinkCodes(ctx context.Context, before time.Time) (int64, error)
}

// Cleanup is the job `capture.cleanup` (ADR-0027): message texts after 30 days
// (SRS-CHT-010), old drafts, entries, replies and link codes, and expired imports
// (SRS-IMP-011). Idempotent; one run is one transaction.
type Cleanup struct {
	Repo    CleanupRepo
	Imports ImportRepo
	Clock   Clock
	Log     *slog.Logger
}

// Execute runs one pass.
func (uc Cleanup) Execute(ctx context.Context) error {
	now := uc.Clock.Now()
	steps := []struct {
		name string
		run  func() (int64, error)
	}{
		{"update_texts", func() (int64, error) { return uc.Repo.ClearUpdateTexts(ctx, now.Add(-TextRetention)) }},
		{"outbox", func() (int64, error) { return uc.Repo.DeleteOldOutbox(ctx, now.Add(-TextRetention)) }},
		{"chat_drafts", func() (int64, error) { return uc.Repo.DeleteOldChatDrafts(ctx, now.Add(-DraftRetention)) }},
		{"chat_entries", func() (int64, error) { return uc.Repo.DeleteOldChatEntries(ctx, now.Add(-EntryRetention)) }},
		{"link_codes", func() (int64, error) { return uc.Repo.DeleteOldLinkCodes(ctx, now.Add(-LinkCodeRetention)) }},
		{"imports", func() (int64, error) { return uc.Imports.DeleteExpired(ctx, now) }},
	}
	for _, s := range steps {
		n, err := s.run()
		if err != nil {
			return err
		}
		if n > 0 {
			uc.Log.Info("capture cleanup", "step", s.name, "rows", n)
		}
	}
	return nil
}
