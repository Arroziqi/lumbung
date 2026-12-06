package parser

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
)

var dayNames = []string{"minggu", "senin", "selasa", "rabu", "kamis", "jumat", "sabtu"} // time.Weekday order
var monthPrefixes = []string{"jan", "feb", "mar", "apr", "mei", "jun", "jul", "agu", "sep", "okt", "nov", "des"}

var (
	reKemarinLusa = regexp.MustCompile(`\bkemarin lusa\b`)
	reKemarin     = regexp.MustCompile(`\b(?:kemarin|kmrn|kmarin)\b`)
	reToday       = regexp.MustCompile(`\b(?:hari ini|tadi|td|barusan)\b`)
	reFuture      = regexp.MustCompile(`\b(besok|lusa)\b`)
	reISO         = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	reDMY         = regexp.MustCompile(`\b(\d{1,2})[/.-](\d{1,2})(?:[/.-](\d{2,4}))?\b`)
	reTgl         = regexp.MustCompile(`\b(?:tgl|tanggal)\.?\s*(\d{1,2})\b`)
	reDayMonth    = regexp.MustCompile(`\b(\d{1,2})\s+(jan|feb|mar|apr|mei|jun|jul|agu|sep|okt|nov|des)[a-z]*(?:\s+(\d{4}))?\b`)
	reWeekday     = regexp.MustCompile(`\b(minggu|senin|selasa|rabu|kamis|jumat|sabtu)\b`)
	reTime        = regexp.MustCompile(`^[-\s]*\d{1,2}[:.]\d{2}(?:[:.]\d{2})?\b`)
)

// mkDate returns a valid date or false.
func mkDate(y, m, d int) (calendar.Date, bool) {
	if y < 100 {
		y += 2000
	}
	if m < 1 || m > 12 || d < 1 || d > 31 {
		return calendar.Date{}, false
	}
	dt := calendar.NewDate(y, time.Month(m), d)
	if dt.Time().Day() != d {
		return calendar.Date{}, false
	}
	return dt, true
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// lastDayOfMonth returns the latest date ≤ ref whose day of month is day (BR-018).
func lastDayOfMonth(ref calendar.Date, day int) (calendar.Date, bool) {
	p := ref.Period()
	for range 13 {
		if day <= p.Days() {
			d := calendar.NewDate(p.Start.Year(), p.Start.Month(), day)
			if !d.After(ref) {
				return d, true
			}
		}
		p = p.Add(-1)
	}
	return calendar.Date{}, false
}

// dateFind is a date expression found in a lower-case string.
type dateFind struct {
	date      calendar.Date
	start     int
	end       int
	withTime  bool // followed by a time (date-time stamp, BR-020)
	numeric   bool // a numeric dd/mm form
	isWeekday bool
}

// findDates returns the date expressions of BR-018 in s (lower case), without
// overlaps. A numeric a/b followed by a unit is a quantity, never a date (BR-018).
func findDates(s string, ref calendar.Date) []dateFind {
	var out []dateFind
	taken := make([]bool, len(s)+1)
	free := func(a, b int) bool {
		for i := a; i < b; i++ {
			if taken[i] {
				return false
			}
		}
		return true
	}
	add := func(f dateFind) {
		for i := f.start; i < f.end; i++ {
			taken[i] = true
		}
		out = append(out, f)
	}
	each := func(re *regexp.Regexp, fn func(m []string, a, b int) (dateFind, bool)) {
		for _, ix := range re.FindAllStringSubmatchIndex(s, -1) {
			if !free(ix[0], ix[1]) {
				continue
			}
			m := make([]string, len(ix)/2)
			for k := range m {
				if ix[2*k] >= 0 {
					m[k] = s[ix[2*k]:ix[2*k+1]]
				}
			}
			if f, ok := fn(m, ix[0], ix[1]); ok {
				f.start, f.end = ix[0], ix[1]
				add(f)
			}
		}
	}
	each(reKemarinLusa, func([]string, int, int) (dateFind, bool) { return dateFind{date: ref.AddDays(-2)}, true })
	each(reKemarin, func([]string, int, int) (dateFind, bool) { return dateFind{date: ref.AddDays(-1)}, true })
	each(reToday, func([]string, int, int) (dateFind, bool) { return dateFind{date: ref}, true })
	each(reFuture, func(m []string, _, _ int) (dateFind, bool) {
		if m[1] == "besok" {
			return dateFind{date: ref.AddDays(1)}, true
		}
		return dateFind{date: ref.AddDays(2)}, true
	})
	each(reISO, func(m []string, _, _ int) (dateFind, bool) {
		d, ok := mkDate(atoi(m[1]), atoi(m[2]), atoi(m[3]))
		return dateFind{date: d, numeric: true}, ok
	})
	each(reDMY, func(m []string, a, b int) (dateFind, bool) {
		rest := strings.TrimSpace(s[b:])
		if w := strings.Fields(rest); len(w) > 0 && unitOf(strings.Trim(w[0], ".,")) != "" && m[3] == "" {
			return dateFind{}, false // "1/2 kg" is a quantity (BR-018)
		}
		if m[3] == "" && strings.Contains(s[a:b], ".") {
			return dateFind{}, false // "3.500" is an amount, not 3 May
		}
		if m[3] == "" && strings.Contains(s[a:b], "-") && a > 0 && s[a-1] >= '0' && s[a-1] <= '9' {
			return dateFind{}, false
		}
		day, mon := atoi(m[1]), atoi(m[2])
		var d calendar.Date
		var ok bool
		if m[3] != "" {
			d, ok = mkDate(atoi(m[3]), mon, day)
		} else {
			d, ok = mkDate(ref.Time().Year(), mon, day)
			if ok && d.After(ref) {
				d, ok = mkDate(ref.Time().Year()-1, mon, day)
			}
		}
		return dateFind{date: d, numeric: true, withTime: reTime.MatchString(s[b:])}, ok
	})
	each(reTgl, func(m []string, _, _ int) (dateFind, bool) {
		d, ok := lastDayOfMonth(ref, atoi(m[1]))
		return dateFind{date: d}, ok
	})
	each(reDayMonth, func(m []string, _, _ int) (dateFind, bool) {
		mon := 0
		for i, p := range monthPrefixes {
			if p == m[2] {
				mon = i + 1
			}
		}
		y := ref.Time().Year()
		if m[3] != "" {
			y = atoi(m[3])
		}
		d, ok := mkDate(y, mon, atoi(m[1]))
		if ok && m[3] == "" && d.After(ref) {
			d, ok = mkDate(y-1, mon, atoi(m[1]))
		}
		return dateFind{date: d}, ok
	})
	each(reWeekday, func(m []string, _, _ int) (dateFind, bool) {
		want := 0
		for i, n := range dayNames {
			if n == m[1] {
				want = i
			}
		}
		d := ref
		for range 7 {
			if int(d.Weekday()) == want {
				break
			}
			d = d.AddDays(-1)
		}
		return dateFind{date: d, isWeekday: true}, true
	})
	return out
}

// removeSpans blanks the found date expressions out of s.
func removeSpans(s string, fs []dateFind) string {
	b := []byte(s)
	for _, f := range fs {
		for i := f.start; i < f.end && i < len(b); i++ {
			b[i] = ' '
		}
	}
	return string(b)
}

// DateOf reads the date written in a table cell (BR-018, SRS-IMP-009): ok when the
// cell holds exactly one distinct date.
func DateOf(cell string, ref calendar.Date) (calendar.Date, bool) {
	fs := findDates(asciiLower(strings.TrimSpace(cell)), ref)
	if len(fs) == 0 {
		return calendar.Date{}, false
	}
	for _, f := range fs[1:] {
		if !f.date.Equal(fs[0].date) {
			return calendar.Date{}, false
		}
	}
	return fs[0].date, true
}
