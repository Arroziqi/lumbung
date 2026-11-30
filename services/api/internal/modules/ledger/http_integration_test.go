package ledger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/ledger"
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
	h      *httptest.Server
	pool   *pgxpool.Pool
	tokens *auth.Tokens
}

// newEnv wires identity, household and ledger as bootstrap does, including the
// sync-in-tx seeding of default categories (SRS-HH-003).
func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t, identity.Migrations(), household.Migrations(), ledger.Migrations())
	keys, err := auth.NewKeyring(auth.GenerateKey(), "")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, tokens: auth.NewTokens(keys, clock.System{})}
	bus := events.NewBus()
	uow := database.NewUnitOfWork(pool)
	clk := clock.System{}
	ident := identity.New(identity.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Limiter: ratelimit.New(clk)})
	house := household.New(household.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Users: ident.Directory(), Limiter: ratelimit.New(clk), WebBaseURL: "http://web.test"})
	led := ledger.New(ledger.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver()})
	bus.Subscribe(household.HouseholdCreated{}.EventName(), "ledger.SeedDefaultCategories", events.SyncInTx, led.SeedDefaultCategories())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.h = httptest.NewServer(httpserver.NewRouter(log, 10*time.Second, pool, func(r chi.Router) {
		house.Routes(r)
		led.Routes(r)
	}))
	t.Cleanup(e.h.Close)
	return e
}

func (e *env) user(name string) (ids.ID, string) {
	uid := ids.New()
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO identity.users (id, email, password_hash, full_name) VALUES ($1, $2, 'x', $3)`, uid, uid.String()+"@mail.test", name); err != nil {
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

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type category struct {
	ID, Name   string
	Icon       *string
	Color      *string
	SortOrder  int     `json:"sort_order"`
	IsDefault  bool    `json:"is_default"`
	ArchivedAt *string `json:"archived_at"`
}

type world struct {
	e                         *env
	hid                       string
	ownerTok, memberTok, xTok string
}

func newWorld(t *testing.T) world {
	t.Helper()
	e := newEnv(t)
	_, ownerTok := e.user("Ani Lestari")
	member, memberTok := e.user("Budi")
	_, xTok := e.user("Cici")
	rec := e.do("POST", "/households", ownerTok, map[string]any{"name": "Keluarga Ani"})
	status(t, rec, 201, "")
	hid := decode[struct{ ID string }](t, rec).ID
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role) VALUES ($1, $2, $3, 'member')`, ids.New(), hid, member); err != nil {
		t.Fatal(err)
	}
	return world{e: e, hid: hid, ownerTok: ownerTok, memberTok: memberTok, xTok: xTok}
}

