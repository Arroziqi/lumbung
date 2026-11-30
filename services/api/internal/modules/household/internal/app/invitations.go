package app

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/domain"
)

// Invitation preview and accept share one budget: 10 per hour per IP (cross-cutting
// concerns §8). Tokens are 256 bits, so the limit is against abuse, not guessing.
const (
	tokenLimit  = 10
	tokenPeriod = time.Hour
)

func (d *Deps) allowToken(op string, ip netip.Addr) error {
	key := "invitation:" + op + ":ip:unknown"
	if ip.IsValid() {
		key = "invitation:" + op + ":ip:" + ip.String()
	}
	if ok, retry := d.Limiter.Allow(key, tokenLimit, tokenPeriod); !ok {
		return apperr.RateLimitedFor(retry)
	}
	return nil
}

func (d *Deps) inviteURL(token string) string {
	return strings.TrimRight(d.WebBaseURL, "/") + "/invite#t=" + token
}

// CreateInvitationCmd creates a link invitation (email invitations arrive later in M1).
type CreateInvitationCmd struct {
	Email          *string
	ExpiresInHours *int
}

// Created is a new invitation with its one-time link (AC-004-1).
type CreatedInvitation struct {
	domain.Invitation
	URL string
}

// CreateInvitation creates a link invitation (owner, SRS-HH-006..008, US-004).
type CreateInvitation struct{ *Deps }

// Execute validates, stores the token hash and returns the link once.
func (uc CreateInvitation) Execute(ctx context.Context, a actor.Actor, cmd CreateInvitationCmd) (CreatedInvitation, error) {
	if !domain.CanManage(a) {
		return CreatedInvitation{}, apperr.Forbidden()
	}
	ttl, e1 := domain.InvitationTTL("expires_in_hours", cmd.ExpiresInHours)
	var e2 *apperr.FieldError
	if cmd.Email != nil {
		// Email invitations (US-005) are added in the next M1 step.
		e2 = &apperr.FieldError{Field: "email", Code: "not_supported", Message: "email invitations are not available yet"}
	}
	if err := domain.Collect(e1, e2); err != nil {
		return CreatedInvitation{}, err
	}
	now := uc.Clock.Now().UTC()
	token := uc.NewToken()
	inv := domain.Invitation{
		ID: ids.New(), HouseholdID: a.HouseholdID, Kind: domain.KindLink, Role: actor.RoleMember,
		Status: domain.StatusPending, InvitedBy: a.UserID, ExpiresAt: now.Add(ttl), CreatedAt: now,
	}
	if err := uc.Invitations.Create(ctx, NewInvitation{Invitation: inv, TokenHash: domain.HashToken(token)}); err != nil {
		return CreatedInvitation{}, err
	}
	return CreatedInvitation{Invitation: inv, URL: uc.inviteURL(token)}, nil
}

// ListInvitations lists a household's invitations, newest first (owner).
type ListInvitations struct{ *Deps }

// Execute returns invitations with their effective status, optionally filtered by it.
func (uc ListInvitations) Execute(ctx context.Context, a actor.Actor, status string) ([]domain.Invitation, error) {
	if !domain.CanManage(a) {
		return nil, apperr.Forbidden()
	}
	switch status {
	case "", domain.StatusPending, domain.StatusAccepted, domain.StatusRevoked, domain.StatusExpired:
	default:
		return nil, apperr.Validation(apperr.FieldError{Field: "status", Code: "invalid_format"})
	}
	all, err := uc.Invitations.List(ctx, a.HouseholdID)
	if err != nil {
		return nil, err
	}
	now := uc.Clock.Now()
	out := make([]domain.Invitation, 0, len(all))
	for _, inv := range all {
		inv.Status = inv.EffectiveStatus(now)
		if status == "" || inv.Status == status {
			out = append(out, inv)
		}
	}
	return out, nil
}

// RevokeInvitation revokes a pending invitation (owner, SRS-HH-008, AC-004-2).
type RevokeInvitation struct{ *Deps }

