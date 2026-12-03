package parser

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// Parser vectors PV-001..PV-039, SRS MVP 2 Appendix B. Today = 2026-12-02 (Wednesday).
// History: beras → Belanja Dapur (kg); teh → Makan & Minum. Last used: Lainnya.

var (
	catMakan  = uuid.MustParse("00000000-0000-7000-8000-000000000001")
	catDapur  = uuid.MustParse("00000000-0000-7000-8000-000000000002")
	catTrans  = uuid.MustParse("00000000-0000-7000-8000-000000000003")
	catRumah  = uuid.MustParse("00000000-0000-7000-8000-000000000004")
	catTagih  = uuid.MustParse("00000000-0000-7000-8000-000000000005")
	catSehat  = uuid.MustParse("00000000-0000-7000-8000-000000000006")
	catHibur  = uuid.MustParse("00000000-0000-7000-8000-000000000007")
	catBelnja = uuid.MustParse("00000000-0000-7000-8000-000000000008")
	catLain   = uuid.MustParse("00000000-0000-7000-8000-000000000009")
)

func defaultCategories() []Category {
	return []Category{
		{ID: catMakan, Name: "Makan & Minum"}, {ID: catDapur, Name: "Belanja Dapur"}, {ID: catTrans, Name: "Transportasi"},
		{ID: catRumah, Name: "Kebutuhan Rumah"}, {ID: catTagih, Name: "Tagihan & Utilitas"}, {ID: catSehat, Name: "Kesehatan"},
		{ID: catHibur, Name: "Hiburan"}, {ID: catBelnja, Name: "Belanja"}, {ID: catLain, Name: "Lainnya"},
	}
}

func ptr(id ids.ID) *ids.ID { return &id }

func vectorHistory() History {
	return History{
		Items: map[string]ItemHistory{
			"beras":      {Category: ptr(catDapur), Unit: "kg"},
			"teh":        {Category: ptr(catMakan)},
			"le mineral": {LastPrice: map[string]PricePoint{"pcs": {UnitPrice: 25000, Date: calendar.NewDate(2026, time.November, 12)}}},
		},
		Categories:   defaultCategories(),
		LastCategory: ptr(catLain),
	}
}

var pvToday = calendar.NewDate(2026, time.December, 2)

func one(t *testing.T, text string) Draft {
	t.Helper()
	ds := Parse(Input{Text: text, Ref: pvToday, History: vectorHistory()})
	if len(ds) != 1 {
		t.Fatalf("want 1 draft, got %d", len(ds))
	}
	return ds[0]
}

type wantItem struct {
	name  string
	qty   int64 // milli-units
	unit  string
	basis string
	price money.IDR
	sub   money.IDR
}

func checkItems(t *testing.T, d Draft, want ...wantItem) {
	t.Helper()
	if len(d.Items) != len(want) {
		t.Fatalf("items: got %d %+v, want %d", len(d.Items), d.Items, len(want))
	}
	for i, w := range want {
		g := d.Items[i]
		if g.Name != w.name || g.Qty.MilliUnits() != w.qty || g.Unit != w.unit || g.Basis != w.basis || g.Price != w.price || g.Subtotal != w.sub {
			t.Errorf("item %d: got {%q %d %s %s %d %d}, want %+v", i, g.Name, g.Qty.MilliUnits(), g.Unit, g.Basis, g.Price, g.Subtotal, w)
		}
	}
}

func codes(d Draft) map[string]int {
	m := map[string]int{}
	for _, is := range d.Issues {
		m[is.Code]++
	}
	return m
}

func wantIssues(t *testing.T, d Draft, want ...string) {
	t.Helper()
	got := codes(d)
	exp := map[string]int{}
	for _, w := range want {
		exp[w]++
	}
	if len(got) != len(exp) {
		t.Fatalf("issues: got %v, want %v", got, exp)
	}
	for k, v := range exp {
		if got[k] != v {
			t.Fatalf("issues: got %v, want %v", got, exp)
		}
	}
}

func wantDate(t *testing.T, d Draft, y int, m time.Month, day int) {
	t.Helper()
	if want := calendar.NewDate(y, m, day); !d.Date.Equal(want) {
		t.Fatalf("date: got %s, want %s", d.Date, want)
	}
}

func wantCategory(t *testing.T, d Draft, id ids.ID) {
	t.Helper()
	if d.CategoryID == nil || *d.CategoryID != id {
		t.Fatalf("category: got %v, want %v", d.CategoryID, id)
	}
}

func hasNote(notes []Note, code string) bool {
	for _, n := range notes {
		if n.Code == code {
			return true
		}
	}
	return false
}

