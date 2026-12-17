package capture_test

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
	"lumbung/services/api/internal/modules/budgeting"
	"lumbung/services/api/internal/modules/capture"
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

// fixed is the API clock: Wednesday 2026-12-02, noon in Jakarta.
type fixed struct{}

func (fixed) Now() time.Time { return time.Date(2026, time.December, 2, 5, 0, 0, 0, time.UTC) }

type env struct {
	t      *testing.T
	h      *httptest.Server
	pool   *pgxpool.Pool
	tokens *auth.Tokens
	capt   *capture.Module
}

// newEnv wires the real modules as bootstrap does: capture reads ledger only through
// ledger.HistoryReader (ADR-0025).
func newEnv(t *testing.T) *env {
	t.Helper()
	return newChatEnv(t, capture.ChatConfig{})
}

// newChatEnv is newEnv with the Telegram channel configured (M9.3 link tests).
func newChatEnv(t *testing.T, chat capture.ChatConfig) *env {
	t.Helper()
	return newChatEnvAt(t, chat, fixed{})
}

// newChatEnvAt is newChatEnv with the modules' clock (the weekly recap moves it).
func newChatEnvAt(t *testing.T, chat capture.ChatConfig, clk clock.Clock, ocr ...capture.OCRConfig) *env {
	t.Helper()
	pool := dbtest.New(t, identity.Migrations(), household.Migrations(), ledger.Migrations(), budgeting.Migrations(), capture.Migrations())
	keys, err := auth.NewKeyring(auth.GenerateKey(), "")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, tokens: auth.NewTokens(keys, clock.System{})}
	bus := events.NewBus()
	uow := database.NewUnitOfWork(pool)
	ident := identity.New(identity.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Limiter: ratelimit.New(clock.System{})})
	house := household.New(household.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Users: ident.Directory(), Limiter: ratelimit.New(clock.System{}), WebBaseURL: "http://web.test"})
	led := ledger.New(ledger.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Users: ident.Directory()})
	bud := budgeting.New(budgeting.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Spending: led.Spending(), Users: ident.Directory()})
	rep := reporting.New(reporting.Deps{Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Spending: led.Spending(), Income: led.Income(), Transactions: led.Transactions(), Budgets: bud.Budgets()})
	bud.Subscribe(bus)
	capt := capture.New(capture.Deps{
		UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), History: led.History(), Writer: led.Writer(),
		Households: house.Primary(), Users: ident.Directory(), Overview: rep.Overview(), Recaps: rep.Recap(), WebBaseURL: "http://web.test", Chat: chat,
		OCR: firstOCR(ocr),
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	e.capt = capt
	bus.Subscribe(household.HouseholdCreated{}.EventName(), "ledger.SeedDefaultCategories", events.SyncInTx, led.SeedDefaultCategories())
	logOut := io.Discard
	if os.Getenv("TEST_LOG") != "" {
		logOut = os.Stderr
	}
	e.h = httptest.NewServer(httpserver.NewRouter(slog.New(slog.NewTextHandler(logOut, nil)), 10*time.Second, pool, func(r chi.Router) {
		house.Routes(r)
		led.Routes(r)
		bud.Routes(r)
		capt.Routes(r)
	}))
	t.Cleanup(e.h.Close)
	return e
}

// firstOCR is the photo entry configuration of a test env (none = off).
func firstOCR(c []capture.OCRConfig) capture.OCRConfig {
	if len(c) == 0 {
		return capture.OCRConfig{}
	}
	return c[0]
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
	e                       *env
	hid                     string
	cats                    map[string]string
	owner, member, stranger string
}

func newWorld(t *testing.T) world {
	t.Helper()
	return worldOf(t, newEnv(t))
}

