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
	"sync"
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
	t        *testing.T
	h        *httptest.Server
	pool     *pgxpool.Pool
	tokens   *auth.Tokens
	mu       sync.Mutex
	recorded []ledger.TransactionRecorded
	led      *ledger.Module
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
	led := ledger.New(ledger.Deps{UoW: uow, Bus: bus, Clock: clk, Tokens: e.tokens, Members: house.Resolver(), Users: ident.Directory()})
	e.led = led
	bus.Subscribe(household.HouseholdCreated{}.EventName(), "ledger.SeedDefaultCategories", events.SyncInTx, led.SeedDefaultCategories())
	bus.Subscribe(ledger.TransactionRecorded{}.EventName(), "test.capture", events.AfterCommit, func(ctx context.Context, ev events.Event) error {
		if database.InTx(ctx) {
			t.Error("TransactionRecorded must be delivered after commit")
		}
		e.mu.Lock()
		e.recorded = append(e.recorded, ev.(ledger.TransactionRecorded))
		e.mu.Unlock()
		return nil
	})
	logOut := io.Discard
	if os.Getenv("TEST_LOG") != "" { // TEST_LOG=1 shows server logs, e.g. the cause of a 500
		logOut = os.Stderr
	}
	log := slog.New(slog.NewTextHandler(logOut, nil))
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

