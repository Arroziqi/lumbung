package postgres

import (
	"context"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres/sqlc"
)

// Cleanup implements app.CleanupRepo.
type Cleanup struct{ db Querier }

// NewCleanup returns the cleanup repository.
func NewCleanup(db Querier) *Cleanup { return &Cleanup{db: db} }

func (r *Cleanup) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

// ClearUpdateTexts removes message texts logged before a time (SRS-CHT-010).
func (r *Cleanup) ClearUpdateTexts(ctx context.Context, before time.Time) (int64, error) {
	return r.q(ctx).ClearUpdateTexts(ctx, ts(before))
}

// DeleteOldOutbox deletes delivered or failed replies created before a time.
func (r *Cleanup) DeleteOldOutbox(ctx context.Context, before time.Time) (int64, error) {
	return r.q(ctx).DeleteOldOutbox(ctx, ts(before))
}

// DeleteOldChatDrafts deletes drafts asked before a time.
func (r *Cleanup) DeleteOldChatDrafts(ctx context.Context, before time.Time) (int64, error) {
	return r.q(ctx).DeleteOldChatDrafts(ctx, ts(before))
}

// DeleteOldChatEntries deletes chat entries recorded before a time.
func (r *Cleanup) DeleteOldChatEntries(ctx context.Context, before time.Time) (int64, error) {
	return r.q(ctx).DeleteOldChatEntries(ctx, ts(before))
}

// DeleteOldLinkCodes deletes link codes created before a time.
func (r *Cleanup) DeleteOldLinkCodes(ctx context.Context, before time.Time) (int64, error) {
	return r.q(ctx).DeleteOldLinkCodes(ctx, ts(before))
}
