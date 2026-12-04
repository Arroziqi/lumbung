package parser

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
)

// dummyRef is used only to detect date-time stamps, where the year is explicit.
var dummyRef = calendar.NewDate(2100, time.January, 1)

// asciiLower lowers A–Z only, so byte positions stay aligned with the original.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

// state is one draft under construction.
type state struct {
	ref       calendar.Date
	h         History
	d         Draft
	receipt   bool
	dates     []calendar.Date
	tags      []string
	stated    money.IDR
	statedRk  int
	afterBrk  bool
	pendingQ  int64
	pendingP  money.IDR
	pendingOK bool
	notes     []string
}

func (s *state) issue(code string, item int, field string, choices []string, text string, amt money.IDR) {
	s.d.Issues = append(s.d.Issues, Issue{Code: code, Item: item, Field: field, Choices: choices, Text: text, Amount: amt})
}

func (s *state) addItem(it Item) int {
	s.d.Items = append(s.d.Items, it)
	return len(s.d.Items) - 1
}

func (s *state) offerStated(rank int, v money.IDR) {
	if rank > 0 && (s.statedRk == 0 || rank < s.statedRk) {
		s.statedRk, s.stated = rank, v
	}
}

// parseOne parses one message into one draft.
func parseOne(raw []string, ref calendar.Date, h History) Draft {
	s := &state{ref: ref, h: h}
	var lines []string
	for _, l := range raw {
		if c := cleanLine(l); c != "" {
			lines = append(lines, c)
		}
	}
	s.d.Date = ref
	if len(lines) == 0 {
		return s.d
	}
	s.receipt = isTextReceipt(lines)
	s.d.Receipt = s.receipt
	if sep := detectTable(lines); sep != "" {
		s.parseTable(lines, sep)
	} else {
		s.parseFree(lines)
	}
	s.finish()
	return s.d
}

// ── Free text and receipts (BR-016, BR-017, BR-020, BR-029) ────────────

// entry is one parsed piece of a line, kept until the store-line decision.
type entry struct {
	line     int
	part     part
	receipt  *Item
	discount *discountLine
}

type discountLine struct {
	amount money.IDR
	words  []string
	after  bool
}

func (s *state) parseFree(lines []string) {
	var es []entry
	for li, line := range lines {
		if f := footerOf(line); f != "" && (s.receipt || plainTotals[f]) {
			if v, ok := lastAmount(line); ok {
				if !s.receipt && plainTotals[f] && amountOf(lastTok(line)).bare {
					v *= 1000
				}
				s.offerStated(statedRank(f), v)
			}
			if isPriceBreak(f) {
				s.afterBrk = true
			}
			for _, d := range findDates(asciiLower(line), s.ref) {
				if d.numeric {
					s.dates = append(s.dates, d.date)
				}
			}
			continue
		}
		if v, ok := paidAmount(line, s.receipt); ok {
			s.offerStated(3, v)
			continue
		}
		if strings.HasPrefix(line, "=") {
			if a := amountOf(strings.TrimSpace(line[1:])); a.ok || a.bare {
				v := a.value
				if a.bare && !s.receipt {
					v *= 1000
				}
				s.offerStated(3, v)
				continue
			}
		}
		if reDiscount.MatchString(line) || (s.receipt && isNegativeOnly(line)) {
			if v, ok := lastAmount(line); ok {
				if v < 0 {
					v = -v
				}
				if !s.receipt && amountOf(lastTok(line)).bare {
					v *= 1000
				}
				es = append(es, entry{line: li, discount: &discountLine{amount: v, words: words(line), after: s.afterBrk}})
			}
			continue
		}
		low := asciiLower(line)
		if ds := findDates(low, s.ref); len(ds) > 0 && strings.TrimSpace(strings.Trim(removeSpans(low, ds), "-.,:")) == "" {
			for _, d := range ds {
				s.dates = append(s.dates, d.date)
			}
			continue
		}
		if s.receipt {
			if q, p, ok := qtyLine(line); ok && !hasLetter(strings.TrimPrefix(strings.ToLower(line), "x")) {
				s.pendingQ, s.pendingP, s.pendingOK = q, p, true
				continue
			}
			// date-time stamp header line (BR-020)
			if ds := findDates(low, s.ref); len(ds) > 0 && ds[0].withTime {
				s.dates = append(s.dates, ds[0].date)
				continue
			}
			if it, void, ok := s.receiptLine(line); ok {
				if void {
					s.voidItem(es, it)
					es = s.dropVoided(es, it)
					continue
				}
				es = append(es, entry{line: li, receipt: &it})
				continue
			}
		}
		for _, p := range splitParts(line, s.receipt) {
			es = append(es, entry{line: li, part: parsePart(p, s.ref, s.receipt)})
		}
	}
	// store line (BR-020): the first line, no amount, not a date, and an item follows
	hasItem := false
	for _, e := range es {
		if e.receipt != nil || (e.part.name != "" && (len(e.part.amounts) > 0 || e.part.unitPrice != nil || len(e.part.bares) > 0)) {
			hasItem = true
		}
	}
	for i, e := range es {
		if e.discount != nil {
			s.applyDiscount(*e.discount)
			continue
		}
		if e.receipt != nil {
			s.addItem(*e.receipt)
			continue
		}
		p := e.part
		if i == 0 && e.line == 0 && p.name != "" && len(p.amounts) == 0 && p.unitPrice == nil && len(p.bares) == 0 && p.qty == 0 && hasItem && len(lines) > 1 && p.note == "" {
			s.d.Description = p.name
			continue
		}
		s.addPart(p)
	}
}

