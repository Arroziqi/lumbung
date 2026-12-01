package app

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

var ctx = context.Background()

func client(ip string) Client { return Client{IP: netip.MustParseAddr(ip), UserAgent: "test"} }

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Code != code {
		t.Fatalf("err = %v; want code %q", err, code)
	}
}

func register(t *testing.T, h *harness, email, pw string) SessionResult {
	t.Helper()
	res, err := Register{h.deps}.Execute(ctx, RegisterCmd{Email: email, Password: pw, FullName: "Ani Lestari", Client: client("10.0.0.1")})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return res
}

// SRS-AUTH-001, AC-001-1, AC-001-4: account created, logged in, password hashed.
func TestRegister_CreatesUserAndSession(t *testing.T) {
	h := newHarness()
	res := register(t, h, " ani@mail.com ", "rahasia123")
	if res.User.Email != "ani@mail.com" || res.AccessToken == "" || res.RefreshToken == "" || res.ExpiresIn != 15*time.Minute {
		t.Fatalf("result = %+v", res)
	}
	if got := h.users[res.User.ID].PasswordHash; got != "hashed:rahasia123" {
		t.Fatalf("stored hash = %q", got)
	}
	if !res.RefreshExpires.Equal(h.clock.t.Add(domain.RefreshTTL)) || res.RefreshExpiresIn != domain.RefreshTTL {
		t.Fatalf("refresh expiry = %v, in %v", res.RefreshExpires, res.RefreshExpiresIn)
	}
}

// AC-001-2: duplicate email, case-insensitive.
func TestRegister_EmailTaken(t *testing.T) {
	h := newHarness()
	register(t, h, "Ani@Mail.com", "rahasia123")
	_, err := Register{h.deps}.Execute(ctx, RegisterCmd{Email: "ani@mail.com", Password: "rahasia123", FullName: "Ani", Client: client("10.0.0.2")})
	wantCode(t, err, "email_taken")
}

// AC-001-3: field errors, nothing created.
func TestRegister_Validation(t *testing.T) {
	h := newHarness()
	_, err := Register{h.deps}.Execute(ctx, RegisterCmd{Email: "ani", Password: "1234567", FullName: "A", Client: client("10.0.0.1")})
	e, _ := apperr.As(err)
	if e == nil || e.Code != "validation_failed" || len(e.Fields) != 3 || len(h.users) != 0 {
		t.Fatalf("err = %+v, users = %d", e, len(h.users))
	}
}

// Cross-cutting §8: register 5/hour per IP.
func TestRegister_RateLimitedPerIP(t *testing.T) {
	h := newHarness()
	for i := 0; i < 5; i++ {
		_, _ = Register{h.deps}.Execute(ctx, RegisterCmd{Email: "x", Client: client("10.0.0.9")})
	}
	_, err := Register{h.deps}.Execute(ctx, RegisterCmd{Email: "x", Client: client("10.0.0.9")})
	wantCode(t, err, "rate_limited")
	if e, _ := apperr.As(err); e.RetryAfter <= 0 {
		t.Fatal("rate limit must carry Retry-After")
	}
}

// AC-002-1, AC-002-2: success; same error for unknown email and wrong password.
func TestLogin(t *testing.T) {
	h := newHarness()
	register(t, h, "ani@mail.com", "rahasia123")
	if _, err := (Login{h.deps}).Execute(ctx, LoginCmd{Email: "ANI@mail.com", Password: "rahasia123", Client: client("10.0.0.1")}); err != nil {
		t.Fatalf("login: %v", err)
	}
	_, errWrong := Login{h.deps}.Execute(ctx, LoginCmd{Email: "ani@mail.com", Password: "salah1234", Client: client("10.0.0.1")})
	_, errUnknown := Login{h.deps}.Execute(ctx, LoginCmd{Email: "x@mail.com", Password: "salah1234", Client: client("10.0.0.1")})
	wantCode(t, errWrong, "invalid_credentials")
	wantCode(t, errUnknown, "invalid_credentials")
	if errWrong.Error() != errUnknown.Error() {
		t.Fatal("errors must be identical")
	}
	_, err := Login{h.deps}.Execute(ctx, LoginCmd{Client: client("10.0.0.1")})
	wantCode(t, err, "validation_failed")
}

// SRS-AUTH-007: 5/min per email+IP.
func TestLogin_RateLimited(t *testing.T) {
	h := newHarness()
	for i := 0; i < 5; i++ {
		_, _ = Login{h.deps}.Execute(ctx, LoginCmd{Email: "ani@mail.com", Password: "x", Client: client("10.0.0.1")})
	}
	_, err := Login{h.deps}.Execute(ctx, LoginCmd{Email: "ani@mail.com", Password: "x", Client: client("10.0.0.1")})
	wantCode(t, err, "rate_limited")
	_, err = Login{h.deps}.Execute(ctx, LoginCmd{Email: "ani@mail.com", Password: "x", Client: client("10.0.0.2")})
	wantCode(t, err, "invalid_credentials") // other IP has its own counter
	h.clock.t = h.clock.t.Add(time.Minute)
	_, err = Login{h.deps}.Execute(ctx, LoginCmd{Email: "ani@mail.com", Password: "x", Client: client("10.0.0.1")})
	wantCode(t, err, "invalid_credentials")
}

