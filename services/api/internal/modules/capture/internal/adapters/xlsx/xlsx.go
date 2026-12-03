// Package xlsx is the minimal XLSX reader of ADR-0028: archive/zip and encoding/xml
// only, cached values only (formulas are never evaluated), and safety limits for
// untrusted uploads (file size, ZIP entries, uncompressed bytes, no DOCTYPE, parts only
// under xl/). It returns the capture sheet.Table of one worksheet.
package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"

	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

// Safety limits of ADR-0028 decision 4.
const (
	MaxEntries    = 100
	MaxPartBytes  = 20 << 20 // uncompressed bytes of one XML part
	MaxTotalBytes = 50 << 20 // uncompressed bytes of all parts read from one file
)

const (
	relWorksheet     = "/worksheet"
	relSharedStrings = "/sharedStrings"
	maxColumnLetters = 3 // XFD, the last Excel column
)

// Workbook is an opened XLSX file: its worksheets and shared strings.
type Workbook struct {
	// Sheets are the worksheet names in workbook order (chart sheets are left out).
	Sheets []string
	// Date1904 tells SerialDate which date system the file uses.
	Date1904 bool

	parts   map[string]*zip.File
	targets []string // worksheet part path per Sheets index
	strings []string
	budget  int64 // uncompressed bytes still allowed
}

// Open checks the limits and reads the workbook, its relationships and the shared
// strings. Every failure that is not a limit is sheet.ErrUnreadable.
func Open(data []byte) (*Workbook, error) {
	if len(data) > sheet.MaxFileBytes {
		return nil, &sheet.LimitError{Limit: sheet.LimitFile, Max: sheet.MaxFileBytes}
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, sheet.Unreadable("not a ZIP archive")
	}
	if len(zr.File) > MaxEntries {
		return nil, sheet.Unreadable("more than %d ZIP entries", MaxEntries)
	}
	w := &Workbook{parts: make(map[string]*zip.File, len(zr.File)), budget: MaxTotalBytes}
	for _, f := range zr.File {
		w.parts[f.Name] = f
	}
	rels, err := w.readRels("xl/_rels/workbook.xml.rels")
	if err != nil {
		return nil, err
	}
	if err := w.readWorkbook(rels); err != nil {
		return nil, err
	}
	if len(w.Sheets) == 0 {
		return nil, sheet.Unreadable("no worksheet")
	}
	for _, r := range rels {
		if strings.HasSuffix(r.Type, relSharedStrings) {
			if err := w.readSharedStrings(r.Target); err != nil {
				return nil, err
			}
			break
		}
	}
	return w, nil
}

// Read returns the non-empty rows of worksheet index (0 = the first sheet, SRS-IMP-002).
func (w *Workbook) Read(index int) (sheet.Table, error) {
	if index < 0 || index >= len(w.Sheets) {
		return sheet.Table{}, sheet.Unreadable("no sheet %d", index)
	}
	d, closer, err := w.open(w.targets[index])
	if err != nil {
		return sheet.Table{}, err
	}
	defer closer()
	return w.readSheet(d)
}

type rel struct{ ID, Type, Target string }

func (w *Workbook) readRels(name string) ([]rel, error) {
	d, closer, err := w.open(name)
	if err != nil {
		return nil, err
	}
	defer closer()
	var out []rel
	for {
		tok, err := d.next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "Relationship" {
			r := rel{ID: attr(se, "Id"), Type: attr(se, "Type")}
			if attr(se, "TargetMode") == "External" {
				continue
			}
			if r.Target, err = partPath(attr(se, "Target")); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
	}
}

// partPath resolves a relationship target against xl/ and rejects anything outside it.
func partPath(target string) (string, error) {
	var p string
	if strings.HasPrefix(target, "/") {
		p = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		p = path.Join("xl", target)
	}
	if !strings.HasPrefix(p, "xl/") || strings.Contains(target, "\\") {
		return "", sheet.Unreadable("part outside xl/: %q", target)
	}
	return p, nil
}

func (w *Workbook) readWorkbook(rels []rel) error {
	byID := make(map[string]rel, len(rels))
	for _, r := range rels {
		byID[r.ID] = r
	}
	d, closer, err := w.open("xl/workbook.xml")
	if err != nil {
		return err
	}
	defer closer()
	for {
		tok, err := d.next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "workbookPr":
			v := attr(se, "date1904")
			w.Date1904 = v == "1" || v == "true"
		case "sheet":
			r, ok := byID[relID(se)]
			if !ok || !strings.HasSuffix(r.Type, relWorksheet) {
				continue // chart sheet or dangling reference
			}
			w.Sheets = append(w.Sheets, attr(se, "name"))
			w.targets = append(w.targets, r.Target)
		}
	}
}

