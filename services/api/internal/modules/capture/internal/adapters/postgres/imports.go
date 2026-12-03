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
	"lumbung/services/api/internal/kernel/money"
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
	return toImport(sqlc.CaptureImport(row), err)
}

// GetForUpdate is Get with a row lock (the confirmation, SRS-IMP-007).
func (r *Imports) GetForUpdate(ctx context.Context, householdID, userID, id ids.ID, now time.Time) (app.Import, error) {
	row, err := r.q(ctx).GetImportForUpdate(ctx, sqlc.GetImportForUpdateParams{ID: id, HouseholdID: householdID, CreatedBy: userID, Now: ts(now)})
	return toImport(sqlc.CaptureImport(row), err)
}

func toImport(row sqlc.CaptureImport, err error) (app.Import, error) {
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

// Delete deletes an import and its upload (SRS-IMP-011).
func (r *Imports) Delete(ctx context.Context, householdID, id ids.ID) error {
	return r.q(ctx).DeleteImport(ctx, sqlc.DeleteImportParams{ID: id, HouseholdID: householdID})
}

// DeleteExpired deletes expired imports of every household (SRS-IMP-011).
func (r *Imports) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	return r.q(ctx).DeleteExpiredImports(ctx, ts(now))
}

// Records implements app.RecordRepo (database schema §6a).
type Records struct{ db Querier }

// NewRecords returns the confirmed-import repository.
func NewRecords(db Querier) *Records { return &Records{db: db} }

func date(d calendar.Date) pgtype.Date { return pgtype.Date{Time: d.Time(), Valid: true} }

func fromDate(d pgtype.Date) calendar.Date {
	return calendar.NewDate(d.Time.Year(), d.Time.Month(), d.Time.Day())
}

// Insert stores a summary; a used idempotency key is app.ErrDuplicateKey.
func (r *Records) Insert(ctx context.Context, x app.ImportRecord) error {
	// Counts are at most 1 000 rows (SRS-IMP-002).
	rows, skipped, txs := int32(x.RowCount), int32(x.SkippedCount), int32(x.TransactionCount) //nolint:gosec // ≤ 1 000
	err := sqlc.New(r.db.Q(ctx)).CreateImportRecord(ctx, sqlc.CreateImportRecordParams{
		ID: x.ID, HouseholdID: x.HouseholdID, CreatedBy: x.CreatedBy, ImportID: x.ImportID, ContentSha256: x.SHA256[:],
		IdempotencyKey: x.IdempotencyKey, RowCount: rows, SkippedCount: skipped, TransactionCount: txs,
		TotalAmount: x.Total.Int64(), DateFrom: date(x.DateFrom), DateTo: date(x.DateTo), ConfirmedAt: ts(x.ConfirmedAt),
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_import_records_key" {
		return app.ErrDuplicateKey
	}
	return err
}

// ByKey returns the user's summary with that idempotency key (BR-024).
func (r *Records) ByKey(ctx context.Context, householdID, userID, key ids.ID) (app.ImportRecord, error) {
	row, err := sqlc.New(r.db.Q(ctx)).GetImportRecordByKey(ctx, sqlc.GetImportRecordByKeyParams{HouseholdID: householdID, CreatedBy: userID, IdempotencyKey: key})
	return toRecord(row, err)
}

// LatestBySHA256 returns the household's latest summary of that content (SRS-IMP-008).
func (r *Records) LatestBySHA256(ctx context.Context, householdID ids.ID, sum [32]byte) (app.ImportRecord, error) {
	row, err := sqlc.New(r.db.Q(ctx)).LatestImportRecordBySHA256(ctx, sqlc.LatestImportRecordBySHA256Params{HouseholdID: householdID, ContentSha256: sum[:]})
	return toRecord(row, err)
}

func toRecord(row sqlc.CaptureImportRecord, err error) (app.ImportRecord, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ImportRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.ImportRecord{}, err
	}
	x := app.ImportRecord{
		ID: row.ID, HouseholdID: row.HouseholdID, CreatedBy: row.CreatedBy, ImportID: row.ImportID, IdempotencyKey: row.IdempotencyKey,
		RowCount: int(row.RowCount), SkippedCount: int(row.SkippedCount), TransactionCount: int(row.TransactionCount),
		Total: money.IDR(row.TotalAmount), DateFrom: fromDate(row.DateFrom), DateTo: fromDate(row.DateTo), ConfirmedAt: row.ConfirmedAt.Time,
	}
	copy(x.SHA256[:], row.ContentSha256)
	return x, nil
}