// AC-002-3, AC-002-5: rotation, then reuse revokes the family.
func TestRefresh_RotationAndReuse(t *testing.T) {
	h := newHarness()
	first := register(t, h, "ani@mail.com", "rahasia123")
	second, err := Refresh{h.deps}.Execute(ctx, first.RefreshToken, client("10.0.0.1"))
	if err != nil || second.RefreshToken == first.RefreshToken || second.AccessToken == "" {
		t.Fatalf("refresh = %+v, %v", second, err)
	}
	_, err = Refresh{h.deps}.Execute(ctx, first.RefreshToken, client("10.0.0.1")) // reuse
	wantCode(t, err, "session_expired")
	_, err = Refresh{h.deps}.Execute(ctx, second.RefreshToken, client("10.0.0.1")) // family revoked
	wantCode(t, err, "session_expired")
	if h.activeSessions(first.User.ID) != 0 {
		t.Fatal("family must be revoked")
	}
}

func TestRefresh_UnknownEmptyAndExpired(t *testing.T) {
	h := newHarness()
	_, err := Refresh{h.deps}.Execute(ctx, "", client("10.0.0.1"))
	wantCode(t, err, "session_expired")
	_, err = Refresh{h.deps}.Execute(ctx, "nope", client("10.0.0.1"))
	wantCode(t, err, "session_expired")
	res := register(t, h, "ani@mail.com", "rahasia123")
	h.clock.t = h.clock.t.Add(domain.RefreshTTL)
	_, err = Refresh{h.deps}.Execute(ctx, res.RefreshToken, client("10.0.0.1"))
	wantCode(t, err, "session_expired")
}

// SRS-AUTH-006, AC-002-4: logout revokes; refresh then fails. Logout is idempotent.
func TestLogout(t *testing.T) {
	h := newHarness()
	res := register(t, h, "ani@mail.com", "rahasia123")
	for _, tok := range []string{res.RefreshToken, res.RefreshToken, "", "unknown"} {
		if err := (Logout{h.deps}).Execute(ctx, tok); err != nil {
			t.Fatalf("logout(%q): %v", tok, err)
		}
	}
	_, err := Refresh{h.deps}.Execute(ctx, res.RefreshToken, client("10.0.0.1"))
	wantCode(t, err, "session_expired")
}

func TestGetMe(t *testing.T) {
	h := newHarness()
	res := register(t, h, "ani@mail.com", "rahasia123")
	u, err := GetMe{h.deps}.Execute(ctx, res.User.ID)
	if err != nil || u.FullName != "Ani Lestari" {
		t.Fatalf("GetMe = %+v, %v", u, err)
	}
	h.users = map[ids.ID]domain.User{}
	_, err = GetMe{h.deps}.Execute(ctx, res.User.ID)
	wantCode(t, err, "unauthenticated")
}

