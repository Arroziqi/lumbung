package household_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household"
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
	t       *testing.T
	h       *httptest.Server
	pool    *pgxpool.Pool
	tokens  *auth.Tokens
	mu      sync.Mutex
	created []household.HouseholdCreated
	failTx  bool // makes the sync-in-tx subscriber fail
	mails   []household.InvitationCreated
	mailErr bool // the fake mail server refuses
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t, identity.Migrations(), household.Migrations())
	keys, err := auth.NewKeyring(auth.GenerateKey(), "")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, tokens: auth.NewTokens(keys, clock.System{})}
	bus := events.NewBus()
	// Stands in for ledger's sync-in-tx category seeding (SRS-HH-003, M2).
	bus.Subscribe(household.HouseholdCreated{}.EventName(), "test.seed", events.SyncInTx, func(ctx context.Context, ev events.Event) error {
		if !database.InTx(ctx) {
			t.Error("HouseholdCreated must be delivered inside the transaction")
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.failTx {
			return io.ErrUnexpectedEOF
		}
		e.created = append(e.created, ev.(household.HouseholdCreated))
		return nil
	})
	uow := database.NewUnitOfWork(pool)
	peers := &latePeers{} // bound below, as in bootstrap (ADR-0023)
	ident := identity.New(identity.Deps{UoW: uow, Bus: bus, Clock: clock.System{}, Tokens: e.tokens, Limiter: ratelimit.New(clock.System{}), Peers: peers})
	m := household.New(household.Deps{
		UoW: uow, Bus: bus, Clock: clock.System{}, Tokens: e.tokens, Users: ident.Directory(),
		Limiter: ratelimit.New(clock.System{}), WebBaseURL: "http://web.test", TrustedProxyHops: 0,
	})
	peers.Peers = m.Peers()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	// Stands in for notification: one send after commit, success recorded (SRS-HH-011).
	bus.Subscribe(household.InvitationCreated{}.EventName(), "test.mail", events.AfterCommit, func(ctx context.Context, ev events.Event) error {
		if database.InTx(ctx) {
			t.Error("the invitation email must be sent after commit")
		}
		e.mu.Lock()
		fail := e.mailErr
		e.mails = append(e.mails, ev.(household.InvitationCreated))
		e.mu.Unlock()
		if fail {
			return nil // logged by notification; nothing recorded
		}
		return m.Delivery().InvitationSent(ctx, ev.(household.InvitationCreated).InvitationID)
	})
	// Identity routes are mounted too: profile photos are served to household peers.
	e.h = httptest.NewServer(httpserver.NewRouter(log, 10*time.Second, pool, func(r chi.Router) { m.Routes(r); ident.Routes(r) }))
	t.Cleanup(e.h.Close)
	return e
}

type latePeers struct{ household.Peers }

// user stores a new identity user and returns its ID and a valid access token.
func (e *env) user() (ids.ID, string) {
	return e.named("Pengguna Uji")
}

