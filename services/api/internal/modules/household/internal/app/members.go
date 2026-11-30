package app

import (
	"context"
	"errors"
	"fmt"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/domain"
)

// MemberView is a member with the user details other members see (AC-007-1).
type MemberView struct {
	domain.Member
	User UserInfo
}

func (d *Deps) views(ctx context.Context, ms []domain.Member) ([]MemberView, error) {
	userIDs := make([]ids.ID, 0, len(ms))
	for _, m := range ms {
		userIDs = append(userIDs, m.UserID)
	}
	users, err := d.Users.Users(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("look up members: %w", err)
	}
	out := make([]MemberView, 0, len(ms))
	for _, m := range ms {
		u, ok := users[m.UserID]
		if !ok {
			return nil, fmt.Errorf("member %s: user %s not found", m.ID, m.UserID)
		}
		out = append(out, MemberView{Member: m, User: u})
	}
	return out, nil
}

// ListMembers lists the active members of the actor's household (US-007 AC-007-1).
type ListMembers struct{ *Deps }

// Execute returns members oldest first with name and email.
func (uc ListMembers) Execute(ctx context.Context, a actor.Actor) ([]MemberView, error) {
	ms, err := uc.Households.Members(ctx, a.HouseholdID)
	if err != nil {
		return nil, err
	}
	return uc.views(ctx, ms)
}

// lockedActor re-reads the actor's role from the locked owner rows, so a role changed
// since the request started is honoured (BR-013 runs on fresh data).
func lockedActor(a actor.Actor, owners []ids.ID) actor.Actor {
	a.Role = actor.RoleMember
	for _, uid := range owners {
		if uid == a.UserID {
			a.Role = actor.RoleOwner
		}
	}
	return a
}

// ChangeRoleCmd changes the role of one member.
type ChangeRoleCmd struct {
	MemberID ids.ID
	Role     string
}

// ChangeMemberRole promotes or demotes a member (owner only, SRS-HH-005, BR-013).
type ChangeMemberRole struct{ *Deps }

// Execute validates the role, then locks owners and the member and applies the rules.
func (uc ChangeMemberRole) Execute(ctx context.Context, a actor.Actor, cmd ChangeRoleCmd) (MemberView, error) {
	role, fe := domain.ParseRole("role", cmd.Role)
	if err := domain.Collect(fe); err != nil {
		return MemberView{}, err
	}
	var m domain.Member
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		owners, err := uc.Households.LockOwners(ctx, a.HouseholdID)
		if err != nil {
			return err
		}
		m, err = uc.Households.MemberForUpdate(ctx, a.HouseholdID, cmd.MemberID)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		if err := domain.CheckRoleChange(lockedActor(a, owners), m, role, len(owners)); err != nil {
			return err
		}
		if m.Role == role {
			return nil
		}
		m.Role = role
		return uc.Households.SetRole(ctx, a.HouseholdID, m.ID, role)
	})
	if err != nil {
		return MemberView{}, err
	}
	vs, err := uc.views(ctx, []domain.Member{m})
	if err != nil {
		return MemberView{}, err
	}
	return vs[0], nil
}

// RemoveMember removes a member (owner) or the caller's own membership (leave,
// SRS-HH-005, AC-008-2). Access ends at the next request (AC-007-4).
type RemoveMember struct{ *Deps }

// Execute locks owners and the member, checks the rules and marks the member removed.
func (uc RemoveMember) Execute(ctx context.Context, a actor.Actor, memberID ids.ID) error {
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		owners, err := uc.Households.LockOwners(ctx, a.HouseholdID)
		if err != nil {
			return err
		}
		m, err := uc.Households.MemberForUpdate(ctx, a.HouseholdID, memberID)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		if err := domain.CheckRemoval(lockedActor(a, owners), m, len(owners)); err != nil {
			return err
		}
		if err := uc.Households.Remove(ctx, a.HouseholdID, m.ID, a.UserID, uc.Clock.Now().UTC()); err != nil {
			return err
		}
		return uc.Events.MemberRemoved(ctx, a.HouseholdID, m.UserID)
	})
}

// UpdateCmd changes household settings; nil fields are kept.
type UpdateCmd struct {
	Name, Timezone *string
}

// UpdateHousehold changes name and timezone (owner only, SRS-HH-014, US-008).
// A timezone change applies to future calculations only (BR-011).
type UpdateHousehold struct{ *Deps }

// Execute validates and saves the settings, returning the updated household.
func (uc UpdateHousehold) Execute(ctx context.Context, a actor.Actor, cmd UpdateCmd) (domain.Membership, error) {
	if !domain.CanManage(a) {
		return domain.Membership{}, apperr.Forbidden()
	}
	if cmd.Name == nil && cmd.Timezone == nil {
		return domain.Membership{}, apperr.Validation(apperr.FieldError{Field: "body", Code: "required"})
	}
	var name, tz *string
	var e1, e2 *apperr.FieldError
	if cmd.Name != nil {
		n, fe := domain.NormalizeName("name", *cmd.Name)
		name, e1 = &n, fe
	}
	if cmd.Timezone != nil {
		z, fe := domain.NormalizeTimezone("timezone", cmd.Timezone)
		tz, e2 = &z, fe
	}
	if err := domain.Collect(e1, e2); err != nil {
		return domain.Membership{}, err
	}
	if err := uc.Households.Update(ctx, a.HouseholdID, name, tz, uc.Clock.Now().UTC()); err != nil {
		return domain.Membership{}, err
	}
	return GetHousehold(uc).Execute(ctx, a)
}
