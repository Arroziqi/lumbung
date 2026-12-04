package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/capture/internal/app"
)

// Chat implements app.ChatRepo: the Telegram update log and the reply outbox (database
// schema §6a). Neither is household-scoped: rows belong to Telegram chats, and the
// household is resolved per message from the link (M9.3).
type Chat struct{ db Querier }

// NewChat returns the chat repository.
func NewChat(db Querier) *Chat { return &Chat{db: db} }

func (r *Chat) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func i8(v int64) pgtype.Int8 { return pgtype.Int8{Int64: v, Valid: v != 0} }

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// LogUpdate inserts the update-log row; false when update_id is already there.
func (r *Chat) LogUpdate(ctx context.Context, row app.UpdateLog) (bool, error) {
	n, err := r.q(ctx).LogTelegramUpdate(ctx, sqlc.LogTelegramUpdateParams{
		UpdateID: row.UpdateID, ChatID: row.ChatID, MessageID: i8(row.MessageID), FromID: i8(row.FromID),
		ReceivedAt: ts(row.ReceivedAt), Text: text(row.Text), Outcome: row.Outcome,
	})
	return n == 1, err
}

// LastUpdateID is the highest processed update_id.
func (r *Chat) LastUpdateID(ctx context.Context) (int64, error) {
	return r.q(ctx).LastTelegramUpdateID(ctx)
}

// Enqueue queues a reply, due now.
func (r *Chat) Enqueue(ctx context.Context, id ids.ID, updateID int64, reply app.Reply, now time.Time) error {
	payload, err := json.Marshal(reply)
	if err != nil {
		return err
	}
	return r.q(ctx).EnqueueReply(ctx, sqlc.EnqueueReplyParams{
		ID: id, UpdateID: i8(updateID), Method: reply.Method, ChatID: reply.ChatID, Payload: payload, CreatedAt: ts(now),
		SubjectID: uid(reply.Subject),
	})
}

// Due locks due undelivered rows (FOR UPDATE SKIP LOCKED).
func (r *Chat) Due(ctx context.Context, now time.Time, limit int) ([]app.OutboxRow, error) {
	rows, err := r.q(ctx).DueReplies(ctx, sqlc.DueRepliesParams{Now: ts(now), Lim: int32(min(limit, 1000))}) //nolint:gosec // ≤ 1 000
	if err != nil {
		return nil, err
	}
	out := make([]app.OutboxRow, 0, len(rows))
	for _, x := range rows {
		var reply app.Reply
		if err := json.Unmarshal(x.Payload, &reply); err != nil {
			return nil, err
		}
		out = append(out, app.OutboxRow{ID: x.ID, Reply: reply, Attempts: int(x.Attempts), CreatedAt: x.CreatedAt.Time})
	}
	return out, nil
}

// MarkSent records a delivered reply.
func (r *Chat) MarkSent(ctx context.Context, id ids.ID, now time.Time, messageID int64) error {
	return r.q(ctx).MarkReplySent(ctx, sqlc.MarkReplySentParams{ID: id, Now: ts(now), SentMessageID: i8(messageID)})
}

// Retry schedules the next attempt.
func (r *Chat) Retry(ctx context.Context, id ids.ID, attempts int, next time.Time, lastErr string) error {
	return r.q(ctx).RetryReply(ctx, sqlc.RetryReplyParams{
		ID: id, Attempts: int32(min(attempts, 1<<20)), NextAttemptAt: ts(next), LastError: pgtype.Text{String: lastErr, Valid: true}, //nolint:gosec // bounded
	})
}

// MarkFailed gives up on a reply.
func (r *Chat) MarkFailed(ctx context.Context, id ids.ID, now time.Time, lastErr string) error {
	return r.q(ctx).MarkReplyFailed(ctx, sqlc.MarkReplyFailedParams{ID: id, Now: ts(now), LastError: pgtype.Text{String: lastErr, Valid: true}})
}