func TestParser_Vectors(t *testing.T) {
	tot := BasisTotal
	cases := []struct {
		id   string
		text string
		run  func(t *testing.T, d Draft)
	}{
		{"PV-001", "teh 10k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"teh", 1000, "pcs", tot, 10000, 10000})
			wantCategory(t, d, catMakan)
			wantDate(t, d, 2026, time.December, 2)
			wantIssues(t, d)
		}},
		{"PV-002", "ayam setengah kilo 24k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"ayam", 500, "kg", tot, 24000, 24000})
			if d.Items[0].UnitPrice != 48000 {
				t.Fatalf("unit price %d", d.Items[0].UnitPrice)
			}
			wantCategory(t, d, catLain)
		}},
		{"PV-003", "telur 2kg @28k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"telur", 2000, "kg", BasisUnit, 28000, 56000})
		}},
		{"PV-004", "telur 2kg 56k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"telur", 2000, "kg", tot, 56000, 56000})
		}},
		{"PV-005", "teh 10k, gula 15k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"teh", 1000, "pcs", tot, 10000, 10000}, wantItem{"gula", 1000, "pcs", tot, 15000, 15000})
			wantCategory(t, d, catMakan)
		}},
		{"PV-006", "servis motor 1,5jt", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"servis motor", 1000, "pcs", tot, 1500000, 1500000})
		}},
		{"PV-007", "indomie 3 x 3.500", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"indomie", 3000, "pcs", BasisUnit, 3500, 10500})
		}},
		{"PV-008", "beras 5 kg 72.500 kemarin", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"beras", 5000, "kg", tot, 72500, 72500})
			wantCategory(t, d, catDapur)
			wantDate(t, d, 2026, time.December, 1)
		}},
		{"PV-009", "sayur 12rb tgl 30", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"sayur", 1000, "pcs", tot, 12000, 12000})
			wantDate(t, d, 2026, time.November, 30)
		}},
		{"PV-010", "bakso 25k senin", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"bakso", 1000, "pcs", tot, 25000, 25000})
			wantDate(t, d, 2026, time.November, 30)
		}},
		{"PV-011", "kopi 18k #makan", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"kopi", 1000, "pcs", tot, 18000, 18000})
			wantCategory(t, d, catMakan)
		}},
		{"PV-012", "kopi 18k #b", func(t *testing.T, d Draft) {
			wantIssues(t, d, IssueUnknownCategory)
			if ch := d.Issues[0].Choices; len(ch) != 2 || ch[0] != catDapur.String() || ch[1] != catBelnja.String() {
				t.Fatalf("choices %v", ch)
			}
		}},
		{"PV-013", "teh 10", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"teh", 1000, "pcs", tot, 10000, 10000})
			wantIssues(t, d)
			if !hasNote(d.Items[0].Notes, NoteReadAsThousands) {
				t.Fatal("missing read_as_thousands note")
			}
			wantCategory(t, d, catMakan)
		}},
		{"PV-014", "gula", func(t *testing.T, d Draft) { wantIssues(t, d, IssueMissingAmount) }},
		{"PV-015", "martabak 35k besok", func(t *testing.T, d Draft) { wantIssues(t, d, IssueFutureDate) }},
		{"PV-016", "selusin telur 30k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"telur", 12000, "pcs", tot, 30000, 30000})
		}},
		{"PV-017", "bawang seperempat 10k", func(t *testing.T, d Draft) { wantIssues(t, d, IssueAmbiguousUnit) }},
		{"PV-018", "1/2 kg daging 70k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"daging", 500, "kg", tot, 70000, 70000})
			wantDate(t, d, 2026, time.December, 2)
		}},
		{"PV-019", "Rp24.000 ayam", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"ayam", 1000, "pcs", tot, 24000, 24000})
		}},
		{"PV-020", "parkir 2k (motor)", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"parkir", 1000, "pcs", tot, 2000, 2000})
			if d.Description != "motor" {
				t.Fatalf("description %q", d.Description)
			}
		}},
		{"PV-021", "teh 10k\ngula 15k\nkemarin", func(t *testing.T, d Draft) {
			if d.Total != 25000 || len(d.Items) != 2 {
				t.Fatalf("total %d items %d", d.Total, len(d.Items))
			}
			wantDate(t, d, 2026, time.December, 1)
		}},
		{"PV-022", "teh 10k kemarin\ngula 15k tgl 30", func(t *testing.T, d Draft) { wantIssues(t, d, IssueAmbiguousDate) }},
		{"PV-023", "TEH PUCUK 2 3.500 7.000", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"TEH PUCUK", 2000, "pcs", BasisUnit, 3500, 7000})
		}},
		{"PV-024", "INDOMARET CIPUTAT\nTEH PUCUK 2 3.500 7.000\nROTI 1 12.000 12.000\nDISKON -2.000\nTOTAL 17.000\nTUNAI 20.000\nKEMBALI 3.000", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"TEH PUCUK", 2000, "pcs", BasisUnit, 3500, 7000}, wantItem{"ROTI", 1000, "pcs", tot, 10000, 10000})
			if !hasNote(d.Items[1].Notes, NoteDiscount) || d.Description != "INDOMARET CIPUTAT" || d.StatedTotal == nil || *d.StatedTotal != 17000 || len(d.Warnings) != 0 {
				t.Fatalf("draft %+v", d)
			}
		}},
		{"PV-025", "INDOMARET CIPUTAT\nTEH PUCUK 2 3.500 7.000\nROTI 1 12.000 12.000\nDISKON -2.000\nTOTAL 19.000\nTUNAI 20.000\nKEMBALI 3.000", func(t *testing.T, d Draft) {
			if len(d.Warnings) != 1 || d.Warnings[0].Code != WarningTotalMismatch || d.Warnings[0].Stated-d.Warnings[0].Total != 2000 {
				t.Fatalf("warnings %+v", d.Warnings)
			}
		}},
		{"PV-026", "| Nama | Qty | Satuan | Harga | Total |\n|---|---|---|---|---|\n| Telur | 2 | kg | 28.000 | 56.000 |\n| Minyak | 1 | l | 18.500 | 18.500 |", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"Telur", 2000, "kg", tot, 56000, 56000}, wantItem{"Minyak", 1000, "l", tot, 18500, 18500})
			wantIssues(t, d)
		}},
		{"PV-027", "Beras\t5\tkg\t14500\t72500\nGula\t1\tkg\t15000\t15000", func(t *testing.T, d Draft) {
			if d.Items[0].Subtotal != 72500 {
				t.Fatalf("subtotal %d", d.Items[0].Subtotal)
			}
			wantIssues(t, d)
			wantCategory(t, d, catDapur)
		}},
		{"PV-028", "Gula;1;kg;15000\nKopi;2;bungkus;5000", func(t *testing.T, d Draft) {
			if len(d.Items) != 2 {
				t.Fatalf("items %d", len(d.Items))
			}
			wantIssues(t, d, IssueColumnsGuessed)
		}},
		{"PV-029", "teh 10k; 2 x", func(t *testing.T, d Draft) { wantIssues(t, d, IssueMissingName) }},
		{"PV-030", "beli sabun\n???", func(t *testing.T, d Draft) { wantIssues(t, d, IssueMissingAmount, IssueUnparsedLine) }},
		{"PV-031", "sayur 12rb 30/11", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"sayur", 1000, "pcs", tot, 12000, 12000})
			wantDate(t, d, 2026, time.November, 30)
		}},
		{"PV-032", "- [x] Jeruk (4) 3k ✅", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"Jeruk", 4000, "pcs", tot, 3000, 3000})
		}},
		{"PV-033", "Telur Beli 6 10k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"Telur", 6000, "pcs", tot, 10000, 10000})
		}},
		{"PV-034", "jeruk 3k\ntomat 1k\n4k dibayar", func(t *testing.T, d Draft) {
			if len(d.Items) != 2 || d.Total != 4000 || d.StatedTotal == nil || *d.StatedTotal != 4000 {
				t.Fatalf("draft %+v", d)
			}
		}},
		{"PV-035", "[29/11/26, 21.16.17] Ibu: kangkung 10k", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"kangkung", 1000, "pcs", tot, 10000, 10000})
			wantDate(t, d, 2026, time.November, 29)
		}},
		{"PV-036", "Minimarket A\nx3 2.900\nIndomie Mi Goreng 85gr 8.700\nAddeline Minyak Goreng 2L 35.900\nTunai: 50.000", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"Indomie Mi Goreng 85gr", 3000, "pcs", BasisUnit, 2900, 8700}, wantItem{"Addeline Minyak Goreng 2L", 1000, "pcs", tot, 35900, 35900})
			if d.Description != "Minimarket A" || !d.Receipt {
				t.Fatalf("description %q receipt %v", d.Description, d.Receipt)
			}
		}},
		{"PV-037", "KP BRANDING (M) 1 200 200\nKP BRANDING (M) -1 200 -200\nULTRA FC 200ML 1 6,300 6,300\nTotal Item 2 6,300\nTotal Belanja 6,300", func(t *testing.T, d Draft) {
			checkItems(t, d, wantItem{"ULTRA FC 200ML", 1000, "pcs", BasisUnit, 6300, 6300})
			if !hasNote(d.Notes, NoteVoided) || d.StatedTotal == nil || *d.StatedTotal != 6300 {
				t.Fatalf("draft %+v", d)
			}
		}},
		{"PV-038", "CIMORY MIX BERRY 225 1 8500 8,500\nFF LOW FAT VAN 225 1 5200 5,200\nHARGA JUAL : 13,700\nDISKON FRISIAN FLAG : (1,300)\nTOTAL : 12,400", func(t *testing.T, d Draft) {
			if len(d.Items) != 2 {
				t.Fatalf("items %d", len(d.Items))
			}
			wantIssues(t, d, IssueAmbiguousDiscount)
			if len(d.Issues[0].Choices) != 2 {
				t.Fatalf("choices %v", d.Issues[0].Choices)
			}
		}},
		{"PV-039", "Le Mineral 26k", func(t *testing.T, d Draft) {
			pc := d.Items[0].PriceChange
			if pc == nil || pc.Change != 1000 || pc.Previous != 25000 || !pc.PreviousDate.Equal(calendar.NewDate(2026, time.November, 12)) {
				t.Fatalf("price change %+v", pc)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) { c.run(t, one(t, c.text)) })
	}
}

