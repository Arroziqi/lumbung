// Package postgres implements the ledger repositories with sqlc queries (schema ledger,
// database schema §5). Queries run in the caller's transaction via UnitOfWork.Q and
// always filter by household_id (BR-001).
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
	"lumbung/services/api/internal/platform/database"
)

// Querier returns the DBTX of the current transaction or the pool.
type Querier interface {
	Q(ctx context.Context) database.DBTX
}

// Categories implements app.CategoryRepo.
type Categories struct{ db Querier }

// New returns the category repository.
func New(db Querier) *Categories { return &Categories{db: db} }

func (r *Categories) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func tsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func nameTaken(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_categories_active_name" {
		return app.ErrNameTaken
	}
	return err
}

func category(id, hid ids.ID, name string, icon, color pgtype.Text, sort int16, def bool, archived pgtype.Timestamptz) domain.Category {
	return domain.Category{ID: id, HouseholdID: hid, Name: name, Icon: textPtr(icon), Color: textPtr(color), SortOrder: int(sort), IsDefault: def, ArchivedAt: tsPtr(archived)}
}

// Create stores a category; a duplicate active name is app.ErrNameTaken (SRS-CAT-003).
func (r *Categories) Create(ctx context.Context, c domain.Category, now time.Time) error {
	return nameTaken(r.q(ctx).CreateCategory(ctx, sqlc.CreateCategoryParams{
		ID: c.ID, HouseholdID: c.HouseholdID, Name: c.Name, Icon: text(c.Icon), Color: text(c.Color),
		SortOrder: int16(c.SortOrder), IsDefault: c.IsDefault, CreatedAt: ts(now), //nolint:gosec // sort order is validated to 0–999
	}))
}

// List returns categories by sort order, then name (uses ix_categories_household).
func (r *Categories) List(ctx context.Context, householdID ids.ID, includeArchived bool) ([]domain.Category, error) {
	rows, err := r.q(ctx).ListCategories(ctx, sqlc.ListCategoriesParams{HouseholdID: householdID, IncludeArchived: includeArchived})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Category, 0, len(rows))
	for _, x := range rows {
		out = append(out, category(x.ID, x.HouseholdID, x.Name, x.Icon, x.Color, x.SortOrder, x.IsDefault, x.ArchivedAt))
	}
	return out, nil
}

// ForUpdate locks one category of the household.
func (r *Categories) ForUpdate(ctx context.Context, householdID, categoryID ids.ID) (domain.Category, error) {
	x, err := r.q(ctx).GetCategoryForUpdate(ctx, sqlc.GetCategoryForUpdateParams{ID: categoryID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Category{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Category{}, err
	}
	return category(x.ID, x.HouseholdID, x.Name, x.Icon, x.Color, x.SortOrder, x.IsDefault, x.ArchivedAt), nil
}

// Update saves name, icon, color and sort order.
func (r *Categories) Update(ctx context.Context, c domain.Category, now time.Time) error {
	return nameTaken(r.q(ctx).UpdateCategory(ctx, sqlc.UpdateCategoryParams{
		ID: c.ID, HouseholdID: c.HouseholdID, Name: c.Name, Icon: text(c.Icon), Color: text(c.Color),
		SortOrder: int16(c.SortOrder), UpdatedAt: ts(now), //nolint:gosec // sort order is validated to 0–999
	}))
}

// Archive sets archived_at on an active category.
func (r *Categories) Archive(ctx context.Context, householdID, categoryID ids.ID, now time.Time) error {
	return r.q(ctx).ArchiveCategory(ctx, sqlc.ArchiveCategoryParams{ID: categoryID, HouseholdID: householdID, ArchivedAt: ts(now)})
}

// Count returns how many categories (active or archived) the household has.
func (r *Categories) Count(ctx context.Context, householdID ids.ID) (int, error) {
	n, err := r.q(ctx).CountCategories(ctx, householdID)
	return int(n), err
}
