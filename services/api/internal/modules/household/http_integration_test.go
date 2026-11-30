package household_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/contracttest"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/database/dbtest"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/httpserver"
)

type env struct {
	t       *testing.T
	h       *httptest.Server
	pool    *pgxpool.Pool
	tokens  *auth.Tokens
	mu      sync.Mutex
	created []household.HouseholdCreated
	failTx  bool // makes the sync-in-tx subscriber fail
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t, household.Migrations())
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
	m := household.New(household.Deps{UoW: database.NewUnitOfWork(pool), Bus: bus, Clock: clock.System{}, Tokens: e.tokens})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.h = httptest.NewServer(httpserver.NewRouter(log, 10*time.Second, pool, m.Routes))
	t.Cleanup(e.h.Close)
	return e
}

// user returns a new user ID and a valid access token for it.
func (e *env) user() (ids.ID, string) {
	uid := ids.New()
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

// SRS §4 authorization matrix, "Read household" row, plus anonymous (SRS-AUTH-008) and
// SRS-HH-013 (404 for non-members, unknown and malformed IDs).
func TestHousehold_AuthorizationMatrix(t *testing.T) {
	e := newEnv(t)
	_, ownerTok := e.user()
	member, memberTok := e.user()
	_, strangerTok := e.user()
	h := decode[hh](t, e.do("POST", "/households", ownerTok, map[string]any{"name": "Keluarga Ani"}))
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role) VALUES ($1, $2, $3, 'member')`, ids.New(), h.ID, member); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		who, token, path string
		want             int
		code             string
	}{
		{"owner", ownerTok, "/households/" + h.ID, 200, ""},
		{"member", memberTok, "/households/" + h.ID, 200, ""},
		{"non-member", strangerTok, "/households/" + h.ID, 404, "not_found"},
		{"anonymous", "", "/households/" + h.ID, 401, "unauthenticated"},
		{"unknown household", ownerTok, "/households/" + ids.New().String(), 404, "not_found"},
		{"malformed id", ownerTok, "/households/abc", 404, "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := e.do("GET", tt.path, tt.token, nil)
			status(t, rec, tt.want, tt.code)
			if tt.who == "member" && decode[hh](t, rec).MyRole != "member" {
				t.Fatalf("member sees my_role %s", rec.Body.String())
			}
		})
	}
	status(t, e.do("GET", "/me/households", "", nil), 401, "unauthenticated")
	status(t, e.do("POST", "/households", "", map[string]any{"name": "Rumah"}), 401, "unauthenticated")
	if got := decode[struct{ Data []hh }](t, e.do("GET", "/me/households", memberTok, nil)).Data; len(got) != 1 || got[0].MyRole != "member" {
		t.Fatalf("member list = %+v", got)
	}

	// A removed member loses access on the next request (AC-007-4 groundwork).
	if _, err := e.pool.Exec(context.Background(), `UPDATE household.members SET removed_at = now() WHERE user_id = $1`, member); err != nil {
		t.Fatal(err)
	}
	status(t, e.do("GET", "/households/"+h.ID, memberTok, nil), 404, "not_found")
}

// Every household operation implemented so far has a contract-checked response.
func TestHousehold_ContractCoverage(t *testing.T) {
	t.Run("create-list-get", TestHousehold_CreateListGet)
	t.Run("matrix", TestHousehold_AuthorizationMatrix)
	for _, op := range []string{"listMyHouseholds", "createHousehold", "getHousehold"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
}
