package parser

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
)

// units maps accepted spellings to canonical units (BR-015).
var units = map[string]string{}

func init() {
	for canon, xs := range map[string][]string{
		"kg": {"kg", "kilo", "kilogram"}, "g": {"g", "gr", "gram"}, "ons": {"ons"}, "l": {"l", "ltr", "liter"},
		"ml": {"ml"}, "pcs": {"pcs", "pc", "bh", "buah", "biji"}, "bungkus": {"bks", "bungkus", "pak", "pack"},
		"butir": {"btr", "butir"}, "ikat": {"ikat"}, "sachet": {"sachet", "saset", "sct"}, "botol": {"btl", "botol"},
		"kaleng": {"klg", "kaleng"}, "dus": {"dus", "kardus", "box"}, "porsi": {"porsi", "prs"},
		"gelas": {"gelas", "cup"}, "lembar": {"lbr", "lembar"},
	} {
		for _, x := range xs {
			units[x] = canon
		}
	}
}

// unitOf returns the canonical unit of a word, or "".
func unitOf(w string) string { return units[strings.ToLower(w)] }

// qtyWords are number words (BR-015), in milli-units.
var qtyWords = map[string]quantity.Q{
	"setengah": 500, "stengah": 500, "seperempat": 250, "sepertiga": 333, "satu": 1000, "dua": 2000,
	"tiga": 3000, "empat": 4000, "lima": 5000, "enam": 6000, "tujuh": 7000, "delapan": 8000,
	"sembilan": 9000, "sepuluh": 10000,
}

var (
	reSuffixed = regexp.MustCompile(`^(\d+)(?:[.,](\d+))?(k|rb|ribu|jt|juta)$`)
	reGrouped  = regexp.MustCompile(`^\d{1,3}(?:[.,]\d{3})+$`)
	reDigits   = regexp.MustCompile(`^\d+$`)
	reDecimal  = regexp.MustCompile(`^(\d+)(?:[.,](\d{1,3}))?$`)
	reFraction = regexp.MustCompile(`^(\d+)/(\d+)$`)
)

// amount is the reading of one token as money (BR-014).
type amount struct {
	value money.IDR
	ok    bool // a full amount (suffix, separators, ≥ 1000 or rp prefix)
	bare  bool // plain digits below 1000 (BR-014 bare number)
}

// amountOf reads a token as money. Brackets and a leading minus make it negative
// (BR-020 receipt mode).
func amountOf(tok string) amount {
	s := strings.ToLower(strings.TrimSpace(tok))
	neg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") && len(s) > 2 {
		s, neg = s[1:len(s)-1], true
	}
	if strings.HasPrefix(s, "-") {
		s, neg = s[1:], true
	}
	rp := false
	for _, p := range []string{"rp.", "rp"} {
		if strings.HasPrefix(s, p) {
			s, rp = strings.TrimSpace(s[len(p):]), true
			break
		}
	}
	sign := money.IDR(1)
	if neg {
		sign = -1
	}
	if m := reSuffixed.FindStringSubmatch(s); m != nil {
		mult := int64(1000)
		if m[3] == "jt" || m[3] == "juta" {
			mult = 1_000_000
		}
		ip, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || len(m[1]) > 9 {
			return amount{}
		}
		frac := int64(0)
		if m[2] != "" {
			if len(m[2]) > 6 {
				return amount{}
			}
			fp, _ := strconv.ParseInt(m[2], 10, 64)
			den := int64(1)
			for range len(m[2]) {
				den *= 10
			}
			frac = (fp*mult*2 + den) / (2 * den) // round half up
		}
		return amount{value: sign * money.IDR(ip*mult+frac), ok: true}
	}
	if reGrouped.MatchString(s) {
		v, err := strconv.ParseInt(strings.NewReplacer(".", "", ",", "").Replace(s), 10, 64)
		if err != nil {
			return amount{}
		}
		return amount{value: sign * money.IDR(v), ok: true}
	}
	if reDigits.MatchString(s) && len(s) <= 13 {
		v, _ := strconv.ParseInt(s, 10, 64)
		if v >= 1000 || rp {
			return amount{value: sign * money.IDR(v), ok: true}
		}
		return amount{value: sign * money.IDR(v), bare: true}
	}
	return amount{}
}

// qtyOf reads a quantity token: digits with up to 3 decimals, a fraction, or a word
// (BR-015). It returns 0 when the token is not a quantity.
func qtyOf(tok string) quantity.Q {
	t := strings.ToLower(tok)
	if q, ok := qtyWords[t]; ok {
		return q
	}
	if m := reFraction.FindStringSubmatch(t); m != nil {
		a, _ := strconv.ParseInt(m[1], 10, 64)
		b, _ := strconv.ParseInt(m[2], 10, 64)
		if b == 0 || a == 0 || a > 1_000_000 {
			return 0
		}
		return quantity.Q((a*1000*2 + b) / (2 * b))
	}
	if m := reDecimal.FindStringSubmatch(t); m != nil {
		if len(m[1]) > 7 {
			return 0
		}
		q, err := quantity.Parse(strings.Replace(t, ",", ".", 1))
		if err != nil {
			return 0
		}
		return q
	}
	return 0
}

// hasLetter reports whether s contains a letter.
func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// hasDigit reports whether s contains a digit.
func hasDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

var reListMark = regexp.MustCompile(`^(?:[-*•]\s*)?(?:\[[ xX]\]\s*)?(?:\d{1,2}[.)]\s+)?`)

// cleanLine removes list marks and emoji (BR-029 rules 1–2).
func cleanLine(line string) string {
	var b strings.Builder
	for _, r := range line {
		if unicode.Is(unicode.So, r) || r == 0xFE0F || r == 0x200D {
			continue
		}
		b.WriteRune(r)
	}
	s := strings.TrimSpace(b.String())
	if loc := reListMark.FindStringIndex(s); loc != nil && loc[1] > 0 {
		// "1. teh 10k" numbering, but never a quantity such as "1/2 kg" or "2 kg".
		s = strings.TrimSpace(s[loc[1]:])
	}
	return s
}
