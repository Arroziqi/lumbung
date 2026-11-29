package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/platform/clock"
)

func newTokens(t *testing.T, cur, prev string, at time.Time) *Tokens {
	t.Helper()
	kr, err := NewKeyring(cur, prev)
	if err != nil {
		t.Fatal(err)
	}
	return NewTokens(kr, clock.Fixed{T: at})
}

func TestIssueVerify_RoundTripAndExpiry(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	key := GenerateKey()
	tk := newTokens(t, key, "", now)
	uid, sid := ids.New(), ids.New()
	s, ttl, err := tk.Issue(uid, sid)
	if err != nil || ttl != 15*time.Minute {
		t.Fatalf("Issue = %v, %v", ttl, err)
	}
	c, err := tk.Verify(s)
	if err != nil || c.UserID != uid || c.SessionID != sid {
		t.Fatalf("Verify = %+v, %v", c, err)
	}
	late := newTokens(t, key, "", now.Add(15*time.Minute+time.Second))
	if _, err := late.Verify(s); err != ErrInvalidToken {
		t.Fatalf("expired token err = %v", err)
	}
	other := newTokens(t, GenerateKey(), "", now)
	if _, err := other.Verify(s); err != ErrInvalidToken {
		t.Fatal("token signed by an unknown key must fail")
	}
	if _, err := tk.Verify(s[:len(s)-2] + "xx"); err != ErrInvalidToken {
		t.Fatal("tampered token must fail")
	}
}

// Key rotation: a token signed with the old key verifies while it is the previous key.
func TestKeyRotation(t *testing.T) {
	t.Parallel()
	now := time.Now()
	oldKey, newKey := GenerateKey(), GenerateKey()
	s, _, _ := newTokens(t, oldKey, "", now).Issue(ids.New(), ids.New())
	if _, err := newTokens(t, newKey, oldKey, now).Verify(s); err != nil {
		t.Fatalf("previous key must verify: %v", err)
	}
	if _, err := newTokens(t, newKey, "", now).Verify(s); err == nil {
		t.Fatal("dropped key must not verify")
	}
}

func TestNewKeyring_InvalidKeys(t *testing.T) {
	t.Parallel()
	for _, tc := range [][2]string{{"", ""}, {"bm90LWEta2V5", ""}, {GenerateKey(), "!!"}} {
		if _, err := NewKeyring(tc[0], tc[1]); err == nil {
			t.Errorf("NewKeyring(%q, %q) must fail", tc[0], tc[1])
		}
	}
}

// SRS-AUTH-008: missing, malformed or invalid Bearer → 401; valid → claims in context.
func TestRequire(t *testing.T) {
	t.Parallel()
	tk := newTokens(t, GenerateKey(), "", time.Now())
	uid := ids.New()
	good, _, _ := tk.Issue(uid, ids.New())
	h := Require(tk)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, ok := UserID(r.Context()); !ok || got != uid {
			t.Errorf("UserID = %v, %v", got, ok)
		}
		w.WriteHeader(204)
	}))
	for hdr, want := range map[string]int{"": 401, "Basic abc": 401, "Bearer ": 401, "Bearer junk": 401, "Bearer " + good: 204} {
		req := httptest.NewRequest("GET", "/me", nil)
		if hdr != "" {
			req.Header.Set("Authorization", hdr)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("Authorization %q → %d; want %d", strings.TrimSuffix(hdr, good), rec.Code, want)
		}
	}
	if _, ok := FromContext(httptest.NewRequest("GET", "/", nil).Context()); ok {
		t.Error("no claims expected")
	}
}
