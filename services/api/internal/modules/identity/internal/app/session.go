package app

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// Client describes the caller's device for session records and rate limits.
type Client struct {
	IP        netip.Addr
	UserAgent string
}

// SessionResult is returned by register, login and refresh.
type SessionResult struct {
	User           domain.User
	AccessToken    string
	ExpiresIn      time.Duration
	RefreshToken   string
	RefreshExpires time.Time
	// RefreshExpiresIn is RefreshExpires measured on the app clock (the cookie Max-Age),
	// so it stays right when the clock is not the wall clock (TEST_CLOCK, ADR-0022).
	RefreshExpiresIn time.Duration
}

// startSession stores a new refresh session in family and issues an access token.
// It must run inside a transaction.
func startSession(ctx context.Context, d *Deps, u domain.User, family ids.ID, c Client) (SessionResult, error) {
	now := d.Clock.Now()
	token := d.NewToken()
	s := NewSession{
		ID: ids.New(), UserID: u.ID, FamilyID: family, TokenHash: domain.HashToken(token),
		UserAgent: truncate(c.UserAgent, 255), IP: c.IP, ExpiresAt: now.Add(domain.RefreshTTL), Now: now,
	}
	if err := d.Sessions.Create(ctx, s); err != nil {
		return SessionResult{}, fmt.Errorf("create session: %w", err)
	}
	access, ttl, err := d.Tokens.Issue(u.ID, s.ID)
	if err != nil {
		return SessionResult{}, err
	}
	return SessionResult{User: u, AccessToken: access, ExpiresIn: ttl, RefreshToken: token, RefreshExpires: s.ExpiresAt, RefreshExpiresIn: s.ExpiresAt.Sub(now)}, nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func ipKey(ip netip.Addr) string {
	if !ip.IsValid() {
		return "unknown"
	}
	return ip.String()
}
