package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
)

// Limits of SRS-TRX-002..004.
const (
	MaxItems       = 100
	maxItemName    = 200
	maxUnit        = 30
	maxDescription = 255
	maxNotes       = 2000
	DefaultUnit    = "pcs"

	BasisUnit  = "unit"
	BasisTotal = "total"

	// SourceTelegram marks a transaction recorded by chat (SRS-TRX-015).
	SourceTelegram = "telegram"

	// Transaction types (MVP 3, SRS-INC-001). Income has no items.
	TypeExpense = "expense"
	TypeIncome  = "income"

	// MaxIncome bounds one income amount (SRS-INC-001, as a transaction total).
	MaxIncome = 100_000_000_000
)

// IsIncome reports income.
func (t Transaction) IsIncome() bool { return t.Type == TypeIncome }

// MinDate is the earliest transaction date (SRS-TRX-003).
var MinDate = calendar.NewDate(2000, time.January, 1)

// ItemInput is one item as sent by the client: exactly one of UnitPrice or LineTotal.
type ItemInput struct {
	Name      string
	Quantity  string
	Unit      *string
	UnitPrice *int64
	LineTotal *int64
}

// Item is an item with server-computed amounts (BR-002).
type Item struct {
	ID         ids.ID
	Position   int
	Name       string
	Quantity   quantity.Q
	Unit       string
	PriceBasis string
	UnitPrice  money.IDR
	Subtotal   money.IDR
}

