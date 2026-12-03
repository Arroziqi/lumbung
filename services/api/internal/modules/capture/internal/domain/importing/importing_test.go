package importing

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

var (
	today   = calendar.NewDate(2026, time.December, 2)
	dapur   = ids.New()
	makan   = ids.New()
	history = parser.History{
		Items:        map[string]parser.ItemHistory{},
		Categories:   []parser.Category{{ID: dapur, Name: "Belanja Dapur"}, {ID: makan, Name: "Makan & Minum"}},
		LastCategory: &dapur,
	}
)

func txt(v string) sheet.Cell { return sheet.Cell{Value: v} }
func num(v string) sheet.Cell { return sheet.Cell{Value: v, Kind: sheet.Number} }

func table(rows ...[]sheet.Cell) sheet.Table {
	var b sheet.Builder
	for i, r := range rows {
		if err := b.Add(i+1, r); err != nil {
			panic(err)
		}
	}
	return b.Table()
}

func textTable(rows ...string) sheet.Table {
	var rs [][]sheet.Cell
	for _, r := range rows {
		var cs []sheet.Cell
		for _, c := range splitBar(r) {
			cs = append(cs, txt(c))
		}
		rs = append(rs, cs)
	}
	return table(rs...)
}

func splitBar(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == '|' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	return append(out, cur)
}

