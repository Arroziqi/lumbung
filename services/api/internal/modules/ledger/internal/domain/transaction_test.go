package domain

import (
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
)

func i64(v int64) *int64   { return &v }
func str(s string) *string { return &s }

func q(t *testing.T, s string) quantity.Q {
	t.Helper()
	v, err := quantity.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// BR-002 examples table (SRS §3), including the half-up case 7500.5 → 7501.
func TestItemAmounts_BR002(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, qty, basis string
		price            money.IDR
		unit, subtotal   money.IDR
	}{
		{"ayam", "0.5", BasisTotal, 24000, 48000, 24000},
		{"telur", "1", BasisUnit, 28000, 28000, 28000},
		{"bawang", "0.25", BasisUnit, 35000, 35000, 8750},
		{"tempe", "3", BasisTotal, 10000, 3333, 10000},
		{"cabai", "0.125", BasisUnit, 60004, 60004, 7501},
		{"zero price", "2", BasisUnit, 0, 0, 0},
		{"max", "1000000", BasisUnit, money.MaxPrice, money.MaxPrice, money.MaxPrice * 1_000_000},
	}
	for _, tt := range tests {
		u, s := ItemAmounts(q(t, tt.qty), tt.basis, tt.price)
		if u != tt.unit || s != tt.subtotal {
			t.Errorf("%s: unit %d subtotal %d; want %d %d", tt.name, u, s, tt.unit, tt.subtotal)
		}
	}
}

// AC-010-1: the receipt totals Rp80.000; ayam's stored unit price is 48000.
func TestBuildItems_Receipt(t *testing.T) {
	t.Parallel()
	items, total, errs := BuildItems([]ItemInput{
		{Name: " Ayam ", Quantity: "0.5", Unit: str("kg"), LineTotal: i64(24000)},
		{Name: "Telur", Quantity: "1", Unit: str("kg"), UnitPrice: i64(28000)},
		{Name: "Teh", Quantity: "1", UnitPrice: i64(10000)},
		{Name: "Minyak", Quantity: "1", Unit: str("liter"), UnitPrice: i64(18000)},
	})
	if errs != nil || total != 80000 || len(items) != 4 {
		t.Fatalf("total %d, errs %v", total, errs)
	}
	a := items[0]
	if a.Name != "Ayam" || a.Position != 1 || a.UnitPrice != 48000 || a.Subtotal != 24000 || a.PriceBasis != BasisTotal || a.Unit != "kg" {
		t.Fatalf("ayam = %+v", a)
	}
	if items[2].Unit != "pcs" || items[3].Position != 4 {
		t.Fatalf("defaults/positions = %+v", items)
	}
}

func fieldCodes(errs []apperr.FieldError) map[string]string {
	m := map[string]string{}
	for _, e := range errs {
		m[e.Field] = e.Code
	}
	return m
}

// AC-010-3, AC-010-5, SRS-TRX-004, BR-003.
func TestBuildItems_Validation(t *testing.T) {
	t.Parallel()
	if _, _, errs := BuildItems(nil); fieldCodes(errs)["items"] != "required" {
		t.Fatalf("no items: %v", errs)
	}
	many := make([]ItemInput, 101)
	if _, _, errs := BuildItems(many); fieldCodes(errs)["items"] != "too_many_items" {
		t.Fatalf("101 items: %v", errs)
	}
	_, _, errs := BuildItems([]ItemInput{
		{Name: "", Quantity: "0", LineTotal: i64(1)},
		{Name: "x", Quantity: "1.2345", UnitPrice: i64(-1)},
		{Name: "x", Quantity: "abc", UnitPrice: i64(1), LineTotal: i64(1)},
		{Name: strings.Repeat("n", 201), Quantity: "1000001", Unit: str(" "), LineTotal: i64(1_000_000_001)},
		{Name: "x", Quantity: "1"},
	})
	got := fieldCodes(errs)
	want := map[string]string{
		"items[0].name": "required", "items[0].quantity": "must_be_positive",
		"items[1].quantity": "too_many_decimals", "items[1].unit_price": "out_of_range",
		"items[2].quantity": "invalid_format", "items[2].price": "exactly_one_price_required",
		"items[3].name": "too_long", "items[3].quantity": "out_of_range", "items[3].unit": "required", "items[3].line_total": "out_of_range",
		"items[4].price": "exactly_one_price_required",
	}
	for f, c := range want {
		if got[f] != c {
			t.Errorf("%s = %q; want %q", f, got[f], c)
		}
	}
	if len(got) != len(want) {
		t.Errorf("extra errors: %v", got)
	}
}

// SRS-TRX-002, 003, AC-009-3.
func TestValidateHeader(t *testing.T) {
	t.Parallel()
	today := calendar.NewDate(2026, time.November, 30)
	h, errs := ValidateHeader(HeaderInput{Date: "2026-11-30", Description: str("  Belanja pasar "), Notes: str("  ")}, today)
	if errs != nil || !h.Date.Equal(today) || *h.Description != "Belanja pasar" || h.Notes != nil {
		t.Fatalf("header = %+v, %v", h, errs)
	}
	tests := map[string]string{"2026-12-01": "date_in_future", "1999-12-31": "date_too_old", "30/11/2026": "invalid_format", "": "required", "2000-01-01": ""}
	for in, want := range tests {
		_, errs := ValidateHeader(HeaderInput{Date: in}, today)
		if fieldCodes(errs)["transaction_date"] != want {
			t.Errorf("date %q: %v; want %s", in, errs, want)
		}
	}
	_, errs = ValidateHeader(HeaderInput{Date: "2026-11-30", Description: str(strings.Repeat("d", 256)), Notes: str(strings.Repeat("n", 2001))}, today)
	if c := fieldCodes(errs); c["description"] != "too_long" || c["notes"] != "too_long" {
		t.Fatalf("lengths: %v", errs)
	}
}

func TestCanModifyAndCodes(t *testing.T) {
	t.Parallel()
	me, other := ids.New(), ids.New()
	if !CanModify(false, me, me) || CanModify(false, me, other) || !CanModify(true, me, other) {
		t.Fatal("SRS-TRX-010")
	}
	if e, _ := apperr.As(CategoryArchived()); e.Code != "category_archived" {
		t.Fatal("archived code")
	}
}