func lastTok(line string) string {
	f := strings.Fields(strings.NewReplacer(":", " ").Replace(line))
	if len(f) == 0 {
		return ""
	}
	return f[len(f)-1]
}

// isNegativeOnly reports a line whose only amount is negative (a discount, BR-020).
func isNegativeOnly(line string) bool {
	if hasLetter(line) {
		return false
	}
	v, ok := lastAmount(line)
	return ok && v < 0
}

// receiptLine reads an item line of a receipt: "NAME q p t", or "NAME total", sizes in
// the name (BR-020 receipt mode, BR-016 rule 2).
func (s *state) receiptLine(line string) (it Item, void bool, ok bool) {
	toks := strings.Fields(line)
	if len(toks) >= 4 {
		qt, pt, tt := toks[len(toks)-3], toks[len(toks)-2], toks[len(toks)-1]
		name := strings.Join(toks[:len(toks)-3], " ")
		neg := strings.HasPrefix(qt, "-")
		q := qtyOf(strings.TrimPrefix(qt, "-"))
		pa, ta := amountOf(pt), amountOf(tt)
		if q > 0 && (pa.ok || pa.bare) && (ta.ok || ta.bare) && hasLetter(name) {
			p, t := pa.value, ta.value
			if t < 0 {
				t = -t
			}
			if p >= 0 && money.MulQty(p, q) == t {
				return Item{Name: name, Qty: q, Unit: "pcs", Basis: BasisUnit, Price: p, HasPrice: true}, neg || ta.value < 0, true
			}
		}
	}
	if len(toks) >= 2 {
		a := amountOf(toks[len(toks)-1])
		name := strings.Join(toks[:len(toks)-1], " ")
		if (a.ok || a.bare) && a.value >= 0 && hasLetter(name) {
			if s.pendingOK {
				q := quantity.Q(s.pendingQ * 1000)
				s.pendingOK = false
				if money.MulQty(s.pendingP, q) == a.value {
					return Item{Name: name, Qty: q, Unit: "pcs", Basis: BasisUnit, Price: s.pendingP, HasPrice: true}, false, true
				}
			}
			return Item{Name: name, Qty: quantity.One, Unit: "pcs", Basis: BasisTotal, Price: a.value, HasPrice: true}, false, true
		}
	}
	return Item{}, false, false
}