// send posts without a contract check and asserts the status (want 0 = any); used for
// bulk setup and concurrent calls.
func (e *env) send(t *testing.T, method, path, bearer string, body any, want int) int {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+bearer)
	rec := httptest.NewRecorder()
	e.h.Config.Handler.ServeHTTP(rec, req)
	if want != 0 && rec.Code != want {
		t.Errorf("%s %s = %d; want %d: %s", method, path, rec.Code, want, rec.Body.String())
	}
	return rec.Code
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
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger.categories WHERE household_id = $1 AND kind = 'expense'`, w.hid).Scan(&n); err != nil || n != 9 {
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
	ownerTx := decode[struct{ ID string }](t, e.do("POST", "/households/"+w.hid+"/transactions", w.ownerTok, quick(first, today()))).ID
	memberTx := func() string {
		return decode[struct{ ID string }](t, e.do("POST", "/households/"+w.hid+"/transactions", w.memberTok, quick(first, today()))).ID
	}
	ownCat := decode[struct{ ID string }](t, e.do("POST", base, w.ownerTok, map[string]any{"name": "Hobi"})).ID
	tx := func(id string) string { return "/households/" + w.hid + "/transactions/" + id }
	memberEdits, ownerEdits, memberDeletes, ownerDeletes := memberTx(), memberTx(), memberTx(), memberTx()
	tests := []struct {
		who, token, method, path string
		body                     any
		want                     int
		code                     string
	}{
		{"owner lists", w.ownerTok, "GET", base, nil, 200, ""},
		{"owner creates", w.ownerTok, "POST", base, map[string]any{"name": "Hewan"}, 201, ""},
		{"owner updates", w.ownerTok, "PATCH", base + "/" + ownCat, map[string]any{"name": "Hobi & Seni"}, 200, ""},
		{"owner records", w.ownerTok, "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 201, ""},
		{"owner lists transactions", w.ownerTok, "GET", "/households/" + w.hid + "/transactions", nil, 200, ""},
		{"owner reads a member's", w.ownerTok, "GET", tx(memberEdits), nil, 200, ""},
		{"owner gets suggestions", w.ownerTok, "GET", "/households/" + w.hid + "/item-suggestions?q=te", nil, 200, ""},
		{"member edits own (AC-011-1)", w.memberTok, "PATCH", tx(memberEdits), map[string]any{"version": 1, "notes": "x"}, 200, ""},
		{"owner edits a member's (SRS §4)", w.ownerTok, "PATCH", tx(ownerEdits), map[string]any{"version": 1, "notes": "x"}, 200, ""},
		{"member deletes own (AC-012-1)", w.memberTok, "DELETE", tx(memberDeletes), nil, 204, ""},
		{"owner deletes a member's (SRS §4)", w.ownerTok, "DELETE", tx(ownerDeletes), nil, 204, ""},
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
		{"owner archives", w.ownerTok, "DELETE", base + "/" + ownCat, nil, 204, ""},
		{"member records (SRS §4)", w.memberTok, "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 201, ""},
		{"non-member records", w.xTok, "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 404, "not_found"},
		{"anonymous records", "", "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 401, "unauthenticated"},
		{"member lists transactions", w.memberTok, "GET", "/households/" + w.hid + "/transactions", nil, 200, ""},
		{"non-member lists transactions", w.xTok, "GET", "/households/" + w.hid + "/transactions", nil, 404, "not_found"},
		{"anonymous lists transactions", "", "GET", "/households/" + w.hid + "/transactions", nil, 401, "unauthenticated"},
		{"member reads owner's", w.memberTok, "GET", "/households/" + w.hid + "/transactions/" + ownerTx, nil, 200, ""},
		{"non-creator member edits owner's (AC-011-3)", w.memberTok, "PATCH", "/households/" + w.hid + "/transactions/" + ownerTx, map[string]any{"version": 1, "notes": "x"}, 403, "forbidden"},
		{"non-creator member deletes owner's (AC-012-3)", w.memberTok, "DELETE", "/households/" + w.hid + "/transactions/" + ownerTx, nil, 403, "forbidden"},
		{"non-member reads", w.xTok, "GET", "/households/" + w.hid + "/transactions/" + ownerTx, nil, 404, "not_found"},
		{"non-member edits", w.xTok, "PATCH", "/households/" + w.hid + "/transactions/" + ownerTx, map[string]any{"version": 1}, 404, "not_found"},
		{"non-member deletes", w.xTok, "DELETE", "/households/" + w.hid + "/transactions/" + ownerTx, nil, 404, "not_found"},
		{"anonymous reads", "", "GET", "/households/" + w.hid + "/transactions/" + ownerTx, nil, 401, "unauthenticated"},
		{"anonymous edits", "", "PATCH", "/households/" + w.hid + "/transactions/" + ownerTx, map[string]any{"version": 1}, 401, "unauthenticated"},
		{"anonymous deletes", "", "DELETE", "/households/" + w.hid + "/transactions/" + ownerTx, nil, 401, "unauthenticated"},
		{"member gets suggestions", w.memberTok, "GET", "/households/" + w.hid + "/item-suggestions?q=te", nil, 200, ""},
		{"non-member gets suggestions", w.xTok, "GET", "/households/" + w.hid + "/item-suggestions", nil, 404, "not_found"},
		{"anonymous gets suggestions", "", "GET", "/households/" + w.hid + "/item-suggestions", nil, 401, "unauthenticated"},
		{"bad suggestion limit", w.memberTok, "GET", "/households/" + w.hid + "/item-suggestions?limit=11", nil, 422, "validation_failed"},
		{"unknown transaction", w.ownerTok, "GET", "/households/" + w.hid + "/transactions/" + unknown, nil, 404, "not_found"},
		{"malformed transaction id", w.ownerTok, "GET", "/households/" + w.hid + "/transactions/abc", nil, 404, "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := e.do(tt.method, tt.path, tt.token, tt.body)
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, tt.method, tt.path, tt.who, rec.Code)
		})
	}
	// Another household's category is not reachable through this household (BR-001).
	_, otherTok := e.user("Dede")
	other := decode[struct{ ID string }](t, e.do("POST", "/households", otherTok, map[string]any{"name": "Rumah Dede"})).ID
	foreign := decode[struct{ Data []category }](t, e.do("GET", "/households/"+other+"/categories", otherTok, nil)).Data[0].ID
	status(t, e.do("PATCH", base+"/"+foreign, w.ownerTok, map[string]any{"name": "Curian"}), 404, "not_found")
}

func today() string {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	return time.Now().In(jkt).Format(time.DateOnly)
}

func quick(categoryID, date string) map[string]any {
	return map[string]any{"category_id": categoryID, "transaction_date": date, "items": []any{map[string]any{"name": "Teh", "quantity": "1", "line_total": 10000}}}
}

type item struct {
	Name, Quantity, Unit string
	PriceBasis           string `json:"price_basis"`
	UnitPrice            int64  `json:"unit_price"`
	Subtotal             int64
	Position             int
}

type transaction struct {
	ID              string
	TotalAmount     int64  `json:"total_amount"`
	TransactionDate string `json:"transaction_date"`
	Items           []item
	Version         int
	CanModify       bool `json:"can_modify"`
	Category        struct{ ID, Name string }
	CreatedBy       struct {
		FullName string `json:"full_name"`
	} `json:"created_by"`
}

// US-009 and US-010 end to end (AC-009-1, 009-3, 010-1, 010-3, 010-4, 010-5),
// SRS-TRX-001..006, 012, 013, SRS-CAT-004, BR-001, BR-002.
func TestLedger_RecordTransaction(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/transactions"
	cats := decode[struct{ Data []category }](t, e.do("GET", "/households/"+w.hid+"/categories", w.ownerTok, nil)).Data
	makan, dapur := cats[0].ID, cats[1].ID

	rec := e.do("POST", base, w.ownerTok, quick(makan, today()))
	status(t, rec, 201, "")
	q := decode[transaction](t, rec)
	if q.TotalAmount != 10000 || len(q.Items) != 1 || q.Items[0].Unit != "pcs" || q.Items[0].PriceBasis != "total" || q.Category.Name != "Makan & Minum" ||
		q.CreatedBy.FullName != "Ani Lestari" || !q.CanModify || q.Version != 1 || q.TransactionDate != today() {
		t.Fatalf("quick = %+v (AC-009-1)", q)
	}
	if !strings.HasSuffix(rec.Header().Get("Location"), "/transactions/"+q.ID) {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}

	// AC-010-1 and AC-010-4: the receipt; a client total is ignored.
	receipt := map[string]any{
		"category_id": dapur, "transaction_date": today(), "description": "Belanja pasar", "total_amount": 1,
		"items": []any{
			map[string]any{"name": "Ayam", "quantity": "0.5", "unit": "kg", "line_total": 24000, "subtotal": 1},
			map[string]any{"name": "Telur", "quantity": "1", "unit": "kg", "unit_price": 28000},
			map[string]any{"name": "Teh", "quantity": "1", "unit": "pcs", "unit_price": 10000},
			map[string]any{"name": "Minyak", "quantity": "1", "unit": "liter", "unit_price": 18000},
		},
	}
	r2 := decode[transaction](t, e.do("POST", base, w.memberTok, receipt))
	if r2.TotalAmount != 80000 || len(r2.Items) != 4 || r2.Items[0].UnitPrice != 48000 || r2.Items[0].Subtotal != 24000 || r2.Items[0].Quantity != "0.5" || r2.Items[3].Position != 4 || !r2.CanModify {
		t.Fatalf("receipt = %+v", r2)
	}
	var total int64
	var count int
	var qty, createdBy, source, typ string
	if err := e.pool.QueryRow(context.Background(), `SELECT t.total_amount, t.item_count, i.quantity::text, t.created_by::text, t.source, t.type
		FROM ledger.transactions t JOIN ledger.transaction_items i ON i.transaction_id = t.id AND i.position = 1 WHERE t.id = $1`, r2.ID).
		Scan(&total, &count, &qty, &createdBy, &source, &typ); err != nil || total != 80000 || count != 4 || qty != "0.500" || source != "web" || typ != "expense" {
		t.Fatalf("row = %d %d %s %s %s, %v (SRS-TRX-012)", total, count, qty, source, typ, err)
	}

	// Validation (AC-009-3, AC-010-3, AC-010-5) and category rules.
	tomorrow := time.Now().Add(48 * time.Hour).Format(time.DateOnly)
	for name, body := range map[string]map[string]any{
		"future date": quick(makan, tomorrow),
		"no items":    {"category_id": makan, "transaction_date": today(), "items": []any{}},
		"bad item":    {"category_id": makan, "transaction_date": today(), "items": []any{map[string]any{"name": "Teh", "quantity": "0", "unit_price": -1}}},
		"both prices": {"category_id": makan, "transaction_date": today(), "items": []any{map[string]any{"name": "Teh", "quantity": "1", "unit_price": 1, "line_total": 1}}},
		"foreign cat": quick(ids.New().String(), today()),
	} {
		rec := e.do("POST", base, w.ownerTok, body)
		if rec.Code != 422 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	bad := e.do("POST", base, w.ownerTok, map[string]any{"category_id": makan, "transaction_date": tomorrow, "items": []any{map[string]any{"name": "Teh", "quantity": "0", "unit_price": -1}}}).Body.String()
	for _, want := range []string{`"field":"transaction_date","code":"date_in_future"`, `"field":"items[0].quantity","code":"must_be_positive"`, `"field":"items[0].unit_price","code":"out_of_range"`} {
		if !strings.Contains(bad, want) {
			t.Errorf("errors miss %s: %s", want, bad)
		}
	}
	status(t, e.do("DELETE", "/households/"+w.hid+"/categories/"+cats[6].ID, w.ownerTok, nil), 204, "")
	status(t, e.do("POST", base, w.ownerTok, quick(cats[6].ID, today())), 409, "category_archived") // SRS-CAT-004

	e.mu.Lock()
	n := len(e.recorded)
	last := e.recorded[n-1]
	e.mu.Unlock()
	if n != 2 || last.TotalAmount != 80000 || last.TransactionID.String() != r2.ID || last.Date.String() != today() {
		t.Fatalf("events = %d, last %+v (SRS-TRX-013)", n, last)
	}

	// The deferred trigger rejects a header whose total does not match its items.
	_, err := e.pool.Exec(context.Background(), `UPDATE ledger.transactions SET total_amount = total_amount + 1 WHERE id = $1`, r2.ID)
	if err != nil {
		t.Fatal(err) // the trigger is on items; header-only changes are the app's job
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE ledger.transaction_items SET name = name WHERE transaction_id = $1 AND position = 1`, r2.ID); err == nil || !strings.Contains(err.Error(), "totals mismatch") {
		t.Fatalf("trigger: %v", err)
	}

	// Amount limits (SRS-TRX-004, OQ-14): the largest allowed amounts are stored; a line
	// above them is out_of_range. A tiny quantity with the largest line total stores a
	// derived unit price of 10^12 (BR-002, informational; the old check made this a 500).
	item := func(q, price string, amount int64) map[string]any {
		return map[string]any{"name": "Barang", "quantity": q, price: amount}
	}
	tx := func(items ...any) map[string]any {
		return map[string]any{"category_id": makan, "transaction_date": today(), "items": items}
	}
	biggest := e.do("POST", base, w.ownerTok, tx(item("0.001", "line_total", 1_000_000_000), item("2", "unit_price", 500_000_000)))
	status(t, biggest, 201, "")
	if got := decode[struct {
		Total int64 `json:"total_amount"`
		Items []struct {
			UnitPrice int64 `json:"unit_price"`
		}
	}](t, biggest); got.Total != 2_000_000_000 || got.Items[0].UnitPrice != 1_000_000_000_000 {
		t.Fatalf("largest amounts stored as %+v", got)
	}
	over := e.do("POST", base, w.ownerTok, tx(item("2", "unit_price", 500_000_001)))
	status(t, over, 422, "validation_failed")
	if !strings.Contains(over.Body.String(), `"field":"items[0].unit_price","code":"out_of_range"`) {
		t.Errorf("subtotal above Rp1.000.000.000: %s", over.Body.String())
	}
	// 100 items at the largest subtotal: the largest possible total, Rp100.000.000.000.
	var many []any
	for range 100 {
		many = append(many, item("1", "line_total", 1_000_000_000))
	}
	most := e.do("POST", base, w.ownerTok, tx(many...))
	status(t, most, 201, "")
	if got := decode[struct {
		Total int64 `json:"total_amount"`
	}](t, most); got.Total != 100_000_000_000 {
		t.Fatalf("largest total %d", got.Total)
	}
}

