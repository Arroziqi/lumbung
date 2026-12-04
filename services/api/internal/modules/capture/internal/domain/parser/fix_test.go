package parser

import (
	"testing"

	"lumbung/services/api/internal/kernel/money"
)

func apply(t *testing.T, d Draft, f Fix) Draft {
	t.Helper()
	out, ok := Apply(d, f, pvToday, vectorHistory())
	if !ok {
		t.Fatalf("fix %+v not applied", f)
	}
	return out
}

// AC-029-2, AC-029-3: `#b` matches Belanja Dapur and Belanja; `#belanja dapur` fixes it.
func TestApply_Category_AC0293(t *testing.T) {
	d := one(t, "kopi 18k #b")
	wantIssues(t, d, IssueUnknownCategory)
	if len(d.Issues[0].Choices) != 2 {
		t.Fatalf("choices %v", d.Issues[0].Choices)
	}
	fixed := apply(t, d, Fix{Kind: FixCategory, Item: -1, Text: "belanja dapur"})
	wantIssues(t, fixed)
	wantCategory(t, fixed, catDapur)
	// a quick-fix button carries the category ID
	fixed = apply(t, d, Fix{Kind: FixCategory, Item: -1, Text: catBelnja.String()})
	wantCategory(t, fixed, catBelnja)
	// still unknown: the issue stays with the closest names (BR-019)
	still := apply(t, d, Fix{Kind: FixCategory, Item: -1, Text: "jajan"})
	wantIssues(t, still, IssueUnknownCategory)
	if still.CategoryID != nil {
		t.Fatal("category kept")
	}
	// the original draft is not changed
	wantIssues(t, d, IssueUnknownCategory)
}

// AC-029-1: an item without a price is fixed by `harga`; the total follows (BR-002).
func TestApply_Price_AC0291(t *testing.T) {
	d := one(t, "gula, teh 10k")
	wantIssues(t, d, IssueMissingAmount)
	fixed := apply(t, d, Fix{Kind: FixPrice, Item: 0, Amount: 15000})
	wantIssues(t, fixed)
	if fixed.Total != 25000 {
		t.Fatalf("total %v", fixed.Total)
	}
	// unit basis is kept (BR-025): 2 kg × 14k
	d = one(t, "telur 2 kg @13k")
	fixed = apply(t, d, Fix{Kind: FixPrice, Item: 0, Amount: 14000})
	if fixed.Items[0].Basis != BasisUnit || fixed.Total != 28000 {
		t.Fatalf("unit basis %+v total %v", fixed.Items[0], fixed.Total)
	}
	if _, ok := Apply(d, Fix{Kind: FixPrice, Item: 3, Amount: 1}, pvToday, vectorHistory()); ok {
		t.Fatal("index out of range applied")
	}
}

func TestApply_RemoveAddRename_BR025(t *testing.T) {
	d := one(t, "teh 10k, gula 15k")
	removed := apply(t, d, Fix{Kind: FixRemove, Item: 0})
	if len(removed.Items) != 1 || removed.Total != 15000 {
		t.Fatalf("remove %+v", removed)
	}
	if _, ok := Apply(removed, Fix{Kind: FixRemove, Item: 0}, pvToday, vectorHistory()); ok {
		t.Fatal("last item removed")
	}
	added := apply(t, d, Fix{Kind: FixAdd, Item: -1, Text: "es batu 5k"})
	if len(added.Items) != 3 || added.Total != 30000 {
		t.Fatalf("add %+v", added)
	}
	if _, ok := Apply(d, Fix{Kind: FixAdd, Item: -1, Text: "   "}, pvToday, vectorHistory()); ok {
		t.Fatal("empty add applied")
	}
	renamed := apply(t, d, Fix{Kind: FixRename, Item: 0, Text: "teh botol"})
	if renamed.Items[0].Name != "teh botol" {
		t.Fatalf("rename %+v", renamed.Items[0])
	}
	// removing an item shifts the issues of later items
	d = one(t, "teh 10k, gula")
	removed = apply(t, d, Fix{Kind: FixRemove, Item: 0})
	if len(removed.Issues) != 1 || removed.Issues[0].Item != 0 {
		t.Fatalf("issues %+v", removed.Issues)
	}
}

// BR-018 through a correction: kemarin, tgl 30, and a future date stays blocking.
func TestApply_Date_BR018(t *testing.T) {
	d := one(t, "teh 10k")
	if got := apply(t, d, Fix{Kind: FixDate, Item: -1, Text: "tanggal kemarin"}).Date; got.String() != "2026-12-01" {
		t.Fatalf("kemarin %v", got)
	}
	if got := apply(t, d, Fix{Kind: FixDate, Item: -1, Text: "tgl 30"}).Date; got.String() != "2026-11-30" {
		t.Fatalf("tgl 30 %v", got)
	}
	wantIssues(t, apply(t, d, Fix{Kind: FixDate, Item: -1, Text: "besok"}), IssueFutureDate)
	if _, ok := Apply(d, Fix{Kind: FixDate, Item: -1, Text: "kapan-kapan"}, pvToday, vectorHistory()); ok {
		t.Fatal("unreadable date applied")
	}
	fut := one(t, "teh 10k besok")
	wantIssues(t, fut, IssueFutureDate)
	wantIssues(t, apply(t, fut, Fix{Kind: FixDate, Item: -1, Text: "2026-12-02"}))
}

func TestApply_UnitAndAmbiguousAmount(t *testing.T) {
	d := one(t, "ayam setengah 24k")
	wantIssues(t, d, IssueAmbiguousUnit)
	fixed := apply(t, d, Fix{Kind: FixUnit, Item: 0, Text: "kg"})
	wantIssues(t, fixed)
	if fixed.Items[0].Unit != "kg" {
		t.Fatalf("unit %q", fixed.Items[0].Unit)
	}
}

func TestItemIndexAndAmount_BR025(t *testing.T) {
	d := one(t, "teh botol 10k, gula 15k, garam 3k")
	for name, want := range map[string]int{"teh botol": 0, "TEH": 0, "gula": 1, "g": -1, "kopi": -1, "": -1} {
		if got := ItemIndex(d, name); got != want {
			t.Errorf("ItemIndex(%q) = %d, want %d", name, got, want)
		}
	}
	for tok, want := range map[string]money.IDR{"12k": 12000, "12.000": 12000, "rp12000": 12000, "12": 12000, "x": 0, "0": 0} {
		v, _, ok := Amount(tok)
		if (want == 0) == ok || v != want {
			t.Errorf("Amount(%q) = %v %v, want %v", tok, v, ok, want)
		}
	}
}
