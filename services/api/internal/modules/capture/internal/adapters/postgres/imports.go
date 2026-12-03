package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/platform/database"
)

// Querier returns the DBTX of the current transaction or the pool.
type Querier interface {
	Q(ctx context.Context) database.DBTX
}

// Imports implements app.ImportRepo (database schema §7a).
type Imports struct{ db Querier }

// NewImports returns the import repository.
func NewImports(db Querier) *Imports { return &Imports{db: db} }

func (r *Imports) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// Create stores an import in progress.
func (r *Imports) Create(ctx context.Context, im app.Import) error {
	return r.q(ctx).CreateImport(ctx, sqlc.CreateImportParams{
		ID: im.ID, HouseholdID: im.HouseholdID, CreatedBy: im.CreatedBy, Kind: im.Kind, Content: im.Content,
		ContentSha256: im.SHA256[:], CreatedAt: ts(im.CreatedAt), ExpiresAt: ts(im.ExpiresAt),
	})
}

// Get returns the creator's import that has not expired at now (household-scoped).
func (r *Imports) Get(ctx context.Context, householdID, userID, id ids.ID, now time.Time) (app.Import, error) {
	row, err := r.q(ctx).GetImport(ctx, sqlc.GetImportParams{ID: id, HouseholdID: householdID, CreatedBy: userID, Now: ts(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Import{}, app.ErrNotFound
	}
	if err != nil {
		return app.Import{}, err
	}
	im := app.Import{
		ID: row.ID, HouseholdID: row.HouseholdID, CreatedBy: row.CreatedBy, Kind: row.Kind, Content: row.Content,
		CreatedAt: row.CreatedAt.Time, ExpiresAt: row.ExpiresAt.Time,
	}
	copy(im.SHA256[:], row.ContentSha256)
	return im, nil
}

// DeleteExpired deletes expired imports of every household (SRS-IMP-011).
func (r *Imports) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	return r.q(ctx).DeleteExpiredImports(ctx, ts(now))
}
