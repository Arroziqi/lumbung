// Package sheet holds the table read from an import source (CSV, XLSX or a pasted
// spreadsheet range) before columns are mapped: rows of cells with their spreadsheet row
// numbers, the import limits of SRS-IMP-002, and Excel serial dates (ADR-0028).
// It is pure: the readers live in capture/internal/adapters.
package sheet

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
)

// Import limits (SRS-IMP-002).
const (
	MaxFileBytes = 1 << 20 // 1 MB for a file or pasted text
	MaxDataRows  = 1000    // data rows, header excluded
	MaxColumns   = 30
	// MaxRows is what a reader accepts before the header is known: the data rows plus
	// one header row. The exact data-row count is checked again after mapping.
	MaxRows = MaxDataRows + 1
)

// Limit names carried by LimitError.
const (
	LimitFile    = "file_size"
	LimitRows    = "rows"
	LimitColumns = "columns"
)

// LimitError reports the import limit that was exceeded (SRS-IMP-002: "the limit named").
type LimitError struct {
	Limit string // LimitFile, LimitRows or LimitColumns
	Max   int
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("sheet: %s limit exceeded (max %d)", e.Limit, e.Max)
}

// ErrUnreadable means the source is not a readable CSV or XLSX (malformed, unsafe or
// in another encoding). The UI asks to save it again as XLSX or CSV (UX spec S-19).
var ErrUnreadable = errors.New("sheet: unreadable")

// ErrNotUTF8 is the SRS-IMP-003 rejection of a CSV in another encoding.
var ErrNotUTF8 = fmt.Errorf("%w: CSV is not UTF-8", ErrUnreadable)

// Unreadable wraps a reason into ErrUnreadable.
func Unreadable(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrUnreadable, fmt.Sprintf(format, args...))
}

// Kind is the type of a cell as the source stored it.
type Kind uint8

const (
	Text   Kind = iota // text (all CSV and pasted cells)
	Number             // XLSX number, kept as the digits written in the file
	Bool               // XLSX boolean, Value "TRUE" or "FALSE"
	Error              // XLSX error value such as "#N/A": read as empty with a row issue
)

// Cell is one value. Numbers stay strings so money is parsed by BR-014 without
// floating point (constitution D1).
type Cell struct {
	Value string
	Kind  Kind
}

// Empty reports whether the cell holds nothing but spaces.
func (c Cell) Empty() bool { return c.Kind != Error && strings.TrimSpace(c.Value) == "" }

// Row is a non-empty source row. Cells are indexed by column (0 = A); gaps are empty
// Text cells and the slice ends at the last non-empty cell.
type Row struct {
	Number int // 1-based row number in the source, shown to the user
	Cells  []Cell
}

// Cell returns the cell at column col, or an empty cell.
func (r Row) Cell(col int) Cell {
	if col < 0 || col >= len(r.Cells) {
		return Cell{}
	}
	return r.Cells[col]
}

// Table is what a reader returns: the non-empty rows in source order.
type Table struct {
	Rows  []Row
	Width int // the number of columns up to the last non-empty one
}

// Builder collects rows while a reader streams, enforcing MaxRows and MaxColumns.
type Builder struct{ t Table }

// Add appends a row. Trailing empty cells are dropped and an empty row is ignored. A
// non-empty cell beyond MaxColumns or a row beyond MaxRows is a LimitError.
func (b *Builder) Add(number int, cells []Cell) error {
	last := -1
	for i, c := range cells {
		if !c.Empty() {
			last = i
		}
	}
	if last < 0 {
		return nil
	}
	if last >= MaxColumns {
		return &LimitError{Limit: LimitColumns, Max: MaxColumns}
	}
	if len(b.t.Rows) >= MaxRows {
		return &LimitError{Limit: LimitRows, Max: MaxDataRows}
	}
	row := Row{Number: number, Cells: append([]Cell(nil), cells[:last+1]...)}
	b.t.Rows = append(b.t.Rows, row)
	b.t.Width = max(b.t.Width, last+1)
	return nil
}

// Table returns the collected table.
func (b *Builder) Table() Table { return b.t }

var (
	epoch1900 = calendar.NewDate(1899, time.December, 30) // serial 61 and later
	epoch1904 = calendar.NewDate(1904, time.January, 1)   // serial 0
)

// maxSerial is 9999-12-31 in the 1900 system, the last date Excel shows.
const maxSerial = 2958465

// SerialDate converts an Excel serial number (the text of a number cell) to a date
// (ADR-0028): the whole-day part only, integer arithmetic, the 1900 system with the
// Lotus leap-year quirk (serial 60 is the non-existent 1900-02-29) or the 1904 system.
// It reports false for anything that is not a plain non-negative decimal in range.
func SerialDate(v string, date1904 bool) (calendar.Date, bool) {
	whole, frac, _ := strings.Cut(strings.TrimSpace(v), ".")
	if whole == "" || len(whole) > 7 || !digits(whole) || (frac != "" && !digits(frac)) {
		return calendar.Date{}, false
	}
	n := 0
	for _, r := range whole {
		n = n*10 + int(r-'0')
	}
	if date1904 {
		if n > maxSerial-1462 {
			return calendar.Date{}, false
		}
		return epoch1904.AddDays(n), true
	}
	switch {
	case n == 0 || n == 60 || n > maxSerial:
		return calendar.Date{}, false
	case n < 60:
		return epoch1900.AddDays(n + 1), true
	default:
		return epoch1900.AddDays(n), true
	}
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ColumnName returns the spreadsheet letters of a 0-based column (0 → "A", 26 → "AA"),
// used for headerless columns ("Kolom C", UX spec S-19).
func ColumnName(col int) string {
	if col < 0 {
		return ""
	}
	var b []byte
	for col >= 0 {
		b = append([]byte{byte('A' + col%26)}, b...)
		col = col/26 - 1
	}
	return string(b)
}
