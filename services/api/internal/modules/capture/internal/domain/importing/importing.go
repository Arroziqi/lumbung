// Package importing builds the import preview (SRS-IMP-004, 005, 009; BR-022, BR-023):
// the proposed column mapping of a table, rows read with a mapping, the rows grouped into
// transactions and each group turned into a draft by the entry parser. It is pure: the
// table comes from the readers, the history snapshot and dates from the caller.
package importing

import (
	"errors"
	"slices"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

// MaxGroupItems splits a group into transactions of at most this many rows (BR-023).
const MaxGroupItems = parser.MaxItems

// SampleCount is how many sample values a column shows (UX spec S-19 step 2).
const SampleCount = 3

// Columns that a mapping may name (BR-022 rule 2); ColSkip ignores a column.
var Columns = []string{
	parser.ColName, parser.ColQuantity, parser.ColUnit, parser.ColUnitPrice, parser.ColLineTotal,
	parser.ColCategory, parser.ColDate, parser.ColDescription, parser.ColStore, parser.ColReceipt, parser.ColSkip,
}

// Column describes one source column for the mapping step.
type Column struct {
	Index    int
	Header   string   // the header cell, "" without a header row
	Samples  []string // up to SampleCount non-empty values from the data rows
	Proposed string   // the proposed mapping, "" when nothing was recognized
}

// Layout is what the mapping step shows about a table (SRS-IMP-004).
type Layout struct {
	Columns   []Column
	Mapping   []string // proposed, one entry per column ("" = not recognized)
	HeaderRow int      // source row number of the header, 0 without one
	Guessed   bool     // headerless table guessed by content (BR-022 rule 4)
	DataRows  int
}

// Propose reads the header and proposes a mapping. More than sheet.MaxDataRows data
// rows is a LimitError (SRS-IMP-002).
func Propose(t sheet.Table) (Layout, error) {
	text := make([][]string, len(t.Rows))
	for i, r := range t.Rows {
		text[i] = make([]string, len(r.Cells))
		for j, c := range r.Cells {
			if c.Kind != sheet.Error {
				text[i][j] = strings.TrimSpace(c.Value)
			}
		}
	}
	mapping, header, guessed := parser.ProposeMapping(text)
	l := Layout{Guessed: guessed, DataRows: len(t.Rows) - header - 1}
	if l.DataRows > sheet.MaxDataRows {
		return Layout{}, &sheet.LimitError{Limit: sheet.LimitRows, Max: sheet.MaxDataRows}
	}
	if header >= 0 {
		l.HeaderRow = t.Rows[header].Number
	}
	l.Mapping = make([]string, t.Width)
	copy(l.Mapping, mapping)
	l.Columns = make([]Column, t.Width)
	for c := range t.Width {
		col := Column{Index: c, Proposed: l.Mapping[c], Samples: []string{}}
		if header >= 0 && c < len(text[header]) {
			col.Header = text[header][c]
		}
		for _, r := range text[header+1:] {
			if c < len(r) && r[c] != "" {
				col.Samples = append(col.Samples, r[c])
				if len(col.Samples) == SampleCount {
					break
				}
			}
		}
		l.Columns[c] = col
	}
	return l, nil
}

// Mapping errors (SRS-IMP-004).
var (
	ErrMappingWidth     = errors.New("importing: mapping does not have one entry per column")
	ErrMappingUnknown   = errors.New("importing: unknown column name")
	ErrMappingDuplicate = errors.New("importing: a column is mapped twice")
	ErrMappingName      = errors.New("importing: name is not mapped")
	ErrMappingPrice     = errors.New("importing: no price column is mapped")
)

// CheckMapping validates a user mapping for a table of width columns: one entry per
// column, known names, each name at most once except skip, and at least the name and
// one price column (SRS-IMP-004).
func CheckMapping(m []string, width int) error {
	if len(m) != width {
		return ErrMappingWidth
	}
	seen := map[string]bool{}
	for _, c := range m {
		if c == "" || c == parser.ColSkip {
			continue
		}
		if !slices.Contains(Columns, c) {
			return ErrMappingUnknown
		}
		if seen[c] {
			return ErrMappingDuplicate
		}
		seen[c] = true
	}
	switch {
	case !seen[parser.ColName]:
		return ErrMappingName
	case !seen[parser.ColUnitPrice] && !seen[parser.ColLineTotal]:
		return ErrMappingPrice
	}
	return nil
}

// Options are the inputs of a preview besides the table.
type Options struct {
	Mapping     []string      // checked with CheckMapping
	DefaultDate calendar.Date // for rows without a date (SRS-IMP-009)
	Ref         calendar.Date // today in the household timezone
	Date1904    bool          // XLSX date system for serial dates
	History     parser.History
}

// Group is one proposed transaction (BR-023).
type Group struct {
	Rows     []int // source row numbers (message numbers for a WhatsApp export)
	ItemRows []int // per draft item, its source row number
	Draft    parser.Draft
}

// Preview is what the check step shows (SRS-IMP-005). Nothing is stored.
type Preview struct {
	Groups    []Group
	RowCount  int       // data rows read
	Total     money.IDR // sum of the drafts' totals
	IssueRows int       // rows with a blocking issue (item issues, or any issue of their group)
}

type row struct {
	number  int
	cells   []string
	date    calendar.Date
	store   string
	receipt string
	issues  []parser.Issue // row issues, Item filled when the draft is built
}

// BuildPreview reads the data rows of t with opts.Mapping (already checked), decides
// each row's date, groups the rows (BR-023) and parses each group into a draft.
func BuildPreview(t sheet.Table, l Layout, opts Options) Preview {
	first := 0
	for i, r := range t.Rows {
		if r.Number == l.HeaderRow {
			first = i + 1
		}
	}
	rows := make([]row, 0, len(t.Rows)-first)
	for _, r := range t.Rows[first:] {
		if x, ok := readRow(r, opts); ok {
			rows = append(rows, x)
		}
	}
	type key struct {
		date           calendar.Date
		store, receipt string
		own            int // rows without store and receipt are a group each
	}
	var order []key
	byKey := map[key][]int{}
	for i, r := range rows {
		k := key{date: r.date, store: strings.ToLower(r.store), receipt: strings.ToLower(r.receipt)}
		if k.store == "" && k.receipt == "" {
			k.own = i + 1
		}
		if _, ok := byKey[k]; !ok {
			order = append(order, k)
		}
		byKey[k] = append(byKey[k], i)
	}
	// newest date first, then source order (UX spec S-19 step 3)
	slices.SortStableFunc(order, func(a, b key) int { return b.date.Time().Compare(a.date.Time()) })

	p := Preview{RowCount: len(rows)}
	for _, k := range order {
		idx := byKey[k]
		for len(idx) > 0 {
			n := min(len(idx), MaxGroupItems)
			g := buildGroup(rows, idx[:n], k.date, opts)
			p.Groups = append(p.Groups, g)
			p.Total += g.Draft.Total
			idx = idx[n:]
		}
	}
	for _, g := range p.Groups {
		p.IssueRows += issueRows(g)
	}
	return p
}

func buildGroup(rows []row, idx []int, date calendar.Date, opts Options) Group {
	cells := make([][]string, len(idx))
	g := Group{Rows: make([]int, len(idx))}
	for i, ri := range idx {
		cells[i], g.Rows[i] = rows[ri].cells, rows[ri].number
	}
	d, itemRows := parser.ParseRows(cells, opts.Mapping, date, opts.Ref, opts.History)
	g.ItemRows = make([]int, len(itemRows))
	itemOf := map[int]int{}
	for item, i := range itemRows {
		g.ItemRows[item] = g.Rows[i]
		itemOf[i] = item
	}
	// The date is decided per row (SRS-IMP-009): a draft-level date issue becomes an
	// issue on each item of the group, so it is shown and skipped with its rows.
	var kept []parser.Issue
	for _, is := range d.Issues {
		if is.Item < 0 && is.Field == "date" {
			for item := range d.Items {
				x := is
				x.Item = item
				kept = append(kept, x)
			}
			continue
		}
		kept = append(kept, is)
	}
	for i, ri := range idx {
		for _, is := range rows[ri].issues {
			is.Item = -1
			if item, ok := itemOf[i]; ok {
				is.Item = item
			}
			kept = append(kept, is)
		}
	}
	d.Issues = kept
	g.Draft = d
	return g
}

// issueRows counts the rows of g with a blocking issue.
func issueRows(g Group) int {
	if len(g.Draft.Issues) == 0 {
		return 0
	}
	marked := map[int]bool{}
	for _, is := range g.Draft.Issues {
		if is.Item < 0 {
			return len(g.Rows)
		}
		marked[g.ItemRows[is.Item]] = true
	}
	return len(marked)
}

// readRow turns the mapped cells of a source row into parser text and decides its
// date. A row whose mapped cells are all empty is not a data row (ok false).
func readRow(r sheet.Row, opts Options) (row, bool) {
	out := row{number: r.Number, cells: make([]string, len(opts.Mapping)), date: opts.DefaultDate}
	var dateCell sheet.Cell
	for c, col := range opts.Mapping {
		cell := r.Cell(c)
		if col == "" || col == parser.ColSkip {
			continue
		}
		if cell.Kind == sheet.Error {
			out.issues = append(out.issues, parser.Issue{Code: parser.IssueUnparsedLine, Field: "line", Text: cell.Value})
			continue
		}
		v := strings.TrimSpace(cell.Value)
		if cell.Kind == sheet.Number {
			v = normalizeNumber(v, col)
		}
		out.cells[c] = v
		switch col {
		case parser.ColDate:
			dateCell = sheet.Cell{Value: v, Kind: cell.Kind}
		case parser.ColStore:
			out.store = v
		case parser.ColReceipt:
			out.receipt = v
		}
	}
	if slices.IndexFunc(out.cells, func(v string) bool { return v != "" }) < 0 && len(out.issues) == 0 {
		return out, false
	}
	if dateCell.Value == "" {
		return out, true
	}
	var d calendar.Date
	var ok bool
	if dateCell.Kind == sheet.Number {
		d, ok = sheet.SerialDate(dateCell.Value, opts.Date1904)
	} else {
		d, ok = parser.DateOf(dateCell.Value, opts.Ref)
	}
	if !ok {
		out.issues = append(out.issues, parser.Issue{Code: parser.IssueAmbiguousDate, Field: "date", Choices: []string{}, Text: dateCell.Value})
		return out, true
	}
	out.date = d
	return out, true
}

// normalizeNumber writes an XLSX number cell so the table rules read it as written
// (D2-16): money is rounded half up to whole rupiah, a quantity to 3 decimals. Other
// columns and exponent forms stay as written.
func normalizeNumber(v, col string) string {
	switch col {
	case parser.ColUnitPrice, parser.ColLineTotal:
		return roundDecimal(v, 0)
	case parser.ColQuantity:
		return roundDecimal(v, 3)
	}
	return v
}

// roundDecimal rounds a plain decimal string half up (away from zero) to places
// decimals; anything else is returned unchanged.
func roundDecimal(v string, places int) string {
	neg := strings.HasPrefix(v, "-")
	body := strings.TrimPrefix(v, "-")
	whole, frac, _ := strings.Cut(body, ".")
	if whole == "" || !digits(whole) || !digits(frac) || len(whole) > 15 {
		return v
	}
	if len(frac) <= places {
		return v
	}
	up := frac[places] >= '5'
	keep := []byte(whole + frac[:places])
	if up {
		i := len(keep) - 1
		for ; i >= 0 && keep[i] == '9'; i-- {
			keep[i] = '0'
		}
		if i < 0 {
			keep = append([]byte{'1'}, keep...)
		} else {
			keep[i]++
		}
	}
	s := string(keep)
	if places > 0 {
		s = s[:len(s)-places] + "." + s[len(s)-places:]
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if neg && strings.Trim(s, "0.") != "" {
		s = "-" + s
	}
	return s
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// WhatsApp builds the preview of a pasted WhatsApp export: one group per message
// (BR-030 rule 3, D2-14), parsed like S-06 text.
func WhatsApp(text string, ref calendar.Date, h parser.History) Preview {
	drafts := parser.Parse(parser.Input{Text: text, Ref: ref, History: h})
	p := Preview{RowCount: len(drafts)}
	for i, d := range drafts {
		g := Group{Rows: []int{i + 1}, ItemRows: make([]int, len(d.Items)), Draft: d}
		for j := range g.ItemRows {
			g.ItemRows[j] = i + 1
		}
		p.Groups = append(p.Groups, g)
		p.Total += d.Total
		p.IssueRows += issueRows(g)
	}
	slices.SortStableFunc(p.Groups, func(a, b Group) int { return b.Draft.Date.Time().Compare(a.Draft.Date.Time()) })
	return p
}
