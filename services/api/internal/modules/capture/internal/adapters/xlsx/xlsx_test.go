package xlsx

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

const (
	nsMain = `http://schemas.openxmlformats.org/spreadsheetml/2006/main`
	nsRel  = `http://schemas.openxmlformats.org/officeDocument/2006/relationships`
	relT   = `http://schemas.openxmlformats.org/officeDocument/2006/relationships/`
)

func txt(v string) sheet.Cell { return sheet.Cell{Value: v} }
func num(v string) sheet.Cell { return sheet.Cell{Value: v, Kind: sheet.Number} }
func boo(v string) sheet.Cell { return sheet.Cell{Value: v, Kind: sheet.Bool} }

// wantTable is the table every producer fixture holds (testdata/README.md).
func wantTable(d [3]string) sheet.Table {
	return sheet.Table{Width: 8, Rows: []sheet.Row{
		{Number: 1, Cells: []sheet.Cell{txt("Tanggal"), txt("Nama barang"), txt("Jumlah"), txt("Satuan"), txt("Harga"), txt("Total"), txt("Toko"), txt("Lunas")}},
		{Number: 2, Cells: []sheet.Cell{num(d[0]), txt("Beras"), num("5"), txt("kg"), num("15000"), num("75000"), txt("Toko Ani"), boo("TRUE")}},
		{Number: 3, Cells: []sheet.Cell{num(d[1]), txt("Telur"), num("1.5"), txt("kg"), num("28000"), num("42000"), {}, boo("FALSE")}},
		{Number: 4, Cells: []sheet.Cell{txt("02/12/2026"), txt("Minyak goreng"), num("2"), txt("liter"), num("18500"), num("37000"), txt("Toko Ani")}},
		{Number: 6, Cells: []sheet.Cell{num(d[2]), txt("Sabun"), num("1"), txt("pcs"), num("4500"), {Value: "#N/A", Kind: sheet.Error}}},
	}}
}

func TestProducers_ADR0028(t *testing.T) {
	d1900 := [3]string{"46356", "46357", "46359"}
	cases := []struct {
		file     string
		sheets   []string
		date1904 bool
		dates    [3]string
	}{
		{"excel.xlsx", []string{"Belanja"}, false, d1900},
		{"excel-mac-1904.xlsx", []string{"Belanja"}, true, [3]string{"44894", "44895", "44897"}},
		{"libreoffice.xlsx", []string{"Lembar1"}, false, d1900},
		{"google-sheets.xlsx", []string{"Belanja", "Rekap"}, false, d1900},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", c.file))
			if err != nil {
				t.Fatal(err)
			}
			wb, err := Open(data)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(wb.Sheets, c.sheets) || wb.Date1904 != c.date1904 {
				t.Fatalf("sheets %v date1904 %v", wb.Sheets, wb.Date1904)
			}
			got, err := wb.Read(0)
			if err != nil {
				t.Fatal(err)
			}
			if want := wantTable(c.dates); !reflect.DeepEqual(got, want) {
				t.Fatalf("table\n got %+v\nwant %+v", got, want)
			}
			for i, want := range []string{"2026-11-30", "2026-12-01", "2026-12-03"} {
				v := got.Rows[[]int{1, 2, 4}[i]].Cells[0].Value
				if d, ok := sheet.SerialDate(v, wb.Date1904); !ok || d.String() != want {
					t.Errorf("date %s = %v %v, want %s", v, d, ok, want)
				}
			}
		})
	}
}