func TestParser_WhatsAppExportSeveralMessages(t *testing.T) {
	ds := Parse(Input{Text: "[29/11/26, 21.14.15] ozi: jeruk 3k\ntomat 1k\n[30/11/26, 08.00.00] ozi: kangkung 10k", Ref: pvToday, History: vectorHistory()})
	if len(ds) != 2 || len(ds[0].Items) != 2 || len(ds[1].Items) != 1 {
		t.Fatalf("drafts %+v", ds)
	}
	wantDate(t, ds[0], 2026, time.November, 29)
	wantDate(t, ds[1], 2026, time.November, 30)
}

func TestParser_PlainTotalLineIsNotReceiptMode(t *testing.T) {
	// A household list with its own "Total :" keeps reading bare numbers as thousands.
	d := one(t, "Kangkung 10\nTempe 10\nTotal : Rp20.000")
	checkItems(t, d, wantItem{"Kangkung", 1000, "pcs", BasisTotal, 10000, 10000}, wantItem{"Tempe", 1000, "pcs", BasisTotal, 10000, 10000})
	if d.Receipt || d.StatedTotal == nil || *d.StatedTotal != 20000 {
		t.Fatalf("receipt %v stated %v", d.Receipt, d.StatedTotal)
	}
}

func TestParser_Deterministic(t *testing.T) {
	in := Input{Text: "teh 10k, gula 15k\nbakso 25k senin #makan", Ref: pvToday, History: vectorHistory()}
	a, b := Parse(in), Parse(in)
	if len(a) != len(b) || a[0].Total != b[0].Total || len(a[0].Items) != len(b[0].Items) {
		t.Fatal("parse is not deterministic")
	}
}

