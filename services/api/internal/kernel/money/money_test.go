package money

import (
	"testing"

	"lumbung/services/api/internal/kernel/quantity"
)

func q(t *testing.T, s string) quantity.Q {
	t.Helper()
	v, err := quantity.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

// BR-002 examples from docs/02-requirements/srs-mvp1.md §3.
func TestBR002Examples(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		qty       string
		unitBasis bool
		price     IDR
		subtotal  IDR
		unitPrice IDR
	}{
		{"ayam 0.5 kg line total", "0.5", false, 24000, 24000, 48000},
		{"telur 1 kg unit", "1", true, 28000, 28000, 28000},
		{"bawang 0.25 kg unit", "0.25", true, 35000, 8750, 35000},
		{"tempe 3 pcs line total", "3", false, 10000, 10000, 3333},
		{"cabai 0.125 kg unit, half rounds up", "0.125", true, 60004, 7501, 60004},
	}
	for _, tt := range tests {
		qty := q(t, tt.qty)
		var sub, unit IDR
		if tt.unitBasis {
			sub, unit = MulQty(tt.price, qty), tt.price
		} else {
			sub, unit = tt.price, DivQty(tt.price, qty)
		}
		if sub != tt.subtotal || unit != tt.unitPrice {
			t.Errorf("%s: subtotal %d unit %d; want %d %d", tt.name, sub, unit, tt.subtotal, tt.unitPrice)
		}
	}
}

func TestNoOverflowAtLimits(t *testing.T) {
	t.Parallel()
	got := MulQty(MaxPrice, quantity.Max)
	if want := IDR(1_000_000_000_000_000); got != want {
		t.Fatalf("MulQty at limits = %d; want %d", got, want)
	}
}

func TestSum(t *testing.T) {
	t.Parallel()
	if got := Sum(24000, 28000, 10000, 18000); got != 80000 {
		t.Fatalf("Sum = %d; want 80000", got)
	}
}

func TestIDR_Int64AndString(t *testing.T) {
	t.Parallel()
	a := IDR(24000)
	if a.Int64() != 24000 || a.String() != "24000" {
		t.Fatalf("Int64/String = %d/%q", a.Int64(), a.String())
	}
	if IDR(0).String() != "0" {
		t.Fatal("zero must format as 0")
	}
}
