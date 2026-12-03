package parser

import (
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/quantity"
)

// Column names of BR-022.
const (
	ColName        = "name"
	ColQuantity    = "quantity"
	ColUnit        = "unit"
	ColUnitPrice   = "unit_price"
	ColLineTotal   = "line_total"
	ColCategory    = "category"
	ColDate        = "date"
	ColDescription = "description"
	ColStore       = "store"
	ColReceipt     = "receipt"
	ColSkip        = "skip"
)

var headerNames = map[string][]string{
	ColName:        {"nama", "barang", "item", "produk", "nama barang", "keterangan barang", "description"},
	ColQuantity:    {"qty", "jumlah", "jml", "kuantitas", "banyak", "quantity"},
	ColUnit:        {"satuan", "unit", "sat"},
	ColUnitPrice:   {"harga", "harga satuan", "harga/unit", "price", "@"},
	ColLineTotal:   {"total", "subtotal", "jumlah harga", "total harga", "amount", "nilai"},
	ColCategory:    {"kategori", "category"},
	ColDate:        {"tanggal", "tgl", "date"},
	ColDescription: {"keterangan", "catatan", "note", "notes"},
	ColStore:       {"toko", "store", "merchant"},
	ColReceipt:     {"nota", "no nota", "no. nota", "struk", "invoice"},
}

var lumbungOrder = []string{ColName, ColQuantity, ColUnit, ColUnitPrice, ColLineTotal, ColCategory, ColDate}

var reHeaderClean = regexp.MustCompile(`[^a-z/@ .]`)

// HeaderKey maps a header cell to a column, or "" (BR-022 rule 2).
func HeaderKey(cell string) string {
	h := strings.TrimSpace(reHeaderClean.ReplaceAllString(strings.ToLower(cell), ""))
	for col, names := range headerNames {
		for _, n := range names {
			if n == h {
				return col
			}
		}
	}
	return ""
}

var reRule = regexp.MustCompile(`^[\s|:\-]+$`)

// detectTable returns the separator of a table text, or "" (BR-022 rule 1).
func detectTable(lines []string) string {
	for _, sep := range []string{"|", "\t", ";"} {
		n := 0
		for _, l := range lines {
			if strings.Count(l, sep) >= 2 {
				n++
			}
		}
		if n >= 2 {
			return sep
		}
	}
	return ""
}

func cellsOf(line, sep string) []string {
	c := strings.Split(line, sep)
	for i := range c {
		c[i] = strings.TrimSpace(c[i])
	}
	if sep == "|" {
		if len(c) > 0 && c[0] == "" {
			c = c[1:]
		}
		if len(c) > 0 && c[len(c)-1] == "" {
			c = c[:len(c)-1]
		}
	}
	return c
}

func (s *state) parseTable(lines []string, sep string) {
	var rows [][]string
	for _, l := range lines {
		if !reRule.MatchString(l) {
			rows = append(rows, cellsOf(l, sep))
		}
	}
	mapping, header, guessed := ProposeMapping(rows)
	rows = rows[header+1:]
	if guessed {
		s.issue(IssueColumnsGuessed, -1, "columns", mapping, "", 0)
	}
	s.d.Mapping = mapping
	s.tableRows(rows, mapping, true)
}

func isSpecialRow(r []string) bool {
	j := strings.Join(r, " ")
	return footerOf(j) != "" || (len(r) > 0 && reDiscount.MatchString(r[0]))
}

// ProposeMapping proposes the column mapping of table rows (BR-022 rules 2–4): the
// first row with at least two header names is the header (its index is returned, -1
// without one); without a header a Lumbung table takes the fixed order; otherwise the
// columns are guessed by content and guessed is true (issue columns_guessed).
func ProposeMapping(rows [][]string) (mapping []string, header int, guessed bool) {
	for i, r := range rows {
		n := 0
		for _, c := range r {
			if HeaderKey(c) != "" {
				n++
			}
		}
		if n >= 2 {
			mapping = make([]string, len(r))
			for j, c := range r {
				mapping[j] = HeaderKey(c)
			}
			return mapping, i, false
		}
	}
	lum, data := 0, 0
	for _, r := range rows {
		if isSpecialRow(r) {
			continue
		}
		data++
		if len(r) >= 5 && len(r) <= 7 && qtyOf(r[1]) > 0 && isAmountCell(r[3]) && isAmountCell(r[4]) {
			lum++
		}
	}
	if lum > 0 && lum == data {
		return append([]string(nil), lumbungOrder...), -1, false
	}
	return guessColumns(rows), -1, true
}