func (e *env) named(name string) (ids.ID, string) {
	uid := ids.New()
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO identity.users (id, email, password_hash, full_name) VALUES ($1, $2, 'x', $3)`,
		uid, uid.String()+"@mail.test", name); err != nil {
		e.t.Fatal(err)
	}
	tok, _, err := e.tokens.Issue(uid, ids.New())
	if err != nil {
		e.t.Fatal(err)
	}
	return uid, tok
}

func (e *env) do(method, path, bearer string, body any) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.send(method, path, bearer, body, true)
}

// send performs the request; checked validates the response against the contract
// (off only for forced infrastructure failures, which the contract does not list).
func (e *env) send(method, path, bearer string, body any, checked bool) *httptest.ResponseRecorder {
	e.t.Helper()
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	e.h.Config.Handler.ServeHTTP(rec, req)
	if checked {
		contracttest.Check(e.t, req, raw, rec)
	}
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

type hh struct {
	ID, Name, Timezone, Currency string
	MyRole                       string `json:"my_role"`
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// US-003 end to end: create (AC-003-1, AC-003-3, AC-003-4), list, get.
func TestHousehold_CreateListGet(t *testing.T) {
	e := newEnv(t)
	ani, tok := e.user()

	list := e.do("GET", "/me/households", tok, nil)
	status(t, list, 200, "")
	if got := decode[struct{ Data []hh }](t, list); len(got.Data) != 0 {
		t.Fatalf("new user has households: %+v", got.Data)
	}

	status(t, e.do("POST", "/households", tok, map[string]any{"name": "A"}), 422, "validation_failed")
	bad := e.do("POST", "/households", tok, map[string]any{"name": "Rumah", "timezone": "Mars/Olympus"})
	status(t, bad, 422, "")
	if !strings.Contains(bad.Body.String(), "invalid_timezone") {
		t.Fatalf("want invalid_timezone, got %s", bad.Body.String())
	}

	rec := e.do("POST", "/households", tok, map[string]any{"name": "Keluarga Ani"})
	status(t, rec, 201, "")
	h := decode[hh](t, rec)
	if h.Name != "Keluarga Ani" || h.Timezone != "Asia/Jakarta" || h.Currency != "IDR" || h.MyRole != "owner" {
		t.Fatalf("created = %+v", h)
	}
	if rec.Header().Get("Location") != "/api/v1/households/"+h.ID {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}
	e.mu.Lock()
	if len(e.created) != 1 || e.created[0].HouseholdID.String() != h.ID || e.created[0].CreatedBy != ani || e.created[0].Timezone != "Asia/Jakarta" {
		t.Fatalf("HouseholdCreated = %+v", e.created)
	}
	e.mu.Unlock()

	// SRS-HH-002: the creator is an owner, stored in the same transaction.
	var role string
	if err := e.pool.QueryRow(context.Background(), `SELECT role FROM household.members WHERE household_id = $1 AND user_id = $2`, h.ID, ani).Scan(&role); err != nil || role != "owner" {
		t.Fatalf("owner row: %q, %v", role, err)
	}

	second := decode[hh](t, e.do("POST", "/households", tok, map[string]any{"name": "Rumah Kedua", "timezone": "Asia/Makassar"}))
	got := decode[struct{ Data []hh }](t, e.do("GET", "/me/households", tok, nil)).Data
	if len(got) != 2 || got[0].ID != h.ID || got[1].ID != second.ID || got[1].Timezone != "Asia/Makassar" {
		t.Fatalf("list = %+v; want oldest first (OQ-11)", got)
	}

	g := e.do("GET", "/households/"+h.ID, tok, nil)
	status(t, g, 200, "")
	if decode[hh](t, g).Name != "Keluarga Ani" {
		t.Fatalf("get = %s", g.Body.String())
	}
}

// SRS-HH-003 atomicity: a failing sync-in-tx subscriber leaves no household behind.
func TestHousehold_CreateRollsBackWhenSubscriberFails(t *testing.T) {
	e := newEnv(t)
	_, tok := e.user()
	e.failTx = true
	status(t, e.send("POST", "/households", tok, map[string]any{"name": "Gagal"}, false), 500, "internal_error")
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM household.households) + (SELECT count(*) FROM household.members)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("rows left after rollback: %d, %v", n, err)
	}
}

type member struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	FullName string `json:"full_name"`
	Email    string
	Role     string
}

// world: Ani owns "Keluarga Ani", Budi is a member, Cici is in no household.
type world struct {
	e                                 *env
	hid                               string
	ani, budi, cici                   ids.ID
	aniTok, budiTok, ciciTok          string
	aniMember, budiMember, unknownMID string
}

func newWorld(t *testing.T) world {
	t.Helper()
	e := newEnv(t)
	w := world{e: e}
	w.ani, w.aniTok = e.named("Ani Lestari")
	w.budi, w.budiTok = e.named("Budi Santoso")
	w.cici, w.ciciTok = e.named("Cici")
	w.hid = decode[hh](t, e.do("POST", "/households", w.aniTok, map[string]any{"name": "Keluarga Ani"})).ID
	bm := ids.New()
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role, joined_at) VALUES ($1, $2, $3, 'member', now() + interval '1 second')`, bm, w.hid, w.budi); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM household.members WHERE user_id = $1`, w.ani).Scan(&w.aniMember); err != nil {
		t.Fatal(err)
	}
	w.budiMember, w.unknownMID = bm.String(), ids.New().String()
	return w
}

// SRS §4 authorization matrix for every household operation built so far, plus
// anonymous (SRS-AUTH-008) and SRS-HH-013 (404 for non-members, unknown and malformed IDs).
// Mutating rows use requests that would be rejected by a rule, or are idempotent, so the
// rows stay independent.
func TestHousehold_AuthorizationMatrix(t *testing.T) {
	w := newWorld(t)
	e := w.e
	h := "/households/" + w.hid
	newLink := func() string {
		return decode[struct{ ID string }](t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{})).ID
	}
	revokeMe, resendMe := newLink(), newLink()
	dede, _ := e.named("Dede")
	dedeMember := ids.New()
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role, joined_at) VALUES ($1, $2, $3, 'member', now())`, dedeMember, w.hid, dede); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		who, token, method, path string
		body                     any
		want                     int
		code                     string
	}{
		{"anonymous lists my households", "", "GET", "/me/households", nil, 401, "unauthenticated"},
		{"anonymous creates a household", "", "POST", "/households", map[string]any{"name": "Rumah"}, 401, "unauthenticated"},
		{"owner reads", w.aniTok, "GET", h, nil, 200, ""},
		{"member reads", w.budiTok, "GET", h, nil, 200, ""},
		{"non-member reads", w.ciciTok, "GET", h, nil, 404, "not_found"},
		{"anonymous reads", "", "GET", h, nil, 401, "unauthenticated"},
		{"unknown household", w.aniTok, "GET", "/households/" + ids.New().String(), nil, 404, "not_found"},
		{"malformed household id", w.aniTok, "GET", "/households/abc", nil, 404, "not_found"},

		{"owner lists members", w.aniTok, "GET", h + "/members", nil, 200, ""},
		{"member lists members", w.budiTok, "GET", h + "/members", nil, 200, ""},
		{"non-member lists members", w.ciciTok, "GET", h + "/members", nil, 404, "not_found"},
		{"anonymous lists members", "", "GET", h + "/members", nil, 401, "unauthenticated"},

		{"owner updates settings", w.aniTok, "PATCH", h, map[string]any{"name": "Keluarga Ani"}, 200, ""},
		{"member updates settings (AC-008-3)", w.budiTok, "PATCH", h, map[string]any{"name": "Punya Budi"}, 403, "forbidden"},
		{"non-member updates settings", w.ciciTok, "PATCH", h, map[string]any{"name": "Punya Cici"}, 404, "not_found"},
		{"anonymous updates settings", "", "PATCH", h, map[string]any{"name": "X y"}, 401, "unauthenticated"},

		{"owner sets same role", w.aniTok, "PATCH", h + "/members/" + w.budiMember, map[string]any{"role": "member"}, 200, ""},
		{"member changes a role", w.budiTok, "PATCH", h + "/members/" + w.budiMember, map[string]any{"role": "owner"}, 403, "forbidden"},
		{"non-member changes a role", w.ciciTok, "PATCH", h + "/members/" + w.budiMember, map[string]any{"role": "owner"}, 404, "not_found"},
		{"anonymous changes a role", "", "PATCH", h + "/members/" + w.budiMember, map[string]any{"role": "owner"}, 401, "unauthenticated"},
		{"unknown member", w.aniTok, "PATCH", h + "/members/" + w.unknownMID, map[string]any{"role": "owner"}, 404, "not_found"},
		{"malformed member id", w.aniTok, "PATCH", h + "/members/abc", map[string]any{"role": "owner"}, 404, "not_found"},

		{"owner lists invitations", w.aniTok, "GET", h + "/invitations", nil, 200, ""},
		{"member lists invitations", w.budiTok, "GET", h + "/invitations", nil, 403, "forbidden"},
		{"non-member lists invitations", w.ciciTok, "GET", h + "/invitations", nil, 404, "not_found"},
		{"anonymous lists invitations", "", "GET", h + "/invitations", nil, 401, "unauthenticated"},
		{"owner bad status filter", w.aniTok, "GET", h + "/invitations?status=bogus", nil, 422, "validation_failed"},
		{"owner creates invitation", w.aniTok, "POST", h + "/invitations", map[string]any{}, 201, ""},
		{"member creates invitation (AC-004-4)", w.budiTok, "POST", h + "/invitations", map[string]any{}, 403, "forbidden"},
		{"non-member creates invitation", w.ciciTok, "POST", h + "/invitations", map[string]any{}, 404, "not_found"},
		{"anonymous creates invitation", "", "POST", h + "/invitations", map[string]any{}, 401, "unauthenticated"},
		{"owner out-of-range expiry", w.aniTok, "POST", h + "/invitations", map[string]any{"expires_in_hours": 0}, 422, "validation_failed"},
		{"member revokes", w.budiTok, "DELETE", h + "/invitations/" + w.unknownMID, nil, 403, "forbidden"},
		{"non-member revokes", w.ciciTok, "DELETE", h + "/invitations/" + w.unknownMID, nil, 404, "not_found"},
		{"anonymous revokes", "", "DELETE", h + "/invitations/" + w.unknownMID, nil, 401, "unauthenticated"},
		{"owner revokes unknown", w.aniTok, "DELETE", h + "/invitations/" + w.unknownMID, nil, 404, "not_found"},
		{"owner revokes", w.aniTok, "DELETE", h + "/invitations/" + revokeMe, nil, 204, ""},
		{"member resends", w.budiTok, "POST", h + "/invitations/" + w.unknownMID + "/resend", nil, 403, "forbidden"},
		{"non-member resends", w.ciciTok, "POST", h + "/invitations/" + w.unknownMID + "/resend", nil, 404, "not_found"},
		{"anonymous resends", "", "POST", h + "/invitations/" + w.unknownMID + "/resend", nil, 401, "unauthenticated"},
		{"owner resends unknown", w.aniTok, "POST", h + "/invitations/" + w.unknownMID + "/resend", nil, 404, "not_found"},
		{"owner resends", w.aniTok, "POST", h + "/invitations/" + resendMe + "/resend", nil, 200, ""},
		{"anonymous accepts", "", "POST", "/invitations/accept", map[string]any{"token": strings.Repeat("a", 43)}, 401, "unauthenticated"},
		{"anyone previews an unknown token", "", "POST", "/invitations/preview", map[string]any{"token": strings.Repeat("a", 43)}, 400, "invitation_invalid"},

		{"only owner leaves", w.aniTok, "DELETE", h + "/members/" + w.aniMember, nil, 409, "last_owner"},
		{"member removes the owner", w.budiTok, "DELETE", h + "/members/" + w.aniMember, nil, 403, "forbidden"},
		{"non-member removes", w.ciciTok, "DELETE", h + "/members/" + w.budiMember, nil, 404, "not_found"},
		{"anonymous removes", "", "DELETE", h + "/members/" + w.budiMember, nil, 401, "unauthenticated"},
		{"owner removes a member (AC-007-3)", w.aniTok, "DELETE", h + "/members/" + dedeMember.String(), nil, 204, ""},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := e.do(tt.method, tt.path, tt.token, tt.body)
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, tt.method, tt.path, tt.who, rec.Code)
		})
	}
	if got := decode[hh](t, e.do("GET", h, w.budiTok, nil)); got.MyRole != "member" {
		t.Fatalf("member sees my_role %q", got.MyRole)
	}
	status(t, e.do("GET", "/me/households", "", nil), 401, "unauthenticated")
	status(t, e.do("POST", "/households", "", map[string]any{"name": "Rumah"}), 401, "unauthenticated")
}