// voidItem notes a cancelled receipt line (BR-020).
func (s *state) voidItem(_ []entry, it Item) {
	s.d.Notes = append(s.d.Notes, Note{Code: NoteVoided, Amount: money.MulQty(it.Price, it.Qty)})
}

// dropVoided removes the latest earlier item with the same name and unit price.
func (s *state) dropVoided(es []entry, it Item) []entry {
	for i := len(es) - 1; i >= 0; i-- {
		if r := es[i].receipt; r != nil && NameKey(r.Name) == NameKey(it.Name) && r.Price == it.Price {
			return append(es[:i], es[i+1:]...)
		}
	}
	return es
}

// applyDiscount folds a discount into an item (BR-020, D2-08).
func (s *state) applyDiscount(dl discountLine) {
	if len(s.d.Items) == 0 {
		s.issue(IssueAmbiguousDiscount, -1, "price", nil, "", dl.amount)
		return
	}
	target := len(s.d.Items) - 1
	if dl.after {
		target = -1
		for i, it := range s.d.Items {
			first := words(it.Name)
			if len(first) == 0 {
				continue
			}
			for _, w := range dl.words {
				if w == first[0] && !reDiscount.MatchString(w) {
					if target >= 0 && target != i {
						target = -2
					} else if target != -2 {
						target = i
					}
				}
			}
		}
		if target < 0 {
			choices := make([]string, len(s.d.Items))
			for i := range s.d.Items {
				choices[i] = strconv.Itoa(i)
			}
			s.issue(IssueAmbiguousDiscount, -1, "price", choices, "", dl.amount)
			return
		}
	}
	it := &s.d.Items[target]
	sub := lineTotal(*it)
	if !it.HasPrice || dl.amount > sub {
		s.issue(IssueAmbiguousDiscount, target, "price", nil, "", dl.amount)
		return
	}
	it.Basis, it.Price = BasisTotal, sub-dl.amount
	it.Notes = append(it.Notes, Note{Code: NoteDiscount, Amount: dl.amount})
}

func lineTotal(it Item) money.IDR {
	if it.Basis == BasisUnit {
		return money.MulQty(it.Price, it.Qty)
	}
	return it.Price
}

// splitParts splits a free-text line into items (BR-017 rule 2).
func splitParts(line string, receipt bool) []string {
	var out []string
	cur := strings.Builder{}
	rs := []rune(line)
	for i, r := range rs {
		split := r == ';'
		if r == ',' && !receipt && i+1 < len(rs) {
			next := rs[i+1]
			prevDigit := i > 0 && rs[i-1] >= '0' && rs[i-1] <= '9'
			nextDigit := next >= '0' && next <= '9'
			split = (!prevDigit || !nextDigit) && (next == ' ' || hasLetter(string(next)))
		}
		if split {
			if t := strings.TrimSpace(cur.String()); t != "" {
				out = append(out, t)
			}
			cur.Reset()
			continue
		}
		cur.WriteRune(r)
	}
	if t := strings.TrimSpace(cur.String()); t != "" {
		out = append(out, t)
	}
	return out
}

// ── One free-text item (BR-014..BR-018, BR-029) ────────────────────────

type part struct {
	text      string
	name      string
	qty       quantity.Q
	unit      string
	unitPrice *money.IDR
	amounts   []money.IDR
	bares     []money.IDR
	note      string
	tag       string
	dates     []calendar.Date
}

var (
	reNoteDash    = regexp.MustCompile(`\s--\s*(.+)$`)
	reNoteBracket = regexp.MustCompile(`\(([^()]*)\)\s*$`)
	reBracketQty  = regexp.MustCompile(`^\((\d+(?:[.,]\d{1,3})?)\s*([a-zA-Z]*)\)$`)
	reTag         = regexp.MustCompile(`#(\S+)`)
	reKategori    = regexp.MustCompile(`(?i)\bkategori\s+(.+)$`)
	reJoinedUnit  = regexp.MustCompile(`^(\d+(?:[.,]\d+)?)([a-zA-Z]+)$`)
	reTimesBefore = regexp.MustCompile(`(?i)^(\d+)x$`)
	reTimesAfter  = regexp.MustCompile(`(?i)^x(\d+)$`)
	reSe          = regexp.MustCompile(`^se(kilo|ons|bungkus|botol|ikat|porsi|gelas|liter)$`)
)

