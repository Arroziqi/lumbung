package budgeting_test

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
	"lumbung/services/api/internal/modules/budgeting"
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

// movable is a clock the test sets to a calendar day (noon in Jakarta, 05:00 UTC).
type movable struct {
	mu sync.Mutex
	t  time.Time
}

func (m *movable) Now() time.Time { m.mu.Lock(); defer m.mu.Unlock(); return m.t }
func (m *movable) day(s string) {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	m.mu.Lock()
	m.t = d.Add(5 * time.Hour)
	m.mu.Unlock()
}

type env struct {
	t      *testing.T
	h      *httptest.Server
	pool   *pgxpool.Pool
	tokens *auth.Tokens
	clock  *movable
	bus    *events.Bus
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.New(t, identity.Migrations(), household.Migrations(), ledger.Migrations(), budgeting.Migrations())
	keys, err := auth.NewKeyring(auth.GenerateKey(), "")
	if err != nil {
		t.Fatal(err)
	}
	clk := &movable{}
	clk.day("2027-01-20")
	e := &env{t: t, pool: pool, clock: clk, tokens: auth.NewTokens(keys, clock.System{})}
	bus := events.NewBus()
	e.bus = bus
	uow := database.NewUnitOfWork(pool)
	ident := identity.New(identity.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Limiter: ratelimit.New(clock.System{})})
	house := household.New(household.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Users: ident.Directory(), Limiter: ratelimit.New(clock.System{}), WebBaseURL: "http://web.test"})
	led := ledger.New(ledger.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Users: ident.Directory()})
	bud := budgeting.New(budgeting.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Spending: led.Spending(), Users: ident.Directory()})
	bus.Subscribe(household.HouseholdCreated{}.EventName(), "ledger.SeedDefaultCategories", events.SyncInTx, led.SeedDefaultCategories())
	bud.Subscribe(bus)
	logOut := io.Discard
	if os.Getenv("TEST_LOG") != "" {
		logOut = os.Stderr
	}
	e.h = httptest.NewServer(httpserver.NewRouter(slog.New(slog.NewTextHandler(logOut, nil)), 10*time.Second, pool, func(r chi.Router) {
		house.Routes(r)
		led.Routes(r)
		bud.Routes(r)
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

func (e *env) req(method, path, bearer string, body any, check bool) *httptest.ResponseRecorder {
	e.t.Helper()
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	r := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
	r.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	e.h.Config.Handler.ServeHTTP(rec, r)
	if check {
		contracttest.Check(e.t, r, raw, rec)
	}
	return rec
}

func (e *env) do(method, path, bearer string, body any) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.req(method, path, bearer, body, true)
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

type detail struct {
	Budget struct {
		ID              string
		Period          string
		PeriodStart     string `json:"period_start"`
		PeriodEnd       string `json:"period_end"`
		Amount          int64
		CurrentRevision int `json:"current_revision"`
	}
	ActualAmount       int64    `json:"actual_amount"`
	RemainingAmount    int64    `json:"remaining_amount"`
	UtilizationPercent *float64 `json:"utilization_percent"`
	Segments           []struct {
		SegmentStart string `json:"segment_start"`
		TargetAmount *int64 `json:"target_amount"`
		ActualAmount int64  `json:"actual_amount"`
		Status       string
	}
}

func targets(d detail) ([]int64, string) {
	var out []int64
	st := ""
	for _, s := range d.Segments {
		v := int64(-1)
		if s.TargetAmount != nil {
			v = *s.TargetAmount
		}
		out = append(out, v)
		st += s.Status[:1]
	}
	return out, st
}

func eq(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type world struct {
	e                              *env
	hid, makan                     string
	ownerTok, memberTok, strangers string
}

func newWorld(t *testing.T) world {
	t.Helper()
	e := newEnv(t)
	_, owner := e.user("Ani Lestari")
	member, memberTok := e.user("Budi")
	_, x := e.user("Cici")
	hid := decode[struct{ ID string }](t, e.do("POST", "/households", owner, map[string]any{"name": "Keluarga Ani"})).ID
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role) VALUES ($1, $2, $3, 'member')`, ids.New(), hid, member); err != nil {
		t.Fatal(err)
	}
	cats := decode[struct{ Data []struct{ ID string } }](t, e.req("GET", "/households/"+hid+"/categories", owner, nil, false)).Data
	return world{e: e, hid: hid, makan: cats[0].ID, ownerTok: owner, memberTok: memberTok, strangers: x}
}

func (w world) spend(t *testing.T, date string, amount int) {
	t.Helper()
	rec := w.e.req("POST", "/households/"+w.hid+"/transactions", w.memberTok, map[string]any{
		"category_id": w.makan, "transaction_date": date, "items": []any{map[string]any{"name": "Belanja", "quantity": "1", "line_total": amount}},
	}, false)
	if rec.Code != 201 {
		t.Fatalf("spend %s: %d %s", date, rec.Code, rec.Body.String())
	}
}

// US-015, US-016, US-017 through HTTP and PostgreSQL with the golden vectors
// TV-001 → TV-002 → TV-003 (first half) → TV-004 of the budget engine spec
// (SRS-BUD-003 revisions and same amount, SRS-BUD-004 segments, SRS-BUD-006 rollover,
// SRS-BUD-008 allocation revisions with reason).
func TestBudgeting_GoldenJourney(t *testing.T) {
	w := newWorld(t)
	e, b := w.e, "/households/"+w.hid+"/budgets/2027-02"

	put := e.do("PUT", b, w.ownerTok, map[string]any{"amount": 2_000_000}) // TV-001, AC-015-1
	status(t, put, 201, "")
	d := decode[detail](t, put)
	if tg, st := targets(d); !eq(tg, []int64{500000, 500000, 500000, 500000}) || st != "pppp" || d.Budget.CurrentRevision != 1 || d.UtilizationPercent == nil || *d.UtilizationPercent != 0 {
		t.Fatalf("TV-001: %v %s %+v", tg, st, d)
	}

	e.clock.day("2027-02-03")
	w.spend(t, "2027-02-03", 450_000)
	e.clock.day("2027-02-08") // TV-002, AC-016-1: the read reconciles
	d = decode[detail](t, e.do("GET", b, w.memberTok, nil))
	if tg, st := targets(d); !eq(tg, []int64{500000, 516667, 516667, 516666}) || st != "ccpp" {
		t.Fatalf("TV-002: %v %s", tg, st)
	}
	if d.ActualAmount != 450_000 || d.RemainingAmount != 1_550_000 || *d.UtilizationPercent != 22.5 || d.Segments[0].ActualAmount != 450_000 {
		t.Fatalf("TV-002 figures: %+v", d)
	}

	e.clock.day("2027-02-10")
	w.spend(t, "2027-02-10", 550_000)
	e.clock.day("2027-02-16")
	w.spend(t, "2027-02-16", 200_000)
	e.clock.day("2027-02-17") // TV-004, AC-017-1: raise on Wednesday of W3
	d = decode[detail](t, e.do("PUT", b, w.ownerTok, map[string]any{"amount": 2_400_000, "reason": " Gaji naik "}))
	if tg, st := targets(d); !eq(tg, []int64{500000, 516667, 500000, 900000}) || st != "cccp" || d.Budget.CurrentRevision != 2 {
		t.Fatalf("TV-004: %v %s rev %d", tg, st, d.Budget.CurrentRevision)
	}
	status(t, e.do("PUT", b, w.ownerTok, map[string]any{"amount": 2_400_000}), 200, "") // AC-017-3: same amount
	revs := decode[struct {
		Data []struct {
			RevisionNumber int `json:"revision_number"`
			Amount         int64
			Reason         *string
			ChangedBy      struct {
				FullName string `json:"full_name"`
			} `json:"changed_by"`
		}
	}](t, e.do("GET", b+"/revisions", w.memberTok, nil)).Data
	if len(revs) != 2 || revs[0].RevisionNumber != 2 || revs[0].Amount != 2_400_000 || *revs[0].Reason != "Gaji naik" || revs[0].ChangedBy.FullName != "Ani Lestari" || revs[1].Reason != nil {
		t.Fatalf("revisions = %+v (AC-017-2, AC-017-3)", revs)
	}

	e.clock.day("2027-02-19")
	w.spend(t, "2027-02-19", 500_000) // W3 actual 700.000
	e.clock.day("2027-02-22")
	d = decode[detail](t, e.do("GET", b, w.ownerTok, nil))
	if tg, st := targets(d); !eq(tg, []int64{500000, 516667, 500000, 700000}) || st != "cccc" {
		t.Fatalf("TV-004 22nd: %v %s", tg, st)
	}
	again := decode[detail](t, e.do("GET", b, w.ownerTok, nil))
	if tg, _ := targets(again); !eq(tg, []int64{500000, 516667, 500000, 700000}) {
		t.Fatal("reconcile is idempotent")
	}

	// History rows: W4 got initial, 2 rollovers (W2, W3 openings), budget change, W4 opening.
	var w4revs, rolloverWithAuthor, w4rev int
	ctx := context.Background()
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.weekly_allocation_revisions r JOIN budgeting.weekly_allocations a ON a.id = r.allocation_id
		WHERE a.monthly_budget_id = $1 AND a.segment_start = '2027-02-22'`, d.Budget.ID).Scan(&w4revs); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT revision_number FROM budgeting.weekly_allocations WHERE monthly_budget_id = $1 AND segment_start = '2027-02-22'`, d.Budget.ID).Scan(&w4rev); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.weekly_allocation_revisions WHERE reason = 'week_rollover' AND triggered_by IS NOT NULL`).Scan(&rolloverWithAuthor); err != nil {
		t.Fatal(err)
	}
	if w4revs != 5 || w4rev != 5 || rolloverWithAuthor != 0 {
		t.Fatalf("W4 revisions %d (row says %d), rollovers with an author %d", w4revs, w4rev, rolloverWithAuthor)
	}
}

// TV-006 (created mid-month: earlier weeks untracked) and AC-017-4 (past budget).
func TestBudgeting_MidMonthAndPast(t *testing.T) {
	w := newWorld(t)
	e := w.e
	e.clock.day("2026-11-01")
	w.spend(t, "2026-11-01", 100_000)
	e.clock.day("2026-11-10")
	w.spend(t, "2026-11-10", 800_000)
	e.clock.day("2026-11-18")
	d := decode[detail](t, e.do("PUT", "/households/"+w.hid+"/budgets/2026-11", w.ownerTok, map[string]any{"amount": 2_000_000}))
	if tg, st := targets(d); !eq(tg, []int64{-1, -1, -1, 513334, 513333, 73333}) || st != "ccccpp" {
		t.Fatalf("TV-006: %v %s", tg, st)
	}
	past := "/households/" + w.hid + "/budgets/2026-10"
	d = decode[detail](t, e.do("PUT", past, w.ownerTok, map[string]any{"amount": 1_500_000}))
	if tg, st := targets(d); !eq(tg, []int64{-1, -1, -1, -1, -1}) || st != "ccccc" {
		t.Fatalf("TV-012a: %v %s", tg, st)
	}
	d = decode[detail](t, e.do("PUT", past, w.ownerTok, map[string]any{"amount": 1_700_000}))
	if tg, _ := targets(d); !eq(tg, []int64{-1, -1, -1, -1, -1}) || d.Budget.CurrentRevision != 2 {
		t.Fatalf("AC-017-4: %v rev %d", tg, d.Budget.CurrentRevision)
	}
	zero := decode[detail](t, e.do("PUT", "/households/"+w.hid+"/budgets/2026-12", w.ownerTok, map[string]any{"amount": 0}))
	if zero.UtilizationPercent != nil {
		t.Fatal("utilization is null for a budget of 0")
	}
}

// SRS §4 "Put monthly budget" row, read rows, validation (AC-015-3, SRS-BUD-002).
func TestBudgeting_AuthorizationAndValidation(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/budgets"
	status(t, e.do("PUT", base+"/2027-02", w.ownerTok, map[string]any{"amount": 2_000_000}), 201, "")
	tests := []struct {
		who, token, method, path string
		body                     any
		want                     int
		code                     string
	}{
		{"owner puts the same amount", w.ownerTok, "PUT", base + "/2027-02", map[string]any{"amount": 2_000_000}, 200, ""},
		{"member puts", w.memberTok, "PUT", base + "/2027-02", map[string]any{"amount": 1}, 403, "forbidden"},
		{"non-member puts", w.strangers, "PUT", base + "/2027-02", map[string]any{"amount": 1}, 404, "not_found"},
		{"anonymous puts", "", "PUT", base + "/2027-02", map[string]any{"amount": 1}, 401, "unauthenticated"},
		{"owner reads", w.ownerTok, "GET", base + "/2027-02", nil, 200, ""},
		{"member reads", w.memberTok, "GET", base + "/2027-02", nil, 200, ""},
		{"non-member reads", w.strangers, "GET", base + "/2027-02", nil, 404, "not_found"},
		{"anonymous reads", "", "GET", base + "/2027-02", nil, 401, "unauthenticated"},
		{"owner lists", w.ownerTok, "GET", base + "?year=2027", nil, 200, ""},
		{"member lists", w.memberTok, "GET", base + "?year=2027", nil, 200, ""},
		{"non-member lists", w.strangers, "GET", base + "?year=2027", nil, 404, "not_found"},
		{"anonymous lists", "", "GET", base + "?year=2027", nil, 401, "unauthenticated"},
		{"owner reads revisions", w.ownerTok, "GET", base + "/2027-02/revisions", nil, 200, ""},
		{"member reads revisions", w.memberTok, "GET", base + "/2027-02/revisions", nil, 200, ""},
		{"non-member reads revisions", w.strangers, "GET", base + "/2027-02/revisions", nil, 404, "not_found"},
		{"anonymous reads revisions", "", "GET", base + "/2027-02/revisions", nil, 401, "unauthenticated"},
		{"unknown period", w.memberTok, "GET", base + "/2027-03", nil, 404, "not_found"},
		{"unknown revisions", w.memberTok, "GET", base + "/2027-03/revisions", nil, 404, "not_found"},
		{"negative amount (AC-015-3)", w.ownerTok, "PUT", base + "/2027-03", map[string]any{"amount": -1}, 422, "validation_failed"},
		{"too large", w.ownerTok, "PUT", base + "/2027-03", map[string]any{"amount": 1_000_000_000_001}, 422, "validation_failed"},
		{"no amount", w.ownerTok, "PUT", base + "/2027-03", map[string]any{}, 422, "validation_failed"},
		{"13 months ahead", w.ownerTok, "PUT", base + "/2028-02", map[string]any{"amount": 1}, 422, "validation_failed"},
		{"bad period", w.ownerTok, "PUT", base + "/2027-13", map[string]any{"amount": 1}, 422, "validation_failed"},
		{"list without year", w.memberTok, "GET", base, nil, 422, "validation_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := e.req(tt.method, tt.path, tt.token, tt.body, tt.code != "validation_failed" || !strings.Contains(tt.path, "2027-13"))
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, tt.method, tt.path, tt.who, rec.Code)
		})
	}
	if !strings.Contains(e.req("PUT", base+"/2028-02", w.ownerTok, map[string]any{"amount": 1}, false).Body.String(), "period_too_far") {
		t.Fatal("period_too_far")
	}
	status(t, e.do("PUT", base+"/2028-01", w.ownerTok, map[string]any{"amount": 1}), 201, "") // exactly 12 months ahead
	list := decode[struct{ Data []struct{ Period string } }](t, e.do("GET", base+"?year=2027", w.memberTok, nil)).Data
	if len(list) != 1 || list[0].Period != "2027-02" {
		t.Fatalf("list = %+v", list)
	}
}

