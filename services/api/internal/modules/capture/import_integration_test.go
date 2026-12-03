package capture_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/platform/contracttest"
)

const xlsxType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// raw sends a non-JSON body (startImport takes the file or text as the body).
func (e *env) raw(method, path, bearer, contentType string, body []byte, check bool) *httptest.ResponseRecorder {
	e.t.Helper()
	r := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(body))
	r.Header.Set("Content-Type", contentType)
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	e.h.Config.Handler.ServeHTTP(rec, r)
	if check {
		contracttest.Check(e.t, r, body, rec)
	}
	return rec
}

type importResp struct {
	ID             string
	Kind           string
	Sheets         []string
	Sheet          int
	HeaderRow      *int `json:"header_row"`
	MappingGuessed bool `json:"mapping_guessed"`
	DataRows       int  `json:"data_rows"`
	Columns        []struct {
		Index    int
		Letter   string
		Header   *string
		Samples  []string
		Proposed *string
	}
	ExpiresAt string      `json:"expires_at"`
	Duplicate *resultResp `json:"duplicate"`
}

type previewResp struct {
	RowCount         int   `json:"row_count"`
	SkippedRowCount  int   `json:"skipped_row_count"`
	TransactionCount int   `json:"transaction_count"`
	TotalAmount      int64 `json:"total_amount"`
	IssueRowCount    int   `json:"issue_row_count"`
	Groups           []struct {
		Rows     []int
		ItemRows []int `json:"item_rows"`
		Draft    draft
	}
}

func (w world) start(t *testing.T, token, contentType string, body []byte) importResp {
	t.Helper()
	rec := w.e.raw("POST", "/households/"+w.hid+"/imports", token, contentType, body, true)
	status(t, rec, 201, "")
	return decode[importResp](t, rec)
}

func (w world) preview(t *testing.T, token, id string, body map[string]any) previewResp {
	t.Helper()
	rec := w.e.req("POST", "/households/"+w.hid+"/imports/"+id+"/preview", token, body, true)
	status(t, rec, 200, "")
	return decode[previewResp](t, rec)
}

func mappingOf(r importResp) []any {
	out := make([]any, len(r.Columns))
	for i, c := range r.Columns {
		if c.Proposed != nil {
			out[i] = *c.Proposed
		}
	}
	return out
}

const csvBelanja = "Tanggal;Nama barang;Jumlah;Satuan;Harga;Toko\n" +
	"30/11/2026;Beras;5;kg;15.000;Toko Ani\n" +
	"30/11/2026;Telur;1,5;kg;28.000;Toko Ani\n" +
	"01/12/2026;Bakso;1;porsi;20.000;\n" +
	";Kantong plastik;1;pcs;500;\n"

// SRS MVP 2 §4: any member starts an import; only its creator reads or previews it.
func TestImport_Authorization(t *testing.T) {
	w := newWorld(t)
	base := "/households/" + w.hid + "/imports"
	for _, tt := range []struct {
		who, token string
		want       int
		code       string
	}{
		{"owner starts", w.owner, 201, ""},
		{"member starts", w.member, 201, ""},
		{"non-member starts", w.stranger, 404, "not_found"},
		{"anonymous starts", "", 401, "unauthenticated"},
	} {
		t.Run(tt.who, func(t *testing.T) {
			rec := w.e.raw("POST", base, tt.token, "text/csv", []byte(csvBelanja), true)
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, "POST", base, tt.who, rec.Code)
		})
	}
	mine := w.start(t, w.member, "text/csv", []byte(csvBelanja))
	owners := w.start(t, w.owner, "text/csv", []byte(csvBelanja))
	body := map[string]any{"mapping": mappingOf(mine)}
	for _, tt := range []struct {
		who, token, id string
		want           int
	}{
		{"member reads own", w.member, mine.ID, 200},
		{"owner reads own", w.owner, owners.ID, 200},
		{"another member's import", w.owner, mine.ID, 404},
		{"non-member reads", w.stranger, mine.ID, 404},
		{"anonymous reads", "", mine.ID, 401},
	} {
		t.Run(tt.who, func(t *testing.T) {
			path := base + "/" + tt.id
			rec := w.e.req("GET", path, tt.token, nil, true)
			status(t, rec, tt.want, "")
			contracttest.Row(t, "GET", path, tt.who, rec.Code)
			rec = w.e.req("POST", path+"/preview", tt.token, body, true)
			status(t, rec, tt.want, "")
			contracttest.Row(t, "POST", path+"/preview", tt.who, rec.Code)
		})
	}
	status(t, w.e.req("GET", base+"/not-a-uuid", w.member, nil, false), 404, "not_found")
	status(t, w.e.req("POST", "/households/"+w.hid+"/imports/00000000-0000-0000-0000-000000000000/preview", w.member, body, true), 404, "not_found")

	// nothing is recorded by start or preview (SRS-IMP-005)
	var n int
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid).Scan(&n); err != nil || n != 0 {
		t.Fatalf("transactions after import preview: %d %v", n, err)
	}
}