func TestGoogleSecondSheet(t *testing.T) {
	data, _ := os.ReadFile(filepath.Join("testdata", "google-sheets.xlsx"))
	wb, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	got, err := wb.Read(1)
	if err != nil {
		t.Fatal(err)
	}
	want := sheet.Table{Width: 2, Rows: []sheet.Row{{Number: 1, Cells: []sheet.Cell{txt("Total"), txt("Rp154000")}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	for _, i := range []int{-1, 2} {
		if _, err := wb.Read(i); !errors.Is(err, sheet.ErrUnreadable) {
			t.Errorf("Read(%d): %v", i, err)
		}
	}
}

// book builds a minimal XLSX from parts; nil body leaves the part out.
type book map[string]string

func minimal(sheetData string) book {
	return book{
		"xl/workbook.xml": `<workbook xmlns="` + nsMain + `" xmlns:r="` + nsRel + `"><sheets><sheet name="S" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + relT + `worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId2" Type="` + relT + `sharedStrings" Target="sharedStrings.xml"/></Relationships>`,
		"xl/sharedStrings.xml":     `<sst xmlns="` + nsMain + `"><si><t>a</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="` + nsMain + `"><sheetData>` + sheetData + `</sheetData></worksheet>`,
	}
}

func (b book) zip(t testing.TB) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range b {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func read(t *testing.T, data []byte) (sheet.Table, error) {
	t.Helper()
	wb, err := Open(data)
	if err != nil {
		return sheet.Table{}, err
	}
	return wb.Read(0)
}

func TestCellForms(t *testing.T) {
	data := minimal(
		`<row><c t="inlineStr"><is><r><t>in</t></r><r><t xml:space="preserve">line </t></r></is></c><c t="s"><v>0</v></c>` +
			`<c t="str"><f>A1</f><v>x</v></c><c t="b"><v>true</v></c><c t="b"/><c t="n"><v>1E-3</v></c><c><v>2.50</v></c><c t="s"/><c t="d"><v>2026-11-30</v></c></row>` +
			`<row><c r="C2"><v>7</v></c><c><v>8</v></c></row>`).zip(t)
	got, err := read(t, data)
	if err != nil {
		t.Fatal(err)
	}
	want := sheet.Table{Width: 9, Rows: []sheet.Row{
		{Number: 1, Cells: []sheet.Cell{txt("inline "), txt("a"), txt("x"), boo("TRUE"), {}, num("1E-3"), num("2.5"), {}, txt("2026-11-30")}},
		{Number: 2, Cells: []sheet.Cell{{}, {}, num("7"), num("8")}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestNoSharedStringsAndChartSheet(t *testing.T) {
	b := minimal(`<row r="3"><c r="B3" t="inlineStr"><is><t>only</t></is></c></row>`)
	delete(b, "xl/sharedStrings.xml")
	b["xl/workbook.xml"] = `<workbook xmlns="` + nsMain + `" xmlns:r="` + nsRel + `"><workbookPr date1904="true"/><sheets>` +
		`<sheet name="Grafik" sheetId="2" r:id="rId9"/><sheet name="Lost" sheetId="3" r:id="rId8"/><sheet name="S" sheetId="1" r:id="rId1"/></sheets></workbook>`
	b["xl/_rels/workbook.xml.rels"] = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId9" Type="` + relT + `chartsheet" Target="chartsheets/sheet1.xml"/>` +
		`<Relationship Id="rId1" Type="` + relT + `worksheet" Target="/xl/worksheets/sheet1.xml"/></Relationships>`
	wb, err := Open(b.zip(t))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(wb.Sheets, []string{"S"}) || !wb.Date1904 {
		t.Fatalf("sheets %v %v", wb.Sheets, wb.Date1904)
	}
	got, err := wb.Read(0)
	if err != nil || len(got.Rows) != 1 || got.Rows[0].Number != 3 || got.Rows[0].Cell(1).Value != "only" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestLimits_SRSIMP002(t *testing.T) {
	var le *sheet.LimitError
	if _, err := Open(make([]byte, sheet.MaxFileBytes+1)); !errors.As(err, &le) || le.Limit != sheet.LimitFile {
		t.Fatalf("size: %v", err)
	}

	var rows strings.Builder
	for i := 1; i <= sheet.MaxRows+1; i++ {
		fmt.Fprintf(&rows, `<row r="%d"><c r="A%d"><v>%d</v></c></row>`, i, i, i)
	}
	if _, err := read(t, minimal(rows.String()).zip(t)); !errors.As(err, &le) || le.Limit != sheet.LimitRows {
		t.Fatalf("rows: %v", err)
	}
	if _, err := read(t, minimal(`<row r="1"><c r="AE1"><v>1</v></c></row>`).zip(t)); !errors.As(err, &le) || le.Limit != sheet.LimitColumns {
		t.Fatalf("columns: %v", err)
	}
	if got, err := read(t, minimal(`<row r="1"><c r="AD1"><v>1</v></c><c r="AE1"/></row>`).zip(t)); err != nil || got.Width != 30 {
		t.Fatalf("30th column with an empty 31st must pass: %v %v", got.Width, err)
	}
}

func TestBadFiles_ADR0028(t *testing.T) {
	bomb := minimal("")
	bomb["xl/worksheets/sheet1.xml"] = `<worksheet xmlns="` + nsMain + `"><sheetData>` + strings.Repeat(" ", MaxPartBytes+1) + `</sheetData></worksheet>`

	total := minimal("")
	pad := strings.Repeat(" ", 18<<20)
	total["xl/workbook.xml"] = strings.Replace(total["xl/workbook.xml"], "<sheets>", pad+"<sheets>", 1)
	total["xl/_rels/workbook.xml.rels"] = strings.Replace(total["xl/_rels/workbook.xml.rels"], "<Relationship ", pad+"<Relationship ", 1)
	total["xl/sharedStrings.xml"] = strings.Replace(total["xl/sharedStrings.xml"], "<si>", pad+"<si>", 1)

	many := minimal("")
	for i := 0; i < MaxEntries; i++ {
		many[fmt.Sprintf("xl/media/pad%d.bin", i)] = ""
	}

	withRels := func(target string) book {
		b := minimal("")
		b["xl/_rels/workbook.xml.rels"] = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + relT + `worksheet" Target="` + target + `"/></Relationships>`
		return b
	}
	missing := func(name string) book { b := minimal(""); delete(b, name); return b }
	sheetXML := minimal
	doctype := minimal("")
	doctype["xl/sharedStrings.xml"] = `<?xml version="1.0"?><!DOCTYPE sst [<!ENTITY a "aaaaaaaaaa">]><sst xmlns="` + nsMain + `"><si><t>&a;</t></si></sst>`
	entity := minimal("")
	entity["xl/sharedStrings.xml"] = `<sst xmlns="` + nsMain + `"><si><t>&xxe;</t></si></sst>`
	noSheets := minimal("")
	noSheets["xl/workbook.xml"] = `<workbook xmlns="` + nsMain + `"><sheets/></workbook>`
	badWorkbook := minimal("")
	badWorkbook["xl/workbook.xml"] = `<workbook><sheets>`
	badSST := minimal("")
	badSST["xl/sharedStrings.xml"] = `<sst><si><t>a</t>`
	missingSST := minimal("")
	missingSST["xl/_rels/workbook.xml.rels"] = strings.Replace(missingSST["xl/_rels/workbook.xml.rels"], `Target="sharedStrings.xml"`, `Target="nope.xml"`, 1)
	missingSheet := withRels("worksheets/nope.xml")

	cases := map[string][]byte{
		"not a zip":           []byte("Nama,Harga\nteh,5000\n"),
		"zip bomb part":       bomb.zip(t),
		"zip bomb total":      total.zip(t),
		"too many entries":    many.zip(t),
		"path outside xl":     withRels("../evil.xml").zip(t),
		"absolute outside xl": withRels("/docProps/app.xml").zip(t),
		"backslash path":      withRels(`worksheets\sheet1.xml`).zip(t),
		"missing workbook":    missing("xl/workbook.xml").zip(t),
		"missing rels":        missing("xl/_rels/workbook.xml.rels").zip(t),
		"missing sheet part":  missingSheet.zip(t),
		"missing shared part": missingSST.zip(t),
		"doctype":             doctype.zip(t),
		"unknown entity":      entity.zip(t),
		"no worksheet":        noSheets.zip(t),
		"truncated workbook":  badWorkbook.zip(t),
		"truncated sst":       badSST.zip(t),
		"bad row number":      sheetXML(`<row r="x"/>`).zip(t),
		"row order":           sheetXML(`<row r="2"/><row r="1"/>`).zip(t),
		"bad cell ref":        sheetXML(`<row><c r="1A"><v>1</v></c></row>`).zip(t),
		"cell ref too wide":   sheetXML(`<row><c r="ABCD1"><v>1</v></c></row>`).zip(t),
		"cell ref no row":     sheetXML(`<row><c r="A"><v>1</v></c></row>`).zip(t),
		"cell order":          sheetXML(`<row><c r="B1"><v>1</v></c><c r="A1"><v>1</v></c></row>`).zip(t),
		"cell outside row":    sheetXML(`<c><v>1</v></c>`).zip(t),
		"bad shared index":    sheetXML(`<row><c t="s"><v>5</v></c></row>`).zip(t),
		"bad shared text":     sheetXML(`<row><c t="s"><v>x</v></c></row>`).zip(t),
		"unknown cell type":   sheetXML(`<row><c t="zz"><v>1</v></c></row>`).zip(t),
	}
	trunc := func(data string) []byte {
		b := minimal("")
		b["xl/worksheets/sheet1.xml"] = data
		return b.zip(t)
	}
	cases["truncated cell"] = trunc(`<worksheet><sheetData><row><c>`)
	cases["truncated v"] = trunc(`<worksheet><sheetData><row><c><v>1`)
	cases["truncated formula"] = trunc(`<worksheet><sheetData><row><c><f>A1`)
	cases["doctype in sheet"] = trunc(`<!DOCTYPE x><worksheet/>`)
	cases["truncated inline str"] = trunc(`<worksheet><sheetData><row><c t="inlineStr"><is><t>a`)

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := read(t, data)
			if !errors.Is(err, sheet.ErrUnreadable) {
				t.Fatalf("want unreadable, got %v", err)
			}
			t.Log(err)
		})
	}
}

func TestCorruptEntry(t *testing.T) {
	data := minimal(`<row><c><v>1</v></c></row>`).zip(t)
	// Flip a byte inside the compressed sheet so the checksum or inflate fails.
	i := bytes.Index(data, []byte("xl/worksheets/sheet1.xml"))
	if i < 0 {
		t.Fatal("entry not found")
	}
	data[i+len("xl/worksheets/sheet1.xml")+4] ^= 0xff
	if _, err := read(t, data); err == nil {
		t.Fatal("corrupt entry must fail")
	}
}

// FuzzRead runs the reader on arbitrary sheet XML and arbitrary bytes: it must never
// panic and must return a table within the limits or an error (ADR-0028 decision 5).
func FuzzRead(f *testing.F) {
	f.Add([]byte(`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1"><f>1+1</f><v>2</v></c></row>`), false)
	f.Add([]byte(`<row><c t="inlineStr"><is><r><t>x</t></r></is></c><c t="e"><v>#REF!</v></c></row>`), false)
	f.Add([]byte(`<row r="9"><c r="AD9" t="b"><v>1</v></c></row>`), false)
	for _, name := range []string{"excel.xlsx", "libreoffice.xlsx", "google-sheets.xlsx"} {
		if data, err := os.ReadFile(filepath.Join("testdata", name)); err == nil {
			f.Add(data, true)
		}
	}
	f.Fuzz(func(t *testing.T, in []byte, raw bool) {
		data := in
		if !raw {
			data = minimal(string(in)).zip(t)
		}
		wb, err := Open(data)
		if err != nil {
			return
		}
		for i := range wb.Sheets {
			tb, err := wb.Read(i)
			if err != nil {
				continue
			}
			if len(tb.Rows) > sheet.MaxRows || tb.Width > sheet.MaxColumns {
				t.Fatalf("limits not enforced: %d rows, %d columns", len(tb.Rows), tb.Width)
			}
		}
	})
}
