// Package delimited reads CSV files and pasted spreadsheet ranges into a capture
// sheet.Table (SRS-IMP-001, SRS-IMP-003): UTF-8 only (a BOM is accepted), the delimiter
// detected among , ; tab | from the first 20 lines, and RFC 4180 quoting.
package delimited

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"unicode/utf8"

	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

// sniffLines is how many lines SRS-IMP-003 looks at to detect the delimiter.
const sniffLines = 20

// candidates in tie-break order: a pasted range is tab-separated (SRS-IMP-001), and
// Indonesian CSV uses ; when , is the decimal separator.
var candidates = []byte{'\t', ';', ',', '|'}

var bom = []byte{0xEF, 0xBB, 0xBF}

// ReadCSV reads an uploaded CSV file.
func ReadCSV(data []byte) (sheet.Table, error) {
	return read(data)
}

// ReadPasted reads text pasted from a spreadsheet (tab-separated, SRS-IMP-001). Other
// delimiters are detected the same way as in a file.
func ReadPasted(text string) (sheet.Table, error) {
	return read([]byte(text))
}

func read(data []byte) (sheet.Table, error) {
	if len(data) > sheet.MaxFileBytes {
		return sheet.Table{}, &sheet.LimitError{Limit: sheet.LimitFile, Max: sheet.MaxFileBytes}
	}
	data = bytes.TrimPrefix(data, bom)
	if !utf8.Valid(data) {
		return sheet.Table{}, sheet.ErrNotUTF8
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = rune(Detect(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true // a stray " in an unquoted cell (5" pipe) is kept as text
	r.ReuseRecord = true
	var b sheet.Builder
	cells := make([]sheet.Cell, 0, sheet.MaxColumns)
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return b.Table(), nil
		}
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				return sheet.Table{}, sheet.Unreadable("CSV line %d: %v", pe.Line, pe.Err)
			}
			return sheet.Table{}, sheet.Unreadable("CSV: %v", err)
		}
		line, _ := r.FieldPos(0)
		cells = cells[:0]
		for _, v := range rec {
			cells = append(cells, sheet.Cell{Value: v})
		}
		if err := b.Add(line, cells); err != nil {
			return sheet.Table{}, err
		}
	}
}

// Detect returns the delimiter of data: the candidate that appears, outside quotes, the
// same non-zero number of times on the most of the first 20 non-empty lines; ties go to
// the higher count, then to the candidate order. Without any, the text is one column
// and ',' is returned.
func Detect(data []byte) byte {
	lines := sniff(data)
	best, bestScore, bestCount := byte(','), 0, 0
	for _, c := range candidates {
		freq := map[int]int{}
		for _, l := range lines {
			if n := countOutsideQuotes(l, c); n > 0 {
				freq[n]++
			}
		}
		score, count := 0, 0
		for n, lines := range freq {
			if lines > score || (lines == score && n > count) {
				score, count = lines, n
			}
		}
		if score > bestScore || (score == bestScore && score > 0 && count > bestCount) {
			best, bestScore, bestCount = c, score, count
		}
	}
	return best
}

// sniff returns the first sniffLines non-empty lines, keeping quoted line breaks
// inside their line.
func sniff(data []byte) [][]byte {
	var out [][]byte
	start, quoted := 0, false
	for i := 0; i < len(data) && len(out) < sniffLines; i++ {
		switch data[i] {
		case '"':
			quoted = !quoted
		case '\n':
			if !quoted {
				if l := bytes.TrimRight(data[start:i], "\r"); len(bytes.TrimSpace(l)) > 0 {
					out = append(out, l)
				}
				start = i + 1
			}
		}
	}
	if len(out) < sniffLines && start < len(data) {
		if l := data[start:]; len(bytes.TrimSpace(l)) > 0 {
			out = append(out, l)
		}
	}
	return out
}

func countOutsideQuotes(line []byte, c byte) int {
	n, quoted := 0, false
	for _, b := range line {
		switch {
		case b == '"':
			quoted = !quoted
		case b == c && !quoted:
			n++
		}
	}
	return n
}