// AC-003-2, SRS-HH-003: creating a household creates the nine default categories.
func TestLedger_DefaultCategories(t *testing.T) {
	w := newWorld(t)
	list := decode[struct{ Data []category }](t, w.e.do("GET", "/households/"+w.hid+"/categories", w.memberTok, nil)).Data
	want := []string{"Makan & Minum", "Belanja Dapur", "Transportasi", "Kebutuhan Rumah", "Tagihan & Utilitas", "Kesehatan", "Hiburan", "Belanja", "Lainnya"}
	if len(list) != len(want) {
		t.Fatalf("categories = %+v", list)
	}
	for i, c := range list {
		if c.Name != want[i] || !c.IsDefault || c.SortOrder != i+1 || c.Icon == nil || c.Color == nil || c.ArchivedAt != nil {
			t.Errorf("category %d = %+v", i, c)
		}
	}
	var n int
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger.categories WHERE household_id = $1`, w.hid).Scan(&n); err != nil || n != 9 {
		t.Fatalf("rows = %d, %v", n, err)
	}
}

// US-014 end to end: AC-014-1..4, SRS-CAT-002..005.
func TestLedger_Categories(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/categories"

	rec := e.do("POST", base, w.ownerTok, map[string]any{"name": "Jajan Anak"})
	status(t, rec, 201, "")
	jajan := decode[category](t, rec)
	if jajan.Name != "Jajan Anak" || jajan.SortOrder != 10 || jajan.IsDefault {
		t.Fatalf("created = %+v (AC-014-1)", jajan)
	}
	status(t, e.do("POST", base, w.ownerTok, map[string]any{"name": "hiburan"}), 409, "category_name_taken") // AC-014-2
	status(t, e.do("POST", base, w.ownerTok, map[string]any{"name": ""}), 422, "validation_failed")
	status(t, e.do("POST", base, w.ownerTok, map[string]any{"name": "X", "sort_order": 1000}), 422, "validation_failed")

	up := e.do("PATCH", base+"/"+jajan.ID, w.ownerTok, map[string]any{"color": "#DB2777", "icon": nil})
	status(t, up, 200, "")
	if got := decode[category](t, up); got.Name != "Jajan Anak" || got.Color == nil || *got.Color != "#DB2777" || got.Icon != nil {
		t.Fatalf("updated = %+v", got)
	}
	status(t, e.do("PATCH", base+"/"+jajan.ID, w.ownerTok, map[string]any{"name": "Belanja"}), 409, "category_name_taken")
	status(t, e.do("PATCH", base+"/"+jajan.ID, w.ownerTok, map[string]any{}), 422, "validation_failed")

	// Archive (AC-014-3): gone from the active list, still listed with include_archived.
	status(t, e.do("DELETE", base+"/"+jajan.ID, w.ownerTok, nil), 204, "")
	status(t, e.do("DELETE", base+"/"+jajan.ID, w.ownerTok, nil), 204, "")
	active := decode[struct{ Data []category }](t, e.do("GET", base, w.memberTok, nil)).Data
	all := decode[struct{ Data []category }](t, e.do("GET", base+"?include_archived=true", w.memberTok, nil)).Data
	if len(active) != 9 || len(all) != 10 || all[9].ArchivedAt == nil {
		t.Fatalf("active %d, all %d", len(active), len(all))
	}
	var archivedAt *time.Time
	if err := e.pool.QueryRow(context.Background(), `SELECT archived_at FROM ledger.categories WHERE id = $1`, jajan.ID).Scan(&archivedAt); err != nil || archivedAt == nil {
		t.Fatalf("row kept with archived_at (SRS-CAT-005): %v, %v", archivedAt, err)
	}
	status(t, e.do("POST", base, w.ownerTok, map[string]any{"name": "Jajan Anak"}), 201, "") // name free again
}

// SRS §4 matrix for categories (OQ-06: owner-only changes), plus anonymous and
// non-members (SRS-HH-013).
func TestLedger_AuthorizationMatrix(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/categories"
	first := decode[struct{ Data []category }](t, e.do("GET", base, w.ownerTok, nil)).Data[0].ID
	unknown := ids.New().String()
	tests := []struct {
		who, token, method, path string
		body                     any
		want                     int
		code                     string
	}{
		{"owner lists", w.ownerTok, "GET", base, nil, 200, ""},
		{"member lists", w.memberTok, "GET", base, nil, 200, ""},
		{"non-member lists", w.xTok, "GET", base, nil, 404, "not_found"},
		{"anonymous lists", "", "GET", base, nil, 401, "unauthenticated"},
		{"bad include_archived", w.ownerTok, "GET", base + "?include_archived=maybe", nil, 422, "validation_failed"},
		{"member creates (AC-014-4)", w.memberTok, "POST", base, map[string]any{"name": "Jajan"}, 403, "forbidden"},
		{"non-member creates", w.xTok, "POST", base, map[string]any{"name": "Jajan"}, 404, "not_found"},
		{"anonymous creates", "", "POST", base, map[string]any{"name": "Jajan"}, 401, "unauthenticated"},
		{"member updates", w.memberTok, "PATCH", base + "/" + first, map[string]any{"name": "Makan"}, 403, "forbidden"},
		{"non-member updates", w.xTok, "PATCH", base + "/" + first, map[string]any{"name": "Makan"}, 404, "not_found"},
		{"anonymous updates", "", "PATCH", base + "/" + first, map[string]any{"name": "Makan"}, 401, "unauthenticated"},
		{"owner updates unknown", w.ownerTok, "PATCH", base + "/" + unknown, map[string]any{"name": "Makan"}, 404, "not_found"},
		{"owner updates malformed id", w.ownerTok, "PATCH", base + "/abc", map[string]any{"name": "Makan"}, 404, "not_found"},
		{"member archives", w.memberTok, "DELETE", base + "/" + first, nil, 403, "forbidden"},
		{"non-member archives", w.xTok, "DELETE", base + "/" + first, nil, 404, "not_found"},
		{"anonymous archives", "", "DELETE", base + "/" + first, nil, 401, "unauthenticated"},
		{"owner archives unknown", w.ownerTok, "DELETE", base + "/" + unknown, nil, 404, "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) { status(t, e.do(tt.method, tt.path, tt.token, tt.body), tt.want, tt.code) })
	}
	// Another household's category is not reachable through this household (BR-001).
	_, otherTok := e.user("Dede")
	other := decode[struct{ ID string }](t, e.do("POST", "/households", otherTok, map[string]any{"name": "Rumah Dede"})).ID
	foreign := decode[struct{ Data []category }](t, e.do("GET", "/households/"+other+"/categories", otherTok, nil)).Data[0].ID
	status(t, e.do("PATCH", base+"/"+foreign, w.ownerTok, map[string]any{"name": "Curian"}), 404, "not_found")
}

func TestLedger_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("defaults", TestLedger_DefaultCategories)
	t.Run("categories", TestLedger_Categories)
	t.Run("matrix", TestLedger_AuthorizationMatrix)
	for _, op := range []string{"listCategories", "createCategory", "updateCategory", "archiveCategory"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
}