// Transaction is an expense with 1–100 items (SRS-TRX-001, 002, 012).
type Transaction struct {
	ID          ids.ID
	HouseholdID ids.ID
	CategoryID  ids.ID
	Date        calendar.Date
	Description *string
	Notes       *string
	Total       money.IDR
	Items       []Item
	Source      string // channel: web or telegram (SRS-TRX-015); empty means web
	Type        string // TypeExpense or TypeIncome (MVP 3); empty means expense
	Version     int
	CreatedBy   ids.ID
	UpdatedBy   ids.ID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ItemAmounts applies BR-002: unit basis → subtotal = round_half_up(q × p); total basis
// → subtotal = t and unit price = round_half_up(t ÷ q).
func ItemAmounts(q quantity.Q, basis string, price money.IDR) (unitPrice, subtotal money.IDR) {
	if basis == BasisUnit {
		return price, money.MulQty(price, q)
	}
	return money.DivQty(price, q), price
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

func text(field, s string, minLen, maxLen int) (string, *apperr.FieldError) {
	s = collapse(s)
	switch n := utf8.RuneCountInString(s); {
	case n < minLen:
		return "", &apperr.FieldError{Field: field, Code: "required"}
	case n > maxLen:
		return "", &apperr.FieldError{Field: field, Code: "too_long"}
	}
	return s, nil
}

func quantityError(field string, err error) *apperr.FieldError {
	code := "invalid_format"
	switch {
	case errors.Is(err, quantity.ErrTooManyDecs):
		code = "too_many_decimals"
	case errors.Is(err, quantity.ErrNotPositive):
		code = "must_be_positive"
	case errors.Is(err, quantity.ErrTooLarge):
		code = "out_of_range"
	}
	return &apperr.FieldError{Field: field, Code: code}
}

func price(field string, v int64) *apperr.FieldError {
	if v < 0 || money.IDR(v) > money.MaxPrice {
		return &apperr.FieldError{Field: field, Code: "out_of_range"}
	}
	return nil
}

// BuildItems validates items (SRS-TRX-004) and computes their amounts and the total
// (BR-002, SRS-TRX-005). Client totals are never read. Field paths are `items[i].x`.
func BuildItems(in []ItemInput) ([]Item, money.IDR, []apperr.FieldError) {
	var errs []apperr.FieldError
	add := func(e *apperr.FieldError) {
		if e != nil {
			errs = append(errs, *e)
		}
	}
	switch {
	case len(in) == 0:
		return nil, 0, []apperr.FieldError{{Field: "items", Code: "required"}}
	case len(in) > MaxItems:
		return nil, 0, []apperr.FieldError{{Field: "items", Code: "too_many_items"}}
	}
	items := make([]Item, 0, len(in))
	var total money.IDR
	for i, x := range in {
		p := fmt.Sprintf("items[%d].", i)
		name, e := text(p+"name", x.Name, 1, maxItemName)
		add(e)
		q, err := quantity.Parse(x.Quantity)
		if err != nil {
			add(quantityError(p+"quantity", err))
		}
		unit := DefaultUnit
		if x.Unit != nil {
			unit, e = text(p+"unit", *x.Unit, 1, maxUnit)
			add(e)
		}
		var basis string
		var amount int64
		switch {
		case (x.UnitPrice == nil) == (x.LineTotal == nil):
			add(&apperr.FieldError{Field: p + "price", Code: "exactly_one_price_required"})
		case x.UnitPrice != nil:
			basis, amount = BasisUnit, *x.UnitPrice
			add(price(p+"unit_price", amount))
		default:
			basis, amount = BasisTotal, *x.LineTotal
			add(price(p+"line_total", amount))
		}
		if len(errs) > 0 {
			continue // keep collecting errors; amounts are meaningless now
		}
		unitPrice, subtotal := ItemAmounts(q, basis, money.IDR(amount))
		if subtotal > money.MaxSubtotal { // only q × unit_price can exceed it (SRS-TRX-004, OQ-14)
			add(&apperr.FieldError{Field: p + "unit_price", Code: "out_of_range"})
			continue
		}
		items = append(items, Item{Position: i + 1, Name: name, Quantity: q, Unit: unit, PriceBasis: basis, UnitPrice: unitPrice, Subtotal: subtotal})
		total += subtotal
	}
	if len(errs) > 0 {
		return nil, 0, errs
	}
	return items, total, nil
}

// HeaderInput is the non-item part of a record or update request.
type HeaderInput struct {
	Date               string
	Description, Notes *string
}

// Header is a validated transaction header.
type Header struct {
	Date               calendar.Date
	Description, Notes *string
}

func optional(field string, s *string, maxLen int) (*string, *apperr.FieldError) {
	if s == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(v) > maxLen {
		return nil, &apperr.FieldError{Field: field, Code: "too_long"}
	}
	return &v, nil
}

// ValidateDate is SRS-TRX-003: not after today in the household timezone, not before
// 2000-01-01.
func ValidateDate(field, s string, today calendar.Date) (calendar.Date, *apperr.FieldError) {
	if strings.TrimSpace(s) == "" {
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "required"}
	}
	d, err := calendar.ParseDate(strings.TrimSpace(s))
	switch {
	case err != nil:
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "invalid_format"}
	case d.After(today):
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "date_in_future"}
	case d.Before(MinDate):
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "date_too_old"}
	}
	return d, nil
}

// ValidateHeader checks date, description (≤ 255) and notes (≤ 2000); blank texts
// become nil (SRS-TRX-002, 003).
func ValidateHeader(in HeaderInput, today calendar.Date) (Header, []apperr.FieldError) {
	var errs []apperr.FieldError
	add := func(e *apperr.FieldError) {
		if e != nil {
			errs = append(errs, *e)
		}
	}
	d, e := ValidateDate("transaction_date", in.Date, today)
	add(e)
	desc, e := optional("description", in.Description, maxDescription)
	add(e)
	notes, e := optional("notes", in.Notes, maxNotes)
	add(e)
	return Header{Date: d, Description: desc, Notes: notes}, errs
}

// CategoryArchived is SRS-CAT-004: archived categories cannot be used for new
// transactions or category changes.
func CategoryArchived() error {
	return apperr.Conflict("category_archived", "the category is archived")
}

// CanModify is SRS-TRX-010 and the §4 matrix: members change their own transactions;
// owners change all.
func CanModify(isOwner bool, userID, createdBy ids.ID) bool { return isOwner || userID == createdBy }
