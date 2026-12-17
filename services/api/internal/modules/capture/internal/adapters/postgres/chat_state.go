package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// Chat recording state (app.ChatState): drafts, entries and reply targets.

func uid(id ids.ID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: id != ids.ID{}} }

// SubjectOf is the draft or transaction a sent bot message is about.
func (r *Chat) SubjectOf(ctx context.Context, chatID, messageID int64) (ids.ID, error) {
	id, err := r.q(ctx).SubjectOfMessage(ctx, sqlc.SubjectOfMessageParams{ChatID: chatID, MessageID: i8(messageID)})
	return id, notFound(err)
}

// InsertDraft stores a new open draft.
func (r *Chat) InsertDraft(ctx context.Context, d app.ChatDraft) error {
	fixes, err := json.Marshal(nonNil(d.Fixes))
	if err != nil {
		return err
	}
	return r.q(ctx).InsertChatDraft(ctx, sqlc.InsertChatDraftParams{
		ID: d.ID, UserID: d.UserID, HouseholdID: d.HouseholdID, ChatID: d.ChatID, UpdateID: d.UpdateID,
		Text: d.Text, Description: pgtype.Text{String: d.Description, Valid: d.Description != ""}, RefDate: date(d.Ref), Fixes: fixes, AskedAt: ts(d.AskedAt), ExpiresAt: ts(d.ExpiresAt),
	})
}

func nonNil(f []parser.Fix) []parser.Fix {
	if f == nil {
		return []parser.Fix{}
	}
	return f
}

func draftOf(x sqlc.CaptureChatDraft) (app.ChatDraft, error) {
	d := app.ChatDraft{
		ID: x.ID, UserID: x.UserID, HouseholdID: x.HouseholdID, ChatID: x.ChatID, UpdateID: x.UpdateID,
		Text: x.Text, Ref: fromDate(x.RefDate), Rev: int(x.Rev), AskedAt: x.AskedAt.Time, ExpiresAt: x.ExpiresAt.Time,
		Closed: x.ClosedAt.Valid, Description: x.Description.String,
	}
	if x.TransactionID.Valid {
		id := ids.ID(x.TransactionID.Bytes)
		d.TransactionID = &id
	}
	return d, json.Unmarshal(x.Fixes, &d.Fixes)
}

// OpenDraft locks the user's open draft.
func (r *Chat) OpenDraft(ctx context.Context, userID ids.ID) (app.ChatDraft, error) {
	x, err := r.q(ctx).OpenChatDraft(ctx, userID)
	if err != nil {
		return app.ChatDraft{}, notFound(err)
	}
	return draftOf(x)
}

// DraftForUpdate locks a draft, open or closed.
func (r *Chat) DraftForUpdate(ctx context.Context, id ids.ID) (app.ChatDraft, error) {
	x, err := r.q(ctx).ChatDraftForUpdate(ctx, id)
	if err != nil {
		return app.ChatDraft{}, notFound(err)
	}
	return draftOf(x)
}

// SaveFixes stores the fixes of an open draft and bumps its revision.
func (r *Chat) SaveFixes(ctx context.Context, id ids.ID, fixes []parser.Fix) error {
	raw, err := json.Marshal(nonNil(fixes))
	if err != nil {
		return err
	}
	return r.q(ctx).UpdateChatDraftFixes(ctx, sqlc.UpdateChatDraftFixesParams{ID: id, Fixes: raw})
}

// CloseDraft closes an open draft with an outcome.
func (r *Chat) CloseDraft(ctx context.Context, id ids.ID, now time.Time, outcome string, transactionID *ids.ID) error {
	p := sqlc.CloseChatDraftParams{ID: id, Now: ts(now), Outcome: pgtype.Text{String: outcome, Valid: true}}
	if transactionID != nil {
		p.TransactionID = uid(*transactionID)
	}
	return r.q(ctx).CloseChatDraft(ctx, p)
}

// InsertEntry stores a transaction recorded by chat.
func (r *Chat) InsertEntry(ctx context.Context, e app.ChatEntry) error {
	return r.q(ctx).InsertChatEntry(ctx, sqlc.InsertChatEntryParams{
		TransactionID: e.TransactionID, HouseholdID: e.HouseholdID, UserID: e.UserID, ChatID: e.ChatID,
		UpdateID: e.UpdateID, Summary: e.Summary, RecordedAt: ts(e.RecordedAt),
	})
}

func entryOf(x sqlc.CaptureChatEntry) app.ChatEntry {
	return app.ChatEntry{
		TransactionID: x.TransactionID, HouseholdID: x.HouseholdID, UserID: x.UserID, ChatID: x.ChatID,
		UpdateID: x.UpdateID, Summary: x.Summary, RecordedAt: x.RecordedAt.Time, Cancelled: x.CancelledAt.Valid,
	}
}

// EntryForUpdate locks a chat entry.
func (r *Chat) EntryForUpdate(ctx context.Context, transactionID ids.ID) (app.ChatEntry, error) {
	x, err := r.q(ctx).ChatEntryForUpdate(ctx, transactionID)
	if err != nil {
		return app.ChatEntry{}, notFound(err)
	}
	return entryOf(x), nil
}

// LastEntry locks the user's most recent chat entry in the household.
func (r *Chat) LastEntry(ctx context.Context, userID, householdID ids.ID) (app.ChatEntry, error) {
	x, err := r.q(ctx).LastChatEntry(ctx, sqlc.LastChatEntryParams{UserID: userID, HouseholdID: householdID})
	if err != nil {
		return app.ChatEntry{}, notFound(err)
	}
	return entryOf(x), nil
}

// CancelEntry marks an entry cancelled.
func (r *Chat) CancelEntry(ctx context.Context, transactionID ids.ID, now time.Time) error {
	return r.q(ctx).CancelChatEntry(ctx, sqlc.CancelChatEntryParams{TransactionID: transactionID, Now: ts(now)})
}

// RetargetReplies makes replies about a draft be about its transaction.
func (r *Chat) RetargetReplies(ctx context.Context, draftID, transactionID ids.ID) error {
	return r.q(ctx).RetargetReplies(ctx, sqlc.RetargetRepliesParams{DraftID: uid(draftID), TransactionID: uid(transactionID)})
}

// UpdateEntrySummary stores an entry's summary after a correction.
func (r *Chat) UpdateEntrySummary(ctx context.Context, transactionID ids.ID, summary string) error {
	return r.q(ctx).UpdateChatEntrySummary(ctx, sqlc.UpdateChatEntrySummaryParams{TransactionID: transactionID, Summary: summary})
}

// RecentFrom counts a Telegram user's updates since a time (SRS-CHT-011).
func (r *Chat) RecentFrom(ctx context.Context, fromID int64, since time.Time) (int, int, error) {
	x, err := r.q(ctx).RecentUpdatesFrom(ctx, sqlc.RecentUpdatesFromParams{FromID: i8(fromID), Since: ts(since)})
	return int(x.Total), int(x.Warned), err
}
