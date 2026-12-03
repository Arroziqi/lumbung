package parser

import (
	"strings"
	"testing"
	"time"
)

// Rule tests beyond the parser vectors: BR-014..BR-022, BR-029..BR-031 edge cases.

func TestParser_Dates_BR018(t *testing.T) {
	cases := []struct {
		text string
		y    int
		m    time.Month
		d    int
	}{
		{"teh 10k kemarin lusa", 2026, time.November, 30},
		{"teh 10k kmrn", 2026, time.December, 1},
		{"teh 10k tadi", 2026, time.December, 2},
		{"teh 10k 2026-11-28", 2026, time.November, 28},
		{"teh 10k 28 nov", 2026, time.November, 28},
		{"teh 10k 28 desember", 2025, time.December, 28}, // after today → previous year
		{"teh 10k 30/11/2026", 2026, time.November, 30},
		{"teh 10k 5/12", 2025, time.December, 5}, // 5 Dec is after today → previous year
		{"teh 10k tanggal 5", 2026, time.November, 5},
		{"teh 10k minggu", 2026, time.November, 29},
		{"teh 10k rabu", 2026, time.December, 2},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			d := one(t, c.text)
			wantDate(t, d, c.y, c.m, c.d)
			wantIssues(t, d)
		})
	}
	wantIssues(t, one(t, "teh 10k lusa"), IssueFutureDate)
	wantIssues(t, one(t, "teh 10k 1999-01-01"), IssueOutOfRange)
}

func TestParser_AmountsAndQuantities(t *testing.T) {
	tot := BasisTotal
	checkItems(t, one(t, "kopi 2 gelas per gelas 15k"), wantItem{"kopi", 2000, "gelas", BasisUnit, 15000, 30000})
	checkItems(t, one(t, "kopi x2 15k"), wantItem{"kopi", 2000, "pcs", BasisUnit, 15000, 30000})
	checkItems(t, one(t, "beras sekilo 14rb"), wantItem{"beras", 1000, "kg", tot, 14000, 14000})
	checkItems(t, one(t, "telur 2 lusin 50k"), wantItem{"telur", 24000, "pcs", tot, 50000, 50000})
	checkItems(t, one(t, "gula 1,5 kg 24.000"), wantItem{"gula", 1500, "kg", tot, 24000, 24000})
	checkItems(t, one(t, "minyak rp 18500"), wantItem{"minyak", 1000, "pcs", tot, 18500, 18500})
	checkItems(t, one(t, "kado 24 ribu"), wantItem{"kado", 1000, "pcs", tot, 24000, 24000})
	checkItems(t, one(t, "beras 5 kg 72.500 -- stok bulanan"), wantItem{"beras", 5000, "kg", tot, 72500, 72500})
	wantIssues(t, one(t, "teh 10k 12k"), IssueAmbiguousAmount)
	wantIssues(t, one(t, "rumah 2jt 1jt"), IssueAmbiguousAmount)
	wantIssues(t, one(t, "mobil 1.500.000.000"), IssueOutOfRange)
	wantIssues(t, one(t, "10k"), IssueMissingName)
}

func TestParser_CategoryKeyword_BR019(t *testing.T) {
	d := one(t, "bensin 20k kategori transportasi")
	wantCategory(t, d, catTrans)
	h := vectorHistory()
	h.LastCategory = nil
	ds := Parse(Input{Text: "barang baru 10k", Ref: pvToday, History: h})
	wantIssues(t, ds[0], IssueMissingCategory)
	// archived categories are not offered
	h = vectorHistory()
	h.Categories = append(h.Categories, Category{ID: catLain, Name: "Jajan", Archived: true})
	ds = Parse(Input{Text: "es 5k #jajan", Ref: pvToday, History: h})
	wantIssues(t, ds[0], IssueUnknownCategory)
}

