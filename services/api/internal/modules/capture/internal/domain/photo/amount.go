package photo

import (
	"regexp"
	"strconv"
	"strings"

	"lumbung/services/api/internal/kernel/money"
)

var (
	// rePrefix glues a currency to its number and splits it from a word OCR glued it
	// to: "Rp 150.000" → "Rp150.000", "PembayaranRp27.500" → "Pembayaran Rp27.500".
	rePrefix   = regexp.MustCompile(`(?i)(-?)(rp\.?|idr)\s*(\d)`)
	reFraction = regexp.MustCompile(`[.,]\d{2}$`)
	reGrouped  = regexp.MustCompile(`^\d{1,3}(?:[.,]\d{3})+$`)
	rePlain    = regexp.MustCompile(`^\d{1,12}$`)
)

// found is one amount found in a row.
type found struct {
	value  money.IDR
	prefix bool // written with Rp or IDR
}

// Amount reads one token as a photo amount (BR-039 rule 1): with Rp/IDR, or digits
// grouped in threes; a two-digit fraction is dropped (Rp 150.000,00). Plain digits
// without a currency are not amounts (account and reference numbers). A leading minus
// is not an amount either (discounts are the parser's, BR-020).
func Amount(tok string) (money.IDR, bool) {
	f, ok := amountOf(tok)
	return f.value, ok
}

func amountOf(tok string) (found, bool) {
	s := strings.ToLower(strings.Trim(tok, ":;()[]"))
	prefix := false
	for _, p := range []string{"rp.", "rp", "idr"} {
		if strings.HasPrefix(s, p) {
			s, prefix = strings.TrimSpace(s[len(p):]), true
			break
		}
	}
	if s == "" || s[0] < '0' || s[0] > '9' {
		return found{}, false
	}
	if reFraction.MatchString(s) {
		head := s[:len(s)-3]
		if reGrouped.MatchString(head) || (prefix && rePlain.MatchString(head)) {
			s = head
		}
	}
	switch {
	case reGrouped.MatchString(s):
		s = strings.NewReplacer(".", "", ",", "").Replace(s)
	case prefix && rePlain.MatchString(s):
	default:
		return found{}, false
	}
	if len(s) > 12 {
		return found{}, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return found{}, false
	}
	return found{value: money.IDR(v), prefix: prefix}, true
}

// tokens splits a row into tokens with each currency glued to its number.
func tokens(row string) []string {
	return strings.Fields(rePrefix.ReplaceAllString(row, " ${1}${2}${3}"))
}

// amountsIn returns the amounts of a row in order; negative ones are skipped.
func amountsIn(row string) []found {
	var out []found
	for _, t := range tokens(row) {
		if strings.HasPrefix(t, "-") {
			continue
		}
		if f, ok := amountOf(t); ok {
			out = append(out, f)
		}
	}
	return out
}

// hasAmount reports any photo amount in row.
func hasAmount(row string) bool { return len(amountsIn(row)) > 0 }

// hasRpAmount reports an amount written with Rp or IDR in row.
func hasRpAmount(row string) bool {
	for _, f := range amountsIn(row) {
		if f.prefix {
			return true
		}
	}
	return false
}

// amountOnly reports a row that is a single amount, possibly negative.
func amountOnly(row string) bool {
	ts := tokens(row)
	if len(ts) != 1 {
		return false
	}
	_, ok := amountOf(strings.TrimPrefix(ts[0], "-"))
	return ok
}

// endAmount reads the last token of a row as a receipt price: a photo amount or plain
// digits of 3..7 (BR-039 rule 1).
func endAmount(row string) (money.IDR, bool) {
	ts := tokens(row)
	if len(ts) < 2 {
		return 0, false
	}
	last := ts[len(ts)-1]
	if f, ok := amountOf(last); ok {
		return f.value, true
	}
	if len(last) >= 3 && len(last) <= 7 && rePlain.MatchString(last) {
		v, _ := strconv.ParseInt(last, 10, 64)
		return money.IDR(v), true
	}
	return 0, false
}
