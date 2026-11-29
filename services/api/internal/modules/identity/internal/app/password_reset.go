package app

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// RequestPasswordReset issues a reset token and asks for the email (SRS-AUTH-009, 010).
type RequestPasswordReset struct{ *Deps }

// Execute answers the same way whether or not the email exists.
func (uc RequestPasswordReset) Execute(ctx context.Context, rawEmail string, ip netip.Addr) error {
	email, fe := domain.NormalizeEmail("email", rawEmail)
	if err := domain.Collect(fe); err != nil {
		return err
	}
	if ok, retry := uc.Limiter.Allow("reset:email:"+strings.ToLower(email), 3, time.Hour); !ok {
		return apperr.RateLimitedFor(retry)
	}
	if ok, retry := uc.Limiter.Allow("reset:ip:"+ipKey(ip), 10, time.Hour); !ok {
		return apperr.RateLimitedFor(retry)
	}
	u, err := uc.Users.ByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		return nil // AC-022-2: same response, no email
	}
	if err != nil {
		return err
	}
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		now := uc.Clock.Now()
		if err := uc.Resets.InvalidateUnused(ctx, u.ID, now); err != nil {
			return err
		}
		token := uc.NewToken()
		r := NewReset{ID: ids.New(), UserID: u.ID, TokenHash: domain.HashToken(token), IP: ip, ExpiresAt: now.Add(domain.ResetTTL), Now: now}
		if err := uc.Resets.Create(ctx, r); err != nil {
			return err
		}
		return uc.Notifier.PasswordResetRequested(ctx, ResetRequested{
			UserID: u.ID, Email: u.Email, FullName: u.FullName, Token: token, ExpiresAt: r.ExpiresAt,
		})
	})
}

// ResetPassword sets a new password with a reset token (SRS-AUTH-011).
type ResetPassword struct{ *Deps }

func resetInvalid() error {
	return apperr.BadRequest("password_reset_invalid", "reset link is invalid or expired")
}

// Execute sets the password, marks the token used and revokes all sessions, atomically.
func (uc ResetPassword) Execute(ctx context.Context, token, newPassword string) error {
	if err := domain.Collect(requiredField("token", token), domain.ValidatePassword("new_password", newPassword)); err != nil {
		return err
	}
	hash, err := uc.Hasher.Hash(newPassword)
	if err != nil {
		return apperr.Internal(err)
	}
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		now := uc.Clock.Now()
		r, err := uc.Resets.ByTokenHash(ctx, domain.HashToken(token))
		if errors.Is(err, ErrNotFound) {
			return resetInvalid()
		}
		if err != nil {
			return err
		}
		if !r.Usable(now) {
			return resetInvalid()
		}
		used, err := uc.Resets.MarkUsed(ctx, r.ID, now)
		if err != nil {
			return err
		}
		if !used {
			return resetInvalid()
		}
		if err := uc.Users.SetPassword(ctx, r.UserID, hash, now); err != nil {
			return err
		}
		return uc.Sessions.RevokeUser(ctx, r.UserID, now)
	})
}