// US-007 and US-008 end to end: list (AC-007-1), promote (AC-007-2), last owner
// (AC-007-3), remove (AC-007-4), settings (AC-008-1), leave (AC-008-2).
func TestHousehold_MembersRolesSettings(t *testing.T) {
	w := newWorld(t)
	e := w.e
	h := "/households/" + w.hid

	list := decode[struct{ Data []member }](t, e.do("GET", h+"/members", w.budiTok, nil)).Data
	if len(list) != 2 || list[0].FullName != "Ani Lestari" || list[0].Role != "owner" || list[1].FullName != "Budi Santoso" || list[1].Email != w.budi.String()+"@mail.test" {
		t.Fatalf("members = %+v", list)
	}

	status(t, e.do("PATCH", h+"/members/"+w.aniMember, w.aniTok, map[string]any{"role": "member"}), 409, "last_owner")
	status(t, e.do("PATCH", h+"/members/"+w.budiMember, w.aniTok, map[string]any{"role": "admin"}), 422, "validation_failed")
	up := e.do("PATCH", h+"/members/"+w.budiMember, w.aniTok, map[string]any{"role": "owner"})
	status(t, up, 200, "")
	if m := decode[member](t, up); m.Role != "owner" || m.FullName != "Budi Santoso" {
		t.Fatalf("promoted = %+v", m)
	}
	// Two owners: Ani steps down, then Budi (now the only owner) cannot leave.
	status(t, e.do("PATCH", h+"/members/"+w.aniMember, w.aniTok, map[string]any{"role": "member"}), 200, "")
	status(t, e.do("DELETE", h+"/members/"+w.budiMember, w.budiTok, nil), 409, "last_owner")
	status(t, e.do("PATCH", h, w.aniTok, map[string]any{"name": "Rumah Ani"}), 403, "forbidden")

	// Settings (AC-008-1, SRS-HH-014), as the new owner.
	status(t, e.do("PATCH", h, w.budiTok, map[string]any{}), 422, "validation_failed")
	bad := e.do("PATCH", h, w.budiTok, map[string]any{"timezone": "Mars/Olympus"})
	status(t, bad, 422, "")
	if !strings.Contains(bad.Body.String(), "invalid_timezone") {
		t.Fatalf("want invalid_timezone, got %s", bad.Body.String())
	}
	got := decode[hh](t, e.do("PATCH", h, w.budiTok, map[string]any{"name": "  Rumah   Budi ", "timezone": "Asia/Jayapura"}))
	if got.Name != "Rumah Budi" || got.Timezone != "Asia/Jayapura" || got.MyRole != "owner" {
		t.Fatalf("updated = %+v", got)
	}

	// Ani (member now) leaves (AC-008-2); she loses access at once.
	status(t, e.do("DELETE", h+"/members/"+w.aniMember, w.aniTok, nil), 204, "")
	status(t, e.do("GET", h, w.aniTok, nil), 404, "not_found")
	if mine := decode[struct{ Data []hh }](t, e.do("GET", "/me/households", w.aniTok, nil)).Data; len(mine) != 0 {
		t.Fatalf("Ani still lists %+v", mine)
	}
	var removedBy string
	if err := e.pool.QueryRow(context.Background(), `SELECT removed_by FROM household.members WHERE id = $1`, w.aniMember).Scan(&removedBy); err != nil || removedBy != w.ani.String() {
		t.Fatalf("removed_by = %q, %v", removedBy, err)
	}

	// Owner removes a member (AC-007-4): re-add Ani as member, Budi removes her.
	again := ids.New()
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role) VALUES ($1, $2, $3, 'member')`, again, w.hid, w.ani); err != nil {
		t.Fatal(err)
	}
	status(t, e.do("GET", h, w.aniTok, nil), 200, "")
	status(t, e.do("DELETE", h+"/members/"+again.String(), w.budiTok, nil), 204, "")
	status(t, e.do("GET", h+"/members", w.aniTok, nil), 404, "not_found")
	status(t, e.do("DELETE", h+"/members/"+again.String(), w.budiTok, nil), 404, "not_found")
}

// BR-013, SRS-HH-004 under concurrency: two owners demote each other at the same time; the owner
// row lock lets exactly one succeed, so one owner always remains.
func TestHousehold_LastOwnerConcurrency(t *testing.T) {
	for range 5 {
		w := newWorld(t)
		e := w.e
		h := "/households/" + w.hid
		status(t, e.do("PATCH", h+"/members/"+w.budiMember, w.aniTok, map[string]any{"role": "owner"}), 200, "")
		var wg sync.WaitGroup
		codes := make([]int, 2)
		for i, c := range []struct{ tok, target string }{{w.aniTok, w.budiMember}, {w.budiTok, w.aniMember}} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				codes[i] = e.send("PATCH", h+"/members/"+c.target, c.tok, map[string]any{"role": "member"}, false).Code
			}()
		}
		wg.Wait()
		var owners int
		if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM household.members WHERE household_id = $1 AND role = 'owner' AND removed_at IS NULL`, w.hid).Scan(&owners); err != nil {
			t.Fatal(err)
		}
		if owners != 1 {
			t.Fatalf("owners = %d after concurrent demotions (codes %v); want 1", owners, codes)
		}
		if (codes[0] != 200 || codes[1] != 403) && (codes[0] != 403 || codes[1] != 200) {
			t.Fatalf("codes = %v; want one 200 and one 403 (the loser is no longer an owner)", codes)
		}
	}
}

