package identity_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HugoSmits86/nativewebp"
	"github.com/jackc/pgx/v5/pgxpool"
	xwebp "golang.org/x/image/webp"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/contracttest"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/database/dbtest"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/httpserver"
	"lumbung/services/api/internal/platform/ratelimit"
)

type env struct {
	t      *testing.T
	h      http.Handler
	pool   *pgxpool.Pool
	mu     sync.Mutex
	tokens []string // reset tokens captured from PasswordResetRequested
	peers  peerSet  // stands in for household.Peers (SRS-PRF-004)
}

type peerSet map[[2]string]bool

func (p peerSet) ShareHousehold(_ context.Context, a, b ids.ID) (bool, error) {
	return p[[2]string{a.String(), b.String()}] || p[[2]string{b.String(), a.String()}], nil
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t, identity.Migrations())
	keys, err := auth.NewKeyring(auth.GenerateKey(), "")
	if err != nil {
		t.Fatal(err)
	}
	clk := clock.System{}
	tokens := auth.NewTokens(keys, clk)
	bus := events.NewBus()
	e := &env{t: t, pool: pool, peers: peerSet{}}
	bus.Subscribe(identity.PasswordResetRequested{}.EventName(), "test.capture", events.AfterCommit, func(_ context.Context, ev events.Event) error {
		e.mu.Lock()
		e.tokens = append(e.tokens, ev.(identity.PasswordResetRequested).Token)
		e.mu.Unlock()
		return nil
	})
	m := identity.New(identity.Deps{UoW: database.NewUnitOfWork(pool), Bus: bus, Clock: clk, Tokens: tokens, Limiter: ratelimit.New(clk), CookieSecure: true, Peers: e.peers})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.h = httpserver.NewRouter(log, 10*time.Second, pool, m.Routes)
	return e
}

type call struct {
	method, path string
	body         any
	cookie       string
	bearer       string
	csrf         bool
	ip           string
	// raw and contentType send a non-JSON body (profile photos).
	raw         []byte
	contentType string
	ifNoneMatch string
}

func (e *env) do(c call) *httptest.ResponseRecorder {
	e.t.Helper()
	raw, ct := c.raw, c.contentType
	if c.body != nil {
		raw, _ = json.Marshal(c.body)
	}
	if ct == "" {
		ct = "application/json"
	}
	req := httptest.NewRequest(c.method, "/api/v1"+c.path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", ct)
	if c.ifNoneMatch != "" {
		req.Header.Set("If-None-Match", c.ifNoneMatch)
	}
	if c.cookie != "" {
		req.AddCookie(&http.Cookie{Name: "pfa_refresh", Value: c.cookie})
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	if c.csrf {
		req.Header.Set("X-Requested-With", "pfa-web")
	}
	req.RemoteAddr = "192.0.2.1:1234"
	if c.ip != "" {
		req.RemoteAddr = c.ip + ":1234"
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	contracttest.Check(e.t, req, raw, rec)
	return rec
}

func status(t *testing.T, rec *httptest.ResponseRecorder, want int, code string) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d; want %d; body %s", rec.Code, want, rec.Body.String())
	}
	if code != "" && !strings.Contains(rec.Body.String(), `"code":"`+code+`"`) {
		t.Fatalf("body %s; want code %s", rec.Body.String(), code)
	}
}

func refreshCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "pfa_refresh" {
			return c
		}
	}
	t.Fatal("no pfa_refresh cookie")
	return nil
}