func TestParser_Discounts_BR020(t *testing.T) {
	// a discount with no item above
	wantIssues(t, one(t, "DISKON -2.000\nTUNAI 10.000"), IssueAmbiguousDiscount)
	// a discount larger than the item
	wantIssues(t, one(t, "ROTI 1 1.000 1.000\nDISKON -2.000\nTUNAI 10.000"), IssueAmbiguousDiscount)
	// a receipt-level discount whose words name exactly one item
	d := one(t, "CIMORY MIX 1 8500 8,500\nFF LOW FAT 1 5200 5,200\nSUBTOTAL : 13,700\nDISKON FF : (1,300)\nTOTAL : 12,400")
	wantIssues(t, d)
	checkItems(t, d, wantItem{"CIMORY MIX", 1000, "pcs", BasisUnit, 8500, 8500}, wantItem{"FF LOW FAT", 1000, "pcs", BasisTotal, 3900, 3900})
	// a free-text discount
	d = one(t, "roti 12k\ndiskon 2")
	checkItems(t, d, wantItem{"roti", 1000, "pcs", BasisTotal, 10000, 10000})
}

func TestParser_StatedTotals(t *testing.T) {
	d := one(t, "teh 10k\nbayar 10k")
	if d.StatedTotal == nil || *d.StatedTotal != 10000 {
		t.Fatalf("stated %v", d.StatedTotal)
	}
	d = one(t, "Kangkung 10\nTempe 10\n=20")
	if d.StatedTotal == nil || *d.StatedTotal != 20000 || len(d.Items) != 2 {
		t.Fatalf("stated %v items %d", d.StatedTotal, len(d.Items))
	}
	d = one(t, "ROTI 1 12.000 12.000\nSUBTOTAL 12.000\nGRAND TOTAL 12.000\nTUNAI 20.000")
	if d.StatedTotal == nil || *d.StatedTotal != 12000 {
		t.Fatalf("stated %v", d.StatedTotal)
	}
}

func TestParser_Tables_BR022(t *testing.T) {
	d := one(t, "| Tanggal | Barang | Total | Kategori |\n|---|---|---|---|\n| 30/11 | Bensin | 20000 | transportasi |\n| 30/11 | Parkir | 2000 | transportasi |")
	wantDate(t, d, 2026, time.November, 30)
	wantCategory(t, d, catTrans)
	if d.Total != 22000 {
		t.Fatalf("total %d", d.Total)
	}
	d = one(t, "nama | harga\nRoti | \nTelur | 28000\nDISKON | -1000\nTOTAL | 27000")
	wantIssues(t, d, IssueMissingAmount)
	if d.StatedTotal == nil || *d.StatedTotal != 27000 {
		t.Fatalf("stated %v", d.StatedTotal)
	}
	d = one(t, "Gula;2;15000;30000\nKopi;1;5000;5000")
	if d.Mapping[2] != ColUnitPrice || d.Mapping[3] != ColLineTotal {
		t.Fatalf("mapping %v", d.Mapping)
	}
	if HeaderKey("Harga Satuan") != ColUnitPrice || HeaderKey("xyz") != "" {
		t.Fatal("header keys")
	}
}

func TestParser_Limits(t *testing.T) {
	var b strings.Builder
	for range MaxItems + 1 {
		b.WriteString("teh 1k\n")
	}
	d := one(t, b.String())
	if !d.Blocking() || codes(d)[IssueTooManyItems] != 1 {
		t.Fatalf("issues %v", codes(d))
	}
	if len(Parse(Input{Text: "", Ref: pvToday})[0].Items) != 0 {
		t.Fatal("empty text gives items")
	}
}

func TestParser_PriceChange_BR031(t *testing.T) {
	// a drop, a different unit, and a later previous purchase
	h := vectorHistory()
	h.Items["minyak"] = ItemHistory{LastPrice: map[string]PricePoint{"l": {UnitPrice: 20000, Date: pvToday.AddDays(-3)}}}
	h.Items["susu"] = ItemHistory{LastPrice: map[string]PricePoint{"pcs": {UnitPrice: 9000, Date: pvToday.AddDays(1)}}}
	ds := Parse(Input{Text: "Le Mineral 24k; minyak 1 btl 18k; susu 8k", Ref: pvToday, History: h})
	it := ds[0].Items
	if it[0].PriceChange == nil || it[0].PriceChange.Change != -1000 {
		t.Fatalf("drop %+v", it[0].PriceChange)
	}
	if it[1].PriceChange != nil || it[2].PriceChange != nil {
		t.Fatalf("unexpected changes %+v %+v", it[1].PriceChange, it[2].PriceChange)
	}
	if ds := Parse(Input{Text: "Le Mineral 25k", Ref: pvToday, History: h}); ds[0].Items[0].PriceChange != nil {
		t.Fatal("same price is no change")
	}
}
