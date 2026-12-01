// Package postgres implements the household repository with sqlc queries (schema
// household, database schema §4). Queries run in the caller's transaction via UnitOfWork.Q.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

// AddMember stores an active membership; a second active one is ErrAlreadyMember.
func (r *Households) AddMember(ctx context.Context, m app.NewMember) error {
	err := r.q(ctx).AddMember(ctx, sqlc.AddMemberParams{ID: m.ID, HouseholdID: m.HouseholdID, UserID: m.UserID, Role: string(m.Role), JoinedAt: ts(m.JoinedAt)})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_members_active" {
		return app.ErrAlreadyMember
	}
	return err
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

// Invitations implements app.InvitationRepo.
type Invitations struct{ *Households }

// ShareHousehold reports whether a and b are active members of a common household
// (uses ix_members_user).
func (r *Households) ShareHousehold(ctx context.Context, a, b ids.ID) (bool, error) {
	return r.q(ctx).ShareHousehold(ctx, sqlc.ShareHouseholdParams{A: a, B: b})
}

// Invitations returns the invitation repository.
func (r *Households) Invitations() *Invitations { return &Invitations{r} }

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

func invitation(id, hid ids.ID, kind string, email pgtype.Text, role, status string, by ids.ID, expires, sent, created pgtype.Timestamptz) domain.Invitation {
	return domain.Invitation{
		ID: id, HouseholdID: hid, Kind: kind, Email: textPtr(email), Role: actor.Role(role), Status: status, InvitedBy: by,
		ExpiresAt: expires.Time.UTC(), LastSentAt: tsPtr(sent), CreatedAt: created.Time.UTC(),
	}
}

// Create stores an invitation with its token hash.
func (r *Invitations) Create(ctx context.Context, n app.NewInvitation) error {
	return r.q(ctx).CreateInvitation(ctx, sqlc.CreateInvitationParams{
		ID: n.ID, HouseholdID: n.HouseholdID, Kind: n.Kind, Email: text(n.Email), Role: string(n.Role), TokenHash: n.TokenHash,
		InvitedBy: n.InvitedBy, ExpiresAt: ts(n.ExpiresAt), CreatedAt: ts(n.CreatedAt),
	})
}

// List returns a household's invitations, newest first (uses ix_invitations_household).
func (r *Invitations) List(ctx context.Context, householdID ids.ID) ([]domain.Invitation, error) {
	rows, err := r.q(ctx).ListInvitations(ctx, householdID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Invitation, 0, len(rows))
	for _, x := range rows {
		out = append(out, invitation(x.ID, x.HouseholdID, x.Kind, x.Email, x.Role, x.Status, x.InvitedBy, x.ExpiresAt, x.LastSentAt, x.CreatedAt))
	}
	return out, nil
}

// ForUpdate locks one invitation of the household.
func (r *Invitations) ForUpdate(ctx context.Context, householdID, invitationID ids.ID) (domain.Invitation, error) {
	x, err := r.q(ctx).GetInvitationForUpdate(ctx, sqlc.GetInvitationForUpdateParams{ID: invitationID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invitation{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Invitation{}, err
	}
	return invitation(x.ID, x.HouseholdID, x.Kind, x.Email, x.Role, x.Status, x.InvitedBy, x.ExpiresAt, x.LastSentAt, x.CreatedAt), nil
}

// ByTokenHash returns the invitation and its household's name (uses uq_invitations_token).
func (r *Invitations) ByTokenHash(ctx context.Context, tokenHash string) (domain.Invitation, string, error) {
	x, err := r.q(ctx).GetInvitationByTokenHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invitation{}, "", app.ErrNotFound
	}
	if err != nil {
		return domain.Invitation{}, "", err
	}
	return invitation(x.ID, x.HouseholdID, x.Kind, x.Email, x.Role, x.Status, x.InvitedBy, x.ExpiresAt, x.LastSentAt, x.CreatedAt), x.HouseholdName, nil
}

// ByTokenHashForUpdate locks the invitation with this token.
func (r *Invitations) ByTokenHashForUpdate(ctx context.Context, tokenHash string) (domain.Invitation, error) {
	x, err := r.q(ctx).GetInvitationByTokenHashForUpdate(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invitation{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Invitation{}, err
	}
	return invitation(x.ID, x.HouseholdID, x.Kind, x.Email, x.Role, x.Status, x.InvitedBy, x.ExpiresAt, x.LastSentAt, x.CreatedAt), nil
}

// Revoke marks a pending invitation revoked.
func (r *Invitations) Revoke(ctx context.Context, householdID, invitationID ids.ID, now time.Time) error {
	return r.q(ctx).RevokeInvitation(ctx, sqlc.RevokeInvitationParams{ID: invitationID, HouseholdID: householdID, RevokedAt: ts(now)})
}

// MarkAccepted marks a pending invitation used by userID.
func (r *Invitations) MarkAccepted(ctx context.Context, invitationID, userID ids.ID, now time.Time) error {
	return r.q(ctx).AcceptInvitation(ctx, sqlc.AcceptInvitationParams{ID: invitationID, AcceptedBy: pgtype.UUID{Bytes: userID, Valid: true}, AcceptedAt: ts(now)})
}

// IsActiveMember reports an active membership (uses uq_members_active).
func (r *Invitations) IsActiveMember(ctx context.Context, householdID, userID ids.ID) (bool, error) {
	return r.q(ctx).IsActiveMember(ctx, sqlc.IsActiveMemberParams{HouseholdID: householdID, UserID: userID})
}

// CountPendingLocked locks the household row and counts pending unexpired invitations.
func (r *Invitations) CountPendingLocked(ctx context.Context, householdID ids.ID, now time.Time) (int, error) {
	if err := r.q(ctx).LockHousehold(ctx, householdID); err != nil {
		return 0, err
	}
	n, err := r.q(ctx).CountPendingInvitations(ctx, sqlc.CountPendingInvitationsParams{HouseholdID: householdID, Now: ts(now)})
	return int(n), err
}

// Get returns one invitation of the household.
func (r *Invitations) Get(ctx context.Context, householdID, invitationID ids.ID) (domain.Invitation, error) {
	x, err := r.q(ctx).GetInvitation(ctx, sqlc.GetInvitationParams{ID: invitationID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invitation{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Invitation{}, err
	}
	return invitation(x.ID, x.HouseholdID, x.Kind, x.Email, x.Role, x.Status, x.InvitedBy, x.ExpiresAt, x.LastSentAt, x.CreatedAt), nil
}

// Reissue replaces the token hash and expiry of a pending invitation.
func (r *Invitations) Reissue(ctx context.Context, householdID, invitationID ids.ID, tokenHash string, expiresAt time.Time) error {
	return r.q(ctx).ReissueInvitation(ctx, sqlc.ReissueInvitationParams{ID: invitationID, HouseholdID: householdID, TokenHash: tokenHash, ExpiresAt: ts(expiresAt)})
}

// MarkSent records a successful send.
func (r *Invitations) MarkSent(ctx context.Context, invitationID ids.ID, at time.Time) error {
	return r.q(ctx).MarkInvitationSent(ctx, sqlc.MarkInvitationSentParams{ID: invitationID, SentAt: ts(at)})
}
