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
		{"member records (SRS §4)", w.memberTok, "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 201, ""},
		{"non-member records", w.xTok, "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 404, "not_found"},
		{"anonymous records", "", "POST", "/households/" + w.hid + "/transactions", quick(first, today()), 401, "unauthenticated"},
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
}

func TestLedger_ContractCoverage(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; the subtests that cover the operations skip too")
	}
	t.Run("defaults", TestLedger_DefaultCategories)
	t.Run("categories", TestLedger_Categories)
	t.Run("matrix", TestLedger_AuthorizationMatrix)
	t.Run("record", TestLedger_RecordTransaction)
	for _, op := range []string{"listCategories", "createCategory", "updateCategory", "archiveCategory", "recordTransaction"} {
		if !contracttest.Covered(op) {
			t.Errorf("operation %s has no contract-checked response", op)
		}
	}
}
