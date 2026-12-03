package capture_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/platform/contracttest"
)

type resultResp struct {
	RowCount         int    `json:"row_count"`
	SkippedRowCount  int    `json:"skipped_row_count"`
	TransactionCount int    `json:"transaction_count"`
	TotalAmount      int64  `json:"total_amount"`
	DateFrom         string `json:"date_from"`
	DateTo           string `json:"date_to"`
	ConfirmedAt      string `json:"confirmed_at"`
}

// confirm posts confirmImport with an Idempotency-Key header.
func (w world) confirm(t *testing.T, token, id, key string, body map[string]any) (int, string) {
	t.Helper()
	return w.confirmCheck(t, token, id, key, body, true)
}

// confirmCheck skips the contract check when check is false (an injected 500).
func (w world) confirmCheck(t *testing.T, token, id, key string, body map[string]any, check bool) (int, string) {
	t.Helper()
	path := "/households/" + w.hid + "/imports/" + id + "/confirm"
	raw := []byte(mustJSON(t, body))
	r := newJSONRequest("POST", path, token, raw)
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	rec := serve(w.e, r)
	if check {
		contracttest.Check(t, r, raw, rec)
	}
	return rec.Code, rec.Body.String()
}

func (w world) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := w.e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// US-034, SRS-IMP-006..008, BR-024: fix, skip, join, confirm once, warn on re-import.
func TestImport_Confirm(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Gula", "kg", 14000)
	im := w.start(t, w.member, "text/csv", []byte(csvBelanja))
	if im.Duplicate != nil {
		t.Fatalf("first import is not a duplicate: %+v", im.Duplicate)
	}
	m := mappingOf(im)
	// fix Bakso's price, skip the plastic bag, join Bakso (1 Dec) … dates differ → 422
	body := map[string]any{"mapping": m, "joins": [][]int{{2, 4}}}
	status(t, w.e.req("POST", "/households/"+w.hid+"/imports/"+im.ID+"/preview", w.member, body, true), 422, "validation_failed")
	body = map[string]any{
		"mapping": m,
		"fixes":   []any{map[string]any{"row": 4, "column": "unit_price", "value": "25.000"}},
		"skip":    []int{5},
	}
	p := w.preview(t, w.member, im.ID, body)
	if p.TransactionCount != 2 || p.SkippedRowCount != 1 || p.TotalAmount != 117000+25000 {
		t.Fatalf("preview %+v", p)
	}
	key := ids.New().String()
	code, out := w.confirm(t, w.member, im.ID, key, body)
	if code != 201 {
		t.Fatalf("confirm %d %s", code, out)
	}
	res := decodeStr[resultResp](t, out)
	if res.RowCount != 3 || res.SkippedRowCount != 1 || res.TransactionCount != 2 || res.TotalAmount != 142000 || res.DateFrom != "2026-11-30" || res.DateTo != "2026-12-01" {
		t.Fatalf("result %+v", res)
	}
	// recorded through the ledger: source web, by the member, with the server's amounts
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1 AND source = 'web' AND description = 'Toko Ani' AND total_amount = 117000`, w.hid); n != 1 {
		t.Fatalf("Toko Ani transaction: %d", n)
	}
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid); n != 3 {
		t.Fatalf("transactions: %d", n)
	}
	// the upload is gone (SRS-IMP-011), only the summary stays
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+im.ID, w.member, nil, true), 404, "not_found")
	if n := w.count(t, `SELECT count(*) FROM capture.import_records WHERE household_id = $1`, w.hid); n != 1 {
		t.Fatalf("records: %d", n)
	}
	// the same key returns the first result and records nothing (BR-024)
	code, again := w.confirm(t, w.member, im.ID, key, body)
	if code != 201 || again != out {
		t.Fatalf("repeat %d %s", code, again)
	}
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid); n != 3 {
		t.Fatalf("transactions after repeat: %d", n)
	}
	// another key on the confirmed import: it is gone
	if code, _ := w.confirm(t, w.member, im.ID, ids.New().String(), body); code != 404 {
		t.Fatalf("second confirmation: %d", code)
	}
	// the same content again: duplicate warning with the earlier summary (SRS-IMP-008),
	// for any member of the household
	again2 := w.start(t, w.owner, "text/csv", []byte(csvBelanja))
	if again2.Duplicate == nil || again2.Duplicate.RowCount != 3 || again2.Duplicate.ConfirmedAt == "" {
		t.Fatalf("duplicate warning: %+v", again2.Duplicate)
	}
	got := decode[importResp](t, w.e.req("GET", "/households/"+w.hid+"/imports/"+again2.ID, w.owner, nil, true))
	pv := decode[struct{ Import importResp }](t, w.e.req("POST", "/households/"+w.hid+"/imports/"+again2.ID+"/preview", w.owner, map[string]any{"mapping": m}, true))
	if got.Duplicate == nil || pv.Import.Duplicate == nil {
		t.Fatal("duplicate on get and preview")
	}
	// other content: no warning
	if other := w.start(t, w.owner, "text/plain", []byte("teh\t5000\n")); other.Duplicate != nil {
		t.Fatalf("other content: %+v", other.Duplicate)
	}
}

// SRS-DRF-002 and the request rules of confirmImport.
func TestImport_ConfirmRejects(t *testing.T) {
	w := newWorld(t)
	im := w.start(t, w.member, "text/csv", []byte(csvBelanja)) // the member has no category yet
	m := mappingOf(im)
	for _, c := range []struct {
		name, key string
		body      map[string]any
		want      int
		code      string
	}{
		{"no key", "", map[string]any{"mapping": m}, 422, `"field":"Idempotency-Key","code":"required"`},
		{"bad key", "abc", map[string]any{"mapping": m}, 422, `"code":"invalid_format"`},
		{"blocking issues", ids.New().String(), map[string]any{"mapping": m}, 422, `"field":"groups","code":"has_issues"`},
		{"all skipped", ids.New().String(), map[string]any{"mapping": m, "skip": []int{2, 3, 4, 5}}, 422, `"code":"no_rows"`},
		{"unknown row", ids.New().String(), map[string]any{"mapping": m, "skip": []int{99}}, 422, `"code":"unknown_row"`},
		{"fix column", ids.New().String(), map[string]any{"mapping": m, "fixes": []any{map[string]any{"row": 2, "column": "text", "value": "x"}}}, 422, `"field":"fixes"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out := w.confirm(t, w.member, im.ID, c.key, c.body)
			if code != c.want || !strings.Contains(out, c.code) {
				t.Fatalf("%d %s; want %d %s", code, out, c.want, c.code)
			}
		})
	}
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid); n != 0 {
		t.Fatalf("recorded %d", n)
	}
	// categories set by fixes clear the issue
	fix := []any{}
	for _, r := range []int{2, 3, 4, 5} {
		fix = append(fix, map[string]any{"row": r, "column": "category", "value": "Belanja Dapur"})
	}
	if code, out := w.confirm(t, w.member, im.ID, ids.New().String(), map[string]any{"mapping": m, "fixes": fix}); code != 201 {
		t.Fatalf("with categories: %d %s", code, out)
	}
}