// SRS-BUD-001, SRS-BUD-010: concurrent first PUTs for one period make one budget, one revision.
func TestBudgeting_ConcurrentCreate(t *testing.T) {
	w := newWorld(t)
	e := w.e
	var wg sync.WaitGroup
	codes := make([]int, 4)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = e.req("PUT", "/households/"+w.hid+"/budgets/2027-02", w.ownerTok, map[string]any{"amount": 2_000_000}, false).Code
		}()
	}
	wg.Wait()
	created := 0
	for _, c := range codes {
		if c == 201 {
			created++
		} else if c != 200 {
			t.Fatalf("codes = %v", codes)
		}
	}
	var budgets, revisions, allocations int
	ctx := context.Background()
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.monthly_budgets`).Scan(&budgets)
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.monthly_budget_revisions`).Scan(&revisions)
	_ = e.pool.QueryRow(ctx, `SELECT count(*) FROM budgeting.weekly_allocations`).Scan(&allocations)
	if created != 1 || budgets != 1 || revisions != 1 || allocations != 4 {
		t.Fatalf("created %d, budgets %d, revisions %d, allocations %d", created, budgets, revisions, allocations)
	}
}

func TestBudgeting_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("journey", TestBudgeting_GoldenJourney)
	t.Run("matrix", TestBudgeting_AuthorizationAndValidation)
	t.Run("periods", TestPeriods_Authorization)
	t.Run("us040", TestPeriods_US040)
	for _, op := range []string{"listBudgets", "getBudget", "putBudget", "listBudgetRevisions", "getBudgetPeriod", "putBudgetPeriod", "cancelBudgetPeriodChange", "listBudgetPeriods"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
	contracttest.AssertAuthz(t, "budgeting", nil) // testing strategy §4
}