func parsePart(raw string, ref calendar.Date, receipt bool) part {
	p := part{text: raw}
	text := raw
	// unclosed bracket → note (BR-029 rule 6)
	if strings.Count(text, "(") > strings.Count(text, ")") {
		i := strings.LastIndex(text, "(")
		p.note = strings.TrimSpace(text[i+1:])
		text = text[:i]
	}
	if m := reNoteDash.FindStringSubmatchIndex(text); m != nil {
		p.note = strings.TrimSpace(text[m[2]:m[3]])
		text = text[:m[0]]
	} else if m := reNoteBracket.FindStringSubmatchIndex(text); m != nil && !reBracketQty.MatchString(strings.TrimSpace(text[m[0]:m[1]])) {
		p.note = strings.TrimSpace(text[m[2]:m[3]])
		text = text[:m[0]]
	}
	if m := reTag.FindStringSubmatchIndex(text); m != nil {
		p.tag = text[m[2]:m[3]]
		text = text[:m[0]] + " " + text[m[1]:]
	} else if m := reKategori.FindStringSubmatchIndex(text); m != nil {
		p.tag = strings.TrimSpace(text[m[2]:m[3]])
		text = text[:m[0]]
	}
	low := asciiLower(text)
	ds := findDates(low, ref)
	for _, d := range ds {
		p.dates = append(p.dates, d.date)
	}
	text = removeSpans(text, ds)

	// normalize tokens
	var toks []string
	orig := strings.Fields(text)
	for i := 0; i < len(orig); i++ {
		w := orig[i]
		lw := strings.ToLower(w)
		nx := ""
		if i+1 < len(orig) {
			nx = strings.ToLower(orig[i+1])
		}
		switch {
		case (lw == "rp" || lw == "rp.") && nx != "" && nx[0] >= '0' && nx[0] <= '9':
			w += orig[i+1]
			i++
		case reDecimal.MatchString(lw) && (nx == "k" || nx == "rb" || nx == "ribu" || nx == "jt" || nx == "juta"):
			w += orig[i+1]
			i++
		}
		if m := reBracketQty.FindStringSubmatch(w); m != nil {
			toks = append(toks, "\x00q", m[1])
			if m[2] != "" {
				toks = append(toks, m[2])
			}
			continue
		}
		if m := reJoinedUnit.FindStringSubmatch(w); m != nil && unitOf(m[2]) != "" && !receipt {
			toks = append(toks, m[1], m[2])
			continue
		}
		if m := reTimesBefore.FindStringSubmatch(w); m != nil {
			toks = append(toks, m[1], "x")
			continue
		}
		if m := reTimesAfter.FindStringSubmatch(w); m != nil {
			toks = append(toks, m[1], "x")
			continue
		}
		if strings.HasPrefix(w, "@") && len(w) > 1 {
			toks = append(toks, "@", w[1:])
			continue
		}
		toks = append(toks, w)
	}

	// receipt layout "q p t" (BR-016 rule 2)
	if len(toks) >= 4 {
		q := qtyOf(toks[len(toks)-3])
		pa, ta := amountOf(toks[len(toks)-2]), amountOf(toks[len(toks)-1])
		if q > 0 && (pa.ok || pa.bare) && (ta.ok || ta.bare) && hasLetter(strings.Join(toks[:len(toks)-3], " ")) && money.MulQty(pa.value, q) == ta.value {
			v := pa.value
			p.qty, p.unitPrice = q, &v
			toks = toks[:len(toks)-3]
		}
	}
	var name []string
	for i := 0; i < len(toks); i++ {
		w := toks[i]
		lw := strings.ToLower(w)
		nx := ""
		if i+1 < len(toks) {
			nx = toks[i+1]
		}
		switch {
		case w == "\x00q":
			if q := qtyOf(nx); q > 0 {
				p.qty = q
				i++
				if i+1 < len(toks) && unitOf(toks[i+1]) != "" {
					p.unit = unitOf(toks[i+1])
					i++
				}
			}
			continue
		case lw == "beli":
			continue // BR-029 rule 5
		case lw == "per" && unitOf(nx) != "" && i+2 < len(toks) && (amountOf(toks[i+2]).ok || amountOf(toks[i+2]).bare):
			// BR-016: "per <unit> <amount>" is a unit price
			a := amountOf(toks[i+2])
			v := a.value
			if a.bare && !receipt {
				v *= 1000
			}
			p.unitPrice = &v
			if p.unit == "" {
				p.unit = unitOf(nx)
			}
			i += 2
			continue
		case lw == "@" || lw == "per":
			if a := amountOf(nx); a.ok || (a.bare && !receipt) {
				v := a.value
				if a.bare {
					v *= 1000
				}
				p.unitPrice = &v
				i++
				continue
			}
		case lw == "x":
			if a := amountOf(nx); a.ok || a.bare {
				v := a.value
				if a.bare && !receipt {
					v *= 1000
				}
				p.unitPrice = &v
				if p.qty == 0 {
					p.qty = quantity.One
				}
				i++
			}
			continue
		case lw == "selusin":
			p.qty, p.unit = 12000, "pcs"
			continue
		case reDigits.MatchString(lw) && strings.ToLower(nx) == "lusin":
			p.qty, p.unit = quantity.Q(atoi(lw)*12000), "pcs"
			i++
			continue
		}
		if m := reSe.FindStringSubmatch(lw); m != nil {
			p.qty, p.unit = quantity.One, unitOf(m[1])
			continue
		}
		q := qtyOf(lw)
		u := unitOf(nx)
		a := amountOf(w)
		if q > 0 && u != "" && !a.ok {
			p.qty, p.unit = q, u
			i++
			continue
		}
		if q > 0 && strings.ToLower(nx) == "x" {
			p.qty = q
			continue
		}
		if _, ok := qtyWords[lw]; ok {
			p.qty = q
			continue
		}
		if reFraction.MatchString(lw) {
			p.qty = q
			continue
		}
		// BR-029 rule 4: "telur 6 10k" → quantity 6
		if a.bare && p.qty == 0 && reDigits.MatchString(lw) {
			if na := amountOf(nx); na.ok {
				p.qty = quantity.Q(int64(a.value) * 1000)
				continue
			}
		}
		if a.ok {
			p.amounts = append(p.amounts, a.value)
			continue
		}
		if a.bare {
			p.bares = append(p.bares, a.value)
			continue
		}
		if unitOf(lw) != "" && p.qty > 0 && p.unit == "" {
			p.unit = unitOf(lw)
			continue
		}
		name = append(name, w)
	}
	p.name = strings.Join(strings.Fields(strings.Join(name, " ")), " ")
	if !hasLetter(p.name) {
		p.name = ""
	}
	return p
}