func preview(t *testing.T, tb sheet.Table, mapping []string, d1904 bool) Preview {
	t.Helper()
	l, err := Propose(tb)
	if err != nil {
		t.Fatal(err)
	}
	if mapping == nil {
		mapping = l.Mapping
	}
	if err := CheckMapping(mapping, tb.Width); err != nil {
		t.Fatalf("mapping %v: %v", mapping, err)
	}
	p, err := BuildPreview(tb, l, Options{Mapping: mapping, DefaultDate: today, Ref: today, Date1904: d1904, History: history})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func codes(d parser.Draft) []string {
	var out []string
	for _, is := range d.Issues {
		out = append(out, fmt.Sprintf("%s@%d", is.Code, is.Item))
	}
	return out
}

func TestPropose_SRSIMP004(t *testing.T) {
	tb := textTable("No|Tanggal|Nama barang|Harga|Total", "1|30/11/2026|Beras|15.000|75.000", "2||Telur||42000", "3|||", "4|01/12|Gula|14000|14000", "5|x|y|1|2")
	l, err := Propose(tb)
	if err != nil {
		t.Fatal(err)
	}
	if l.HeaderRow != 1 || l.Guessed || l.DataRows != 5 || !reflect.DeepEqual(l.Mapping, []string{"", "date", "name", "unit_price", "line_total"}) {
		t.Fatalf("layout %+v", l)
	}
	if c := l.Columns[1]; c.Header != "Tanggal" || !reflect.DeepEqual(c.Samples, []string{"30/11/2026", "01/12", "x"}) || c.Proposed != "date" {
		t.Fatalf("column %+v", c)
	}
	if c := l.Columns[3]; !reflect.DeepEqual(c.Samples, []string{"15.000", "14000", "1"}) {
		t.Fatalf("samples skip empty cells: %+v", c)
	}

	lum, _ := Propose(textTable("beras|5|kg|15000|75000|Belanja Dapur|30/11/2026", "telur|1,5|kg|28000|42000"))
	if lum.HeaderRow != 0 || lum.Guessed || lum.Mapping[0] != "name" || lum.Mapping[4] != "line_total" || len(lum.Mapping) != 7 {
		t.Fatalf("lumbung table: %+v", lum)
	}
	g, _ := Propose(textTable("beras|75000", "telur|42000"))
	if !g.Guessed || !reflect.DeepEqual(g.Mapping, []string{"name", "line_total"}) || g.Columns[0].Header != "" {
		t.Fatalf("guessed: %+v", g)
	}

	var rows [][]sheet.Cell
	rows = append(rows, []sheet.Cell{txt("Nama"), txt("Harga")})
	for i := 0; i < sheet.MaxDataRows; i++ {
		rows = append(rows, []sheet.Cell{txt("teh"), num("5000")})
	}
	if l, err := Propose(table(rows...)); err != nil || l.DataRows != sheet.MaxDataRows {
		t.Fatalf("1 000 data rows + header must pass: %v", err)
	}
	rows[0] = []sheet.Cell{txt("teh"), num("5000")} // no header: 1 001 data rows
	var le *sheet.LimitError
	if _, err := Propose(table(rows...)); !errors.As(err, &le) || le.Limit != sheet.LimitRows {
		t.Fatalf("1 001 data rows: %v", err)
	}
}

func TestCheckMapping_SRSIMP004(t *testing.T) {
	cases := []struct {
		m    []string
		want error
	}{
		{[]string{"name", "line_total"}, nil},
		{[]string{"name", "skip", "unit_price", ""}, ErrMappingWidth},
		{[]string{"name", "skip", "unit_price", "skip"}, nil},
		{[]string{"name", "price"}, ErrMappingUnknown},
		{[]string{"name", "name"}, ErrMappingDuplicate},
		{[]string{"quantity", "line_total"}, ErrMappingName},
		{[]string{"name", "quantity"}, ErrMappingPrice},
	}
	for _, c := range cases {
		width := len(c.m)
		if c.want == ErrMappingWidth {
			width = 3
		}
		if err := CheckMapping(c.m, width); !errors.Is(err, c.want) {
			t.Errorf("%v: %v, want %v", c.m, err, c.want)
		}
	}
}

// BR-023: same date + same store or receipt → one transaction; rows without either are
// one transaction each; newest date first.
func TestGrouping_BR023(t *testing.T) {
	tb := textTable(
		"Tanggal|Nama|Total|Toko|Nota|Kategori|Keterangan",
		"30/11/2026|Beras|75000|Toko Ani||Belanja Dapur|",
		"30/11/2026|Telur|42000|toko ani||belanja dapur|",
		"01/12/2026|Bakso|20000|||Makan & Minum|makan siang",
		"01/12/2026|Es teh|5000|||Makan & Minum|",
		"30/11/2026|Sabun|4500||A-17||",
		"30/11/2026|Sikat|12000||A-17|Belanja Dapur|",
		"30/11/2026|Odol|9000|Toko Ani||Makan & Minum|",
	)
	p := preview(t, tb, nil, false)
	if p.RowCount != 7 || len(p.Groups) != 4 || p.Total != 167500 || p.IssueRows != 0 {
		t.Fatalf("preview: rows %d groups %d total %d issues %d", p.RowCount, len(p.Groups), p.Total, p.IssueRows)
	}
	got := make([]string, len(p.Groups))
	for i, g := range p.Groups {
		got[i] = fmt.Sprintf("%s %v %d %q", g.Draft.Date, g.Rows, g.Draft.Total, g.Draft.Description)
	}
	want := []string{
		`2026-12-01 [4] 20000 "makan siang"`,
		`2026-12-01 [5] 5000 ""`,
		`2026-11-30 [2 3 8] 126000 "Toko Ani"`,
		`2026-11-30 [6 7] 16500 ""`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups\n got %q\nwant %q", got, want)
	}
	// category: the cells disagree in the Toko Ani group → BR-019 (last used: Belanja Dapur)
	if c := p.Groups[2].Draft.CategoryID; c == nil || *c != dapur || p.Groups[2].Draft.Notes[0].Code != parser.NoteCategoryLastUsed {
		t.Fatalf("disagreeing category: %+v", p.Groups[2].Draft)
	}
	if c := p.Groups[0].Draft.CategoryID; c == nil || *c != makan {
		t.Fatalf("agreeing category: %v", c)
	}
	if c := p.Groups[3].Draft.CategoryID; c == nil || *c != dapur {
		t.Fatalf("one empty, one set: %v", c)
	}
	if !reflect.DeepEqual(p.Groups[2].ItemRows, []int{2, 3, 8}) {
		t.Fatalf("item rows %v", p.Groups[2].ItemRows)
	}
}

func TestGroupSplit_BR023(t *testing.T) {
	rows := []string{"Nama|Total|Toko"}
	for i := 0; i < 205; i++ {
		rows = append(rows, fmt.Sprintf("barang %d|1000|Toko Ani", i))
	}
	p := preview(t, textTable(rows...), nil, false)
	if len(p.Groups) != 3 || len(p.Groups[0].Draft.Items) != 100 || len(p.Groups[2].Draft.Items) != 5 || p.Total != 205000 {
		t.Fatalf("split: %d groups, %d/%d items, total %d, issues %v", len(p.Groups), len(p.Groups[0].Draft.Items), len(p.Groups[2].Draft.Items), p.Total, codes(p.Groups[0].Draft))
	}
	if p.Groups[1].Rows[0] != 102 {
		t.Fatalf("second group starts at row %d", p.Groups[1].Rows[0])
	}
}

// SRS-IMP-009: explicit dates, Excel serial dates (both systems), the default date,
// unreadable dates and future dates (blocking on the row).
func TestDates_SRSIMP009(t *testing.T) {
	tb := table(
		[]sheet.Cell{txt("Tanggal"), txt("Nama"), txt("Total")},
		[]sheet.Cell{num("46356"), txt("Beras"), num("75000")},
		[]sheet.Cell{txt("2026-11-29"), txt("Telur"), num("42000")},
		[]sheet.Cell{{}, txt("Gula"), num("14000")},
		[]sheet.Cell{txt("kapan ya"), txt("Garam"), num("3000")},
		[]sheet.Cell{txt("05/12/2026"), txt("Kopi"), num("18000")},
		[]sheet.Cell{num("46360"), txt("Teh"), num("9000")},
		[]sheet.Cell{txt("1999-12-31"), txt("Jamu"), num("5000")},
	)
	p := preview(t, tb, nil, false)
	byName := map[string]parser.Draft{}
	for _, g := range p.Groups {
		byName[g.Draft.Items[0].Name] = g.Draft
	}
	for name, want := range map[string]string{"Beras": "2026-11-30", "Telur": "2026-11-29", "Gula": "2026-12-02", "Garam": "2026-12-02", "Kopi": "2026-12-05", "Teh": "2026-12-04", "Jamu": "1999-12-31"} {
		if got := byName[name].Date.String(); got != want {
			t.Errorf("%s date %s, want %s", name, got, want)
		}
	}
	for name, want := range map[string][]string{
		"Beras": nil, "Gula": nil,
		"Garam": {"ambiguous_date@0"},
		"Kopi":  {"future_date@0"},
		"Teh":   {"future_date@0"},
		"Jamu":  {"out_of_range@0"},
	} {
		if got := codes(byName[name]); !reflect.DeepEqual(got, want) {
			t.Errorf("%s issues %v, want %v", name, got, want)
		}
	}
	if p.IssueRows != 4 {
		t.Errorf("issue rows %d", p.IssueRows)
	}
	if p.Groups[0].Draft.Items[0].Name != "Kopi" {
		t.Errorf("newest first: %s", p.Groups[0].Draft.Items[0].Name)
	}

	p = preview(t, table([]sheet.Cell{txt("Tgl"), txt("Nama"), txt("Total")}, []sheet.Cell{num("44894"), txt("Beras"), num("75000")}), nil, true)
	if p.Groups[0].Draft.Date.String() != "2026-11-30" {
		t.Errorf("1904 serial: %s", p.Groups[0].Draft.Date)
	}
}

// D2-16: numbers are read as written; XLSX number cells are rounded for money and
// quantities; error cells are an issue on the row.
func TestCells_D216(t *testing.T) {
	tb := table(
		[]sheet.Cell{txt("Nama"), txt("Jumlah"), txt("Satuan"), txt("Harga"), txt("Catatan"), txt("Toko")},
		[]sheet.Cell{txt("Kantong plastik"), num("1"), txt("pcs"), num("500")},
		[]sheet.Cell{txt("Kantong"), txt("2"), txt("pcs"), txt("500")},
		[]sheet.Cell{txt("Telur"), num("0.33333333333333298"), txt("kg"), num("28000.5")},
		[]sheet.Cell{txt("Bawang"), num("1E-3"), txt("kg"), num("40000.4999")},
		[]sheet.Cell{txt("Rusak"), num("1"), txt("pcs"), {Value: "#DIV/0!", Kind: sheet.Error}},
		[]sheet.Cell{txt("Abaikan"), num("1"), txt("pcs"), num("1000"), {Value: "#N/A", Kind: sheet.Error}},
		[]sheet.Cell{{}, {}, {}, {}, txt("hanya catatan yang diabaikan")},
		[]sheet.Cell{{}, {}, {}, {}, {}, {Value: "#REF!", Kind: sheet.Error}},
	)
	mapping := []string{"name", "quantity", "unit", "unit_price", "skip", "store"}
	p := preview(t, tb, mapping, false)
	if p.RowCount != 7 {
		t.Fatalf("rows %d (an empty mapped row is not data)", p.RowCount)
	}
	items := map[string]parser.Item{}
	issues := map[string][]string{}
	for _, g := range p.Groups {
		for _, it := range g.Draft.Items {
			items[it.Name] = it
			issues[it.Name] = codes(g.Draft)
		}
	}
	check := func(name, qty string, sub int64) {
		t.Helper()
		it := items[name]
		if it.Qty.String() != qty || it.Subtotal.Int64() != sub {
			t.Errorf("%s: qty %s subtotal %d; want %s %d", name, it.Qty, it.Subtotal, qty, sub)
		}
	}
	check("Kantong plastik", "1", 500)
	check("Kantong", "2", 1000)
	check("Telur", "0.333", 9324) // 28001 × 0.333 = 9324.333 (BR-002)
	if items["Telur"].Price.Int64() != 28001 {
		t.Errorf("money rounded half up: %d", items["Telur"].Price)
	}
	if items["Bawang"].Price.Int64() != 40000 || items["Bawang"].Qty.String() != "1" {
		t.Errorf("exponent quantity stays as written (not read, default 1): %+v", items["Bawang"])
	}
	if !reflect.DeepEqual(issues["Rusak"], []string{"missing_amount@0", "unparsed_line@0"}) {
		t.Errorf("error price cell: %v", issues["Rusak"])
	}
	if len(issues["Abaikan"]) != 0 {
		t.Errorf("an error in an ignored column is not an issue: %v", issues["Abaikan"])
	}
	var orphan []string
	for _, g := range p.Groups {
		if len(g.Draft.Items) == 0 {
			orphan = codes(g.Draft)
		}
	}
	if !reflect.DeepEqual(orphan, []string{"unparsed_line@-1"}) {
		t.Errorf("error-only row: %v", orphan)
	}
}

func TestRoundDecimal(t *testing.T) {
	for _, c := range []struct {
		in     string
		places int
		want   string
	}{
		{"28000.5", 0, "28001"}, {"28000.49", 0, "28000"}, {"999.5", 0, "1000"}, {"-2000.5", 0, "-2001"},
		{"-0.4", 0, "0"}, {"15000", 0, "15000"}, {"0.33333", 3, "0.333"}, {"0.9996", 3, "1"},
		{"1.5", 3, "1.5"}, {"2.1250", 3, "2.125"}, {"1E-3", 3, "1E-3"}, {"abc", 0, "abc"}, {".5", 0, ".5"},
		{"12.3x", 0, "12.3x"}, {"1234567890123456.7", 0, "1234567890123456.7"},
	} {
		if got := roundDecimal(c.in, c.places); got != c.want {
			t.Errorf("roundDecimal(%q, %d) = %q, want %q", c.in, c.places, got, c.want)
		}
	}
	if normalizeNumber("1.5", "description") != "1.5" {
		t.Error("other columns stay as written")
	}
}

// BR-030 rule 3, D2-14: a pasted WhatsApp export is one group per message.
func TestWhatsApp_BR030(t *testing.T) {
	p, err := WhatsApp("[29/11/26, 21.14.15] Ibu: jeruk 3k\ntomat 1k\n[30/11/26, 08.00.00] Ibu: kangkung 10k\n[30/11/26, 09.00.00] Ibu: teh 5k besok", today, history, Edits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Groups) != 3 || p.RowCount != 3 || p.Total != 19000 || p.IssueRows != 1 {
		t.Fatalf("whatsapp: %+v", p)
	}
	if p.Groups[0].Draft.Date.String() != "2026-12-01" || p.Groups[2].Draft.Date.String() != "2026-11-29" || !reflect.DeepEqual(p.Groups[2].ItemRows, []int{1, 1}) {
		t.Fatalf("order and rows: %+v", p.Groups)
	}
	if parser.MessageCount("teh 5k") != 1 {
		t.Fatal("plain text is one message")
	}
}
