package parser

import (
	"regexp"
	"strings"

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
	mapping := []string(nil)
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
			rows = rows[i+1:]
			break
		}
	}
	isSpecial := func(r []string) bool {
		j := strings.Join(r, " ")
		return footerOf(j) != "" || (len(r) > 0 && reDiscount.MatchString(r[0]))
	}
	if mapping == nil {
		lum, data := 0, 0
		for _, r := range rows {
			if isSpecial(r) {
				continue
			}
			data++
			if len(r) >= 5 && len(r) <= 7 && qtyOf(r[1]) > 0 && isAmountCell(r[3]) && isAmountCell(r[4]) {
				lum++
			}
		}
		if lum > 0 && lum == data {
			mapping = append([]string(nil), lumbungOrder...)
		} else {
			mapping = guessColumns(rows)
			s.issue(IssueColumnsGuessed, -1, "columns", mapping, "", 0)
		}
	}
	s.d.Mapping = mapping
	get := func(r []string, col string) string {
		for i, m := range mapping {
			if m == col && i < len(r) {
				return strings.TrimSpace(r[i])
			}
		}
		return ""
	}
	for _, r := range rows {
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
		if name == "" {
			s.issue(IssueMissingName, k, "name", nil, "", 0)
		}
		if !it.HasPrice {
			s.issue(IssueMissingAmount, k, "price", nil, "", 0)
		}
		if c := get(r, ColCategory); c != "" {
			s.tags = append(s.tags, c)
		}
		if dv := get(r, ColDate); dv != "" {
			for _, d := range findDates(asciiLower(dv), s.ref) {
				s.dates = append(s.dates, d.date)
			}
		}
	}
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