// SRS-AUTH-009..011, AC-022-1..5: reset flow, same answer for unknown email, single use,
// superseded, expiry, and all sessions revoked.
func TestPasswordReset_Flow(t *testing.T) {
	h := newHarness()
	ip := netip.MustParseAddr("10.0.0.1")
	reg := register(t, h, "ani@mail.com", "rahasia123")
	if err := (RequestPasswordReset{h.deps}).Execute(ctx, "x@mail.com", ip); err != nil || len(h.sent) != 0 {
		t.Fatalf("unknown email: err=%v sent=%d", err, len(h.sent))
	}
	if err := (RequestPasswordReset{h.deps}).Execute(ctx, "ani@mail.com", ip); err != nil || len(h.sent) != 1 {
		t.Fatalf("request: err=%v sent=%d", err, len(h.sent))
	}
	old := h.sent[0].Token
	if err := (RequestPasswordReset{h.deps}).Execute(ctx, "ani@mail.com", ip); err != nil {
		t.Fatal(err)
	}
	newest := h.sent[1].Token
	if !h.sent[1].ExpiresAt.Equal(h.clock.t.Add(60 * time.Minute)) {
		t.Fatalf("expires = %v", h.sent[1].ExpiresAt)
	}
	wantCode(t, ResetPassword{h.deps}.Execute(ctx, old, "barubaru123"), "password_reset_invalid") // superseded
	wantCode(t, ResetPassword{h.deps}.Execute(ctx, newest, "short"), "validation_failed")
	if err := (ResetPassword{h.deps}).Execute(ctx, newest, "barubaru123"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	wantCode(t, ResetPassword{h.deps}.Execute(ctx, newest, "lagilagi123"), "password_reset_invalid") // used
	if h.users[reg.User.ID].PasswordHash != "hashed:barubaru123" || h.activeSessions(reg.User.ID) != 0 {
		t.Fatal("password must change and sessions must be revoked")
	}
	wantCode(t, ResetPassword{h.deps}.Execute(ctx, "unknown-token-xxxxxxxxxx", "barubaru123"), "password_reset_invalid")
	// expiry
	if err := (RequestPasswordReset{h.deps}).Execute(ctx, "ani@mail.com", ip); err != nil {
		t.Fatal(err)
	}
	h.clock.t = h.clock.t.Add(61 * time.Minute)
	wantCode(t, ResetPassword{h.deps}.Execute(ctx, h.sent[2].Token, "barubaru123"), "password_reset_invalid")
	wantCode(t, RequestPasswordReset{h.deps}.Execute(ctx, "bukan-email", ip), "validation_failed")
}

// AC-022-6: 4th request for the same email within an hour is rate-limited.
func TestPasswordReset_RateLimitedPerEmail(t *testing.T) {
	h := newHarness()
	for i := 0; i < 3; i++ {
		if err := (RequestPasswordReset{h.deps}).Execute(ctx, "x@mail.com", netip.MustParseAddr("10.0.0.1")); err != nil {
			t.Fatal(err)
		}
	}
	wantCode(t, RequestPasswordReset{h.deps}.Execute(ctx, "X@mail.com", netip.MustParseAddr("10.0.0.2")), "rate_limited")
}

// SRS-AUTH-009: the 11th request from one IP within an hour is rate-limited, whatever
// the email (found by the M5.5 release traceability audit: only the per-email limit was tested).
func TestPasswordReset_RateLimitedPerIP(t *testing.T) {
	h := newHarness()
	ip := netip.MustParseAddr("10.0.0.7")
	for i := range 10 {
		if err := (RequestPasswordReset{h.deps}).Execute(ctx, fmt.Sprintf("orang%d@mail.com", i), ip); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
	err := RequestPasswordReset{h.deps}.Execute(ctx, "lain@mail.com", ip)
	wantCode(t, err, "rate_limited")
	if e, _ := apperr.As(err); e.RetryAfter <= 0 {
		t.Fatal("rate limit must carry Retry-After")
	}
	if err := (RequestPasswordReset{h.deps}).Execute(ctx, "lain@mail.com", netip.MustParseAddr("10.0.0.8")); err != nil {
		t.Fatalf("another IP: %v", err)
	}
}

// Directory contract: known users by ID; unknown IDs skipped; empty input needs no query.
func TestLookupUsers(t *testing.T) {
	t.Parallel()
	s := newStore()
	ani := domain.User{ID: ids.New(), Email: "ani@mail.test", FullName: "Ani Lestari"}
	s.users[ani.ID] = ani
	uc := LookupUsers{&Deps{Users: users{s}}}
	got, err := uc.Execute(context.Background(), []ids.ID{ani.ID, ids.New()})
	if err != nil || len(got) != 1 || got[ani.ID].FullName != "Ani Lestari" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got, err := uc.Execute(context.Background(), nil); err != nil || len(got) != 0 {
		t.Fatalf("empty: %+v, %v", got, err)
	}
}

// US-023 AC (SRS-PRF-001): name 2–150 characters, spaces collapsed; unknown user is unauthenticated.
func TestUpdateProfile(t *testing.T) {
	h := newHarness()
	res := register(t, h, "ani@mail.com", "rahasia123")
	uc := UpdateProfile{h.deps}

	u, err := uc.Execute(ctx, UpdateProfileCmd{UserID: res.User.ID, FullName: "  Ani   Lestari  Putri "})
	if err != nil || u.FullName != "Ani Lestari Putri" || u.Email != "ani@mail.com" {
		t.Fatalf("UpdateProfile = %+v, %v", u, err)
	}
	if h.users[res.User.ID].FullName != "Ani Lestari Putri" {
		t.Fatalf("stored name = %q", h.users[res.User.ID].FullName)
	}

	for _, tc := range []struct{ name, code string }{
		{"", "required"}, {"   ", "required"}, {"A", "too_short"}, {strings.Repeat("a", 151), "too_long"},
	} {
		_, err := uc.Execute(ctx, UpdateProfileCmd{UserID: res.User.ID, FullName: tc.name})
		wantField(t, err, "full_name", tc.code)
	}
	if h.users[res.User.ID].FullName != "Ani Lestari Putri" {
		t.Fatal("a rejected name must not change the stored one")
	}

	_, err = uc.Execute(ctx, UpdateProfileCmd{UserID: ids.New(), FullName: "Budi"})
	wantCode(t, err, "unauthenticated")
}

func wantField(t *testing.T, err error, field, code string) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Code != "validation_failed" || len(e.Fields) != 1 || e.Fields[0].Field != field || e.Fields[0].Code != code {
		t.Fatalf("err = %+v; want %s %s", err, field, code)
	}
}