type authBody struct {
	User struct {
		ID, Email, FullName string
	} `json:"user"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) authBody {
	t.Helper()
	var b authBody
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	return b
}

// US-001, US-002 end to end through HTTP and PostgreSQL (SRS-AUTH-001, SRS-AUTH-004 token
// lifetime and cookie attributes, SRS-AUTH-005, SRS-AUTH-006).
func TestIdentity_RegisterLoginRefreshLogout(t *testing.T) {
	e := newEnv(t)
	reg := e.do(call{method: "POST", path: "/auth/register", body: map[string]string{"email": "Ani@Mail.com", "password": "rahasia123", "full_name": "Ani Lestari"}})
	status(t, reg, 201, "")
	c := refreshCookie(t, reg)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/api/v1/auth" || c.MaxAge < 2591000 {
		t.Fatalf("cookie attributes = %+v", c)
	}
	body := decode(t, reg)
	if body.ExpiresIn != 900 || body.AccessToken == "" {
		t.Fatalf("auth body = %+v", body)
	}

	// AC-001-4: Argon2id at rest.
	var hash string
	if err := e.pool.QueryRow(t.Context(), `SELECT password_hash FROM identity.users`).Scan(&hash); err != nil || !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q, %v", hash, err)
	}
	// SRS-AUTH-005: refresh token stored only as a hash.
	var stored string
	if err := e.pool.QueryRow(t.Context(), `SELECT refresh_token_hash FROM identity.sessions`).Scan(&stored); err != nil || stored == c.Value || len(stored) != 64 {
		t.Fatalf("stored token = %q, %v", stored, err)
	}

	status(t, e.do(call{method: "POST", path: "/auth/register", body: map[string]string{"email": "ani@mail.com", "password": "rahasia123", "full_name": "Ani"}}), 409, "email_taken")
	status(t, e.do(call{method: "POST", path: "/auth/register", body: map[string]string{"email": "x", "password": "123", "full_name": "A"}}), 422, "validation_failed")

	me := e.do(call{method: "GET", path: "/me", bearer: body.AccessToken})
	status(t, me, 200, "")
	status(t, e.do(call{method: "GET", path: "/me"}), 401, "unauthenticated")
	status(t, e.do(call{method: "GET", path: "/me", bearer: "garbage"}), 401, "unauthenticated")

	login := e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "ani@mail.com", "password": "rahasia123"}})
	status(t, login, 200, "")
	wrong := e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "ani@mail.com", "password": "salah12345"}})
	unknown := e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "x@mail.com", "password": "salah12345"}})
	status(t, wrong, 401, "invalid_credentials")
	status(t, unknown, 401, "invalid_credentials")

	// AC-002-3 refresh; CSRF guard.
	status(t, e.do(call{method: "POST", path: "/auth/refresh", cookie: c.Value}), 403, "forbidden")
	ref := e.do(call{method: "POST", path: "/auth/refresh", cookie: c.Value, csrf: true})
	status(t, ref, 200, "")
	c2 := refreshCookie(t, ref)
	// AC-002-5 reuse of the rotated token revokes the family.
	status(t, e.do(call{method: "POST", path: "/auth/refresh", cookie: c.Value, csrf: true}), 401, "session_expired")
	status(t, e.do(call{method: "POST", path: "/auth/refresh", cookie: c2.Value, csrf: true}), 401, "session_expired")

	// AC-002-4 logout of the login session; refresh then fails.
	lc := refreshCookie(t, login)
	status(t, e.do(call{method: "POST", path: "/auth/logout", cookie: lc.Value}), 403, "forbidden")
	out := e.do(call{method: "POST", path: "/auth/logout", cookie: lc.Value, csrf: true})
	status(t, out, 204, "")
	if cleared := refreshCookie(t, out); cleared.MaxAge >= 0 {
		t.Fatalf("logout must clear the cookie: %+v", cleared)
	}
	status(t, e.do(call{method: "POST", path: "/auth/refresh", cookie: lc.Value, csrf: true}), 401, "session_expired")
	status(t, e.do(call{method: "POST", path: "/auth/logout", csrf: true}), 204, "")
}

// SRS-AUTH-007: 6th login within a minute from the same email+IP → 429 with Retry-After.
func TestIdentity_LoginRateLimit(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 5; i++ {
		e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "a@mail.com", "password": "x"}, ip: "198.51.100.7"})
	}
	rec := e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "a@mail.com", "password": "x"}, ip: "198.51.100.7"})
	status(t, rec, 429, "rate_limited")
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("Retry-After missing")
	}
}

// US-022 end to end (SRS-AUTH-009..011): forgot → reset → old password fails, sessions
// revoked, single use.
func TestIdentity_PasswordReset(t *testing.T) {
	e := newEnv(t)
	reg := e.do(call{method: "POST", path: "/auth/register", body: map[string]string{"email": "ani@mail.com", "password": "rahasia123", "full_name": "Ani Lestari"}})
	status(t, reg, 201, "")
	device := refreshCookie(t, reg)

	status(t, e.do(call{method: "POST", path: "/auth/password/forgot", body: map[string]string{"email": "x@mail.com"}}), 202, "")
	status(t, e.do(call{method: "POST", path: "/auth/password/forgot", body: map[string]string{"email": "ani@mail.com"}}), 202, "")
	status(t, e.do(call{method: "POST", path: "/auth/password/forgot", body: map[string]string{"email": "nope"}}), 422, "validation_failed")
	e.mu.Lock()
	if len(e.tokens) != 1 {
		t.Fatalf("captured %d reset events; want 1", len(e.tokens))
	}
	token := e.tokens[0]
	e.mu.Unlock()
	var n int
	_ = e.pool.QueryRow(t.Context(), `SELECT count(*) FROM identity.password_resets WHERE token_hash = $1`, token).Scan(&n)
	if n != 0 {
		t.Fatal("plaintext reset token must not be stored")
	}

	status(t, e.do(call{method: "POST", path: "/auth/password/reset", body: map[string]string{"token": token, "new_password": "pendek"}}), 422, "validation_failed")
	status(t, e.do(call{method: "POST", path: "/auth/password/reset", body: map[string]string{"token": token, "new_password": "barubaru123"}}), 204, "")
	status(t, e.do(call{method: "POST", path: "/auth/password/reset", body: map[string]string{"token": token, "new_password": "lagilagi123"}}), 400, "password_reset_invalid")

	status(t, e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "ani@mail.com", "password": "rahasia123"}}), 401, "invalid_credentials")
	status(t, e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "ani@mail.com", "password": "barubaru123"}}), 200, "")
	status(t, e.do(call{method: "POST", path: "/auth/refresh", cookie: device.Value, csrf: true}), 401, "session_expired") // AC-022-4

	// AC-022-6: 4th request for the same email in an hour.
	for i := 0; i < 2; i++ {
		e.do(call{method: "POST", path: "/auth/password/forgot", body: map[string]string{"email": "ani@mail.com"}})
	}
	status(t, e.do(call{method: "POST", path: "/auth/password/forgot", body: map[string]string{"email": "ani@mail.com"}}), 429, "rate_limited")
}

// US-023 SRS-PRF-001: change the own name; email stays; validation and auth.
func TestIdentity_UpdateProfile(t *testing.T) {
	e := newEnv(t)
	reg := e.do(call{method: "POST", path: "/auth/register", body: map[string]string{"email": "ani@mail.com", "password": "rahasia123", "full_name": "Ani Lestari"}})
	status(t, reg, 201, "")
	token := decode(t, reg).AccessToken

	upd := e.do(call{method: "PATCH", path: "/me", bearer: token, body: map[string]string{"full_name": "  Ani   Putri "}})
	status(t, upd, 200, "")
	var u struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
	}
	if err := json.Unmarshal(upd.Body.Bytes(), &u); err != nil || u.FullName != "Ani Putri" || u.Email != "ani@mail.com" {
		t.Fatalf("updated user = %+v, %v", u, err)
	}
	if !strings.Contains(e.do(call{method: "GET", path: "/me", bearer: token}).Body.String(), `"full_name":"Ani Putri"`) {
		t.Fatal("GET /me does not show the new name")
	}
	var updatedAt, createdAt time.Time
	if err := e.pool.QueryRow(t.Context(), `SELECT updated_at, created_at FROM identity.users`).Scan(&updatedAt, &createdAt); err != nil || !updatedAt.After(createdAt) {
		t.Fatalf("updated_at = %v, created_at = %v, %v", updatedAt, createdAt, err)
	}

	status(t, e.do(call{method: "PATCH", path: "/me", bearer: token, body: map[string]string{"full_name": "A"}}), 422, "validation_failed")
	status(t, e.do(call{method: "PATCH", path: "/me", bearer: token, body: map[string]string{}}), 422, "validation_failed")
	status(t, e.do(call{method: "PATCH", path: "/me", body: map[string]string{"full_name": "Budi"}}), 401, "unauthenticated")
}

func webpImage(t *testing.T, w, h int) []byte {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range m.Pix {
		m.Pix[i] = byte(i * 7)
	}
	var b bytes.Buffer
	if err := nativewebp.Encode(&b, m, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// US-023 SRS-PRF-002..004 through HTTP and PostgreSQL: upload, avatar_url everywhere the
// user is returned, caching (ETag, 304), peers vs strangers (AC-023-5), removal (AC-023-4).
func TestIdentity_Avatar(t *testing.T) {
	e := newEnv(t)
	reg := func(email string) (string, string) {
		rec := e.do(call{method: "POST", path: "/auth/register", body: map[string]string{"email": email, "password": "rahasia123", "full_name": "Ani Lestari"}})
		status(t, rec, 201, "")
		var b struct {
			User struct {
				ID string `json:"id"`
			} `json:"user"`
			AccessToken string `json:"access_token"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &b)
		return b.User.ID, b.AccessToken
	}
	meID, me := reg("ani@mail.com")
	peerID, peer := reg("budi@mail.com")
	_, stranger := reg("citra@mail.com")
	e.peers[[2]string{meID, peerID}] = true
	path := "/users/" + meID + "/avatar"

	status(t, e.do(call{method: "GET", path: path, bearer: me}), 404, "not_found") // no photo yet
	status(t, e.do(call{method: "PUT", path: "/me/avatar", bearer: me, raw: webpImage(t, 256, 256), contentType: "image/jpeg"}), 422, "validation_failed")
	status(t, e.do(call{method: "PUT", path: "/me/avatar", bearer: me, raw: []byte("not an image"), contentType: "image/webp"}), 422, "validation_failed")
	status(t, e.do(call{method: "PUT", path: "/me/avatar", bearer: me, raw: webpImage(t, 300, 200), contentType: "image/webp"}), 422, "out_of_range")
	status(t, e.do(call{method: "PUT", path: "/me/avatar", bearer: me, raw: make([]byte, 210*1024), contentType: "image/webp"}), 422, "too_long")
	status(t, e.do(call{method: "PUT", path: "/me/avatar", raw: webpImage(t, 256, 256), contentType: "image/webp"}), 401, "unauthenticated")

	put := e.do(call{method: "PUT", path: "/me/avatar", bearer: me, raw: webpImage(t, 256, 256), contentType: "image/webp"})
	status(t, put, 200, "")
	var u struct {
		AvatarURL *string `json:"avatar_url"`
	}
	_ = json.Unmarshal(put.Body.Bytes(), &u)
	if u.AvatarURL == nil || !strings.HasPrefix(*u.AvatarURL, "/api/v1"+path+"?v=") {
		t.Fatalf("avatar_url = %v", u.AvatarURL)
	}
	if !strings.Contains(e.do(call{method: "GET", path: "/me", bearer: me}).Body.String(), *u.AvatarURL) {
		t.Fatal("GET /me does not carry avatar_url")
	}
	login := e.do(call{method: "POST", path: "/auth/login", body: map[string]string{"email": "ani@mail.com", "password": "rahasia123"}})
	if !strings.Contains(login.Body.String(), *u.AvatarURL) {
		t.Fatal("login response does not carry avatar_url")
	}

	for _, who := range []string{me, peer} {
		got := e.do(call{method: "GET", path: path, bearer: who})
		status(t, got, 200, "")
		if got.Header().Get("Content-Type") != "image/webp" || got.Header().Get("Cache-Control") != "private, max-age=86400" || got.Header().Get("ETag") == "" {
			t.Fatalf("headers = %v", got.Header())
		}
		if _, err := xwebp.Decode(bytes.NewReader(got.Body.Bytes())); err != nil {
			t.Fatalf("served image does not decode: %v", err)
		}
		status(t, e.do(call{method: "GET", path: path, bearer: who, ifNoneMatch: got.Header().Get("ETag")}), 304, "")
	}
	status(t, e.do(call{method: "GET", path: path, bearer: stranger}), 404, "not_found") // AC-023-5
	status(t, e.do(call{method: "GET", path: "/users/not-a-uuid/avatar", bearer: me}), 404, "not_found")
	status(t, e.do(call{method: "GET", path: path}), 401, "unauthenticated")

	var n int
	_ = e.pool.QueryRow(t.Context(), `SELECT octet_length(bytes) FROM identity.user_avatars`).Scan(&n)
	if n == 0 || n > 204800 {
		t.Fatalf("stored size = %d", n)
	}

	status(t, e.do(call{method: "DELETE", path: "/me/avatar", bearer: me}), 204, "")
	status(t, e.do(call{method: "GET", path: path, bearer: peer}), 404, "not_found")
	if !strings.Contains(e.do(call{method: "GET", path: "/me", bearer: me}).Body.String(), `"avatar_url":null`) {
		t.Fatal("avatar_url must be null after removal")
	}
	status(t, e.do(call{method: "DELETE", path: "/me/avatar"}), 401, "unauthenticated")
}