type page struct {
	Data []transaction
	Meta struct {
		Page       int `json:"page"`
		PageSize   int `json:"page_size"`
		TotalItems int `json:"total_items"`
		TotalPages int `json:"total_pages"`
	}
	Summary struct {
		TotalAmount int64 `json:"total_amount"`
		Days        []struct {
			Date        string
			TotalAmount int64 `json:"total_amount"`
			Count       int
		}
		Months []struct {
			Period      string
			TotalAmount int64 `json:"total_amount"`
			Count       int
		}
	}
}

func entry(categoryID, date, name string, amount int, desc string) map[string]any {
	b := map[string]any{"category_id": categoryID, "transaction_date": date, "items": []any{map[string]any{"name": name, "quantity": "1", "line_total": amount}}}
	if desc != "" {
		b["description"] = desc
	}
	return b
}

// US-013 (AC-013-1..4), SRS-TRX-011: paging, filters, search, server totals.
func TestLedger_History(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/transactions"
	cats := decode[struct{ Data []category }](t, e.do("GET", "/households/"+w.hid+"/categories", w.ownerTok, nil)).Data
	makan, dapur := cats[0].ID, cats[1].ID
	// 45 transactions: 28 Oct .. 11 Dec 2026 is too far in the future, so use 2025 dates:
	// one per day from 2025-10-20, alternating categories; amounts 1000 × (n+1).
	start := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)
	var all int64
	for n := 0; n < 45; n++ {
		cat := makan
		if n%2 == 1 {
			cat = dapur
		}
		amount := 1000 * (n + 1)
		all += int64(amount)
		name := "Teh"
		if n == 10 {
			name = "Minyak goreng"
		}
		desc := ""
		if n == 20 {
			desc = "Belanja MINYAK curah"
		}
		e.send(t, "POST", base, w.memberTok, entry(cat, start.AddDate(0, 0, n).Format(time.DateOnly), name, amount, desc), 201)
	}
	// Two on the same day, to see day grouping.
	e.send(t, "POST", base, w.ownerTok, entry(makan, "2025-12-03", "Kopi", 500, ""), 201)
	all += 500

	p := decode[page](t, e.do("GET", base, w.memberTok, nil)) // AC-013-1
	if len(p.Data) != 20 || p.Meta.TotalItems != 46 || p.Meta.TotalPages != 3 || p.Summary.TotalAmount != all {
		t.Fatalf("first page: %d items, meta %+v, total %d", len(p.Data), p.Meta, p.Summary.TotalAmount)
	}
	if p.Data[0].TransactionDate != "2025-12-03" || p.Data[0].Items[0].Name != "Kopi" || p.Data[1].TransactionDate != "2025-12-03" {
		t.Fatalf("newest first, then created_at: %s %s", p.Data[0].TransactionDate, p.Data[1].TransactionDate)
	}
	if p.Summary.Days[0].Date != "2025-12-03" || p.Summary.Days[0].Count != 2 || p.Summary.Days[0].TotalAmount != 45000+500 {
		t.Fatalf("day totals: %+v", p.Summary.Days[0])
	}
	if len(p.Summary.Months) != 1 || p.Summary.Months[0].Period != "2025-11" && p.Summary.Months[0].Period != "2025-12" {
		t.Logf("months on page 1: %+v", p.Summary.Months)
	}
	p3 := decode[page](t, e.do("GET", base+"?page=3", w.memberTok, nil))
	if len(p3.Data) != 6 || p3.Data[5].TransactionDate != "2025-10-20" {
		t.Fatalf("last page: %d, last %s", len(p3.Data), p3.Data[len(p3.Data)-1].TransactionDate)
	}

	// AC-013-2: Nov 2025 + Belanja Dapur.
	nov := decode[page](t, e.do("GET", base+"?from=2025-11-01&to=2025-11-30&category_id="+dapur+"&page_size=100", w.memberTok, nil))
	var novSum int64
	for _, x := range nov.Data {
		if x.Category.ID != dapur || x.TransactionDate < "2025-11-01" || x.TransactionDate > "2025-11-30" {
			t.Fatalf("out of filter: %+v", x)
		}
		novSum += x.TotalAmount
	}
	if nov.Meta.TotalItems != 15 || nov.Summary.TotalAmount != novSum || len(nov.Summary.Months) != 1 || nov.Summary.Months[0].Count != 15 {
		t.Fatalf("Nov dapur: %d items, total %d vs %d, months %+v", nov.Meta.TotalItems, nov.Summary.TotalAmount, novSum, nov.Summary.Months)
	}

	// AC-013-3: search item name and description, case-insensitive; wildcards are literal.
	found := decode[page](t, e.do("GET", base+"?q=minyak", w.memberTok, nil))
	if found.Meta.TotalItems != 2 {
		t.Fatalf("q=minyak found %d", found.Meta.TotalItems)
	}
	if none := decode[page](t, e.do("GET", base+"?q=%25", w.memberTok, nil)); none.Meta.TotalItems != 0 || len(none.Summary.Days) != 0 {
		t.Fatalf("q=%% must match a literal percent sign only: %d", none.Meta.TotalItems)
	}

	// AC-013-4: 28 Oct – 3 Nov across two months, grouped by month then day, range total.
	r := decode[page](t, e.do("GET", base+"?from=2025-10-28&to=2025-11-03", w.memberTok, nil))
	if r.Meta.TotalItems != 7 || len(r.Summary.Months) != 2 || r.Summary.Months[0].Period != "2025-11" || r.Summary.Months[0].Count != 3 || r.Summary.Months[1].Count != 4 || len(r.Summary.Days) != 7 {
		t.Fatalf("range: %d items, months %+v, days %d", r.Meta.TotalItems, r.Summary.Months, len(r.Summary.Days))
	}
	var rSum int64
	for _, x := range r.Data {
		rSum += x.TotalAmount
	}
	if r.Summary.TotalAmount != rSum {
		t.Fatalf("range total %d vs %d", r.Summary.TotalAmount, rSum)
	}

	status(t, e.do("GET", base+"?from=2025-11-04&to=2025-11-03", w.memberTok, nil), 422, "validation_failed")
	status(t, e.do("GET", base+"?page_size=101", w.memberTok, nil), 422, "validation_failed")
	if empty := decode[page](t, e.do("GET", base+"?from=2000-01-01&to=2000-01-02", w.memberTok, nil)); len(empty.Data) != 0 || empty.Meta.TotalPages != 0 {
		t.Fatalf("empty = %+v", empty.Meta)
	}
}

