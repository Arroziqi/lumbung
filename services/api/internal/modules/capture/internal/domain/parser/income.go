package parser

import (
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// Income by chat (BR-036, SRS-INC-005). Pure like the rest of the parser.

// IncomeHistory is what choosing an income category needs (BR-036 rule 1).
type IncomeHistory struct {
	Categories   []Category // income categories, archived ones marked
	LastCategory *ids.ID    // the member's last used income category
}

// Income is an income message as read by BR-036.
type Income struct {
	Amount money.IDR
	// ReadAsThousands marks a bare number below 1 000 read as thousands (BR-014, D2-13).
	ReadAsThousands bool
	Date            calendar.Date
	FutureDate      bool // a written date after the reference date (not recorded)
	Description     string
	CategoryID      *ids.ID
	// Tag is a `#tag` or `kategori …` that matched no active income category; Choices
	// lists the IDs of its prefix matches (BR-019 rule 1).
	Tag      string
	Choices  []string
	LastUsed bool // BR-036 rule 1: the member's last used income category
}

// Blocking reports an income that cannot be recorded as read.
func (in Income) Blocking() bool { return in.CategoryID == nil || in.FutureDate }

// IncomeDefaultCategory is the fallback income category name (BR-036 rule 1).
const IncomeDefaultCategory = "Lainnya"

var (
	reIncomeWords = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(gaji|pemasukan|transfer\s+masuk|bonus|thr)(?:$|[^\p{L}])`)
	amountSuffix  = map[string]bool{"k": true, "rb": true, "ribu": true, "jt": true, "juta": true}
)

// ParseIncome reads a message whose first token is `+` followed by an amount, or `+`, a
// space and an amount (BR-036 rule 1). ok is false for any other text.
func ParseIncome(text string, ref calendar.Date, h IncomeHistory) (Income, bool) {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "+") || strings.Contains(t, "\n") {
		return Income{}, false
	}
	fields := strings.Fields(t[1:])
	if len(fields) == 0 {
		return Income{}, false
	}
	_, n, a := amountAt(fields, 0)
	if n == 0 {
		return Income{}, false
	}
	return incomeOf(a, fields[n:], ref, h), true
}

// ParseIncomeWords reads income words without `+` (BR-036 rule 2, after the member
// answered Pemasukan): the first amount anywhere, the rest as description.
func ParseIncomeWords(text string, ref calendar.Date, h IncomeHistory) (Income, bool) {
	t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "+"))
	if strings.Contains(t, "\n") {
		return Income{}, false
	}
	fields := strings.Fields(t)
	for i := range fields {
		if at, n, a := amountAt(fields, i); n > 0 {
			rest := append(append([]string{}, fields[:at]...), fields[at+n:]...)
			return incomeOf(a, rest, ref, h), true
		}
	}
	return Income{}, false
}

// LooksLikeIncome reports a message with an amount and an income word but no `+`
// (BR-036 rule 2): it is asked about before anything is recorded.
func LooksLikeIncome(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" || strings.HasPrefix(t, "+") || strings.Contains(t, "\n") || !reIncomeWords.MatchString(t) {
		return false
	}
	fields := strings.Fields(t)
	for i := range fields {
		if _, n, _ := amountAt(fields, i); n > 0 {
			return true
		}
	}
	return false
}

// amountAt reads an amount starting at fields[i]: an optional `rp` field, the number,
// and an optional separate suffix (`24 ribu`, BR-014). It returns the fields used (0 =
// no amount there).
func amountAt(fields []string, i int) (start, n int, a amount) {
	start = i
	j := i
	prefix := ""
	if low := strings.ToLower(fields[j]); (low == "rp" || low == "rp.") && j+1 < len(fields) {
		prefix, j = "rp", j+1
	}
	tok := strings.TrimRight(fields[j], ",;")
	used := j - i + 1
	if j+1 < len(fields) && amountSuffix[strings.ToLower(fields[j+1])] && reDigits.MatchString(strings.NewReplacer(".", "", ",", "").Replace(tok)) {
		tok += fields[j+1]
		used++
	}
	a = amountOf(prefix + tok)
	if !a.ok && !a.bare || a.value < 0 {
		return i, 0, amount{}
	}
	return start, used, a
}

func incomeOf(a amount, rest []string, ref calendar.Date, h IncomeHistory) Income {
	in := Income{Amount: a.value, Date: ref}
	if a.bare {
		in.Amount, in.ReadAsThousands = a.value*1000, true
	}
	text := strings.Join(rest, " ")
	tag := ""
	if m := reTag.FindStringSubmatchIndex(text); m != nil {
		tag = text[m[2]:m[3]]
		text = text[:m[0]] + " " + text[m[1]:]
	} else if m := reKategori.FindStringSubmatchIndex(text); m != nil {
		tag = strings.TrimSpace(text[m[2]:m[3]])
		text = text[:m[0]]
	}
	if ds := findDates(asciiLower(text), ref); len(ds) > 0 {
		in.Date = ds[0].date
		in.FutureDate = in.Date.After(ref)
		text = removeSpans(text, ds)
	}
	in.Description = strings.Join(strings.Fields(text), " ")
	norm := func(x string) string { return strings.NewReplacer(" ", "", "&", "").Replace(strings.ToLower(x)) }
	active := func(id ids.ID) bool {
		for _, c := range h.Categories {
			if c.ID == id {
				return !c.Archived
			}
		}
		return false
	}
	if tag != "" {
		if id, choices, ok := resolveTag(tag, h.Categories); ok {
			in.CategoryID = &id
		} else {
			in.Tag, in.Choices = tag, choices
		}
		return in
	}
	// a word of the description naming an income category (`+5jt gaji` → Gaji)
	for _, w := range strings.Fields(in.Description) {
		for _, c := range h.Categories {
			if !c.Archived && norm(c.Name) == norm(strings.Trim(w, ".,!?")) {
				id := c.ID
				in.CategoryID = &id
				return in
			}
		}
	}
	if h.LastCategory != nil && active(*h.LastCategory) {
		id := *h.LastCategory
		in.CategoryID, in.LastUsed = &id, true
		return in
	}
	var first *ids.ID
	for _, c := range h.Categories {
		if c.Archived {
			continue
		}
		id := c.ID
		if strings.EqualFold(c.Name, IncomeDefaultCategory) {
			in.CategoryID = &id
			return in
		}
		if first == nil {
			first = &id
		}
	}
	in.CategoryID = first
	return in
}

// ResolveCategory applies BR-019 rule 1 to a category name or tag against cats (used by
// income corrections, BR-036 rule 3).
func ResolveCategory(tag string, cats []Category) (ids.ID, bool) {
	id, _, ok := resolveTag(tag, cats)
	return id, ok
}