// US-032: CSV → proposed mapping → preview grouped per BR-023 with row numbers.
func TestImport_CSVPreview(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Gula", "kg", 14000) // last used category (BR-019 rule 3)
	im := w.start(t, w.member, "text/csv; charset=utf-8", []byte("\xEF\xBB\xBF"+csvBelanja))
	if im.Kind != "csv" || im.HeaderRow == nil || *im.HeaderRow != 1 || im.DataRows != 4 || len(im.Columns) != 6 || im.MappingGuessed || len(im.Sheets) != 0 {
		t.Fatalf("import %+v", im)
	}
	if c := im.Columns[4]; c.Letter != "E" || *c.Header != "Harga" || *c.Proposed != "unit_price" || strings.Join(c.Samples, ",") != "15.000,28.000,20.000" {
		t.Fatalf("column %+v", c)
	}
	if exp, _ := time.Parse(time.RFC3339, im.ExpiresAt); !exp.Equal(fixed{}.Now().Add(24 * time.Hour)) {
		t.Fatalf("expires at %s (SRS-IMP-011)", im.ExpiresAt)
	}
	p := w.preview(t, w.member, im.ID, map[string]any{"mapping": mappingOf(im), "default_date": "2026-11-28"})
	if p.RowCount != 4 || p.TransactionCount != 3 || p.TotalAmount != 75000+42000+20000+500 || p.IssueRowCount != 0 {
		t.Fatalf("preview %+v", p)
	}
	got := []string{}
	for _, g := range p.Groups {
		got = append(got, fmt.Sprintf("%s %v %d", g.Draft.TransactionDate, g.Rows, g.Draft.TotalAmount))
	}
	if strings.Join(got, " | ") != "2026-12-01 [4] 20000 | 2026-11-30 [2 3] 117000 | 2026-11-28 [5] 500" {
		t.Fatalf("groups %q", got)
	}
	if d := p.Groups[1].Draft; d.Items[1].Quantity != "1.5" || *d.Items[1].Subtotal != 42000 {
		t.Fatalf("telur %+v", d.Items[1])
	}
	// the user changes the mapping: Toko ignored → every row is its own transaction
	m := mappingOf(im)
	m[5] = "skip"
	if p := w.preview(t, w.member, im.ID, map[string]any{"mapping": m}); p.TransactionCount != 4 || p.Groups[3].Draft.TransactionDate != "2026-11-30" {
		t.Fatalf("store skipped: %+v", p)
	}
}

// US-033: an XLSX with two sheets (the fixture of the reader tests) and a pasted range.
func TestImport_XLSXAndPaste(t *testing.T) {
	w := newWorld(t)
	w.record(t, "Belanja Dapur", "2026-11-12", "Gula", "kg", 14000)
	data, err := os.ReadFile(filepath.Join("internal", "adapters", "xlsx", "testdata", "google-sheets.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	im := w.start(t, w.member, xlsxType, data)
	if im.Kind != "xlsx" || strings.Join(im.Sheets, ",") != "Belanja,Rekap" || im.Sheet != 0 || im.DataRows != 4 {
		t.Fatalf("xlsx %+v", im)
	}
	p := w.preview(t, w.member, im.ID, map[string]any{"mapping": mappingOf(im)})
	// 30 Nov and 2 Dec are both Toko Ani but on different dates: four transactions
	if p.TransactionCount != 4 || p.Groups[0].Draft.TransactionDate != "2026-12-03" || p.IssueRowCount != 1 {
		t.Fatalf("xlsx preview %+v", p)
	}
	// 3 Dec is after today (2 Dec) and its total is #N/A
	var codes []string
	for _, is := range p.Groups[0].Draft.Issues {
		codes = append(codes, is.Code)
	}
	if strings.Join(codes, ",") != "future_date,unparsed_line" || *p.Groups[0].Draft.Items[0].Subtotal != 4500 {
		t.Fatalf("sabun issues %v", codes)
	}
	sheet := decode[importResp](t, w.e.req("GET", "/households/"+w.hid+"/imports/"+im.ID+"?sheet=1", w.member, nil, true))
	if sheet.Sheet != 1 || sheet.DataRows != 1 || sheet.Columns[0].Samples[0] != "Total" {
		t.Fatalf("second sheet %+v", sheet)
	}
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+im.ID+"?sheet=2", w.member, nil, true), 422, "validation_failed")
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+im.ID+"?sheet=x", w.member, nil, true), 422, "validation_failed")

	paste := w.start(t, w.member, "text/plain", []byte("Nama\tJumlah\tHarga\nTelur\t1,5\t28000\nTeh\t2\t5000\n"))
	if paste.Kind != "paste" || paste.DataRows != 2 {
		t.Fatalf("paste %+v", paste)
	}
	if p := w.preview(t, w.member, paste.ID, map[string]any{"mapping": mappingOf(paste)}); p.TransactionCount != 2 || p.TotalAmount != 52000 {
		t.Fatalf("paste preview %+v", p)
	}
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+paste.ID+"?sheet=1", w.member, nil, true), 422, "validation_failed")
}