// SRS-IMP-007: one database transaction. A failure after the ledger wrote leaves no
// transaction and keeps the import.
func TestImport_ConfirmAllOrNothing(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Gula", "kg", 14000)
	im := w.start(t, w.member, "text/csv", []byte(csvBelanja))
	ctx := context.Background()
	for _, sql := range []string{
		`CREATE FUNCTION capture.fail_record() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected'; END $$`,
		`CREATE TRIGGER fail_record BEFORE INSERT ON capture.import_records FOR EACH ROW EXECUTE FUNCTION capture.fail_record()`,
	} {
		if _, err := w.e.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	code, _ := w.confirmCheck(t, w.member, im.ID, ids.New().String(), map[string]any{"mapping": mappingOf(im)}, false)
	if code != 500 {
		t.Fatalf("injected failure: %d", code)
	}
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid); n != 1 {
		t.Fatalf("transactions after a failed confirm: %d (only the earlier one)", n)
	}
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+im.ID, w.member, nil, true), 200, "")
	if _, err := w.e.pool.Exec(ctx, `DROP TRIGGER fail_record ON capture.import_records`); err != nil {
		t.Fatal(err)
	}
	if code, out := w.confirm(t, w.member, im.ID, ids.New().String(), map[string]any{"mapping": mappingOf(im)}); code != 201 {
		t.Fatalf("after the failure: %d %s", code, out)
	}
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid); n != 4 {
		t.Fatalf("transactions: %d", n)
	}
}

// SRS MVP 2 §4 for confirmImport.
func TestImport_ConfirmAuthorization(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Gula", "kg", 14000)
	mine := w.start(t, w.member, "text/plain", []byte("Nama\tHarga\tKategori\nteh\t5000\tMakan & Minum\n"))
	owners := w.start(t, w.owner, "text/plain", []byte("Nama\tHarga\tKategori\nkopi\t7000\tMakan & Minum\n"))
	body := map[string]any{"mapping": mappingOf(mine)}
	for _, tt := range []struct {
		who, token, id string
		want           int
	}{
		{"non-member confirms", w.stranger, mine.ID, 404},
		{"anonymous confirms", "", mine.ID, 401},
		{"another member's import", w.owner, mine.ID, 404},
		{"member confirms own", w.member, mine.ID, 201},
		{"owner confirms own", w.owner, owners.ID, 201},
	} {
		t.Run(tt.who, func(t *testing.T) {
			path := "/households/" + w.hid + "/imports/" + tt.id + "/confirm"
			code, out := w.confirm(t, tt.token, tt.id, ids.New().String(), body)
			if code != tt.want {
				t.Fatalf("%d %s", code, out)
			}
			contracttest.Row(t, "POST", path, tt.who, code)
		})
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func newJSONRequest(method, path, bearer string, body []byte) *http.Request {
	r := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	return r
}

func serve(e *env, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.h.Config.Handler.ServeHTTP(rec, r)
	return rec
}

func decodeStr[T any](t *testing.T, s string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// Testing strategy §5: two confirmations at once record once. With different keys the
// import's row lock makes the second find the import gone (404); with the same key both
// get the first result.
func TestImport_ConfirmConcurrent(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Gula", "kg", 14000)
	for _, sameKey := range []bool{false, true} {
		im := w.start(t, w.member, "text/csv", []byte(csvBelanja))
		body := map[string]any{"mapping": mappingOf(im)}
		key := ids.New().String()
		codes := make(chan int, 2)
		for range 2 {
			k := key
			if !sameKey {
				k = ids.New().String()
			}
			go func() {
				code, _ := w.confirmCheck(t, w.member, im.ID, k, body, false)
				codes <- code
			}()
		}
		a, b := <-codes, <-codes
		if sameKey && (a != 201 || b != 201) || !sameKey && a+b != 201+404 {
			t.Fatalf("same key %v: %d %d", sameKey, a, b)
		}
	}
	// 1 earlier + 2 confirmed imports × 3 transactions
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid); n != 7 {
		t.Fatalf("transactions: %d", n)
	}
}
