// Package postgres implements the household repository with sqlc queries (schema
// household, database schema §4). Queries run in the caller's transaction via UnitOfWork.Q.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/household/internal/app"
	"lumbung/services/api/internal/modules/household/internal/domain"
	"lumbung/services/api/internal/platform/database"
)

// Querier returns the DBTX of the current transaction or the pool.
type Querier interface {
	Q(ctx context.Context) database.DBTX
}

// Households implements app.HouseholdRepo.
type Households struct{ db Querier }

// New returns the household repository.
func New(db Querier) *Households { return &Households{db: db} }

func (r *Households) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// Create stores a household.
func (r *Households) Create(ctx context.Context, h domain.Household) error {
	return r.q(ctx).CreateHousehold(ctx, sqlc.CreateHouseholdParams{ID: h.ID, Name: h.Name, Timezone: h.Timezone, CreatedBy: h.CreatedBy, CreatedAt: ts(h.CreatedAt)})
}

// AddMember stores an active membership.
func (r *Households) AddMember(ctx context.Context, m app.NewMember) error {
	return r.q(ctx).AddMember(ctx, sqlc.AddMemberParams{ID: m.ID, HouseholdID: m.HouseholdID, UserID: m.UserID, Role: string(m.Role), JoinedAt: ts(m.JoinedAt)})
}

// ForMember returns the household for an active member (uses uq_members_active).
func (r *Households) ForMember(ctx context.Context, householdID, userID ids.ID) (domain.Membership, error) {
	row, err := r.q(ctx).GetHouseholdForMember(ctx, sqlc.GetHouseholdForMemberParams{HouseholdID: householdID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Membership{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Membership{}, err
	}
	return membership(row.ID, row.Name, row.Timezone, row.Currency, row.CreatedAt, row.Role), nil
}

// ListForUser returns the user's active memberships, oldest first (uses ix_members_user).
func (r *Households) ListForUser(ctx context.Context, userID ids.ID) ([]domain.Membership, error) {
	rows, err := r.q(ctx).ListHouseholdsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Membership, 0, len(rows))
	for _, x := range rows {
		out = append(out, membership(x.ID, x.Name, x.Timezone, x.Currency, x.CreatedAt, x.Role))
	}
	return out, nil
}

func membership(id ids.ID, name, tz, cur string, created pgtype.Timestamptz, role string) domain.Membership {
	return domain.Membership{
		Household: domain.Household{ID: id, Name: name, Timezone: tz, Currency: cur, CreatedAt: created.Time.UTC()},
		Role:      actor.Role(role),
	}
}