// relID returns the r:id attribute of a <sheet>, whatever its prefix.
func relID(se xml.StartElement) string {
	for _, a := range se.Attr {
		if a.Name.Local == "id" && strings.HasSuffix(a.Name.Space, "/relationships") {
			return a.Value
		}
	}
	return ""
}

func (w *Workbook) readSharedStrings(name string) error {
	d, closer, err := w.open(name)
	if err != nil {
		return err
	}
	defer closer()
	for {
		tok, err := d.next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "si" {
			s, err := d.text("si")
			if err != nil {
				return err
			}
			w.strings = append(w.strings, s)
		}
	}
}

// readSheet streams <sheetData>. Rows and cells without an r attribute follow the
// previous one, as the format allows.
func (w *Workbook) readSheet(d *decoder) (sheet.Table, error) {
	var b sheet.Builder
	rowNum := 0
	var cells []sheet.Cell
	col := -1
	inRow := false
	for {
		tok, err := d.next()
		if err == io.EOF {
			return b.Table(), nil
		}
		if err != nil {
			return sheet.Table{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				n := rowNum + 1
				if r := attr(t, "r"); r != "" {
					if n, err = strconv.Atoi(r); err != nil || n <= rowNum {
						return sheet.Table{}, sheet.Unreadable("bad row number %q", r)
					}
				}
				rowNum, cells, col, inRow = n, cells[:0], -1, true
			case "c":
				if !inRow {
					return sheet.Table{}, sheet.Unreadable("cell outside a row")
				}
				c := col + 1
				if r := attr(t, "r"); r != "" {
					if c, err = columnOf(r); err != nil || c <= col {
						return sheet.Table{}, sheet.Unreadable("bad cell reference %q", r)
					}
				}
				col = c
				cell, err := w.readCell(d, attr(t, "t"))
				if err != nil {
					return sheet.Table{}, err
				}
				if cell.Empty() {
					continue
				}
				if col >= sheet.MaxColumns {
					return sheet.Table{}, &sheet.LimitError{Limit: sheet.LimitColumns, Max: sheet.MaxColumns}
				}
				for len(cells) < col {
					cells = append(cells, sheet.Cell{})
				}
				cells = append(cells, cell)
			}
		case xml.EndElement:
			if t.Name.Local == "row" {
				inRow = false
				if err := b.Add(rowNum, cells); err != nil {
					return sheet.Table{}, err
				}
			}
		}
	}
}

// readCell reads the inside of a <c> of type typ: the cached <v> or the inline string.
func (w *Workbook) readCell(d *decoder, typ string) (sheet.Cell, error) {
	var v, inline string
	for {
		tok, err := d.next()
		if err != nil {
			if err == io.EOF {
				err = sheet.Unreadable("unexpected end of sheet")
			}
			return sheet.Cell{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "v":
				if v, err = d.text("v"); err != nil {
					return sheet.Cell{}, err
				}
			case "is":
				if inline, err = d.text("is"); err != nil {
					return sheet.Cell{}, err
				}
			default: // <f> and extensions: formulas are never evaluated
				if err := d.skip(); err != nil {
					return sheet.Cell{}, err
				}
			}
		case xml.EndElement:
			return w.cellValue(typ, v, inline)
		}
	}
}

func (w *Workbook) cellValue(typ, v, inline string) (sheet.Cell, error) {
	switch typ {
	case "s":
		if v == "" {
			return sheet.Cell{}, nil
		}
		i, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || i < 0 || i >= len(w.strings) {
			return sheet.Cell{}, sheet.Unreadable("bad shared string index %q", v)
		}
		return sheet.Cell{Value: w.strings[i]}, nil
	case "inlineStr":
		return sheet.Cell{Value: inline}, nil
	case "str", "d":
		return sheet.Cell{Value: v}, nil
	case "b":
		switch strings.TrimSpace(v) {
		case "1", "true":
			return sheet.Cell{Value: "TRUE", Kind: sheet.Bool}, nil
		case "":
			return sheet.Cell{}, nil
		default:
			return sheet.Cell{Value: "FALSE", Kind: sheet.Bool}, nil
		}
	case "e":
		return sheet.Cell{Value: v, Kind: sheet.Error}, nil
	case "", "n":
		if v == "" {
			return sheet.Cell{}, nil
		}
		return sheet.Cell{Value: trimZeros(strings.TrimSpace(v)), Kind: sheet.Number}, nil
	default:
		return sheet.Cell{}, sheet.Unreadable("unknown cell type %q", typ)
	}
}

