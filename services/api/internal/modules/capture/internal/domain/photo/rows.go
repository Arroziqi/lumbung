package photo

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lines splits OCR text into trimmed lines, dropping empty ones and icon noise: a short
// line (at most 3 characters) without a Latin letter or a digit, such as an app icon
// read as `思`.
func Lines(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" && !noise(l) {
			out = append(out, l)
		}
	}
	return out
}

func noise(l string) bool {
	if utf8.RuneCountInString(l) > 3 {
		return false
	}
	for _, r := range l {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}

// Rows joins OCR lines into rows (BR-039 rule 2): the OCR service returns a label and
// its value, or a receipt item and its price, as separate lines. A line that is only an
// amount joins the line before it when that line has letters and no amount; a line that
// is only a label takes the line after it.
func Rows(lines []string) []string {
	var out []string
	open := false // the last row is a bare label waiting for its value
	for _, l := range lines {
		n := len(out)
		switch {
		case open:
			out[n-1] += " " + l
			open = false
			continue
		case n > 0 && amountOnly(l) && hasLetter(out[n-1]) && !hasAmount(out[n-1]) && !labelled(out[n-1]):
			out[n-1] += " " + l
			continue
		}
		out = append(out, l)
		open = labelOnly(l)
	}
	return out
}

// labelled reports a row that is a label with its value already (`Tanggal 17 Des`):
// it never takes a second value.
func labelled(row string) bool {
	_, rest, ok := anyLabel(row)
	return ok && rest != ""
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
