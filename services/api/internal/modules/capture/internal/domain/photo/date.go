package photo

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
)

// Month names (BR-039 rule 5), Indonesian and English, full or short; longest first so
// the alternation takes the whole word.
var monthNames = []struct {
	name string
	m    time.Month
}{
	{"september", 9}, {"desember", 12}, {"december", 12}, {"november", 11}, {"februari", 2},
	{"february", 2}, {"agustus", 8}, {"oktober", 10}, {"october", 10}, {"januari", 1},
	{"january", 1}, {"august", 8}, {"maret", 3}, {"march", 3}, {"april", 4}, {"juni", 6},
	{"june", 6}, {"juli", 7}, {"july", 7}, {"sept", 9}, {"jan", 1}, {"feb", 2}, {"mar", 3},
	{"apr", 4}, {"mei", 5}, {"may", 5}, {"jun", 6}, {"jul", 7}, {"agu", 8}, {"agt", 8},
	{"aug", 8}, {"sep", 9}, {"okt", 10}, {"oct", 10}, {"nov", 11}, {"des", 12}, {"dec", 12},
}

var (
	reNamed   = regexp.MustCompile(`(?:^|[^0-9])(\d{1,2})\s*(` + names() + `)\.?\s*,?\s*(\d{4})`)
	reNumeric = regexp.MustCompile(`(?:^|[^0-9])(\d{1,2})[/.\-](\d{1,2})[/.\-](\d{4})(?:[^0-9]|$)`)
	reISODate = regexp.MustCompile(`(?:^|[^0-9])(\d{4})-(\d{2})-(\d{2})(?:[^0-9]|$)`)
)

func names() string {
	parts := make([]string, len(monthNames))
	for i, n := range monthNames {
		parts[i] = n.name
	}
	return strings.Join(parts, "|")
}

func monthOf(name string) time.Month {
	for _, n := range monthNames {
		if n.name == name {
			return n.m
		}
	}
	return 0
}

// DateIn finds the first date in the OCR text (BR-039 rule 5). An invalid date or one
// after today is ignored (ok false: the entry gets today, BR-018).
func DateIn(text string, today calendar.Date) (calendar.Date, bool) {
	d, ok := dateIn(strings.ToLower(text))
	if !ok || d.After(today) {
		return calendar.Date{}, false
	}
	return d, true
}

// dateIn returns the earliest valid date expression in s (lower case).
func dateIn(s string) (calendar.Date, bool) {
	best, at := calendar.Date{}, -1
	try := func(pos int, y, m, d int) {
		if at >= 0 && pos >= at {
			return
		}
		if dt, ok := valid(y, m, d); ok {
			best, at = dt, pos
		}
	}
	for _, m := range reNamed.FindAllStringSubmatchIndex(s, -1) {
		try(m[2], atoi(s[m[6]:m[7]]), int(monthOf(s[m[4]:m[5]])), atoi(s[m[2]:m[3]]))
	}
	for _, m := range reNumeric.FindAllStringSubmatchIndex(s, -1) {
		try(m[2], atoi(s[m[6]:m[7]]), atoi(s[m[4]:m[5]]), atoi(s[m[2]:m[3]]))
	}
	for _, m := range reISODate.FindAllStringSubmatchIndex(s, -1) {
		try(m[2], atoi(s[m[2]:m[3]]), atoi(s[m[4]:m[5]]), atoi(s[m[6]:m[7]]))
	}
	return best, at >= 0
}

func valid(y, m, d int) (calendar.Date, bool) {
	if y < 2000 || y > 2100 || m < 1 || m > 12 || d < 1 || d > 31 {
		return calendar.Date{}, false
	}
	dt := calendar.NewDate(y, time.Month(m), d)
	if dt.Time().Day() != d {
		return calendar.Date{}, false
	}
	return dt, true
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }
