package photo

import (
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Input is what Compose reads: the OCR text, the member's caption and today in the
// household timezone.
type Input struct {
	OCRText string
	Caption string
	Today   calendar.Date
}

// Reading is the result of BR-039.
type Reading struct {
	Kind Kind
	// Text is the parser input; "" when there is nothing to parse (rule 8d).
	Text string
	// Description, when not empty, replaces the drafts' description.
	Description string
}

// Compose turns a photo's text and caption into parser input (BR-039 rule 8). It only
// chains the steps above; each is tested on its own.
func Compose(in Input) Reading {
	rows := Rows(Lines(in.OCRText))
	kind := KindOf(rows)
	caption := ReadCaption(in.Caption)
	amount, hasAmount := PaymentAmount(rows)
	date, hasDate := DateIn(in.OCRText, in.Today)

	switch {
	case caption.List: // rule 8a
		parts := []string{caption.Text}
		if hasAmount {
			parts = append(parts, "total "+amount.String())
		}
		if hasDate {
			parts = append(parts, date.String())
		}
		return Reading{Kind: kind, Text: strings.Join(parts, "\n")}
	case kind == KindReceipt: // rule 8b
		return Reading{Kind: kind, Text: ReceiptText(rows), Description: caption.Text}
	case kind == KindPayment: // rule 8c
		payee := Payee(rows)
		name, desc := caption.Text, payee
		if name == "" {
			name, desc = nameOf(payee, Transfer(rows)), ""
		}
		return Reading{Kind: kind, Text: paymentLine(name, amount, date, hasDate), Description: desc}
	}
	return Reading{Kind: KindUnknown} // rule 8d
}

var (
	reDigits = regexp.MustCompile(`[0-9][0-9.,:/-]*`)
	// reSplitters are characters the parser splits items on (`teh 10k, gula 5k`).
	reSplitters = regexp.MustCompile(`[,;|+&]+`)
)

// nameOf makes an item name from the payee without its digits (a store number or an
// account would be read as an amount or a quantity: SPBUPERTAMINA34.123 →
// SPBUPERTAMINA), else Transfer or Pembayaran.
func nameOf(payee string, transfer bool) string {
	var ws []string
	for _, w := range strings.Fields(reSplitters.ReplaceAllString(reDigits.ReplaceAllString(payee, " "), " ")) {
		if hasLetter(w) {
			ws = append(ws, strings.Trim(w, "-.,:"))
		}
	}
	if len(ws) > 0 {
		return strings.Join(ws, " ")
	}
	if transfer {
		return "Transfer"
	}
	return "Pembayaran"
}

func paymentLine(name string, amount money.IDR, date calendar.Date, hasDate bool) string {
	s := name + " " + amount.String()
	if hasDate {
		s += " " + date.String()
	}
	return s
}
