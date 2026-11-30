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

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// Update changes name and/or timezone.
func (r *Households) Update(ctx context.Context, householdID ids.ID, name, timezone *string, now time.Time) error {
	return r.q(ctx).UpdateHousehold(ctx, sqlc.UpdateHouseholdParams{ID: householdID, Name: text(name), Timezone: text(timezone), UpdatedAt: ts(now)})
}

// LockOwners locks the active owner rows (BR-013) and returns their user IDs.
func (r *Households) LockOwners(ctx context.Context, householdID ids.ID) ([]ids.ID, error) {
	rows, err := r.q(ctx).LockOwners(ctx, householdID)
	if err != nil {
		return nil, err
	}
	out := make([]ids.ID, 0, len(rows))
	for _, x := range rows {
		out = append(out, x.UserID)
	}
	return out, nil
}

func member(id, hid, uid ids.ID, role string, joined pgtype.Timestamptz) domain.Member {
	return domain.Member{ID: id, HouseholdID: hid, UserID: uid, Role: actor.Role(role), JoinedAt: joined.Time.UTC()}
}

// MemberForUpdate locks one active member of the household.
func (r *Households) MemberForUpdate(ctx context.Context, householdID, memberID ids.ID) (domain.Member, error) {
	x, err := r.q(ctx).GetMemberForUpdate(ctx, sqlc.GetMemberForUpdateParams{ID: memberID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Member{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Member{}, err
	}
	return member(x.ID, x.HouseholdID, x.UserID, x.Role, x.JoinedAt), nil
}

// SetRole changes an active member's role.
func (r *Households) SetRole(ctx context.Context, householdID, memberID ids.ID, role actor.Role) error {
	return r.q(ctx).SetMemberRole(ctx, sqlc.SetMemberRoleParams{ID: memberID, HouseholdID: householdID, Role: string(role)})
}

// Remove soft-deletes a membership (ADR-0012: removed_at, removed_by).
func (r *Households) Remove(ctx context.Context, householdID, memberID, by ids.ID, now time.Time) error {
	return r.q(ctx).RemoveMember(ctx, sqlc.RemoveMemberParams{ID: memberID, HouseholdID: householdID, RemovedAt: ts(now), RemovedBy: pgtype.UUID{Bytes: by, Valid: true}})
}

// Members lists active members, oldest first.
func (r *Households) Members(ctx context.Context, householdID ids.ID) ([]domain.Member, error) {
	rows, err := r.q(ctx).ListMembers(ctx, householdID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Member, 0, len(rows))
	for _, x := range rows {
		out = append(out, member(x.ID, x.HouseholdID, x.UserID, x.Role, x.JoinedAt))
	}
	return out, nil
}
