// Package postgres implements the identity repositories with sqlc queries (schema
// identity, database schema §3). Queries run in the caller's transaction via UnitOfWork.Q.
package postgres

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/identity/internal/app"
	"lumbung/services/api/internal/modules/identity/internal/domain"
	"lumbung/services/api/internal/platform/database"
)

// Querier returns the DBTX of the current transaction or the pool.
type Querier interface {
	Q(ctx context.Context) database.DBTX
}

// Repos implements app.UserRepo, app.SessionRepo and app.ResetRepo.
type Repos struct{ db Querier }

// New returns the identity repositories.
func New(db Querier) *Repos { return &Repos{db: db} }

func (r *Repos) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func tsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func addr(a netip.Addr) *netip.Addr {
	if !a.IsValid() {
		return nil
	}
	return &a
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	return err
}

// Users returns the user repository.
func (r *Repos) Users() app.UserRepo { return users{r} }

// Sessions returns the session repository.
func (r *Repos) Sessions() app.SessionRepo { return sessions{r} }

// Resets returns the password reset repository.
func (r *Repos) Resets() app.ResetRepo { return resets{r} }

// Avatars returns the profile photo repository (ADR-0016).
func (r *Repos) Avatars() app.AvatarRepo { return avatars{r} }

type avatars struct{ *Repos }

func (r avatars) Put(ctx context.Context, userID ids.ID, b []byte, etag string, now time.Time) error {
	return r.q(ctx).UpsertAvatar(ctx, sqlc.UpsertAvatarParams{UserID: userID, Bytes: b, Etag: etag, UpdatedAt: ts(now)})
}

func (r avatars) Delete(ctx context.Context, userID ids.ID) error {
	return r.q(ctx).DeleteAvatar(ctx, userID)
}

func (r avatars) Get(ctx context.Context, userID ids.ID) (app.Avatar, error) {
	row, err := r.q(ctx).GetAvatar(ctx, userID)
	if err != nil {
		return app.Avatar{}, notFound(err)
	}
	return app.Avatar{Bytes: row.Bytes, ETag: row.Etag}, nil
}

type users struct{ *Repos }

func (r users) Create(ctx context.Context, u domain.User, now time.Time) error {
	err := r.q(ctx).CreateUser(ctx, sqlc.CreateUserParams{ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash, FullName: u.FullName, CreatedAt: ts(now)})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_users_email_lower" {
		return app.ErrEmailTaken
	}
	return err
}

func (r users) ByEmail(ctx context.Context, email string) (domain.User, error) {
	row, err := r.q(ctx).GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, notFound(err)
	}
	return domain.User{ID: row.ID, Email: row.Email, PasswordHash: row.PasswordHash, FullName: row.FullName, Locale: row.Locale, AvatarETag: row.AvatarEtag.String}, nil
}

func (r users) ByID(ctx context.Context, id ids.ID) (domain.User, error) {
	row, err := r.q(ctx).GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, notFound(err)
	}
	return domain.User{ID: row.ID, Email: row.Email, PasswordHash: row.PasswordHash, FullName: row.FullName, Locale: row.Locale, AvatarETag: row.AvatarEtag.String}, nil
}

func (r users) Summaries(ctx context.Context, userIDs []ids.ID) ([]domain.User, error) {
	rows, err := r.q(ctx).GetUserSummaries(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(rows))
	for _, x := range rows {
		out = append(out, domain.User{ID: x.ID, Email: x.Email, FullName: x.FullName, AvatarETag: x.AvatarEtag.String})
	}
	return out, nil
}

func (r users) SetPassword(ctx context.Context, id ids.ID, hash string, now time.Time) error {
	return r.q(ctx).UpdatePassword(ctx, sqlc.UpdatePasswordParams{ID: id, PasswordHash: hash, UpdatedAt: ts(now)})
}

func (r users) SetFullName(ctx context.Context, id ids.ID, name string, now time.Time) error {
	n, err := r.q(ctx).UpdateFullName(ctx, sqlc.UpdateFullNameParams{ID: id, FullName: name, UpdatedAt: ts(now)})
	if err != nil {
		return err
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

type sessions struct{ *Repos }

func (r sessions) Create(ctx context.Context, s app.NewSession) error {
	return r.q(ctx).CreateSession(ctx, sqlc.CreateSessionParams{
		ID: s.ID, UserID: s.UserID, FamilyID: s.FamilyID, RefreshTokenHash: s.TokenHash,
		UserAgent: pgtype.Text{String: s.UserAgent, Valid: s.UserAgent != ""}, Ip: addr(s.IP),
		ExpiresAt: ts(s.ExpiresAt), LastUsedAt: ts(s.Now),
	})
}

func (r sessions) ByTokenHash(ctx context.Context, hash string) (domain.Session, error) {
	row, err := r.q(ctx).GetSessionByTokenHash(ctx, hash)
	if err != nil {
		return domain.Session{}, notFound(err)
	}
	return domain.Session{ID: row.ID, UserID: row.UserID, FamilyID: row.FamilyID, ExpiresAt: row.ExpiresAt.Time,
		RotatedAt: tsPtr(row.RotatedAt), RevokedAt: tsPtr(row.RevokedAt)}, nil
}

func (r sessions) Rotate(ctx context.Context, id ids.ID, now time.Time) (bool, error) {
	n, err := r.q(ctx).RotateSession(ctx, sqlc.RotateSessionParams{ID: id, RotatedAt: ts(now)})
	return n == 1, err
}

func (r sessions) RevokeFamily(ctx context.Context, fam ids.ID, now time.Time) error {
	return r.q(ctx).RevokeFamily(ctx, sqlc.RevokeFamilyParams{FamilyID: fam, RevokedAt: ts(now)})
}

func (r sessions) RevokeUser(ctx context.Context, uid ids.ID, now time.Time) error {
	return r.q(ctx).RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: uid, RevokedAt: ts(now)})
}

type resets struct{ *Repos }

func (r resets) InvalidateUnused(ctx context.Context, uid ids.ID, now time.Time) error {
	return r.q(ctx).InvalidateUnusedResets(ctx, sqlc.InvalidateUnusedResetsParams{UserID: uid, InvalidatedAt: ts(now)})
}

func (r resets) Create(ctx context.Context, n app.NewReset) error {
	return r.q(ctx).CreatePasswordReset(ctx, sqlc.CreatePasswordResetParams{
		ID: n.ID, UserID: n.UserID, TokenHash: n.TokenHash, RequestedIp: addr(n.IP), ExpiresAt: ts(n.ExpiresAt), CreatedAt: ts(n.Now),
	})
}

func (r resets) ByTokenHash(ctx context.Context, hash string) (domain.PasswordReset, error) {
	row, err := r.q(ctx).GetPasswordResetByTokenHash(ctx, hash)
	if err != nil {
		return domain.PasswordReset{}, notFound(err)
	}
	return domain.PasswordReset{ID: row.ID, UserID: row.UserID, ExpiresAt: row.ExpiresAt.Time,
		UsedAt: tsPtr(row.UsedAt), InvalidatedAt: tsPtr(row.InvalidatedAt)}, nil
}

func (r resets) MarkUsed(ctx context.Context, id ids.ID, now time.Time) (bool, error) {
	n, err := r.q(ctx).MarkPasswordResetUsed(ctx, sqlc.MarkPasswordResetUsedParams{ID: id, UsedAt: ts(now)})
	return n == 1, err
}