// worldOf creates the household of a world in e: Ani (owner), Budi (member), Cici (no household).
func worldOf(t *testing.T, e *env) world {
	t.Helper()
	_, owner := e.user("Ani Lestari")
	member, memberTok := e.user("Budi")
	_, stranger := e.user("Cici")
	hid := decode[struct{ ID string }](t, e.req("POST", "/households", owner, map[string]any{"name": "Keluarga Ani"}, false)).ID
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO household.members (id, household_id, user_id, role) VALUES ($1, $2, $3, 'member')`, ids.New(), hid, member); err != nil {
		t.Fatal(err)
	}
	list := decode[struct{ Data []struct{ ID, Name string } }](t, e.req("GET", "/households/"+hid+"/categories", owner, nil, false)).Data
	cats := map[string]string{}
	for _, c := range list {
		cats[c.Name] = c.ID
	}
	return world{e: e, hid: hid, cats: cats, owner: owner, member: memberTok, stranger: stranger}
}

// record stores a one-item expense as the member.
func (w world) record(t *testing.T, category, date, name, unit string, lineTotal int) string {
	t.Helper()
	body := map[string]any{"category_id": w.cats[category], "transaction_date": date, "items": []any{map[string]any{"name": name, "quantity": "1", "unit": unit, "line_total": lineTotal}}}
	rec := w.e.req("POST", "/households/"+w.hid+"/transactions", w.member, body, true)
	status(t, rec, 201, "")
	return decode[struct{ ID string }](t, rec).ID
}

type draft struct {
	Items []struct {
		Name        string
		Quantity    string
		Unit        string
		PriceBasis  string `json:"price_basis"`
		Price       *int64
		Subtotal    *int64
		Notes       []struct{ Code string }
		PriceChange *struct {
			PreviousUnitPrice int64  `json:"previous_unit_price"`
			PreviousDate      string `json:"previous_date"`
			Change            int64
		} `json:"price_change"`
	}
	CategoryID      *string `json:"category_id"`
	TransactionDate string  `json:"transaction_date"`
	Description     *string
	TotalAmount     int64 `json:"total_amount"`
	Issues          []struct{ Code string }
	Notes           []struct{ Code string }
	Warnings        []struct {
		Code      string
		Duplicate *struct {
			TransactionID   string `json:"transaction_id"`
			Title           string
			TotalAmount     int64  `json:"total_amount"`
			TransactionDate string `json:"transaction_date"`
		}
	}
}

func (w world) parse(t *testing.T, token, text string) []draft {
	t.Helper()
	rec := w.e.req("POST", "/households/"+w.hid+"/entry-drafts/parse", token, map[string]any{"text": text}, true)
	status(t, rec, 200, "")
	return decode[struct{ Drafts []draft }](t, rec).Drafts
}

// SRS MVP 2 §4: parseEntry is any member's; non-members get 404, anonymous 401.
func TestParseEntry_AuthorizationAndValidation(t *testing.T) {
	w := newWorld(t)
	path := "/households/" + w.hid + "/entry-drafts/parse"
	tests := []struct {
		who, token string
		body       any
		want       int
		code       string
	}{
		{"owner parses", w.owner, map[string]any{"text": "teh 10k"}, 200, ""},
		{"member parses", w.member, map[string]any{"text": "teh 10k"}, 200, ""},
		{"non-member parses", w.stranger, map[string]any{"text": "teh 10k"}, 404, "not_found"},
		{"anonymous parses", "", map[string]any{"text": "teh 10k"}, 401, "unauthenticated"},
		{"blank text", w.member, map[string]any{"text": "  \n "}, 422, "validation_failed"},
		{"too long", w.member, map[string]any{"text": strings.Repeat("a", 8001)}, 422, "validation_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			// A body over maxLength breaks the request schema on purpose; only its status is checked.
			rec := w.e.req("POST", path, tt.token, tt.body, tt.who != "too long" && tt.who != "blank text")
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, "POST", path, tt.who, rec.Code)
		})
	}
	if body := w.e.req("POST", path, w.member, map[string]any{"text": strings.Repeat("a", 8001)}, false).Body.String(); !strings.Contains(body, `"code":"too_long"`) {
		t.Errorf("too long: %s", body)
	}
	status(t, w.e.req("POST", "/households/"+ids.New().String()+"/entry-drafts/parse", w.member, map[string]any{"text": "teh 10k"}, true), 404, "not_found")
	// nothing is stored (SRS-PRS-008)
	var n int
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid).Scan(&n); err != nil || n != 0 {
		t.Fatalf("transactions after parsing: %d %v", n, err)
	}
}

// US-026, US-037, D2-13, BR-019, BR-030, BR-031 through the HTTP API.
func TestParseEntry_UsesHistory(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Le Mineral", "pcs", 25000)
	w.record(t, "Makan & Minum", "2026-11-20", "Teh", "pcs", 10000)

	d := w.parse(t, w.member, "Le Mineral 26k")[0]
	if len(d.Items) != 1 || d.Items[0].PriceChange == nil || d.Items[0].PriceChange.Change != 1000 || d.Items[0].PriceChange.PreviousDate != "2026-11-12" {
		t.Fatalf("price change: %+v", d.Items)
	}
	if d.CategoryID == nil || *d.CategoryID != w.cats["Belanja Dapur"] {
		t.Fatalf("category from history: %v", d.CategoryID)
	}

	d = w.parse(t, w.member, "kangkung 10")[0]
	if *d.Items[0].Price != 10000 || d.Items[0].Notes[0].Code != "read_as_thousands" || len(d.Issues) != 0 {
		t.Fatalf("thousands: %+v", d)
	}
	// a new item takes the member's last used category (Makan & Minum, recorded last)
	if d.CategoryID == nil || *d.CategoryID != w.cats["Makan & Minum"] || d.Notes[0].Code != "category_last_used" {
		t.Fatalf("last used category: %v %+v", d.CategoryID, d.Notes)
	}

	ds := w.parse(t, w.member, "[29/11/26, 21.14.15] Ibu: jeruk 3k\ntomat 1k\n[30/11/26, 08.00.00] Ibu: kangkung 10k")
	if len(ds) != 2 || ds[0].TransactionDate != "2026-11-29" || ds[0].TotalAmount != 4000 || ds[1].TransactionDate != "2026-11-30" {
		t.Fatalf("whatsapp export: %+v", ds)
	}

	d = w.parse(t, w.member, "kopi 18k #b")[0]
	if len(d.Issues) != 1 || d.Issues[0].Code != "unknown_category" {
		t.Fatalf("issues: %+v", d.Issues)
	}
	d = w.parse(t, w.member, "martabak 35k besok")[0]
	if len(d.Issues) != 1 || d.Issues[0].Code != "future_date" {
		t.Fatalf("future date: %+v", d.Issues)
	}
	// the owner has recorded nothing and the item is new: no category to guess (BR-019 rule 4)
	d = w.parse(t, w.owner, "martabak 35k")[0]
	if len(d.Issues) != 1 || d.Issues[0].Code != "missing_category" {
		t.Fatalf("missing category: %+v", d.Issues)
	}
}

// SRS-TRX-018: transaction reads carry each item's price change (BR-031).
func TestLedgerReads_PriceChange(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Le Mineral", "pcs", 25000)
	w.record(t, "Belanja Dapur", "2026-11-20", "le mineral", "botol", 30000) // other unit: not compared
	id := w.record(t, "Belanja Dapur", "2026-11-28", "Le  Mineral", "pcs", 26000)
	type item struct {
		Name        string
		PriceChange *struct{ Change int64 } `json:"price_change"`
	}
	tx := decode[struct {
		Source string
		Items  []item
	}](t, w.e.req("GET", "/households/"+w.hid+"/transactions/"+id, w.member, nil, true))
	if tx.Source != "web" || tx.Items[0].PriceChange == nil || tx.Items[0].PriceChange.Change != 1000 {
		t.Fatalf("detail: %+v", tx)
	}
	list := decode[struct {
		Data []struct{ Items []item }
	}](t, w.e.req("GET", "/households/"+w.hid+"/transactions", w.member, nil, true))
	if len(list.Data) != 3 || list.Data[0].Items[0].PriceChange == nil || list.Data[1].Items[0].PriceChange != nil || list.Data[2].Items[0].PriceChange != nil {
		t.Fatalf("list: %+v", list.Data)
	}
}

func TestCapture_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("matrix", TestParseEntry_AuthorizationAndValidation)
	t.Run("history", TestParseEntry_UsesHistory)
	t.Run("duplicate", TestParseEntry_PossibleDuplicate_AC0269)
	t.Run("import matrix", TestImport_Authorization)
	t.Run("import csv", TestImport_CSVPreview)
	t.Run("import xlsx", TestImport_XLSXAndPaste)
	t.Run("import validation", TestImport_Validation)
	t.Run("confirm", TestImport_Confirm)
	t.Run("confirm matrix", TestImport_ConfirmAuthorization)
	t.Run("telegram matrix", TestTelegramLink_Authorization)
	t.Run("telegram flow", TestTelegramLink_Flow)
	t.Run("telegram unavailable", TestTelegramLink_Unavailable)
	t.Run("photo matrix", TestParsePhoto_Authorization)
	t.Run("photo reading", TestParsePhoto_US050)
	t.Run("photo off", TestParsePhoto_Off)
	for _, op := range []string{"parseEntry", "parseEntryPhoto", "startImport", "getImport", "previewImport", "confirmImport", "getTelegramLink", "createTelegramLinkCode", "unlinkTelegram", "updateTelegramLink"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
	contracttest.AssertAuthz(t, "capture", nil) // testing strategy §4
}

// AC-026-9, BR-021 possible_duplicate: the same expense already recorded that day (names
// ignoring case) gives a warning pointing to it; another total, another day, other names
// or a deleted transaction give none. Never blocking.
func TestParseEntry_PossibleDuplicate_AC0269(t *testing.T) {
	w := newWorld(t)
	id := w.record(t, "Makan & Minum", "2026-12-02", "Teh", "pcs", 10000)
	d := w.parse(t, w.member, "teh 10k")[0]
	if len(d.Warnings) != 1 || d.Warnings[0].Code != "possible_duplicate" || d.Warnings[0].Duplicate == nil ||
		d.Warnings[0].Duplicate.TransactionID != id || d.Warnings[0].Duplicate.Title != "Teh" || d.Warnings[0].Duplicate.TransactionDate != "2026-12-02" {
		t.Fatalf("duplicate warning %+v", d.Warnings)
	}
	if len(d.Issues) != 0 {
		t.Fatalf("a warning is not an issue: %+v", d.Issues)
	}
	for _, text := range []string{"teh 12k", "teh 10k kemarin", "kopi 10k", "teh 5k, gula 5k"} {
		if d := w.parse(t, w.member, text)[0]; len(d.Warnings) != 0 {
			t.Errorf("%q: %+v", text, d.Warnings)
		}
	}
	status(t, w.e.req("DELETE", "/households/"+w.hid+"/transactions/"+id, w.member, nil, false), 204, "")
	if d := w.parse(t, w.member, "teh 10k")[0]; len(d.Warnings) != 0 {
		t.Fatalf("deleted transaction still warns: %+v", d.Warnings)
	}
}