// BR-030 rule 3: a pasted WhatsApp export is one group per message, no mapping.
func TestImport_WhatsApp(t *testing.T) {
	w := newWorld(t)
	im := w.start(t, w.member, "text/plain; charset=utf-8", []byte("[29/11/26, 21.14.15] Ibu: jeruk 3k\ntomat 1k\n[30/11/26, 08.00.00] Ibu: kangkung 10k"))
	if im.Kind != "whatsapp" || im.DataRows != 2 || len(im.Columns) != 0 || im.HeaderRow != nil {
		t.Fatalf("whatsapp %+v", im)
	}
	p := w.preview(t, w.member, im.ID, map[string]any{})
	if p.TransactionCount != 2 || p.Groups[0].Draft.TransactionDate != "2026-11-30" || p.TotalAmount != 14000 || p.Groups[1].Rows[0] != 1 {
		t.Fatalf("whatsapp preview %+v", p)
	}
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+im.ID+"?sheet=1", w.member, nil, true), 422, "validation_failed")
}

// SRS-IMP-002..004, 009: rejected sources and requests, each naming the field and code.
func TestImport_Validation(t *testing.T) {
	w := newWorld(t)
	base := "/households/" + w.hid + "/imports"
	var many strings.Builder
	many.WriteString("Nama,Harga\n")
	for i := 0; i < 1001; i++ {
		many.WriteString("teh,5000\n")
	}
	for _, tt := range []struct {
		name, ctype string
		body        []byte
		code        string
	}{
		{"empty", "text/csv", []byte("  \n"), `"code":"required"`},
		{"too large", "text/csv", bytes.Repeat([]byte("a,b\n"), 1<<18+1), `"code":"too_large"`},
		{"too many rows", "text/csv", []byte(many.String()), `"code":"too_many_rows"`},
		{"too many columns", "text/csv", []byte(strings.Repeat("a,", 30) + "a\n"), `"code":"too_many_columns"`},
		{"latin-1", "text/csv", []byte("Nama,Harga\nkop\xe9,5000\n"), `"code":"not_utf8"`},
		{"latin-1 paste", "text/plain", []byte("kop\xe9\t5000\n"), `"code":"not_utf8"`},
		{"old xls", "application/vnd.ms-excel", []byte("\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1\x00\x00"), `"code":"not_utf8"`},
		{"broken xlsx", xlsxType, []byte("PK\x03\x04garbage"), `"code":"unreadable"`},
		{"header only", "text/csv", []byte("Nama,Harga\n"), `"code":"no_rows"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := w.e.raw("POST", base, w.member, tt.ctype, tt.body, true)
			status(t, rec, 422, "validation_failed")
			if !strings.Contains(rec.Body.String(), tt.code) || !strings.Contains(rec.Body.String(), `"field":"source"`) {
				t.Fatalf("body %s; want %s", rec.Body.String(), tt.code)
			}
		})
	}
	im := w.start(t, w.member, "text/csv", []byte(csvBelanja))
	pv := base + "/" + im.ID + "/preview"
	for _, tt := range []struct {
		name string
		body map[string]any
		want string
	}{
		{"no mapping", map[string]any{}, `"field":"mapping","code":"invalid_format"`},
		{"short mapping", map[string]any{"mapping": []any{"name", "unit_price"}}, `"field":"mapping","code":"invalid_format"`},
		{"unknown column", map[string]any{"mapping": []any{"date", "name", "quantity", "unit", "harga", nil}}, `"code":"invalid_format"`},
		{"twice", map[string]any{"mapping": []any{"date", "name", "name", "unit", "unit_price", nil}}, `"code":"duplicate_column"`},
		{"no name", map[string]any{"mapping": []any{"date", nil, "quantity", "unit", "unit_price", nil}}, `"code":"name_required"`},
		{"no price", map[string]any{"mapping": []any{"date", "name", "quantity", "unit", nil, nil}}, `"code":"price_required"`},
		{"future default", map[string]any{"mapping": mappingOf(im), "default_date": "2026-12-03"}, `"code":"date_in_future"`},
		{"old default", map[string]any{"mapping": mappingOf(im), "default_date": "1999-12-31"}, `"code":"date_too_old"`},
		{"bad default", map[string]any{"mapping": mappingOf(im), "default_date": "kemarin"}, `"code":"invalid_format"`},
		{"negative sheet", map[string]any{"mapping": mappingOf(im), "sheet": -1}, `"field":"sheet"`},
		{"csv sheet", map[string]any{"mapping": mappingOf(im), "sheet": 1}, `"code":"out_of_range"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// invalid bodies break the request schema on purpose; only the response is checked
			rec := w.e.req("POST", pv, w.member, tt.body, true)
			status(t, rec, 422, "validation_failed")
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Fatalf("body %s; want %s", rec.Body.String(), tt.want)
			}
		})
	}
}

