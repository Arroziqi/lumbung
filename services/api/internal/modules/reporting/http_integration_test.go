package reporting_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	"lumbung/services/api/internal/modules/reporting"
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
}

// newEnv wires the real modules as bootstrap does: reporting reads ledger and budgeting
// only through their public contracts (SRS-RPT-007).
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
	uow := database.NewUnitOfWork(pool)
	ident := identity.New(identity.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Limiter: ratelimit.New(clock.System{})})
	house := household.New(household.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Users: ident.Directory(), Limiter: ratelimit.New(clock.System{}), WebBaseURL: "http://web.test"})
	led := ledger.New(ledger.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Users: ident.Directory()})
	bud := budgeting.New(budgeting.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Spending: led.Spending(), Users: ident.Directory()})
	rep := reporting.New(reporting.Deps{Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Spending: led.Spending(), Income: led.Income(), Transactions: led.Transactions(), Budgets: bud.Budgets(), Periods: bud.Periods()})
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
		rep.Routes(r)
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

type world struct {
	e                        *env
	hid                      string
	cats                     map[string]string
	owner, member, strangers string
}

func newWorld(t *testing.T) world {
	t.Helper()
	e := newEnv(t)
	_, owner := e.user("Ani Lestari")
	member, memberTok := e.user("Budi")
	_, x := e.user("Cici")
	hid := decode[struct{ ID string }](t, e.req("POST", "/households", owner, map[string]any{"name": "Keluarga Ani"}, false)).ID
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role) VALUES ($1, $2, $3, 'member')`, ids.New(), hid, member); err != nil {
		t.Fatal(err)
	}
	list := decode[struct{ Data []struct{ ID, Name string } }](t, e.req("GET", "/households/"+hid+"/categories", owner, nil, false)).Data
	cats := map[string]string{}
	for _, c := range list {
		cats[c.Name] = c.ID
	}
	return world{e: e, hid: hid, cats: cats, owner: owner, member: memberTok, strangers: x}
}

// spend records a one-item expense as the member and returns its ID.
func (w world) spend(t *testing.T, category, date, name string, amount int, description string) string {
	t.Helper()
	body := map[string]any{"category_id": w.cats[category], "transaction_date": date, "items": []any{map[string]any{"name": name, "quantity": "1", "line_total": amount}}}
	if description != "" {
		body["description"] = description
	}
	rec := w.e.req("POST", "/households/"+w.hid+"/transactions", w.member, body, false)
	if rec.Code != 201 {
		t.Fatalf("spend %s: %d %s", date, rec.Code, rec.Body.String())
	}
	return decode[struct{ ID string }](t, rec).ID
}

type week struct {
	WeekStart            string `json:"week_start"`
	WeekEnd              string `json:"week_end"`
	TargetAmount         *int64 `json:"target_amount"`
	ActualAmount         int64  `json:"actual_amount"`
	Difference           *int64
	RemainingTarget      *int64 `json:"remaining_target"`
	OverTarget           bool   `json:"over_target"`
	Status               string
	HasUntrackedSegments bool `json:"has_untracked_segments"`
	Segments             []struct {
		Period       string
		SegmentStart string `json:"segment_start"`
		TargetAmount *int64 `json:"target_amount"`
		ActualAmount int64  `json:"actual_amount"`
	}
}

type dashboard struct {
	AsOf   string `json:"as_of"`
	Period string
	Month  struct {
		BudgetAmount       *int64   `json:"budget_amount"`
		ActualAmount       int64    `json:"actual_amount"`
		RemainingAmount    *int64   `json:"remaining_amount"`
		UtilizationPercent *float64 `json:"utilization_percent"`
		OverBudget         bool     `json:"over_budget"`
	}
	Pace struct {
		DaysInMonth   int    `json:"days_in_month"`
		DaysElapsed   int    `json:"days_elapsed"`
		ActualToDate  int64  `json:"actual_to_date"`
		PlannedToDate *int64 `json:"planned_to_date"`
		Difference    *int64
		Days          []struct {
			Date              string
			CumulativeActual  *int64 `json:"cumulative_actual"`
			PlannedCumulative *int64 `json:"planned_cumulative"`
		}
	}
	CurrentWeek        week  `json:"current_week"`
	PreviousWeekActual int64 `json:"previous_week_actual"`
	WeekChange         struct {
		Amount  int64
		Percent *float64
	} `json:"week_change"`
	CategoryBreakdown []struct {
		Category struct{ Name string }
		Amount   int64
		Percent  float64
	} `json:"category_breakdown"`
	RecentTransactions []struct {
		ID              string
		TransactionDate string `json:"transaction_date"`
		Title           string
		TotalAmount     int64 `json:"total_amount"`
		ItemCount       int   `json:"item_count"`
		Category        struct{ Name string }
	} `json:"recent_transactions"`
}

func (w world) dashboard(t *testing.T, token, query string) dashboard {
	t.Helper()
	rec := w.e.req("GET", "/households/"+w.hid+"/dashboard"+query, token, nil, true)
	status(t, rec, 200, "")
	return decode[dashboard](t, rec)
}

func v(p *int64) int64 {
	if p == nil {
		return -1
	}
	return *p
}

// US-018 through HTTP and PostgreSQL on the golden budget of TV-001 → TV-002: the week
// card shows the rolled-over target, the pace and the figures follow SRS-RPT-001..008.
func TestDashboard_GoldenWeekAndPace(t *testing.T) {
	w := newWorld(t)
	e := w.e
	status(t, e.req("PUT", "/households/"+w.hid+"/budgets/2027-02", w.owner, map[string]any{"amount": 2_000_000}, false), 201, "") // TV-001
	e.clock.day("2027-02-03")
	w.spend(t, "Makan & Minum", "2027-02-03", "Belanja", 450_000, "")

	e.clock.day("2027-02-08") // TV-002: W2 opens with 516.667
	d := w.dashboard(t, w.member, "")
	if d.AsOf != "2027-02-08" || d.Period != "2027-02" {
		t.Fatalf("as of %s %s", d.AsOf, d.Period)
	}
	cw := d.CurrentWeek
	if cw.WeekStart != "2027-02-08" || cw.WeekEnd != "2027-02-14" || v(cw.TargetAmount) != 516_667 || cw.ActualAmount != 0 ||
		v(cw.RemainingTarget) != 516_667 || v(cw.Difference) != 516_667 || cw.OverTarget || cw.Status != "current" || cw.HasUntrackedSegments || len(cw.Segments) != 1 {
		t.Fatalf("TV-002 week: %+v", cw)
	}
	if d.PreviousWeekActual != 450_000 || d.WeekChange.Amount != -450_000 || d.WeekChange.Percent == nil || *d.WeekChange.Percent != -100 {
		t.Fatalf("change: %d %+v", d.PreviousWeekActual, d.WeekChange)
	}
	m := d.Month
	if v(m.BudgetAmount) != 2_000_000 || m.ActualAmount != 450_000 || v(m.RemainingAmount) != 1_550_000 || *m.UtilizationPercent != 22.5 || m.OverBudget {
		t.Fatalf("month: %+v", m)
	}
	// SRS-RPT-008: round_half_up(2.000.000 × 8 ÷ 28) = 571.429.
	p := d.Pace
	if p.DaysInMonth != 28 || p.DaysElapsed != 8 || p.ActualToDate != 450_000 || v(p.PlannedToDate) != 571_429 || v(p.Difference) != -121_429 || len(p.Days) != 28 {
		t.Fatalf("pace: %+v", p)
	}
	if v(p.Days[2].CumulativeActual) != 450_000 || p.Days[8].CumulativeActual != nil || v(p.Days[27].PlannedCumulative) != 2_000_000 {
		t.Fatalf("pace days: %+v %+v", p.Days[2], p.Days[8])
	}
	if len(d.CategoryBreakdown) != 1 || d.CategoryBreakdown[0].Category.Name != "Makan & Minum" || d.CategoryBreakdown[0].Percent != 100 {
		t.Fatalf("categories: %+v", d.CategoryBreakdown)
	}
	if len(d.RecentTransactions) != 1 || d.RecentTransactions[0].Title != "Belanja" || d.RecentTransactions[0].ItemCount != 1 {
		t.Fatalf("recent: %+v", d.RecentTransactions)
	}

	// AC-009-2 / AC-009-4: spending moves the week's actual; over target is shown, never blocked.
	e.clock.day("2027-02-09")
	extra := w.spend(t, "Belanja Dapur", "2027-02-09", "Beras", 600_000, "Belanja bulanan")
	d = w.dashboard(t, w.owner, "")
	cw = d.CurrentWeek
	if cw.ActualAmount != 600_000 || v(cw.TargetAmount) != 516_667 || !cw.OverTarget || v(cw.RemainingTarget) != 0 || v(cw.Difference) != -83_333 {
		t.Fatalf("AC-009-4: %+v", cw)
	}
	if d.WeekChange.Amount != 150_000 || *d.WeekChange.Percent != 33.3 { // (600−450)/450 = 33,33%
		t.Fatalf("change: %+v", d.WeekChange)
	}
	if got := d.CategoryBreakdown; len(got) != 2 || got[0].Category.Name != "Belanja Dapur" || got[0].Percent != 57.1 || got[1].Percent != 42.9 {
		t.Fatalf("AC-020-1 order and SRS-RPT-005 percents: %+v", got)
	}
	if r := d.RecentTransactions; len(r) != 2 || r[0].Title != "Belanja bulanan" || r[0].TransactionDate != "2027-02-09" {
		t.Fatalf("recent: %+v", r)
	}

	// As of an earlier date: the month to that day, its week (closed), nothing recorded later.
	d = w.dashboard(t, w.member, "?date=2027-02-05")
	cw = d.CurrentWeek
	if d.AsOf != "2027-02-05" || d.Month.ActualAmount != 450_000 || cw.WeekStart != "2027-02-01" || v(cw.TargetAmount) != 500_000 || cw.Status != "closed" ||
		d.PreviousWeekActual != 0 || d.WeekChange.Percent != nil || len(d.RecentTransactions) != 1 || d.Pace.DaysElapsed != 5 {
		t.Fatalf("as of 5 Feb: %+v", d)
	}

	// SRS-RPT-006: a deleted transaction counts nowhere.
	status(t, e.req("DELETE", "/households/"+w.hid+"/transactions/"+extra, w.member, nil, false), 204, "")
	d = w.dashboard(t, w.member, "")
	if d.CurrentWeek.ActualAmount != 0 || d.Month.ActualAmount != 450_000 || len(d.CategoryBreakdown) != 1 || len(d.RecentTransactions) != 1 {
		t.Fatalf("after delete: %+v", d)
	}

	// AC-018-3: spending above the budget makes remaining negative.
	w.spend(t, "Belanja", "2027-02-09", "Kulkas", 1_800_000, "")
	d = w.dashboard(t, w.member, "")
	if v(d.Month.RemainingAmount) != -250_000 || !d.Month.OverBudget || *d.Month.UtilizationPercent != 112.5 {
		t.Fatalf("AC-018-3: %+v", d.Month)
	}
}

// Budget engine §5 / AC-016-5: the week of 30 Nov – 6 Dec 2026 takes its target from the
// November and December budgets and its actual from both months; only 5 recent rows.
func TestDashboard_WeekAcrossTwoMonths(t *testing.T) {
	w := newWorld(t)
	e := w.e
	e.clock.day("2026-10-20") // both months are future: every week planned
	status(t, e.req("PUT", "/households/"+w.hid+"/budgets/2026-11", w.owner, map[string]any{"amount": 3_000_000}, false), 201, "")
	status(t, e.req("PUT", "/households/"+w.hid+"/budgets/2026-12", w.owner, map[string]any{"amount": 3_100_000}, false), 201, "")
	e.clock.day("2026-12-02")
	w.spend(t, "Makan & Minum", "2026-11-29", "Sate", 10_000, "") // previous week
	w.spend(t, "Makan & Minum", "2026-11-30", "Bakso", 25_000, "")
	for i, day := range []string{"2026-12-01", "2026-12-01", "2026-12-02", "2026-12-02", "2026-12-02"} {
		w.spend(t, "Transportasi", day, "Ojek", 10_000+i, "")
	}
	d := w.dashboard(t, w.member, "")
	cw := d.CurrentWeek
	if cw.WeekStart != "2026-11-30" || cw.WeekEnd != "2026-12-06" || len(cw.Segments) != 2 || cw.Segments[0].Period != "2026-11" || cw.Segments[1].Period != "2026-12" {
		t.Fatalf("segments: %+v", cw)
	}
	if v(cw.TargetAmount) != v(cw.Segments[0].TargetAmount)+v(cw.Segments[1].TargetAmount) || cw.HasUntrackedSegments || cw.Status != "current" {
		t.Fatalf("target = Σ segments (TV-007): %+v", cw)
	}
	if cw.ActualAmount != 25_000+50_010 || cw.Segments[0].ActualAmount != 25_000 || d.Month.ActualAmount != 50_010 || d.PreviousWeekActual != 10_000 {
		t.Fatalf("actuals: week %d, segments %+v, month %d, previous %d", cw.ActualAmount, cw.Segments, d.Month.ActualAmount, d.PreviousWeekActual)
	}
	if len(d.RecentTransactions) != 5 || d.RecentTransactions[0].TotalAmount != 10_004 || d.RecentTransactions[4].TransactionDate != "2026-12-01" {
		t.Fatalf("recent: %+v", d.RecentTransactions)
	}

	// December without a budget elsewhere: a household with no budget at all (AC-018-2).
	w2 := newWorld(t)
	w2.e.clock.day("2026-12-02")
	w2.spend(t, "Makan & Minum", "2026-11-30", "Bakso", 25_000, "")
	d = w2.dashboard(t, w2.member, "")
	if d.Month.BudgetAmount != nil || d.Month.RemainingAmount != nil || d.Month.UtilizationPercent != nil || d.Pace.PlannedToDate != nil || d.Pace.Days[0].PlannedCumulative != nil {
		t.Fatalf("no budget: %+v", d.Month)
	}
	if d.CurrentWeek.TargetAmount != nil || !d.CurrentWeek.HasUntrackedSegments || len(d.CurrentWeek.Segments) != 0 || d.CurrentWeek.ActualAmount != 25_000 {
		t.Fatalf("no budget week: %+v", d.CurrentWeek)
	}
}

// SRS §4 read row (reports) and the as-of validation.
func TestDashboard_AuthorizationAndValidation(t *testing.T) {
	w := newWorld(t)
	path := "/households/" + w.hid + "/dashboard"
	tests := []struct {
		who, token, query string
		want              int
		code              string
	}{
		{"owner reads", w.owner, "", 200, ""},
		{"member reads", w.member, "", 200, ""},
		{"non-member reads", w.strangers, "", 404, "not_found"},
		{"anonymous reads", "", "", 401, "unauthenticated"},
		{"future date", w.member, "?date=2027-01-21", 422, "validation_failed"},
		{"too old", w.member, "?date=1999-12-31", 422, "validation_failed"},
		{"bad date", w.member, "?date=20-01-2027", 422, "validation_failed"},
		{"oldest date", w.member, "?date=2000-01-01", 200, ""},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			// The contract types `date` as a date, so a malformed one is checked only for its status.
			rec := w.e.req("GET", path+tt.query, tt.token, nil, tt.who != "bad date")
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, "GET", path+tt.query, tt.who, rec.Code)
		})
	}
	for q, code := range map[string]string{"?date=2027-01-21": "date_in_future", "?date=1999-12-31": "date_too_old", "?date=20-01-2027": "invalid_format"} {
		if body := w.e.req("GET", path+q, w.member, nil, false).Body.String(); !strings.Contains(body, `"code":"`+code+`"`) {
			t.Errorf("%s: %s; want %s", q, body, code)
		}
	}
	status(t, w.e.req("GET", "/households/"+ids.New().String()+"/dashboard", w.member, nil, true), 404, "not_found")
}

func TestReporting_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("golden", TestDashboard_GoldenWeekAndPace)
	t.Run("matrix", TestDashboard_AuthorizationAndValidation)
	t.Run("weekly", TestWeeklyReport_AC_019)
	t.Run("weekly matrix", TestWeeklyReport_AuthorizationAndValidation)
	t.Run("monthly", TestMonthlyReport_US020_US021)
	t.Run("monthly price changes", TestMonthlyReport_PriceChanges_AC0376)
	t.Run("monthly matrix", TestMonthlyReport_AuthorizationAndValidation)
	for _, op := range []string{"getDashboard", "getWeeklyReport", "getMonthlyReport"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
	contracttest.AssertAuthz(t, "reporting", nil) // testing strategy §4
}

type weeklyReport struct {
	From, To string
	Weeks    []struct {
		week
		ChangeVsPrevious struct {
			Amount  int64
			Percent *float64
		} `json:"change_vs_previous"`
	}
	TotalActual int64  `json:"total_actual"`
	TotalTarget *int64 `json:"total_target"`
}

// US-019 through HTTP and PostgreSQL: Feb 2027 budget (TV-001), W1 500.000, W2 450.000 →
// W2 target after rollover, change −50.000 (−10,0%) (AC-019-3); a January week without a
// budget; a deleted expense counts nowhere.
func TestWeeklyReport_AC_019(t *testing.T) {
	w := newWorld(t)
	e := w.e
	status(t, e.req("PUT", "/households/"+w.hid+"/budgets/2027-02", w.owner, map[string]any{"amount": 2_000_000}, false), 201, "")
	e.clock.day("2027-02-05")
	w.spend(t, "Makan & Minum", "2027-02-03", "Belanja", 500_000, "")
	e.clock.day("2027-02-10")
	w.spend(t, "Makan & Minum", "2027-02-09", "Belanja", 450_000, "")
	gone := w.spend(t, "Belanja", "2027-02-10", "Sepatu", 99_000, "")
	status(t, e.req("DELETE", "/households/"+w.hid+"/transactions/"+gone, w.member, nil, false), 204, "")

	rec := e.req("GET", "/households/"+w.hid+"/reports/weekly?from=2027-01-27&to=2027-02-10", w.member, nil, true)
	status(t, rec, 200, "")
	r := decode[weeklyReport](t, rec)
	if r.From != "2027-01-25" || r.To != "2027-02-14" || len(r.Weeks) != 3 {
		t.Fatalf("range %s..%s, %d weeks", r.From, r.To, len(r.Weeks))
	}
	jan, w1, w2 := r.Weeks[0], r.Weeks[1], r.Weeks[2]
	if jan.TargetAmount != nil || !jan.HasUntrackedSegments || jan.Status != "closed" || jan.ActualAmount != 0 || jan.ChangeVsPrevious.Percent != nil {
		t.Fatalf("January week: %+v", jan)
	}
	if v(w1.TargetAmount) != 500_000 || w1.ActualAmount != 500_000 || v(w1.Difference) != 0 || w1.Status != "closed" || w1.ChangeVsPrevious.Percent != nil || w1.ChangeVsPrevious.Amount != 500_000 {
		t.Fatalf("W1: %+v", w1)
	}
	// TV-002 kind of rollover: (2.000.000 − 500.000) over three 7-day weeks.
	if v(w2.TargetAmount) != 500_000 || w2.ActualAmount != 450_000 || v(w2.Difference) != 50_000 || w2.Status != "current" || w2.OverTarget {
		t.Fatalf("W2: %+v", w2)
	}
	if w2.ChangeVsPrevious.Amount != -50_000 || w2.ChangeVsPrevious.Percent == nil || *w2.ChangeVsPrevious.Percent != -10 {
		t.Fatalf("AC-019-3: %+v", w2.ChangeVsPrevious)
	}
	if r.TotalActual != 950_000 || v(r.TotalTarget) != 1_000_000 {
		t.Fatalf("totals %d %v", r.TotalActual, v(r.TotalTarget))
	}

	// A household without budgets: no targets anywhere, total_target null.
	w2nd := newWorld(t)
	r = decode[weeklyReport](t, w2nd.e.req("GET", "/households/"+w2nd.hid+"/reports/weekly?from=2027-01-01&to=2027-01-20", w2nd.owner, nil, true))
	if r.TotalTarget != nil || len(r.Weeks) != 4 || r.Weeks[0].WeekStart != "2026-12-28" {
		t.Fatalf("no budget: %+v", r)
	}
}

// SRS §4 read row for reports, and the range validation.
func TestWeeklyReport_AuthorizationAndValidation(t *testing.T) {
	w := newWorld(t)
	path := "/households/" + w.hid + "/reports/weekly"
	tests := []struct {
		who, token, query string
		want              int
		field             string
	}{
		{"owner reads", w.owner, "?from=2027-01-01&to=2027-01-20", 200, ""},
		{"member reads", w.member, "?from=2027-01-01&to=2027-01-20", 200, ""},
		{"non-member reads", w.strangers, "?from=2027-01-01&to=2027-01-20", 404, ""},
		{"anonymous reads", "", "?from=2027-01-01&to=2027-01-20", 401, ""},
		{"missing", w.member, "", 422, `"field":"from","code":"required"`},
		{"to before from", w.member, "?from=2027-01-20&to=2027-01-01", 422, `"field":"to","code":"out_of_range"`},
		{"27 weeks", w.member, "?from=2026-06-01&to=2026-11-30", 422, `"field":"to","code":"out_of_range"`},
		{"too old", w.member, "?from=1999-12-01&to=2000-01-10", 422, `"field":"from","code":"date_too_old"`},
		{"26 weeks", w.member, "?from=2026-06-08&to=2026-12-06", 200, ""},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := w.e.req("GET", path+tt.query, tt.token, nil, true)
			status(t, rec, tt.want, "")
			contracttest.Row(t, "GET", path+tt.query, tt.who, rec.Code)
			if tt.field != "" && !strings.Contains(rec.Body.String(), tt.field) {
				t.Fatalf("body %s; want %s", rec.Body.String(), tt.field)
			}
		})
	}
	// Malformed dates are not valid against the contract's `format: date`, so only the status is checked.
	status(t, w.e.req("GET", path+"?from=01-01-2027&to=2027-01-20", w.member, nil, false), 422, "validation_failed")
}

type monthlyReport struct {
	Period             string
	BudgetAmount       *int64   `json:"budget_amount"`
	ActualAmount       int64    `json:"actual_amount"`
	RemainingAmount    *int64   `json:"remaining_amount"`
	UtilizationPercent *float64 `json:"utilization_percent"`
	CategoryBreakdown  []struct {
		Category struct{ Name string }
		Amount   int64
		Percent  float64
	} `json:"category_breakdown"`
	Weeks    []week
	TopItems []struct {
		Name        string
		Amount      int64
		TimesBought int `json:"times_bought"`
	} `json:"top_items"`
	PriceChanges []struct {
		Name              string
		Unit              string
		PreviousUnitPrice int64  `json:"previous_unit_price"`
		PreviousDate      string `json:"previous_date"`
		CurrentUnitPrice  int64  `json:"current_unit_price"`
		Change            int64
	} `json:"price_changes"`
}

func (w world) monthly(t *testing.T, token, period string) monthlyReport {
	t.Helper()
	rec := w.e.req("GET", "/households/"+w.hid+"/reports/monthly?period="+period, token, nil, true)
	status(t, rec, 200, "")
	return decode[monthlyReport](t, rec)
}

// US-020 and US-021 through HTTP and PostgreSQL: October with a budget set on the 1st;
// read in November: totals, categories (Σ = actual), top items grouped ignoring case,
// one row per October segment with the targets frozen in October; an October expense
// edited in November moves the actual, never the targets (BR-011).
func TestMonthlyReport_US020_US021(t *testing.T) {
	w := newWorld(t)
	e := w.e
	e.clock.day("2026-10-01")
	status(t, e.req("PUT", "/households/"+w.hid+"/budgets/2026-10", w.owner, map[string]any{"amount": 3_100_000}, false), 201, "")
	e.clock.day("2026-10-03")
	w.spend(t, "Belanja Dapur", "2026-10-03", "Telur", 28_000, "")
	beras := w.spend(t, "Belanja Dapur", "2026-10-03", "Beras", 120_000, "")
	w.spend(t, "Makan & Minum", "2026-10-03", "Bakso", 25_000, "")
	e.clock.day("2026-10-20")
	w.spend(t, "Belanja Dapur", "2026-10-20", "telur", 30_000, "")
	gone := w.spend(t, "Belanja", "2026-10-20", "Kulkas", 2_000_000, "")
	status(t, e.req("DELETE", "/households/"+w.hid+"/transactions/"+gone, w.member, nil, false), 204, "") // AC-020-2

	e.clock.day("2026-11-05")
	frozen := decode[struct {
		Segments []struct {
			SegmentStart string `json:"segment_start"`
			TargetAmount *int64 `json:"target_amount"`
		}
	}](t, e.req("GET", "/households/"+w.hid+"/budgets/2026-10", w.member, nil, false)).Segments

	r := w.monthly(t, w.member, "2026-10")
	if r.Period != "2026-10" || v(r.BudgetAmount) != 3_100_000 || r.ActualAmount != 203_000 || v(r.RemainingAmount) != 2_897_000 || *r.UtilizationPercent != 6.5 {
		t.Fatalf("AC-020-1 totals: %+v", r)
	}
	c := r.CategoryBreakdown
	if len(c) != 2 || c[0].Category.Name != "Belanja Dapur" || c[0].Amount != 178_000 || c[0].Percent != 87.7 || c[1].Percent != 12.3 || c[0].Amount+c[1].Amount != r.ActualAmount {
		t.Fatalf("AC-020-1, AC-020-3 categories: %+v", c)
	}
	ti := r.TopItems
	if len(ti) != 3 || ti[0].Name != "Beras" || ti[1].Name != "telur" || ti[1].Amount != 58_000 || ti[1].TimesBought != 2 || ti[2].Name != "Bakso" {
		t.Fatalf("top items: %+v", ti)
	}
	if len(r.Weeks) != len(frozen) || len(r.Weeks) != 5 || r.Weeks[0].WeekStart != "2026-10-01" || r.Weeks[0].WeekEnd != "2026-10-04" || r.Weeks[4].WeekEnd != "2026-10-31" {
		t.Fatalf("weeks: %+v", r.Weeks)
	}
	for i, wk := range r.Weeks {
		if v(wk.TargetAmount) != v(frozen[i].TargetAmount) || wk.Status != "closed" || len(wk.Segments) != 1 || wk.Segments[0].Period != "2026-10" {
			t.Fatalf("AC-021-1 week %d: %+v vs %v", i, wk, v(frozen[i].TargetAmount))
		}
	}
	if r.Weeks[0].ActualAmount != 173_000 || r.Weeks[3].ActualAmount != 30_000 {
		t.Fatalf("week actuals: %d %d", r.Weeks[0].ActualAmount, r.Weeks[3].ActualAmount)
	}

	// AC-021-2: edit the October Beras in November.
	status(t, e.req("PATCH", "/households/"+w.hid+"/transactions/"+beras, w.member, map[string]any{
		"version": 1, "items": []any{map[string]any{"name": "Beras", "quantity": "1", "line_total": 150_000}},
	}, false), 200, "")
	after := w.monthly(t, w.member, "2026-10")
	if after.ActualAmount != 233_000 || after.Weeks[0].ActualAmount != 203_000 {
		t.Fatalf("AC-021-2 actual: %d", after.ActualAmount)
	}
	for i := range after.Weeks {
		if v(after.Weeks[i].TargetAmount) != v(r.Weeks[i].TargetAmount) {
			t.Fatalf("AC-021-2: target of week %d moved", i)
		}
	}

	// November so far, no budget: actual only, every week untracked.
	n := w.monthly(t, w.owner, "2026-11")
	if n.BudgetAmount != nil || n.RemainingAmount != nil || n.UtilizationPercent != nil || n.ActualAmount != 0 || len(n.Weeks) != 6 || n.Weeks[0].TargetAmount != nil || !n.Weeks[0].HasUntrackedSegments || len(n.TopItems) != 0 {
		t.Fatalf("November: %+v", n)
	}
}

// SRS §4 read row for reports, and the period validation.
func TestMonthlyReport_AuthorizationAndValidation(t *testing.T) {
	w := newWorld(t)
	path := "/households/" + w.hid + "/reports/monthly"
	for _, tt := range []struct {
		who, token, query string
		want              int
	}{
		{"owner reads", w.owner, "?period=2027-01", 200},
		{"member reads", w.member, "?period=2027-01", 200},
		{"non-member reads", w.strangers, "?period=2027-01", 404},
		{"anonymous reads", "", "?period=2027-01", 401},
		{"future month", w.member, "?period=2027-06", 200},
	} {
		t.Run(tt.who, func(t *testing.T) {
			rec := w.e.req("GET", path+tt.query, tt.token, nil, true)
			status(t, rec, tt.want, "")
			contracttest.Row(t, "GET", path+tt.query, tt.who, rec.Code)
		})
	}
	// Not valid against the contract's Period pattern, so only status and code are checked.
	for _, q := range []string{"", "?period=2027-13", "?period=1999-12", "?period=2027-1"} {
		rec := w.e.req("GET", path+q, w.member, nil, false)
		status(t, rec, 422, "validation_failed")
		if !strings.Contains(rec.Body.String(), `"field":"period","code":"invalid_format"`) {
			t.Fatalf("%s: %s", q, rec.Body.String())
		}
	}
}

// AC-037-6, SRS-PRC-004, BR-031 rule 5 through HTTP and PostgreSQL: the month's last
// unit price against the last one before the month, or against the first one in the
// month for an item first bought then; same name ignoring case; deleted transactions and
// unchanged prices left out; rises first, then by absolute change, then by name.
func TestMonthlyReport_PriceChanges_AC0376(t *testing.T) {
	w := newWorld(t)
	e := w.e
	e.clock.day("2026-11-20")
	w.spend(t, "Belanja Dapur", "2026-11-12", "Le Mineral", 25_000, "")
	w.spend(t, "Belanja Dapur", "2026-11-20", "Telur", 28_000, "")
	w.spend(t, "Belanja Dapur", "2026-11-20", "Beras", 120_000, "")
	e.clock.day("2026-12-04")
	w.spend(t, "Belanja Dapur", "2026-12-01", "Gula", 14_000, "")
	w.spend(t, "Belanja Dapur", "2026-12-02", "le mineral", 26_000, "")
	w.spend(t, "Belanja Dapur", "2026-12-03", "Telur", 26_000, "")
	w.spend(t, "Belanja Dapur", "2026-12-03", "Beras", 120_000, "")
	w.spend(t, "Belanja Dapur", "2026-12-04", "Gula", 15_000, "")
	gone := w.spend(t, "Belanja Dapur", "2026-12-04", "Telur", 40_000, "")
	status(t, e.req("DELETE", "/households/"+w.hid+"/transactions/"+gone, w.member, nil, false), 204, "")

	pc := w.monthly(t, w.member, "2026-12").PriceChanges
	got := make([]string, 0, len(pc))
	for _, c := range pc {
		got = append(got, fmt.Sprintf("%s/%s %d(%s)->%d %+d", c.Name, c.Unit, c.PreviousUnitPrice, c.PreviousDate, c.CurrentUnitPrice, c.Change))
	}
	want := []string{
		"Gula/pcs 14000(2026-12-01)->15000 +1000",
		"le mineral/pcs 25000(2026-11-12)->26000 +1000",
		"Telur/pcs 28000(2026-11-20)->26000 -2000",
	}
	if strings.Join(got, "; ") != strings.Join(want, "; ") {
		t.Fatalf("price changes:\n got %v\nwant %v", got, want)
	}
	if pc := w.monthly(t, w.member, "2026-10").PriceChanges; len(pc) != 0 {
		t.Fatalf("empty month: %+v", pc)
	}
}