// Testing strategy §4: every protected identity operation rejects a caller without a
// token (SRS-AUTH-008). Photo access between users is covered by TestIdentity_Avatar and
// the household peers test.
func TestIdentity_AuthorizationMatrix(t *testing.T) {
	e := newEnv(t)
	photo := "/users/" + ids.New().String() + "/avatar"
	for _, tt := range []struct{ who, method, path string }{
		{"anonymous reads me", "GET", "/me"},
		{"anonymous updates me", "PATCH", "/me"},
		{"anonymous uploads a photo", "PUT", "/me/avatar"},
		{"anonymous removes a photo", "DELETE", "/me/avatar"},
		{"anonymous reads a photo", "GET", photo},
	} {
		t.Run(tt.who, func(t *testing.T) {
			rec := e.do(call{method: tt.method, path: tt.path, body: map[string]string{"full_name": "Budi"}})
			status(t, rec, 401, "unauthenticated")
			contracttest.Row(t, tt.method, tt.path, tt.who, rec.Code)
		})
	}
}

// Testing strategy §8: every implemented identity operation is contract-checked.
func TestIdentity_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("register-login", TestIdentity_RegisterLoginRefreshLogout)
	t.Run("reset", TestIdentity_PasswordReset)
	t.Run("profile", TestIdentity_UpdateProfile)
	t.Run("avatar", TestIdentity_Avatar)
	t.Run("matrix", TestIdentity_AuthorizationMatrix)
	for _, op := range []string{"register", "login", "refreshSession", "logout", "requestPasswordReset", "resetPassword", "getMe", "updateMe",
		"putMyAvatar", "deleteMyAvatar", "getUserAvatar"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
	contracttest.AssertAuthz(t, "identity", nil) // testing strategy §4
}
