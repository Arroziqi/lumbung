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

// CreateInvitationCmd creates a link invitation, or an email invitation when Email is set.
type CreateInvitationCmd struct {
	Email          *string
	ExpiresInHours *int
}

// Email delivery outcomes reported with a new or reissued invitation (contract
// InvitationCreated.email_delivery).
const (
	DeliverySent          = "sent"
	DeliveryFailed        = "failed"
	DeliveryNotApplicable = "not_applicable"
)

// CreatedInvitation is a new or reissued invitation with its one-time link (AC-004-1).
type CreatedInvitation struct {
	domain.Invitation
	URL      string
	Delivery string
}

// issue prepares the email of an email invitation (inviter and household names).
func (d *Deps) issue(ctx context.Context, a actor.Actor, inv domain.Invitation, url string) (Issued, error) {
	users, err := d.Users.Users(ctx, []ids.ID{a.UserID})
	if err != nil {
		return Issued{}, err
	}
	h, err := d.Households.ForMember(ctx, a.HouseholdID, a.UserID)
	if err != nil {
		return Issued{}, err
	}
	return Issued{
		InvitationID: inv.ID, HouseholdID: inv.HouseholdID, Email: *inv.Email,
		InviterName: users[a.UserID].FullName, HouseholdName: h.Household.Name, URL: url, ExpiresAt: inv.ExpiresAt,
	}, nil
}

// delivered re-reads the invitation after commit: the email subscriber records
// last_sent_at when the mail server accepted the message (SRS-HH-011).
func (d *Deps) delivered(ctx context.Context, inv domain.Invitation) (domain.Invitation, string, error) {
	if inv.Kind != domain.KindEmail {
		return inv, DeliveryNotApplicable, nil
	}
	got, err := d.Invitations.Get(ctx, inv.HouseholdID, inv.ID)
	if err != nil {
		return inv, "", err
	}
	if got.LastSentAt != nil {
		return got, DeliverySent, nil
	}
	return got, DeliveryFailed, nil
}

// CreateInvitation creates a link or email invitation (owner, SRS-HH-006..011, 015,
// US-004, US-005).
type CreateInvitation struct{ *Deps }

// Execute validates, enforces the pending limit, stores the token hash, sends the email
// after commit for the email kind, and returns the link once.
func (uc CreateInvitation) Execute(ctx context.Context, a actor.Actor, cmd CreateInvitationCmd) (CreatedInvitation, error) {
	if !domain.CanManage(a) {
		return CreatedInvitation{}, apperr.Forbidden()
	}
	ttl, e1 := domain.InvitationTTL("expires_in_hours", cmd.ExpiresInHours)
	kind, email := domain.KindLink, (*string)(nil)
	var e2 *apperr.FieldError
	if cmd.Email != nil {
		var addr string
		addr, e2 = domain.NormalizeEmail("email", *cmd.Email)
		kind, email = domain.KindEmail, &addr
	}
	if err := domain.Collect(e1, e2); err != nil {
		return CreatedInvitation{}, err
	}
	now := uc.Clock.Now().UTC()
	token := uc.NewToken()
	inv := domain.Invitation{
		ID: ids.New(), HouseholdID: a.HouseholdID, Kind: kind, Email: email, Role: actor.RoleMember,
		Status: domain.StatusPending, InvitedBy: a.UserID, ExpiresAt: now.Add(ttl), CreatedAt: now,
	}
	url := uc.inviteURL(token)
	var mail Issued
	if kind == domain.KindEmail {
		var err error
		if mail, err = uc.issue(ctx, a, inv, url); err != nil {
			return CreatedInvitation{}, err
		}
	}
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		n, err := uc.Invitations.CountPendingLocked(ctx, a.HouseholdID, now)
		if err != nil {
			return err
		}
		if n >= domain.MaxPendingInvitations {
			return domain.InvitationLimit()
		}
		if err := uc.Invitations.Create(ctx, NewInvitation{Invitation: inv, TokenHash: domain.HashToken(token)}); err != nil {
			return err
		}
		if kind == domain.KindEmail {
			return uc.Events.InvitationIssued(ctx, mail)
		}
		return nil
	})
	if err != nil {
		return CreatedInvitation{}, err
	}
	inv, delivery, err := uc.delivered(ctx, inv)
	if err != nil {
		return CreatedInvitation{}, err
	}
	return CreatedInvitation{Invitation: inv, URL: url, Delivery: delivery}, nil
}

