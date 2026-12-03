// Command gen writes the producer fixtures of the XLSX reader tests (ADR-0028 decision 5).
//
//	go run ./internal/modules/capture/internal/adapters/xlsx/testdata/gen
//
// Each file holds the same table (see ../README.md) with the part layout and XML habits
// of one producer: Microsoft Excel (Windows and the Mac 1904 date system), LibreOffice
// Calc and Google Sheets. They are reconstructions, not saved by those programs; a real
// export of the same table can replace a file without changing the tests.
package main

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	nsMain = `http://schemas.openxmlformats.org/spreadsheetml/2006/main`
	nsRel  = `http://schemas.openxmlformats.org/officeDocument/2006/relationships`
	nsPkg  = `http://schemas.openxmlformats.org/package/2006/relationships`
	relT   = `http://schemas.openxmlformats.org/officeDocument/2006/relationships/`
	decl   = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
)

type part struct{ name, body string }

func main() {
	dir := filepath.Join("internal", "modules", "capture", "internal", "adapters", "xlsx", "testdata")
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	files := map[string][]part{
		"excel.xlsx":          excel(false),
		"excel-mac-1904.xlsx": excel(true),
		"libreoffice.xlsx":    libreOffice(),
		"google-sheets.xlsx":  googleSheets(),
	}
	for name, parts := range files {
		if err := write(filepath.Join(dir, name), parts); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func write(file string, parts []part) error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	stamp := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	for _, p := range parts {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: p.name, Method: zip.Deflate, Modified: stamp})
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(p.body)); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}