// addPart turns a parsed piece into an item and its issues.
func (s *state) addPart(p part) {
	s.dates = append(s.dates, p.dates...)
	if p.tag != "" {
		s.tags = append(s.tags, p.tag)
	}
	if p.note != "" {
		s.notes = append(s.notes, p.note)
	}
	hasAmount := len(p.amounts) > 0 || p.unitPrice != nil || len(p.bares) > 0
	if p.name == "" && !hasAmount && p.qty == 0 {
		if !hasLetter(p.text) && !hasDigit(p.text) {
			s.issue(IssueUnparsedLine, -1, "line", nil, p.text, 0)
		}
		return
	}
	it := Item{Name: p.name, Qty: p.qty, Unit: p.unit, Basis: BasisTotal}
	if it.Qty == 0 {
		it.Qty = quantity.One
	}
	hist, known := s.h.Items[NameKey(p.name)]
	if it.Unit == "" {
		if known && hist.Unit != "" {
			it.Unit = hist.Unit
		} else {
			it.Unit = "pcs"
		}
	}
	k := len(s.d.Items)
	switch {
	case p.unitPrice != nil:
		it.Basis, it.Price, it.HasPrice = BasisUnit, *p.unitPrice, true
	case len(p.amounts) == 1:
		it.Price, it.HasPrice = p.amounts[0], true
	case len(p.amounts) > 1:
		ch := make([]string, len(p.amounts))
		for i, a := range p.amounts {
			ch[i] = a.String()
		}
		s.issue(IssueAmbiguousAmount, k, "price", ch, "", 0)
	case len(p.bares) > 0:
		v := p.bares[0]
		if !s.receipt {
			v *= 1000 // D2-13
			it.Notes = append(it.Notes, Note{Code: NoteReadAsThousands, Amount: v})
		}
		it.Price, it.HasPrice = v, true
	}
	if p.name == "" {
		s.issue(IssueMissingName, k, "name", nil, "", 0)
	} else if !it.HasPrice && len(p.amounts) <= 1 {
		s.issue(IssueMissingAmount, k, "price", nil, "", 0)
	}
	if p.qty%1000 != 0 && p.unit == "" && (!known || hist.Unit == "") {
		s.issue(IssueAmbiguousUnit, k, "unit", []string{"kg", "g", "pcs"}, "", 0)
	}
	s.addItem(it)
}