// trimZeros drops trailing zeros of a plain decimal fraction ("75000.0" → "75000",
// "1.50" → "1.5"), as some producers write them; other forms stay as written.
func trimZeros(v string) string {
	whole, frac, ok := strings.Cut(v, ".")
	if !ok || strings.ContainsAny(frac, "eE") || strings.ContainsAny(whole, "eE") {
		return v
	}
	frac = strings.TrimRight(frac, "0")
	if frac == "" {
		return whole
	}
	return whole + "." + frac
}

// columnOf returns the 0-based column of a cell reference such as "AB12".
func columnOf(ref string) (int, error) {
	col, n := 0, 0
	for n < len(ref) && ref[n] >= 'A' && ref[n] <= 'Z' {
		col = col*26 + int(ref[n]-'A'+1)
		n++
	}
	if n == 0 || n > maxColumnLetters || n == len(ref) {
		return 0, errors.New("bad reference")
	}
	if _, err := strconv.Atoi(ref[n:]); err != nil {
		return 0, err
	}
	return col - 1, nil
}

func attr(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local && a.Name.Space == "" {
			return a.Value
		}
	}
	return ""
}

// open returns a guarded decoder over the part name.
func (w *Workbook) open(name string) (*decoder, func(), error) {
	f, ok := w.parts[name]
	if !ok {
		return nil, nil, sheet.Unreadable("missing part %s", name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, nil, sheet.Unreadable("part %s: %v", name, err)
	}
	lr := &limitReader{r: rc, part: MaxPartBytes, total: &w.budget}
	xd := xml.NewDecoder(lr)
	xd.Strict = true
	xd.Entity = nil // only the five predefined entities
	return &decoder{xd: xd}, func() { _ = rc.Close() }, nil
}

// errTooBig is the ZIP bomb guard (ADR-0028: 20 MB per part, 50 MB per file).
var errTooBig = sheet.Unreadable("uncompressed size limit exceeded")

// limitReader fails, rather than truncates, once a part or the file budget is spent.
type limitReader struct {
	r     io.Reader
	part  int64
	total *int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	l.part -= int64(n)
	*l.total -= int64(n)
	if l.part < 0 || *l.total < 0 {
		return 0, errTooBig
	}
	return n, err
}

// decoder wraps the XML decoder: it rejects a DOCTYPE anywhere (no entity expansion)
// and maps syntax errors to sheet.ErrUnreadable.
type decoder struct{ xd *xml.Decoder }

func (d *decoder) next() (xml.Token, error) {
	tok, err := d.xd.Token()
	if err != nil {
		if err == io.EOF || errors.Is(err, sheet.ErrUnreadable) {
			return nil, err
		}
		return nil, sheet.Unreadable("xml: %v", err)
	}
	if dir, ok := tok.(xml.Directive); ok && bytes.HasPrefix(bytes.TrimSpace(dir), []byte("DOCTYPE")) {
		return nil, sheet.Unreadable("DOCTYPE is not allowed")
	}
	return tok, nil
}

// text returns the concatenated <t> texts inside the element end (shared string items
// and inline strings, rich-text runs included), leaving out phonetic runs (<rPh>).
// For <v> it returns the character data.
func (d *decoder) text(end string) (string, error) {
	var sb strings.Builder
	inT := end == "v"
	for {
		tok, err := d.next()
		if err != nil {
			if err == io.EOF {
				err = sheet.Unreadable("unexpected end in <%s>", end)
			}
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inT = true
			case "rPh", "phoneticPr":
				if err := d.skip(); err != nil {
					return "", err
				}
			}
		case xml.CharData:
			if inT {
				sb.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case end:
				return sb.String(), nil
			case "t":
				inT = false
			}
		}
	}
}

// skip consumes the rest of the current element.
func (d *decoder) skip() error {
	depth := 1
	for depth > 0 {
		tok, err := d.next()
		if err != nil {
			if err == io.EOF {
				err = sheet.Unreadable("unexpected end of part")
			}
			return err
		}
		switch tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
	}
	return nil
}
