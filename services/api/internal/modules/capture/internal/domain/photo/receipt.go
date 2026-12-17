package photo

import (
	"regexp"
	"strings"
)

// reGluedQty finds a quantity with a unit glued to the word before it (OCR lost the
// space): TELURAYAM1KG → TELURAYAM 1KG.
var reGluedQty = regexp.MustCompile(`(?i)(\p{L})(\d+(?:[.,]\d+)?(?:kg|gr|gram|g|ml|ltr|liter|l|pcs|pc|bks|btl|dus|pak|pack|ikat|buah|bh)\b)`)

// ReceiptText is the receipt's rows as parser input (BR-039 rule 8b), the parser's
// receipt mode (BR-020) does the rest.
func ReceiptText(rows []string) string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = reGluedQty.ReplaceAllString(r, "$1 $2")
	}
	return strings.Join(out, "\n")
}