// ── Finishing: date, category, amounts, totals, price changes ──────────

func (s *state) finish() {
	d := &s.d
	// date (BR-018)
	var uniq []calendar.Date
	for _, x := range s.dates {
		dup := false
		for _, u := range uniq {
			if u.Equal(x) {
				dup = true
			}
		}
		if !dup {
			uniq = append(uniq, x)
		}
	}
	if len(uniq) > 0 {
		d.Date = uniq[0]
	}
	switch {
	case len(uniq) > 1:
		ch := make([]string, len(uniq))
		for i, u := range uniq {
			ch[i] = u.String()
		}
		s.issue(IssueAmbiguousDate, -1, "date", ch, "", 0)
	case d.Date.After(s.ref):
		s.issue(IssueFutureDate, -1, "date", nil, d.Date.String(), 0)
	case d.Date.Before(calendar.NewDate(2000, time.January, 1)):
		s.issue(IssueOutOfRange, -1, "date", nil, "", 0)
	}
	// description (BR-017 rule 4)
	if len(s.notes) > 0 {
		joined := strings.Join(s.notes, "; ")
		if d.Description == "" {
			d.Description = joined
		} else {
			d.Description += "; " + joined
		}
	}
	// amounts (BR-002) and limits
	for i := range d.Items {
		it := &d.Items[i]
		if !it.HasPrice {
			continue
		}
		if it.Basis == BasisUnit {
			it.UnitPrice, it.Subtotal = it.Price, money.MulQty(it.Price, it.Qty)
		} else {
			it.Subtotal, it.UnitPrice = it.Price, money.DivQty(it.Price, it.Qty)
		}
		if it.Subtotal > MaxItemTotal || len([]rune(it.Name)) > ItemNameMaxLen {
			s.issue(IssueOutOfRange, i, "price", nil, "", 0)
		}
		d.Total += it.Subtotal
	}
	s.category()
	s.priceChanges()
	if s.statedRk > 0 {
		v := s.stated
		d.StatedTotal = &v
		if v != d.Total {
			d.Warnings = append(d.Warnings, Warning{Code: WarningTotalMismatch, Stated: v, Total: d.Total})
		}
	}
	if len(d.Items) > MaxItems {
		s.issue(IssueTooManyItems, -1, "items", nil, "", 0)
	}
}