// tableRows reads data rows with a known mapping (BR-022 rules 5–6). It returns, per
// item, the index of its row. Dates in a date column are collected only for
// pasted text (an import decides dates and the category per group, BR-023).
func (s *state) tableRows(rows [][]string, mapping []string, pasted bool) []int {
	get := func(r []string, col string) string {
		for i, m := range mapping {
			if m == col && i < len(r) {
				return strings.TrimSpace(r[i])
			}
		}
		return ""
	}
	var itemRows []int
	for ri, r := range rows {
		line := strings.Join(r, " ")
		if len(r) > 0 && reDiscount.MatchString(r[0]) {
			if v, ok := lastAmount(line); ok {
				if v < 0 {
					v = -v
				}
				s.applyDiscount(discountLine{amount: v, words: words(line), after: s.afterBrk})
			}
			continue
		}
		if f := footerOf(line); f != "" {
			if v, ok := lastAmount(line); ok {
				s.offerStated(statedRank(f), v)
			}
			if isPriceBreak(f) {
				s.afterBrk = true
			}
			continue
		}
		name := get(r, ColName)
		if name == "" && strings.TrimSpace(line) == "" {
			continue
		}
		q := quantity.One
		if v := get(r, ColQuantity); v != "" {
			if qq := qtyOf(v); qq > 0 {
				q = qq
			}
		}
		unit := unitOf(get(r, ColUnit))
		if unit == "" {
			unit = get(r, ColUnit)
		}
		if unit == "" {
			unit = "pcs"
		}
		it := Item{Name: name, Qty: q, Unit: unit, Basis: BasisUnit}
		if a := amountOf(get(r, ColLineTotal)); a.ok || a.bare {
			it.Basis, it.Price, it.HasPrice = BasisTotal, a.value, true
		} else if a := amountOf(get(r, ColUnitPrice)); a.ok || a.bare {
			it.Price, it.HasPrice = a.value, true
		}
		k := s.addItem(it)
		itemRows = append(itemRows, ri)
		if name == "" {
			s.issue(IssueMissingName, k, "name", nil, "", 0)
		}
		if !it.HasPrice {
			s.issue(IssueMissingAmount, k, "price", nil, "", 0)
		}
		if c := get(r, ColCategory); c != "" && pasted {
			s.tags = append(s.tags, c)
		}
		if dv := get(r, ColDate); dv != "" && pasted {
			for _, d := range findDates(asciiLower(dv), s.ref) {
				s.dates = append(s.dates, d.date)
			}
		}
	}
	return itemRows
}

// ParseRows turns the rows of one import group into one draft (BR-022 rules 5–6,
// BR-023): every row is on date, already decided per row by the caller. The category
// is the category cell when all non-empty ones agree, else BR-019 over the group; the
// description is the first store value, else the joined row descriptions. ItemRows[i]
// is the index in rows of item i (footer and discount rows make no item).
func ParseRows(rows [][]string, mapping []string, date, ref calendar.Date, h History) (d Draft, itemRows []int) {
	s := &state{ref: ref, h: h}
	s.d.Date = date
	s.d.Mapping = mapping
	itemRows = s.tableRows(rows, mapping, false)
	cell := func(r []string, col string) string {
		for i, m := range mapping {
			if m == col && i < len(r) {
				if v := strings.TrimSpace(r[i]); v != "" {
					return v
				}
			}
		}
		return ""
	}
	var cat, store string
	agree := true
	var descs []string
	for _, r := range rows {
		if c := cell(r, ColCategory); c != "" {
			if cat != "" && !strings.EqualFold(cat, c) {
				agree = false
			}
			cat = c
		}
		if v := cell(r, ColStore); v != "" && store == "" {
			store = v
		}
		if v := cell(r, ColDescription); v != "" {
			descs = append(descs, v)
		}
	}
	if cat != "" && agree {
		s.tags = []string{cat}
	}
	if store != "" {
		s.d.Description = store
	} else {
		s.d.Description = strings.Join(descs, "; ")
	}
	s.finish()
	return s.d, itemRows
}

func isAmountCell(c string) bool { a := amountOf(c); return a.ok || a.bare }

// guessColumns guesses a headerless table (BR-022 rule 4).
func guessColumns(rows [][]string) []string {
	var sample []string
	for _, r := range rows {
		if len(r) >= 2 {
			sample = r
			break
		}
	}
	out := make([]string, len(sample))
	money := []int{}
	for i, c := range sample {
		switch {
		case hasLetter(c) && unitOf(c) == "":
			out[i] = ColName
		case unitOf(c) != "":
			out[i] = ColUnit
		case qtyOf(c) > 0 && !amountOf(c).ok:
			out[i] = ColQuantity
		default:
			money = append(money, i)
		}
	}
	if len(money) == 1 {
		out[money[0]] = ColLineTotal
	} else if len(money) > 1 {
		best := money[0]
		for _, i := range money {
			if amountOf(sample[i]).value > amountOf(sample[best]).value {
				best = i
			}
		}
		for _, i := range money {
			if i == best {
				out[i] = ColLineTotal
			} else {
				out[i] = ColUnitPrice
			}
		}
	}
	return out
}