// SRS-PRS-007: a 50-line text parses in ≤ 50 ms. A timing check, so it runs only with
// PERF=1 (`make perf`, CI job api / perf) like TestPerf_NFR01; PERF_FACTOR loosens the
// limit. Under coverage instrumentation on a shared runner a parse took 60 ms (PR #36),
// so the plain test run must not depend on machine speed. BenchmarkParser50Lines
// measures it locally (≈ 1 ms).
func TestParser_Performance50Lines(t *testing.T) {
	if os.Getenv("PERF") != "1" {
		t.Skip("set PERF=1 (make perf) to run the SRS-PRS-007 timing check")
	}
	limit := 50 * time.Millisecond
	if f, err := strconv.ParseFloat(os.Getenv("PERF_FACTOR"), 64); err == nil && f > 0 {
		limit = time.Duration(float64(limit) * f)
	}
	var b strings.Builder
	for i := range 50 {
		fmt.Fprintf(&b, "barang %d 2kg @%dk kemarin #makan\n", i, 10+i)
	}
	in := Input{Text: b.String(), Ref: pvToday, History: vectorHistory()}
	start := time.Now()
	for range 20 {
		Parse(in)
	}
	per := time.Since(start) / 20
	t.Logf("SRS-PRS-007: 50 lines in %s per parse (limit %s)", per, limit)
	if per > limit {
		t.Fatalf("50 lines took %s per parse; limit %s", per, limit)
	}
}

func BenchmarkParser50Lines(b *testing.B) {
	var sb strings.Builder
	for i := range 50 {
		fmt.Fprintf(&sb, "barang %d 2kg @%dk\n", i, 10+i)
	}
	in := Input{Text: sb.String(), Ref: pvToday, History: vectorHistory()}
	for b.Loop() {
		Parse(in)
	}
}