type invitationCreated struct {
	ID, Kind, Status string
	URL              string    `json:"invitation_url"`
	Delivery         string    `json:"email_delivery"`
	ExpiresAt        time.Time `json:"expires_at"`
}

func tokenOf(t *testing.T, url string) string {
	t.Helper()
	tok, ok := strings.CutPrefix(url, "http://web.test/invite#t=")
	if !ok || len(tok) != 43 {
		t.Fatalf("invitation_url = %q", url)
	}
	return tok
}

// US-004 and US-006 end to end (AC-004-1..3, AC-006-1..4), single use under concurrency.
func TestHousehold_InviteByLink(t *testing.T) {
	w := newWorld(t)
	e := w.e
	h := "/households/" + w.hid

	rec := e.do("POST", h+"/invitations", w.aniTok, map[string]any{})
	status(t, rec, 201, "")
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("the one-time link must not be cached")
	}
	inv := decode[invitationCreated](t, rec)
	tok := tokenOf(t, inv.URL)
	if inv.Kind != "link" || inv.Status != "pending" || inv.Delivery != "not_applicable" || time.Until(inv.ExpiresAt) < 71*time.Hour || time.Until(inv.ExpiresAt) > 73*time.Hour {
		t.Fatalf("created = %+v", inv)
	}
	var stored string
	if err := e.pool.QueryRow(context.Background(), `SELECT token_hash FROM household.invitations WHERE id = $1`, inv.ID).Scan(&stored); err != nil || strings.Contains(stored, tok) || len(stored) != 64 {
		t.Fatalf("token_hash = %q, %v (SRS-HH-007)", stored, err)
	}
	status(t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{"email": "budi"}), 422, "validation_failed")

	list := decode[struct{ Data []invitationCreated }](t, e.do("GET", h+"/invitations?status=pending", w.aniTok, nil)).Data
	if len(list) != 1 || list[0].ID != inv.ID || list[0].URL != "" {
		t.Fatalf("pending list = %+v (no link in lists)", list)
	}

	pv := e.do("POST", "/invitations/preview", "", map[string]any{"token": tok})
	status(t, pv, 200, "")
	if b := pv.Body.String(); !strings.Contains(b, `"household_name":"Keluarga Ani"`) || !strings.Contains(b, `"inviter_name":"Ani Lestari"`) {
		t.Fatalf("preview = %s", b)
	}
	status(t, e.do("POST", "/invitations/preview", "", map[string]any{"token": "short"}), 400, "invitation_invalid")

	status(t, e.do("POST", "/invitations/accept", w.budiTok, map[string]any{"token": tok}), 409, "already_member") // AC-006-4

	// Two people race for the same link: exactly one joins (single use, AC-004-3).
	_, dedeTok := e.named("Dede")
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, bearer := range []string{w.ciciTok, dedeTok} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = e.send("POST", "/invitations/accept", bearer, map[string]any{"token": tok}, false).Code
		}()
	}
	wg.Wait()
	if (codes[0] != 200 || codes[1] != 400) && (codes[0] != 400 || codes[1] != 200) {
		t.Fatalf("concurrent accepts = %v; want one 200 and one 400", codes)
	}
	var members int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM household.members WHERE household_id = $1 AND removed_at IS NULL`, w.hid).Scan(&members); err != nil || members != 3 {
		t.Fatalf("members = %d, %v; want 3", members, err)
	}

	// A fresh link, accepted with a contract check (AC-006-2), then reused (AC-004-3).
	inv2 := decode[invitationCreated](t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{"expires_in_hours": 1}))
	_, ekaTok := e.named("Eka")
	acc := e.do("POST", "/invitations/accept", ekaTok, map[string]any{"token": tokenOf(t, inv2.URL)})
	status(t, acc, 200, "")
	if got := decode[hh](t, acc); got.ID != w.hid || got.MyRole != "member" {
		t.Fatalf("accepted = %+v", got)
	}
	status(t, e.do("GET", h, ekaTok, nil), 200, "")
	status(t, e.do("POST", "/invitations/preview", "", map[string]any{"token": tokenOf(t, inv2.URL)}), 400, "invitation_invalid")
	status(t, e.do("DELETE", h+"/invitations/"+inv2.ID, w.aniTok, nil), 409, "invitation_not_pending")

	// Revoke (AC-004-2).
	inv3 := decode[invitationCreated](t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{}))
	status(t, e.do("DELETE", h+"/invitations/"+inv3.ID, w.aniTok, nil), 204, "")
	_, fajarTok := e.named("Fajar")
	status(t, e.do("POST", "/invitations/accept", fajarTok, map[string]any{"token": tokenOf(t, inv3.URL)}), 400, "invitation_invalid")

	// Expired (AC-006-3): move the expiry into the past.
	inv4 := decode[invitationCreated](t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{}))
	if _, err := e.pool.Exec(context.Background(), `UPDATE household.invitations SET expires_at = now() - interval '1 minute' WHERE id = $1`, inv4.ID); err != nil {
		t.Fatal(err)
	}
	status(t, e.do("POST", "/invitations/accept", fajarTok, map[string]any{"token": tokenOf(t, inv4.URL)}), 400, "invitation_invalid")
	all := decode[struct{ Data []invitationCreated }](t, e.do("GET", h+"/invitations", w.aniTok, nil)).Data
	statuses := map[string]string{}
	for _, i := range all {
		statuses[i.ID] = i.Status
	}
	if statuses[inv.ID] != "accepted" || statuses[inv2.ID] != "accepted" || statuses[inv3.ID] != "revoked" || statuses[inv4.ID] != "expired" {
		t.Fatalf("statuses = %v", statuses)
	}
}

type invitationRow struct {
	ID, Kind, Status string
	Email            *string
	LastSentAt       *time.Time `json:"last_sent_at"`
}

// US-005 end to end: AC-005-1..4, SRS-HH-009, 011, 012, 015, 016.
func TestHousehold_InviteByEmail(t *testing.T) {
	w := newWorld(t)
	e := w.e
	h := "/households/" + w.hid
	dede, dedeTok := e.named("Dede")
	_, ciciTok := w.cici, w.ciciTok
	dedeEmail := strings.ToUpper(dede.String()) + "@MAIL.TEST" // other letter case

	rec := e.do("POST", h+"/invitations", w.aniTok, map[string]any{"email": dedeEmail})
	status(t, rec, 201, "")
	inv := decode[invitationCreated](t, rec)
	if inv.Kind != "email" || inv.Delivery != "sent" {
		t.Fatalf("created = %+v (AC-005-1)", inv)
	}
	e.mu.Lock()
	mail := e.mails[0]
	e.mu.Unlock()
	if mail.Email != dedeEmail || mail.URL != inv.URL || mail.InviterName != "Ani Lestari" || mail.HouseholdName != "Keluarga Ani" {
		t.Fatalf("mail = %+v", mail)
	}
	rows := decode[struct{ Data []invitationRow }](t, e.do("GET", h+"/invitations?status=pending", w.aniTok, nil)).Data
	if len(rows) != 1 || rows[0].Email == nil || *rows[0].Email != dedeEmail || rows[0].LastSentAt == nil {
		t.Fatalf("pending = %+v", rows)
	}
	pv := e.do("POST", "/invitations/preview", "", map[string]any{"token": tokenOf(t, inv.URL)})
	status(t, pv, 200, "")
	if !strings.Contains(pv.Body.String(), `"kind":"email"`) || !strings.Contains(pv.Body.String(), `"email_hint":"`) || strings.Contains(pv.Body.String(), dede.String()[1:]) {
		t.Fatalf("preview = %s (masked hint only)", pv.Body.String())
	}

	status(t, e.do("POST", "/invitations/accept", ciciTok, map[string]any{"token": tokenOf(t, inv.URL)}), 403, "invitation_email_mismatch") // AC-005-3

	re := e.do("POST", h+"/invitations/"+inv.ID+"/resend", w.aniTok, nil) // AC-005-4
	status(t, re, 200, "")
	again := decode[invitationCreated](t, re)
	if again.ID != inv.ID || again.URL == inv.URL || again.Delivery != "sent" {
		t.Fatalf("resend = %+v", again)
	}
	status(t, e.do("POST", "/invitations/accept", dedeTok, map[string]any{"token": tokenOf(t, inv.URL)}), 400, "invitation_invalid")

	// The mail server refuses (AC-005-2): the invitation stays, delivery failed.
	e.mu.Lock()
	e.mailErr = true
	e.mu.Unlock()
	failed := decode[invitationCreated](t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{"email": "fajar@mail.test"}))
	if failed.Delivery != "failed" {
		t.Fatalf("failed create = %+v", failed)
	}
	failedRe := decode[invitationCreated](t, e.do("POST", h+"/invitations/"+inv.ID+"/resend", w.aniTok, nil))
	if failedRe.Delivery != "failed" {
		t.Fatalf("failed resend = %+v (last_sent_at is from the earlier send)", failedRe)
	}
	e.mu.Lock()
	e.mailErr = false
	e.mu.Unlock()

	// SRS-HH-016: the third resend this hour was the one above; the fourth is refused.
	status(t, e.do("POST", h+"/invitations/"+inv.ID+"/resend", w.aniTok, nil), 200, "")
	status(t, e.do("POST", h+"/invitations/"+inv.ID+"/resend", w.aniTok, nil), 429, "rate_limited")

	// The latest token works for the invited address (SRS-HH-009).
	latest := e.mails[len(e.mails)-1]
	acc := e.do("POST", "/invitations/accept", dedeTok, map[string]any{"token": tokenOf(t, latest.URL)})
	status(t, acc, 200, "")
	revoked := decode[invitationCreated](t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{}))
	status(t, e.do("DELETE", h+"/invitations/"+revoked.ID, w.aniTok, nil), 204, "")
	status(t, e.do("POST", h+"/invitations/"+revoked.ID+"/resend", w.aniTok, nil), 409, "invitation_not_pending")

	// SRS-HH-015: 20 pending, unexpired invitations at most (both kinds).
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.invitations (id, household_id, kind, token_hash, invited_by, expires_at)
		SELECT gen_random_uuid(), $1, 'link', md5(random()::text) || md5(random()::text), $2, now() + interval '1 day' FROM generate_series(1, 19)`, w.hid, w.ani); err != nil {
		t.Fatal(err)
	}
	status(t, e.do("POST", h+"/invitations", w.aniTok, map[string]any{}), 409, "invitation_limit")
}

// Every household operation implemented so far has a contract-checked response.
// SRS-PRF-004, AC-023-5 across modules: identity asks household whether two users share a
// household; members see each other's photo, others and former members get 404. The
// member list carries avatar_url (Member schema).
func TestHousehold_MemberAvatars(t *testing.T) {
	w := newWorld(t)
	e := w.e
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO identity.user_avatars (user_id, bytes, etag) VALUES ($1, '\x52494646', 'abcdef0123456789')`, w.ani); err != nil {
		t.Fatal(err)
	}
	photo := "/users/" + w.ani.String() + "/avatar"
	status(t, e.do("GET", photo, w.aniTok, nil), 200, "")
	status(t, e.do("GET", photo, w.budiTok, nil), 200, "")
	status(t, e.do("GET", photo, w.ciciTok, nil), 404, "not_found")

	list := e.do("GET", "/households/"+w.hid+"/members", w.budiTok, nil)
	status(t, list, 200, "")
	want := `"avatar_url":"/api/v1/users/` + w.ani.String() + `/avatar?v=abcdef0123456789"`
	if !strings.Contains(list.Body.String(), want) || !strings.Contains(list.Body.String(), `"avatar_url":null`) {
		t.Fatalf("members = %s", list.Body.String())
	}

	status(t, e.do("DELETE", "/households/"+w.hid+"/members/"+w.budiMember, w.aniTok, nil), 204, "")
	status(t, e.do("GET", photo, w.budiTok, nil), 404, "not_found") // a former member is no longer a peer
}

func TestHousehold_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("create-list-get", TestHousehold_CreateListGet)
	t.Run("matrix", TestHousehold_AuthorizationMatrix)
	t.Run("members", TestHousehold_MembersRolesSettings)
	t.Run("invitations", TestHousehold_InviteByLink)
	t.Run("email", TestHousehold_InviteByEmail)
	t.Run("avatars", TestHousehold_MemberAvatars)
	for _, op := range []string{"listMyHouseholds", "createHousehold", "getHousehold", "updateHousehold", "listMembers", "changeMemberRole", "removeMember",
		"listInvitations", "createInvitation", "revokeInvitation", "resendInvitation", "previewInvitation", "acceptInvitation"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
	contracttest.AssertAuthz(t, "household", nil) // testing strategy §4
}