// Execute fails with invitation_not_pending for accepted, revoked or expired ones.
func (uc RevokeInvitation) Execute(ctx context.Context, a actor.Actor, invitationID ids.ID) error {
	if !domain.CanManage(a) {
		return apperr.Forbidden()
	}
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		inv, err := uc.Invitations.ForUpdate(ctx, a.HouseholdID, invitationID)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		now := uc.Clock.Now().UTC()
		if !inv.Usable(now) {
			return apperr.Conflict("invitation_not_pending", "invitation is not pending")
		}
		return uc.Invitations.Revoke(ctx, a.HouseholdID, inv.ID, now)
	})
}

// Preview is what a token holder sees before joining (SRS-HH-012, AC-006-1).
type Preview struct {
	HouseholdName, InviterName, Kind string
	EmailHint                        *string
	ExpiresAt                        time.Time
}

// PreviewInvitation shows household and inviter for a valid token without joining.
type PreviewInvitation struct{ *Deps }

// Execute answers invitation_invalid for every unusable token (AC-006-3).
func (uc PreviewInvitation) Execute(ctx context.Context, token string, ip netip.Addr) (Preview, error) {
	if err := uc.allowToken("preview", ip); err != nil {
		return Preview{}, err
	}
	inv, name, err := uc.Invitations.ByTokenHash(ctx, domain.HashToken(token))
	if errors.Is(err, ErrNotFound) {
		return Preview{}, domain.InvitationInvalid()
	}
	if err != nil {
		return Preview{}, err
	}
	if !inv.Usable(uc.Clock.Now()) {
		return Preview{}, domain.InvitationInvalid()
	}
	users, err := uc.Users.Users(ctx, []ids.ID{inv.InvitedBy})
	if err != nil {
		return Preview{}, err
	}
	return Preview{HouseholdName: name, InviterName: users[inv.InvitedBy].FullName, Kind: inv.Kind, ExpiresAt: inv.ExpiresAt}, nil
}

// AcceptInvitation joins the household of a token (US-006).
type AcceptInvitation struct{ *Deps }

// Execute locks the invitation, checks BR-012 and membership, adds the caller as a
// member and marks the invitation used, all in one transaction (single use, SRS-HH-008).
func (uc AcceptInvitation) Execute(ctx context.Context, userID ids.ID, token string, ip netip.Addr) (domain.Membership, error) {
	if err := uc.allowToken("accept", ip); err != nil {
		return domain.Membership{}, err
	}
	var hid ids.ID
	var role actor.Role
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		inv, err := uc.Invitations.ByTokenHashForUpdate(ctx, domain.HashToken(token))
		if errors.Is(err, ErrNotFound) {
			return domain.InvitationInvalid()
		}
		if err != nil {
			return err
		}
		now := uc.Clock.Now().UTC()
		if !inv.Usable(now) {
			return domain.InvitationInvalid()
		}
		member, err := uc.Invitations.IsActiveMember(ctx, inv.HouseholdID, userID)
		if err != nil {
			return err
		}
		if member {
			// AC-006-4: no duplicate membership; the invitation stays usable.
			return apperr.Conflict("already_member", "you are already a member of this household")
		}
		err = uc.Households.AddMember(ctx, NewMember{ID: ids.New(), HouseholdID: inv.HouseholdID, UserID: userID, Role: inv.Role, JoinedAt: now})
		if errors.Is(err, ErrAlreadyMember) { // joined through another invitation meanwhile
			return apperr.Conflict("already_member", "you are already a member of this household")
		}
		if err != nil {
			return err
		}
		if err := uc.Invitations.MarkAccepted(ctx, inv.ID, userID, now); err != nil {
			return err
		}
		hid, role = inv.HouseholdID, inv.Role
		return uc.Events.MemberJoined(ctx, inv.HouseholdID, userID, inv.Role)
	})
	if err != nil {
		return domain.Membership{}, err
	}
	m, err := uc.Households.ForMember(ctx, hid, userID)
	if err != nil {
		return domain.Membership{}, err
	}
	m.Role = role
	return m, nil
}