// resolveTag applies BR-019 rule 1 to a `#tag` or `kategori <name>`: an active category
// whose name matches exactly ignoring case, spaces and `&`, else by a unique prefix.
// A category ID (a quick-fix button) matches that category when it is active. Without a
// match, choices lists the IDs of the prefix matches.
func resolveTag(tag string, cats []Category) (id ids.ID, choices []string, ok bool) {
	norm := func(x string) string {
		return strings.NewReplacer(" ", "", "&", "").Replace(strings.ToLower(x))
	}
	if byID, err := ids.Parse(strings.TrimSpace(tag)); err == nil {
		for _, c := range cats {
			if c.ID == byID && !c.Archived {
				return c.ID, nil, true
			}
		}
		return ids.ID{}, nil, false
	}
	t := norm(tag)
	var exact, prefix []Category
	for _, c := range cats {
		if c.Archived {
			continue
		}
		n := norm(c.Name)
		if n == t {
			exact = append(exact, c)
		}
		if strings.HasPrefix(n, t) {
			prefix = append(prefix, c)
		}
	}
	switch {
	case len(exact) == 1:
		return exact[0].ID, nil, true
	case len(prefix) == 1:
		return prefix[0].ID, nil, true
	}
	choices = make([]string, 0, len(prefix))
	for _, c := range prefix {
		choices = append(choices, c.ID.String())
	}
	return ids.ID{}, choices, false
}

// category resolves the transaction category (BR-019).
func (s *state) category() {
	if len(s.tags) > 0 {
		tag := s.tags[len(s.tags)-1]
		if id, choices, ok := resolveTag(tag, s.h.Categories); ok {
			s.d.CategoryID = &id
		} else {
			s.issue(IssueUnknownCategory, -1, "category", choices, tag, 0)
		}
		return
	}
	type score struct {
		id  ids.ID
		n   int
		sub money.IDR
		ord int
	}
	order := map[ids.ID]int{}
	for i, c := range s.h.Categories {
		order[c.ID] = i
	}
	byID := map[ids.ID]*score{}
	for _, it := range s.d.Items {
		h, ok := s.h.Items[NameKey(it.Name)]
		if !ok || h.Category == nil {
			continue
		}
		sc := byID[*h.Category]
		if sc == nil {
			sc = &score{id: *h.Category, ord: order[*h.Category]}
			byID[*h.Category] = sc
		}
		sc.n++
		sc.sub += it.Subtotal
	}
	if len(byID) > 0 {
		list := make([]*score, 0, len(byID))
		for _, v := range byID {
			list = append(list, v)
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].n != list[j].n {
				return list[i].n > list[j].n
			}
			if list[i].sub != list[j].sub {
				return list[i].sub > list[j].sub
			}
			return list[i].ord < list[j].ord
		})
		id := list[0].id
		s.d.CategoryID = &id
		s.d.Notes = append(s.d.Notes, Note{Code: NoteCategoryHistory})
		return
	}
	if s.h.LastCategory != nil {
		id := *s.h.LastCategory
		s.d.CategoryID = &id
		s.d.Notes = append(s.d.Notes, Note{Code: NoteCategoryLastUsed})
		return
	}
	s.issue(IssueMissingCategory, -1, "category", nil, "", 0)
}

// priceChanges compares items with their last purchase (BR-031 rules 1–2).
func (s *state) priceChanges() {
	for i := range s.d.Items {
		it := &s.d.Items[i]
		if !it.HasPrice || it.Name == "" {
			continue
		}
		h, ok := s.h.Items[NameKey(it.Name)]
		if !ok {
			continue
		}
		pp, ok := h.LastPrice[it.Unit]
		if !ok || pp.Date.After(s.d.Date) || pp.UnitPrice == it.UnitPrice {
			continue
		}
		it.PriceChange = &PriceChange{Previous: pp.UnitPrice, PreviousDate: pp.Date, Change: it.UnitPrice - pp.UnitPrice}
	}
}