// US-011, US-012: get, edit with optimistic concurrency, delete; SRS-TRX-007..010.
func TestLedger_EditDelete(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid+"/transactions"
	cats := decode[struct{ Data []category }](t, e.do("GET", "/households/"+w.hid+"/categories", w.ownerTok, nil)).Data
	created := decode[transaction](t, e.do("POST", base, w.memberTok, entry(cats[0].ID, today(), "Teh", 10000, "")))
	path := base + "/" + created.ID

	got := e.do("GET", path, w.ownerTok, nil)
	status(t, got, 200, "")
	if g := decode[transaction](t, got); g.ID != created.ID || !g.CanModify || g.Version != 1 {
		t.Fatalf("get = %+v", g)
	}
	// AC-011-1: the creator changes the price; total recalculated; version 2.
	upd := e.do("PATCH", path, w.memberTok, map[string]any{"version": 1, "items": []any{map[string]any{"name": "Teh", "quantity": "2", "unit_price": 6000}}, "description": "Teh sore"})
	status(t, upd, 200, "")
	if u := decode[transaction](t, upd); u.TotalAmount != 12000 || u.Version != 2 || len(u.Items) != 1 || u.Items[0].PriceBasis != "unit" {
		t.Fatalf("updated = %+v", u)
	}
	status(t, e.do("PATCH", path, w.ownerTok, map[string]any{"version": 1, "description": "x"}), 409, "version_conflict") // AC-011-2
	status(t, e.do("PATCH", path, w.ownerTok, map[string]any{"description": "x"}), 422, "validation_failed")
	status(t, e.do("PATCH", path, w.ownerTok, map[string]any{"version": 2, "items": []any{}}), 422, "validation_failed")

	// Two owners' edits race on version 2: exactly one wins.
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, tok := range []string{w.ownerTok, w.memberTok} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = e.send(t, "PATCH", path, tok, map[string]any{"version": 2, "notes": "balapan"}, 0)
		}()
	}
	wg.Wait()
	if (codes[0] != 200 || codes[1] != 409) && (codes[0] != 409 || codes[1] != 200) {
		t.Fatalf("concurrent edits = %v; want one 200 and one 409", codes)
	}
	var items int
	var total int64
	if err := e.pool.QueryRow(context.Background(), `SELECT t.total_amount, (SELECT count(*) FROM ledger.transaction_items i WHERE i.transaction_id = t.id) FROM ledger.transactions t WHERE t.id = $1`, created.ID).Scan(&total, &items); err != nil || total != 12000 || items != 1 {
		t.Fatalf("after edits: total %d items %d, %v", total, items, err)
	}

	// AC-012-1, AC-012-2: delete; row kept with deleted_at/deleted_by; gone from reads.
	status(t, e.do("DELETE", path, w.ownerTok, nil), 204, "")
	status(t, e.do("GET", path, w.ownerTok, nil), 404, "not_found")
	status(t, e.do("DELETE", path, w.ownerTok, nil), 404, "not_found")
	var deletedBy *string
	if err := e.pool.QueryRow(context.Background(), `SELECT deleted_by::text FROM ledger.transactions WHERE id = $1 AND deleted_at IS NOT NULL`, created.ID).Scan(&deletedBy); err != nil || deletedBy == nil {
		t.Fatalf("soft delete: %v, %v", deletedBy, err)
	}
	if p := decode[page](t, e.do("GET", base, w.ownerTok, nil)); p.Meta.TotalItems != 0 {
		t.Fatalf("deleted still listed: %d", p.Meta.TotalItems)
	}
}

