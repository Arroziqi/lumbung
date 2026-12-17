package capture_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture"
	"lumbung/services/api/internal/platform/contracttest"
)

var pngImage = []byte("\x89PNG\r\n\x1a\n-test-image-")

// photoReq posts parseEntryPhoto as multipart; the fake OCR answers by file name
// (ADR-0035).
func (e *env) photoReq(hid, bearer, file string, image []byte, caption string, check bool) *httptest.ResponseRecorder {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if image != nil {
		part, _ := w.CreateFormFile("image", file)
		_, _ = part.Write(image)
	}
	if caption != "" {
		_ = w.WriteField("caption", caption)
	}
	_ = w.Close()
	raw := buf.Bytes()
	r := httptest.NewRequest("POST", "/api/v1/households/"+hid+"/entry-drafts/parse-photo", bytes.NewReader(raw))
	r.Header.Set("Content-Type", w.FormDataContentType())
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

type photoReading struct {
	Kind    string
	OCRText string `json:"ocr_text"`
	Text    *string
	Drafts  []draft
}

func newPhotoWorld(t *testing.T) world {
	t.Helper()
	return worldOf(t, newChatEnvAt(t, capture.ChatConfig{}, fixed{}, capture.OCRConfig{Fake: true}))
}

// SRS MVP 3 §4 (as parseEntry): any member; non-members 404, anonymous 401.
func TestParsePhoto_Authorization(t *testing.T) {
	w := newPhotoWorld(t)
	path := "/households/" + w.hid + "/entry-drafts/parse-photo"
	tests := []struct {
		who, token string
		want       int
		code       string
	}{
		{"owner reads a photo", w.owner, 200, ""},
		{"member reads a photo", w.member, 200, ""},
		{"non-member reads a photo", w.stranger, 404, "not_found"},
		{"anonymous reads a photo", "", 401, "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.who, func(t *testing.T) {
			rec := w.e.photoReq(w.hid, tt.token, "qris-bensin.png", pngImage, "bensin", true)
			status(t, rec, tt.want, tt.code)
			contracttest.Row(t, "POST", path, tt.who, rec.Code)
		})
	}
	status(t, w.e.photoReq(ids.New().String(), w.member, "qris-bensin.png", pngImage, "", true), 404, "not_found")
}

// US-050 through HTTP with the fake OCR (AC-050-1..5, SRS-PHO-001..004).
func TestParsePhoto_US050(t *testing.T) {
	w := newPhotoWorld(t)
	w.record(t, "Transportasi", "2026-11-20", "bensin", "pcs", 50000)

	// AC-050-1: QRIS proof + caption; the category comes from history (BR-019)
	rec := w.e.photoReq(w.hid, w.member, "qris-bensin.png", pngImage, "bensin", true)
	status(t, rec, 200, "")
	r := decode[photoReading](t, rec)
	// the fixture's date (17 Des 2026) is after the test clock (2 Dec 2026): ignored
	// (BR-039 rule 5), so the entry gets today
	if r.Kind != "payment" || r.Text == nil || *r.Text != "bensin 100000" {
		t.Fatalf("reading %+v %v", r, r.Text)
	}
	if !strings.HasPrefix(r.OCRText, "Pembayaran Berhasil") || len(r.Drafts) != 1 {
		t.Fatalf("reading %+v", r)
	}
	d := r.Drafts[0]
	if d.TotalAmount != 100000 || d.Items[0].Name != "bensin" || d.TransactionDate != "2026-12-02" || d.Description == nil || *d.Description != "SPBUPERTAMINA34.123" {
		t.Fatalf("draft %+v", d)
	}
	if d.CategoryID == nil || *d.CategoryID != w.cats["Transportasi"] || len(d.Issues) != 0 {
		t.Fatalf("category %v issues %+v", d.CategoryID, d.Issues)
	}

	// AC-050-2: a receipt without caption
	r = decode[photoReading](t, w.e.photoReq(w.hid, w.member, "struk.jpg", pngImage, "", true))
	if r.Kind != "receipt" || len(r.Drafts) != 1 || len(r.Drafts[0].Items) != 3 || r.Drafts[0].TotalAmount != 139400 {
		t.Fatalf("receipt %+v", r)
	}

	// AC-050-3: the caption is the list, the photo's amount the stated total
	r = decode[photoReading](t, w.e.photoReq(w.hid, w.member, "transfer.png", pngImage, "beras 5kg 100rb\ntelur 1kg 40rb", true))
	if len(r.Drafts) != 1 || r.Drafts[0].TotalAmount != 140000 || len(r.Drafts[0].Warnings) != 1 || r.Drafts[0].Warnings[0].Code != "total_mismatch" {
		t.Fatalf("list %+v", r.Drafts)
	}

	// AC-050-6: a SeaBank QRIS proof is one payment of its total, never a list of its
	// rows (the Product Owner's photo, names and numbers replaced)
	r = decode[photoReading](t, w.e.photoReq(w.hid, w.member, "seabank-qris.jpg", pngImage, "jajan", true))
	if r.Kind != "payment" || len(r.Drafts) != 1 || len(r.Drafts[0].Items) != 1 || r.Drafts[0].Items[0].Name != "jajan" || r.Drafts[0].TotalAmount != 3500 {
		t.Fatalf("seabank %+v", r.Drafts)
	}

	// AC-050-4: nothing read
	r = decode[photoReading](t, w.e.photoReq(w.hid, w.member, "no-amount.png", pngImage, "bensin", true))
	if r.Kind != "unknown" || r.Text != nil || len(r.Drafts) != 0 || r.OCRText == "" {
		t.Fatalf("unknown %+v", r)
	}

	// validation (SRS-PHO-001) and an undecodable image
	cases := []struct {
		name, file string
		image      []byte
		caption    string
		want       string
	}{
		{"no image", "", nil, "bensin", `"code":"required"`},
		{"not an image", "a.png", []byte("hello"), "", `"code":"unsupported"`},
		{"caption too long", "qris-bensin.png", pngImage, strings.Repeat("a", 501), `"code":"too_long"`},
		{"too large", "a.png", append(append([]byte{}, pngImage...), make([]byte, 1<<20)...), "", `"code":"too_large"`},
		{"undecodable", "unreadable.png", pngImage, "", `"code":"unreadable"`},
	}
	for _, c := range cases {
		rec := w.e.photoReq(w.hid, w.member, c.file, c.image, c.caption, c.name != "too large")
		if rec.Code != 422 || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body.String())
		}
	}
	// AC-050-5: the service is down
	status(t, w.e.photoReq(w.hid, w.member, "offline.png", pngImage, "", true), 503, "ocr_unavailable")

	// nothing is stored (SRS-PHO-002): only the one recorded expense
	var n int
	if err := w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, w.hid).Scan(&n); err != nil || n != 1 {
		t.Fatalf("transactions: %d %v", n, err)
	}
}

// Without OCR_URL photo entry is off: 503 ocr_unavailable (SRS-PHO-004).
func TestParsePhoto_Off(t *testing.T) {
	w := newWorld(t)
	status(t, w.e.photoReq(w.hid, w.member, "qris-bensin.png", pngImage, "bensin", true), 503, "ocr_unavailable")
}
