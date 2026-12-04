package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/capture/internal/app"
)

// Links implements app.LinkRepo (database schema §6a): link codes and channel links,
// keyed by user, not by household (a link belongs to a person, SRS-CHN-005).
type Links struct{ db Querier }

// NewLinks returns the link repository.
func NewLinks(db Querier) *Links { return &Links{db: db} }

func (r *Links) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	return err
}

// CountCodesSince counts the user's codes created after since (BR-028).
func (r *Links) CountCodesSince(ctx context.Context, userID ids.ID, since time.Time) (int, error) {
	n, err := r.q(ctx).CountLinkCodesSince(ctx, sqlc.CountLinkCodesSinceParams{UserID: userID, Since: ts(since)})
	return int(n), err
}

// ReplaceCode revokes the user's unused codes and stores the new one (SRS-CHN-001).
func (r *Links) ReplaceCode(ctx context.Context, userID ids.ID, sum [32]byte, now, expires time.Time) error {
	if err := r.q(ctx).RevokeUnusedLinkCodes(ctx, sqlc.RevokeUnusedLinkCodesParams{UserID: userID, Now: ts(now)}); err != nil {
		return err
	}
	return r.q(ctx).CreateLinkCode(ctx, sqlc.CreateLinkCodeParams{CodeSha256: sum[:], UserID: userID, CreatedAt: ts(now), ExpiresAt: ts(expires)})
}

// PeekCode returns the owner of a valid code.
func (r *Links) PeekCode(ctx context.Context, sum [32]byte, now time.Time) (ids.ID, error) {
	id, err := r.q(ctx).PeekLinkCode(ctx, sqlc.PeekLinkCodeParams{CodeSha256: sum[:], Now: ts(now)})
	return id, notFound(err)
}

// UseCode marks a valid code used (single use, SRS-CHN-002).
func (r *Links) UseCode(ctx context.Context, sum [32]byte, now time.Time) (ids.ID, error) {
	id, err := r.q(ctx).UseLinkCode(ctx, sqlc.UseLinkCodeParams{CodeSha256: sum[:], Now: ts(now)})
	return id, notFound(err)
}

func toLink(row sqlc.GetChannelLinkByUserRow, err error) (app.Link, error) {
	if err != nil {
		return app.Link{}, notFound(err)
	}
	return app.Link{
		UserID: row.UserID, TelegramUserID: row.TelegramUserID, Name: row.TelegramName, Username: row.TelegramUsername.String,
		LinkedAt: row.LinkedAt.Time, RecapEnabled: row.RecapEnabled,
	}, nil
}

// ByUser returns the user's link.
func (r *Links) ByUser(ctx context.Context, userID ids.ID) (app.Link, error) {
	return toLink(r.q(ctx).GetChannelLinkByUser(ctx, userID))
}

// ByTelegram returns the link of a Telegram user.
func (r *Links) ByTelegram(ctx context.Context, telegramUserID int64) (app.Link, error) {
	x, err := r.q(ctx).GetChannelLinkByTelegram(ctx, telegramUserID)
	return toLink(sqlc.GetChannelLinkByUserRow(x), err)
}

// SetRecap turns a member's weekly recap on or off; ErrNotFound when not linked.
func (r *Links) SetRecap(ctx context.Context, userID ids.ID, enabled bool) error {
	n, err := r.q(ctx).SetRecapEnabled(ctx, sqlc.SetRecapEnabledParams{UserID: userID, RecapEnabled: enabled})
	if err == nil && n == 0 {
		return app.ErrNotFound
	}
	return err
}

// RecapLinks lists members with the recap on (SRS-RCP-001).
func (r *Links) RecapLinks(ctx context.Context) ([]app.RecapLink, error) {
	rows, err := r.q(ctx).RecapLinks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]app.RecapLink, 0, len(rows))
	for _, x := range rows {
		l := app.RecapLink{UserID: x.UserID, TelegramUserID: x.TelegramUserID}
		if x.LastRecapWeek.Valid {
			w := fromDate(x.LastRecapWeek)
			l.LastWeek = &w
		}
		out = append(out, l)
	}
	return out, nil
}

// ClaimRecapWeek records the week of a member's recap; false when already claimed
// (SRS-RCP-003).
func (r *Links) ClaimRecapWeek(ctx context.Context, userID ids.ID, week calendar.Date) (bool, error) {
	n, err := r.q(ctx).ClaimRecapWeek(ctx, sqlc.ClaimRecapWeekParams{UserID: userID, Week: date(week)})
	return n == 1, err
}

// ErrTelegramTaken is a Telegram user linked to someone else (a concurrent link).
var ErrTelegramTaken = errors.New("capture: telegram account already linked")

// Save links the user, replacing the user's earlier link (SRS-CHN-005).
func (r *Links) Save(ctx context.Context, l app.Link) error {
	err := r.q(ctx).UpsertChannelLink(ctx, sqlc.UpsertChannelLinkParams{
		UserID: l.UserID, TelegramUserID: l.TelegramUserID, TelegramName: l.Name,
		TelegramUsername: pgtype.Text{String: l.Username, Valid: l.Username != ""}, LinkedAt: ts(l.LinkedAt),
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_channel_links_telegram" {
		return ErrTelegramTaken
	}
	return err
}

// DeleteByUser unlinks the user (idempotent).
func (r *Links) DeleteByUser(ctx context.Context, userID ids.ID) error {
	_, err := r.q(ctx).DeleteChannelLinkByUser(ctx, userID)
	return err
}

// DeleteByTelegram unlinks a Telegram user (idempotent).
func (r *Links) DeleteByTelegram(ctx context.Context, telegramUserID int64) error {
	_, err := r.q(ctx).DeleteChannelLinkByTelegram(ctx, telegramUserID)
	return err
}

// CountStartsSince counts /start-with-code attempts of a Telegram user (BR-028).
func (r *Links) CountStartsSince(ctx context.Context, telegramUserID int64, since time.Time) (int, error) {
	n, err := r.q(ctx).CountStartAttemptsSince(ctx, sqlc.CountStartAttemptsSinceParams{FromID: pgtype.Int8{Int64: telegramUserID, Valid: true}, Since: ts(since)})
	return int(n), err
}