func contentTypes(extra string) part {
	return part{"[Content_Types].xml", decl + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
		extra +
		`<Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
		`</Types>`}
}

func rootRels() part {
	return part{"_rels/.rels", decl + `<Relationships xmlns="` + nsPkg + `">` +
		`<Relationship Id="rId1" Type="` + relT + `officeDocument" Target="xl/workbook.xml"/></Relationships>`}
}

func styles() part {
	return part{"xl/styles.xml", decl + `<styleSheet xmlns="` + nsMain + `"><numFmts count="1"><numFmt numFmtId="164" formatCode="dd/mm/yyyy"/></numFmts>` +
		`<fonts count="1"><font><sz val="11"/><name val="Calibri"/></font></fonts><fills count="1"><fill><patternFill patternType="none"/></fill></fills>` +
		`<borders count="1"><border/></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs></styleSheet>`}
}

// sst is the shared string table every producer writes in this order.
// Index: 0 Tanggal 1 Nama barang 2 Jumlah 3 Satuan 4 Harga 5 Total 6 Toko 7 Lunas
// 8 Beras 9 kg 10 Toko Ani 11 Telur 12 02/12/2026 13 Minyak goreng (rich text)
// 14 liter 15 Sabun 16 pcs
func sst(richMinyak string, phonetic bool) part {
	plain := []string{"Tanggal", "Nama barang", "Jumlah", "Satuan", "Harga", "Total", "Toko", "Lunas",
		"Beras", "kg", "Toko Ani", "Telur", "02/12/2026"}
	var b strings.Builder
	b.WriteString(decl + `<sst xmlns="` + nsMain + `" count="22" uniqueCount="17">`)
	for i, s := range plain {
		if phonetic && i == 8 { // Excel keeps phonetic guides; they are not cell text
			b.WriteString(`<si><t>` + s + `</t><rPh sb="0" eb="5"><t>BERASU</t></rPh><phoneticPr fontId="1"/></si>`)
			continue
		}
		b.WriteString(`<si><t>` + s + `</t></si>`)
	}
	b.WriteString(richMinyak)
	b.WriteString(`<si><t>liter</t></si><si><t>Sabun</t></si><si><t>pcs</t></si></sst>`)
	return part{"xl/sharedStrings.xml", b.String()}
}

// cells writes the eight-column table. dates are the serials of 30 Nov, 1 Dec and
// 3 Dec 2026 in the file's date system; c formats one cell.
type cellFn func(ref, typ, style, formula, value string) string

func table(c cellFn, row func(n int, body string) string, dates [3]string, fNum func(string) string) string {
	r := func(n int, cs ...string) string { return row(n, strings.Join(cs, "")) }
	return r(1, c("A1", "s", "", "", "0"), c("B1", "s", "", "", "1"), c("C1", "s", "", "", "2"), c("D1", "s", "", "", "3"),
		c("E1", "s", "", "", "4"), c("F1", "s", "", "", "5"), c("G1", "s", "", "", "6"), c("H1", "s", "", "", "7")) +
		r(2, c("A2", "", "1", "", dates[0]), c("B2", "s", "", "", "8"), c("C2", "", "", "", "5"), c("D2", "s", "", "", "9"),
			c("E2", "", "", "", "15000"), c("F2", "", "", "C2*E2", fNum("75000")), c("G2", "s", "", "", "10"), c("H2", "b", "", "", "1")) +
		r(3, c("A3", "", "1", "", dates[1]), c("B3", "s", "", "", "11"), c("C3", "", "", "", "1.5"), c("D3", "s", "", "", "9"),
			c("E3", "", "", "", "28000"), c("F3", "", "", "C3*E3", fNum("42000")), c("H3", "b", "", "", "0")) +
		r(4, c("A4", "s", "", "", "12"), c("B4", "s", "", "", "13"), c("C4", "", "", "", "2"), c("D4", "s", "", "", "14"),
			c("E4", "", "", "", "18500"), c("F4", "", "", "C4*E4", fNum("37000")), c("G4", "s", "", "", "10")) +
		r(6, c("A6", "", "1", "", dates[2]), c("B6", "s", "", "", "15"), c("C6", "", "", "", "1"), c("D6", "s", "", "", "16"),
			c("E6", "", "", "", "4500"), c("F6", "e", "", "NA()", "#N/A"))
}

func worksheet(head, data, tail string) part {
	return part{"xl/worksheets/sheet1.xml", decl + head + `<sheetData>` + data + `</sheetData>` + tail + `</worksheet>`}
}

// excel: Microsoft 365 on Windows (or Mac with the 1904 date system): markup
// compatibility namespaces, spans and dyDescent on rows, an empty Toko cell with only
// a style, a theme part and docProps.
func excel(date1904 bool) []part {
	dates := [3]string{"46356", "46357", "46359"}
	pr := `<workbookPr defaultThemeVersion="166925"/>`
	if date1904 {
		dates = [3]string{"44894", "44895", "44897"}
		pr = `<workbookPr date1904="1" defaultThemeVersion="166925"/>`
	}
	c := func(ref, typ, style, formula, value string) string {
		a := ` r="` + ref + `"`
		if style != "" {
			a += ` s="` + style + `"`
		}
		if typ != "" {
			a += ` t="` + typ + `"`
		}
		f := ""
		if formula != "" {
			f = `<f>` + formula + `</f>`
		}
		return `<c` + a + `>` + f + `<v>` + value + `</v></c>`
	}
	row := func(n int, body string) string {
		if n == 3 { // an empty but styled cell, as Excel writes after clearing it
			body = strings.Replace(body, `<c r="H3"`, `<c r="G3" s="1"/><c r="H3"`, 1)
		}
		return fmt.Sprintf(`<row r="%d" spans="1:8" x14ac:dyDescent="0.25">%s</row>`, n, body)
	}
	head := `<worksheet xmlns="` + nsMain + `" xmlns:r="` + nsRel + `" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" ` +
		`mc:Ignorable="x14ac xr" xmlns:x14ac="http://schemas.microsoft.com/office/spreadsheetml/2009/9/ac" xmlns:xr="http://schemas.microsoft.com/office/spreadsheetml/2014/revision">` +
		`<dimension ref="A1:H6"/><sheetViews><sheetView tabSelected="1" workbookViewId="0"/></sheetViews><sheetFormatPr defaultRowHeight="15" x14ac:dyDescent="0.25"/>` +
		`<cols><col min="2" max="2" width="14" customWidth="1"/></cols>`
	tail := `<pageMargins left="0.7" right="0.7" top="0.75" bottom="0.75" header="0.3" footer="0.3"/>`
	rich := `<si><r><rPr><b/><sz val="11"/><rFont val="Calibri"/></rPr><t xml:space="preserve">Minyak </t></r><r><rPr><sz val="11"/><rFont val="Calibri"/></rPr><t>goreng</t></r></si>`
	return []part{
		contentTypes(`<Override PartName="/xl/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>`),
		rootRels(),
		{"docProps/app.xml", decl + `<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>Microsoft Excel</Application></Properties>`},
		{"xl/workbook.xml", decl + `<workbook xmlns="` + nsMain + `" xmlns:r="` + nsRel + `" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" mc:Ignorable="x15">` +
			`<fileVersion appName="xl" lastEdited="7" lowestEdited="7" rupBuild="27425"/>` + pr +
			`<bookViews><workbookView xWindow="-110" yWindow="-110" windowWidth="19420" windowHeight="10300"/></bookViews>` +
			`<sheets><sheet name="Belanja" sheetId="1" r:id="rId1"/></sheets><calcPr calcId="191029"/></workbook>`},
		{"xl/_rels/workbook.xml.rels", decl + `<Relationships xmlns="` + nsPkg + `">` +
			`<Relationship Id="rId3" Type="` + relT + `styles" Target="styles.xml"/>` +
			`<Relationship Id="rId2" Type="` + relT + `theme" Target="theme/theme1.xml"/>` +
			`<Relationship Id="rId1" Type="` + relT + `worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId4" Type="` + relT + `sharedStrings" Target="sharedStrings.xml"/></Relationships>`},
		{"xl/theme/theme1.xml", decl + `<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Office Theme"/>`},
		styles(),
		sst(rich, true),
		worksheet(head, table(c, row, dates, func(s string) string { return s }), tail),
	}
}

// libreOffice: Calc writes absolute relationship targets in older versions, t="n" on
// numbers, aca="false" on formulas, state="visible" on sheets and date1904="false".
func libreOffice() []part {
	c := func(ref, typ, style, formula, value string) string {
		if typ == "" {
			typ = "n"
		}
		if style == "" {
			style = "0"
		}
		f := ""
		if formula != "" {
			f = `<f aca="false">` + formula + `</f>`
		}
		return `<c r="` + ref + `" s="` + style + `" t="` + typ + `">` + f + `<v>` + value + `</v></c>`
	}
	row := func(n int, body string) string {
		return fmt.Sprintf(`<row r="%d" customFormat="false" ht="12.8" hidden="false" customHeight="false" outlineLevel="0" collapsed="false">%s</row>`, n, body)
	}
	head := `<worksheet xmlns="` + nsMain + `" xmlns:r="` + nsRel + `" xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing">` +
		`<sheetPr filterMode="false"><pageSetUpPr fitToPage="false"/></sheetPr><dimension ref="A1:H6"/>` +
		`<sheetViews><sheetView showFormulas="false" tabSelected="true" workbookViewId="0"/></sheetViews><sheetFormatPr defaultColWidth="11.53515625" defaultRowHeight="12.8"/>`
	rich := `<si><r><rPr><b val="true"/><sz val="10"/><rFont val="Arial"/><family val="2"/></rPr><t xml:space="preserve">Minyak </t></r><r><rPr><sz val="10"/><rFont val="Arial"/><family val="2"/></rPr><t xml:space="preserve">goreng</t></r></si>`
	return []part{
		contentTypes(""),
		rootRels(),
		{"docProps/app.xml", decl + `<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>LibreOffice/24.8.3.2$Linux_X86_64</Application></Properties>`},
		{"xl/workbook.xml", decl + `<workbook xmlns="` + nsMain + `" xmlns:r="` + nsRel + `"><fileVersion appName="Calc"/>` +
			`<workbookPr backupFile="false" showObjects="all" date1904="false"/><workbookProtection/>` +
			`<sheets><sheet name="Lembar1" sheetId="1" state="visible" r:id="rId2"/></sheets><calcPr iterateCount="100" refMode="A1" iterate="false" iterateDelta="0.001"/></workbook>`},
		{"xl/_rels/workbook.xml.rels", decl + `<Relationships xmlns="` + nsPkg + `">` +
			`<Relationship Id="rId1" Type="` + relT + `styles" Target="/xl/styles.xml"/>` +
			`<Relationship Id="rId2" Type="` + relT + `worksheet" Target="/xl/worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId3" Type="` + relT + `sharedStrings" Target="/xl/sharedStrings.xml"/></Relationships>`},
		styles(),
		sst(rich, false),
		worksheet(head, table(c, row, [3]string{"46356", "46357", "46359"}, func(s string) string { return s }),
			`<printOptions headings="false" gridLines="false"/>`),
	}
}

// googleSheets: no row attributes beyond r, cached formula numbers with a trailing
// ".0", a second sheet with a text formula (t="str"), and an external hyperlink
// relationship on the sheet.
func googleSheets() []part {
	c := func(ref, typ, style, formula, value string) string {
		a := ` r="` + ref + `"`
		if style == "" {
			style = "2"
		}
		a += ` s="` + style + `"`
		if typ != "" {
			a += ` t="` + typ + `"`
		}
		f := ""
		if formula != "" {
			f = `<f>` + formula + `</f>`
		}
		return `<c` + a + `>` + f + `<v>` + value + `</v></c>`
	}
	row := func(n int, body string) string { return fmt.Sprintf(`<row r="%d">%s</row>`, n, body) }
	head := `<worksheet xmlns:xm="http://schemas.microsoft.com/office/excel/2006/main" xmlns:x14ac="http://schemas.microsoft.com/office/spreadsheetml/2009/9/ac" ` +
		`xmlns:x14="http://schemas.microsoft.com/office/spreadsheetml/2009/9/main" xmlns:mv="urn:schemas-microsoft-com:mac:vml" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" ` +
		`xmlns:mx="http://schemas.microsoft.com/office/mac/excel/2008/main" xmlns:r="` + nsRel + `" xmlns="` + nsMain + `">` +
		`<sheetPr><outlinePr summaryBelow="0" summaryRight="0"/></sheetPr><sheetFormatPr customHeight="1" defaultColWidth="12.63" defaultRowHeight="15.75"/>`
	rich := `<si><r><rPr><b/><color rgb="FF000000"/><sz val="10.0"/></rPr><t xml:space="preserve">Minyak </t></r><r><rPr><color rgb="FF000000"/><sz val="10.0"/></rPr><t>goreng</t></r></si>`
	second := decl + `<worksheet xmlns="` + nsMain + `" xmlns:r="` + nsRel + `"><sheetData>` +
		`<row r="1"><c r="A1" s="2" t="s"><v>5</v></c><c r="B1" s="2" t="str"><f>CONCATENATE("Rp";SUM(Belanja!F2:F4))</f><v>Rp154000</v></c></row>` +
		`</sheetData><hyperlinks><hyperlink r:id="rId1" ref="A1"/></hyperlinks></worksheet>`
	return []part{
		contentTypes(`<Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`),
		rootRels(),
		{"xl/workbook.xml", decl + `<workbook xmlns="` + nsMain + `" xmlns:r="` + nsRel + `"><workbookPr/>` +
			`<sheets><sheet state="visible" name="Belanja" sheetId="1" r:id="rId3"/><sheet state="visible" name="Rekap" sheetId="2" r:id="rId4"/></sheets><definedNames/><calcPr/></workbook>`},
		{"xl/_rels/workbook.xml.rels", decl + `<Relationships xmlns="` + nsPkg + `">` +
			`<Relationship Id="rId1" Type="` + relT + `styles" Target="styles.xml"/>` +
			`<Relationship Id="rId2" Type="` + relT + `sharedStrings" Target="sharedStrings.xml"/>` +
			`<Relationship Id="rId3" Type="` + relT + `worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId4" Type="` + relT + `worksheet" Target="worksheets/sheet2.xml"/></Relationships>`},
		{"xl/worksheets/_rels/sheet2.xml.rels", decl + `<Relationships xmlns="` + nsPkg + `">` +
			`<Relationship Id="rId1" Type="` + relT + `hyperlink" Target="https://example.com/" TargetMode="External"/></Relationships>`},
		styles(),
		sst(rich, false),
		worksheet(head, table(c, row, [3]string{"46356", "46357", "46359"}, func(s string) string { return s + ".0" }), ""),
		{"xl/worksheets/sheet2.xml", second},
	}
}