// Resend limits (SRS-HH-016, OQ-10).
const (
	resendLimit  = 3
	resendPeriod = time.Hour
)

// ResendInvitation issues a new token for a pending invitation; the old one stops
// working, the expiry becomes 72 h from now, and the email is sent again (owner,
// AC-005-4, SRS-HH-016).
type ResendInvitation struct{ *Deps }

// Execute is limited to 3 per hour per invitation.
func (uc ResendInvitation) Execute(ctx context.Context, a actor.Actor, invitationID ids.ID) (CreatedInvitation, error) {
	if !domain.CanManage(a) {
		return CreatedInvitation{}, apperr.Forbidden()
	}
	if ok, retry := uc.Limiter.Allow("invitation:resend:"+invitationID.String(), resendLimit, resendPeriod); !ok {
		return CreatedInvitation{}, apperr.RateLimitedFor(retry)
	}
	now := uc.Clock.Now().UTC().Truncate(time.Microsecond) // PostgreSQL keeps microseconds
	token := uc.NewToken()
	url := uc.inviteURL(token)
	var inv domain.Invitation
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		var err error
		inv, err = uc.Invitations.ForUpdate(ctx, a.HouseholdID, invitationID)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		if !inv.Usable(now) {
			return apperr.Conflict("invitation_not_pending", "invitation is not pending")
		}
		inv.ExpiresAt = now.Add(domain.DefaultInvitationTTL)
		if err := uc.Invitations.Reissue(ctx, a.HouseholdID, inv.ID, domain.HashToken(token), inv.ExpiresAt); err != nil {
			return err
		}
		if inv.Kind != domain.KindEmail {
			return nil
		}
		mail, err := uc.issue(ctx, a, inv, url)
		if err != nil {
			return err
		}
		return uc.Events.InvitationIssued(ctx, mail)
	})
	if err != nil {
		return CreatedInvitation{}, err
	}
	inv, delivery, err := uc.delivered(ctx, inv)
	if err != nil {
		return CreatedInvitation{}, err
	}
	if delivery == DeliverySent && inv.LastSentAt.Before(now) {
		delivery = DeliveryFailed // last_sent_at is from an earlier send, not this one
	}
	return CreatedInvitation{Invitation: inv, URL: url, Delivery: delivery}, nil
}

// RecordInvitationSent stores that an invitation email was accepted by the mail server
// (household contract InvitationDelivery, called by notification after sending).
type RecordInvitationSent struct{ *Deps }

// Execute sets last_sent_at of a pending invitation.
func (uc RecordInvitationSent) Execute(ctx context.Context, invitationID ids.ID) error {
	return uc.Invitations.MarkSent(ctx, invitationID, uc.Clock.Now().UTC())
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
	p := Preview{HouseholdName: name, InviterName: users[inv.InvitedBy].FullName, Kind: inv.Kind, ExpiresAt: inv.ExpiresAt}
	if inv.Email != nil {
		hint := domain.MaskEmail(*inv.Email)
		p.EmailHint = &hint
	}
	return p, nil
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
		if inv.Kind == domain.KindEmail {
			users, err := uc.Users.Users(ctx, []ids.ID{userID})
			if err != nil {
				return err
			}
			if !inv.EmailMatches(users[userID].Email) { // SRS-HH-009, AC-005-3
				return domain.InvitationEmailMismatch()
			}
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