// AC-009-5, SRS-TRX-014 through HTTP and PostgreSQL.
func TestLedger_Suggestions(t *testing.T) {
	w := newWorld(t)
	e, base := w.e, "/households/"+w.hid
	cats := decode[struct{ Data []category }](t, e.do("GET", base+"/categories", w.ownerTok, nil)).Data
	makan, dapur := cats[0].ID, cats[1].ID
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	day := func(n int) string { return time.Now().In(jkt).AddDate(0, 0, -n).Format(time.DateOnly) }
	e.send(t, "POST", base+"/transactions", w.ownerTok, entry(dapur, day(3), "Telur", 28000, ""), 201)
	e.send(t, "POST", base+"/transactions", w.memberTok, entry(dapur, day(2), "telur", 28000, ""), 201)
	e.send(t, "POST", base+"/transactions", w.ownerTok, entry(makan, day(1), "Teh", 10000, ""), 201)
	e.send(t, "POST", base+"/transactions", w.ownerTok, entry(makan, day(200), "Teh lama", 5000, ""), 201)
	gone := decode[transaction](t, e.do("POST", base+"/transactions", w.ownerTok, entry(makan, day(1), "Tempe", 7000, "")))
	status(t, e.do("DELETE", base+"/transactions/"+gone.ID, w.ownerTok, nil), 204, "")

	rec := e.do("GET", base+"/item-suggestions?q=te", w.memberTok, nil)
	status(t, rec, 200, "")
	var got struct {
		Data []struct {
			Name             string
			TimesUsed        int `json:"times_used"`
			Category         *struct{ Name string }
			CommonLineTotals []int64 `json:"common_line_totals"`
		}
		CommonLineTotals []int64 `json:"common_line_totals"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 2 || got.Data[0].Name != "telur" || got.Data[0].TimesUsed != 2 || got.Data[0].Category == nil || got.Data[0].Category.Name != "Belanja Dapur" || got.Data[0].CommonLineTotals[0] != 28000 || got.Data[1].Name != "Teh" {
		t.Fatalf("suggestions = %+v (deleted and >180-day items excluded)", got.Data)
	}
	if len(got.CommonLineTotals) != 2 || got.CommonLineTotals[0] != 28000 {
		t.Fatalf("household common = %v", got.CommonLineTotals)
	}
}

func TestLedger_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("defaults", TestLedger_DefaultCategories)
	t.Run("categories", TestLedger_Categories)
	t.Run("matrix", TestLedger_AuthorizationMatrix)
	t.Run("record", TestLedger_RecordTransaction)
	t.Run("history", TestLedger_History)
	t.Run("edit", TestLedger_EditDelete)
	t.Run("suggestions", TestLedger_Suggestions)
	t.Run("income", TestLedger_Income)
	for _, op := range []string{"listCategories", "createCategory", "updateCategory", "archiveCategory", "recordTransaction",
		"listTransactions", "getTransaction", "updateTransaction", "deleteTransaction", "listItemSuggestions", "recordIncome"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
	// testing strategy §4: creator vs non-creator for transaction changes (SRS §4).
	contracttest.AssertAuthz(t, "ledger", map[string][]string{
		"updateTransaction": {contracttest.NonCreator}, "deleteTransaction": {contracttest.NonCreator},
	})
}