// SRS-IMP-011: an expired import is gone for its creator and is deleted when the next
// import starts.
func TestImport_Expiry(t *testing.T) {
	w := newWorld(t)
	old := w.start(t, w.member, "text/csv", []byte(csvBelanja))
	keep := w.start(t, w.owner, "text/csv", []byte(csvBelanja))
	ctx := context.Background()
	if _, err := w.e.pool.Exec(ctx, `UPDATE capture.imports SET created_at = $2, expires_at = $3 WHERE id = $1`,
		old.ID, fixed{}.Now().Add(-25*time.Hour), fixed{}.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	status(t, w.e.req("GET", "/households/"+w.hid+"/imports/"+old.ID, w.member, nil, true), 404, "not_found")
	var n int
	_ = w.e.pool.QueryRow(ctx, `SELECT count(*) FROM capture.imports`).Scan(&n)
	if n != 2 {
		t.Fatalf("expired row deleted too early: %d", n)
	}
	w.start(t, w.member, "text/plain", []byte("teh\t5000\nkopi\t7000\n"))
	_ = w.e.pool.QueryRow(ctx, `SELECT count(*) FROM capture.imports WHERE id = $1`, old.ID).Scan(&n)
	if n != 0 {
		t.Fatal("expired import not deleted when an import started")
	}
	var hash []byte
	if err := w.e.pool.QueryRow(ctx, `SELECT content_sha256 FROM capture.imports WHERE id = $1`, keep.ID).Scan(&hash); err != nil || len(hash) != 32 {
		t.Fatalf("content hash: %x %v", hash, err)
	}
}

// SRS-IMP-010: a 1 000-row preview is ready in ≤ 2 s server side. PERF=1 only (`make
// perf`), like the other timing checks; PERF_FACTOR loosens the limit.
func TestImport_Performance1000Rows(t *testing.T) {
	if os.Getenv("PERF") != "1" {
		t.Skip("timing check: run with PERF=1 (make perf)")
	}
	limit := 2 * time.Second
	if f, err := strconv.ParseFloat(os.Getenv("PERF_FACTOR"), 64); err == nil && f > 0 {
		limit = time.Duration(float64(limit) * f)
	}
	w := newWorld(t)
	var b strings.Builder
	b.WriteString("Tanggal;Nama barang;Jumlah;Satuan;Harga;Total;Toko;Kategori\n")
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&b, "%02d/11/2026;barang nomor %d;%d;kg;%d;;Toko %d;Belanja Dapur\n", 1+i%28, i, 1+i%5, 1000+i*7, i%40)
	}
	im := w.start(t, w.member, "text/csv", []byte(b.String()))
	body := map[string]any{"mapping": mappingOf(im)}
	start := time.Now()
	p := w.preview(t, w.member, im.ID, body)
	el := time.Since(start)
	t.Logf("1 000-row preview: %v (%d transactions)", el, p.TransactionCount)
	if p.RowCount != 1000 {
		t.Fatalf("rows %d", p.RowCount)
	}
	if el > limit {
		t.Fatalf("SRS-IMP-010: preview took %v, limit %v", el, limit)
	}
}
