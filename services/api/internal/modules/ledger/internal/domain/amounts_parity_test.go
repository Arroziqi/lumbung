package domain

import (
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
)

// Testing strategy §3: the web preview (S-06) and the backend read the same BR-002 cases
// from contracts/fixtures/amounts.json. A case failing here or in the web test
// (apps/web/src/features/ledger/model/amounts.parity.test.ts) is a parity bug.

type fixtureItem struct {
	Quantity string `json:"quantity"`
	Basis    string `json:"basis"`
	Price    int64  `json:"price"`
}

type amountsFixture struct {
	Items []struct {
		fixtureItem
		ID        string `json:"id"`
		UnitPrice int64  `json:"unit_price"`
		Subtotal  int64  `json:"subtotal"`
		Error     string `json:"error"`
	} `json:"items"`
	Transactions []struct {
		ID    string        `json:"id"`
		Items []fixtureItem `json:"items"`
		Total int64         `json:"total"`
	} `json:"transactions"`
	Quantities []struct {
		Input     string `json:"input"`
		Milli     int64  `json:"milli"`
		Canonical string `json:"canonical"`
		Error     string `json:"error"`
	} `json:"quantities"`
}

func loadAmounts(t *testing.T) amountsFixture {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		raw, err := os.ReadFile(filepath.Join(dir, "contracts", "fixtures", "amounts.json"))
		if err == nil {
			var f amountsFixture
			if err := json.Unmarshal(raw, &f); err != nil {
				t.Fatalf("amounts.json: %v", err)
			}
			if len(f.Items) == 0 || len(f.Transactions) == 0 || len(f.Quantities) == 0 {
				t.Fatal("amounts.json has an empty section")
			}
			return f
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("contracts/fixtures/amounts.json not found above the test directory")
		}
		dir = parent
	}
}

func (it fixtureItem) input(t *testing.T) ItemInput {
	t.Helper()
	in := ItemInput{Name: "Barang", Quantity: it.Quantity}
	p := it.Price
	switch it.Basis {
	case BasisUnit:
		in.UnitPrice = &p
	case BasisTotal:
		in.LineTotal = &p
	default:
		t.Fatalf("unknown basis %q", it.Basis)
	}
	return in
}

func TestAmountsFixture_Items(t *testing.T) {
	t.Parallel()
	for _, c := range loadAmounts(t).Items {
		t.Run(c.ID, func(t *testing.T) {
			u, s := ItemAmounts(q(t, c.Quantity), c.Basis, money.IDR(c.Price))
			if u.Int64() != c.UnitPrice || s.Int64() != c.Subtotal {
				t.Errorf("unit %d subtotal %d; want %d %d", u, s, c.UnitPrice, c.Subtotal)
			}
			// The same amounts through the validated path the HTTP handler uses.
			items, total, errs := BuildItems([]ItemInput{c.input(t)})
			if c.Error != "" {
				if len(errs) != 1 || errs[0].Field != "items[0].unit_price" || errs[0].Code != c.Error {
					t.Fatalf("BuildItems errs %v; want items[0].unit_price %s", errs, c.Error)
				}
				return
			}
			if errs != nil {
				t.Fatalf("BuildItems: %v", errs)
			}
			if items[0].UnitPrice.Int64() != c.UnitPrice || items[0].Subtotal.Int64() != c.Subtotal || total.Int64() != c.Subtotal {
				t.Errorf("BuildItems unit %d subtotal %d total %d; want %d %d %d", items[0].UnitPrice, items[0].Subtotal, total, c.UnitPrice, c.Subtotal, c.Subtotal)
			}
		})
	}
}

func TestAmountsFixture_Transactions(t *testing.T) {
	t.Parallel()
	for _, c := range loadAmounts(t).Transactions {
		t.Run(c.ID, func(t *testing.T) {
			in := make([]ItemInput, len(c.Items))
			for i, it := range c.Items {
				in[i] = it.input(t)
			}
			_, total, errs := BuildItems(in)
			if errs != nil || total.Int64() != c.Total {
				t.Errorf("total %d, errs %v; want %d", total, errs, c.Total)
			}
		})
	}
}

func TestAmountsFixture_Quantities(t *testing.T) {
	t.Parallel()
	for _, c := range loadAmounts(t).Quantities {
		t.Run(fmt.Sprintf("%q", c.Input), func(t *testing.T) {
			got, err := quantity.Parse(c.Input)
			if c.Error != "" {
				if err == nil {
					t.Fatalf("parsed as %d; want error %s", got, c.Error)
				}
				if code := quantityError("quantity", err).Code; code != c.Error {
					t.Fatalf("error code %s; want %s", code, c.Error)
				}
				return
			}
			if err != nil || got.MilliUnits() != c.Milli || got.String() != c.Canonical {
				t.Fatalf("got %d %q, err %v; want %d %q", got, got.String(), err, c.Milli, c.Canonical)
			}
		})
	}
}

// Testing strategy §3 property: for random valid item lists (1–100 items, any quantity
// and price within SRS-TRX-004, subtotal ≤ 10^9), each amount equals BR-002 computed with
// math/big, total_amount = Σ subtotal, and the total stays ≤ 10^11 (OQ-14).
func TestBuildItems_TotalIsSumOfSubtotals(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(2026, 12))
	for n := 0; n < 2000; n++ {
		in := make([]ItemInput, 1+r.IntN(MaxItems))
		want := new(big.Int)
		for i := range in {
			qm := 1 + r.Int64N(quantity.Max.MilliUnits())
			if r.IntN(2) == 0 {
				qm = 1 + r.Int64N(10_000) // small quantities are the common case
			}
			p := r.Int64N(money.MaxPrice.Int64() + 1)
			in[i] = ItemInput{Name: "Barang", Quantity: quantity.Q(qm).String()}
			sub := new(big.Int)
			if r.IntN(2) == 0 {
				// The largest unit price whose subtotal stays ≤ MaxSubtotal for this quantity.
				if limit := (money.MaxSubtotal.Int64()*1000 + 499) / qm; p > limit {
					p = r.Int64N(limit + 1)
				}
				in[i].UnitPrice = &p
				sub.Mul(big.NewInt(qm), big.NewInt(p)).Add(sub, big.NewInt(500)).Quo(sub, big.NewInt(1000))
			} else {
				in[i].LineTotal = &p
				sub.SetInt64(p)
			}
			want.Add(want, sub)
		}
		items, total, errs := BuildItems(in)
		if errs != nil {
			t.Fatalf("case %d: %v", n, errs)
		}
		var sum money.IDR
		for _, it := range items {
			sum += it.Subtotal
		}
		if total != sum || big.NewInt(total.Int64()).Cmp(want) != 0 || total > 100*money.MaxSubtotal {
			t.Fatalf("case %d: total %d, Σ subtotal %d, exact %s", n, total, sum, want)
		}
	}
}
