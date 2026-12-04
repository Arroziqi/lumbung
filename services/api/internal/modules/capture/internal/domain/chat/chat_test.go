package chat

import (
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// BR-025 grammar; SRS-CHT-002 keeps entry text out of it.
func TestParseCommand_BR025(t *testing.T) {
	for _, c := range []struct {
		text  string
		reply bool
		want  Command
		ok    bool
	}{
		{"batal", false, Command{Kind: KindCancel}, true},
		{" Hapus ", false, Command{Kind: KindCancel}, true},
		{"cancel", false, Command{Kind: KindCancel}, true},
		{"harga 12k", false, Command{Kind: KindPrice, Amount: 12000}, true},
		{"harga teh botol 12.000", false, Command{Kind: KindPrice, Item: "teh botol", Amount: 12000}, true},
		{"harga 12", false, Command{Kind: KindPrice, Amount: 12000}, true},
		{"gula 17k", true, Command{Kind: KindPrice, Item: "gula", Amount: 17000}, true},
		{"gula 17k", false, Command{}, false}, // entry text without a reply
		{"kategori jajan", false, Command{Kind: KindCategory, Text: "jajan"}, true},
		{"#belanja dapur", false, Command{Kind: KindCategory, Text: "belanja dapur"}, true},
		{"tanggal kemarin", false, Command{Kind: KindDate, Text: "tanggal kemarin"}, true},
		{"tgl 30", false, Command{Kind: KindDate, Text: "tgl 30"}, true},
		{"tgl 30 bakso 25k", false, Command{}, false}, // a dated entry
		{"hapus teh", false, Command{Kind: KindRemove, Item: "teh"}, true},
		{"tambah es batu 5k", false, Command{Kind: KindAdd, Text: "es batu 5k"}, true},
		{"ganti teh jadi teh botol", false, Command{Kind: KindRename, Item: "teh", Text: "teh botol"}, true},
		{"teh 10k", false, Command{}, false},
		{"kopi 18k #b", false, Command{}, false},
		{"batal\nteh 10k", false, Command{}, false},
		{"", false, Command{}, false},
	} {
		got, ok := ParseCommand(c.text, c.reply)
		if ok != c.ok || got != c.want {
			t.Errorf("ParseCommand(%q, %v) = %+v %v, want %+v %v", c.text, c.reply, got, ok, c.want, c.ok)
		}
	}
}

// SRS-CHT-013 formats.
func TestFormats_SRSCHT013(t *testing.T) {
	for v, want := range map[money.IDR]string{0: "Rp0", 999: "Rp999", 10000: "Rp10.000", 1234567: "Rp1.234.567", -2000: "-Rp2.000"} {
		if got := Rp(v); got != want {
			t.Errorf("Rp(%d) = %q, want %q", v, got, want)
		}
	}
	if got := Date(calendar.NewDate(2026, time.December, 2)); got != "2 Des 2026" {
		t.Errorf("Date = %q", got)
	}
	if got := Qty("0.5"); got != "0,5" {
		t.Errorf("Qty = %q", got)
	}
}

// AC-028-1, AC-028-5 and S-20 lines.
func TestRecordedText_S20(t *testing.T) {
	r := Recorded{
		Items:    []RecordedItem{{Name: "teh", Qty: "1", Unit: "pcs", Basis: parser.BasisTotal, UnitPrice: 10000, Subtotal: 10000}},
		Total:    10000,
		Category: "Makan & Minum",
		Date:     calendar.NewDate(2026, time.December, 2),
	}
	got := RecordedText(r)
	for _, want := range []string{"Tercatat · 1 item · Rp10.000", "\nteh Rp10.000", "\nMakan & Minum · 2 Des 2026"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if Summary(r) != "teh Rp10.000" {
		t.Errorf("summary %q", Summary(r))
	}
	stated := money.IDR(18000)
	r = Recorded{
		Items: []RecordedItem{
			{Name: "ayam", Qty: "0.5", Unit: "kg", Basis: parser.BasisTotal, UnitPrice: 48000, Subtotal: 24000},
			{Name: "telur", Qty: "2", Unit: "kg", Basis: parser.BasisUnit, UnitPrice: 28000, Subtotal: 56000, Previous: 26000, Change: 2000},
			{Name: "kangkung", Qty: "1", Unit: "ikat", Basis: parser.BasisTotal, UnitPrice: 10000, Subtotal: 10000, Previous: 12000, Change: -2000},
			{Name: "garam", Qty: "1", Unit: "pcs", UnitPrice: 3000, Subtotal: 3000},
		},
		Total: 93000, Category: "Belanja Dapur", Date: calendar.NewDate(2026, time.December, 2),
		LastUsedCategory: true, ReadAsThousands: []NamedAmount{{"kangkung", 10000}}, Discounts: []NamedAmount{{"ayam", -2000}}, Stated: &stated,
	}
	got = RecordedText(r)
	for _, want := range []string{
		"\nayam 0,5 kg Rp24.000", "\ntelur 2 kg × Rp28.000 = Rp56.000", "\nkangkung 1 ikat Rp10.000",
		"📈 telur naik Rp2.000 (Rp26.000 → Rp28.000)", "📉 kangkung turun Rp2.000 (Rp12.000 → Rp10.000)",
		"ℹ️ kangkung dibaca Rp10.000", "ℹ️ diskon Rp2.000 untuk ayam", "selisih Rp75.000", "kategori terakhir dipakai",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if s := Summary(r); s != "ayam, telur, kangkung +1 · Rp93.000" {
		t.Errorf("summary %q", s)
	}
}

// SRS-CHT-004: issues in plain Indonesian with quick-fix choices.
func TestDescribe_SRSCHT004(t *testing.T) {
	ref := calendar.NewDate(2026, time.December, 2)
	h := parser.History{Categories: []parser.Category{{ID: [16]byte{1}, Name: "Belanja Dapur"}, {ID: [16]byte{2}, Name: "Belanja"}}}
	d := parser.ParseMessage("kopi 18k #b", ref, h)
	names := map[string]string{h.Categories[0].ID.String(): "Belanja Dapur", h.Categories[1].ID.String(): "Belanja"}
	p := Describe(d, d.Issues[0], func(id string) string { return names[id] }, nil)
	if len(p.Choices) != 2 || p.Choices[0] != "Belanja Dapur" {
		t.Fatalf("category problem %+v", p)
	}
	d = parser.ParseMessage("gula", ref, h)
	p = Describe(d, d.Issues[0], nil, nil)
	if !strings.Contains(p.Text, "gula: harganya berapa?") {
		t.Fatalf("missing amount %+v", p)
	}
	q := NeedsFix([]Problem{p})
	if !strings.HasPrefix(q, "Hampir selesai") || !strings.Contains(q, "• gula") {
		t.Fatalf("question %q", q)
	}
}

// S-20 Corrected; AC-031-10 lists the choices and changes nothing.
func TestCorrectedAndNotChanged_BR025(t *testing.T) {
	r := Recorded{
		Items:    []RecordedItem{{Name: "teh", Qty: "1", Unit: "pcs", UnitPrice: 12000, Subtotal: 12000}, {Name: "gula", Qty: "1", Unit: "pcs", UnitPrice: 15000, Subtotal: 15000}},
		Total:    27000,
		Category: "Makan & Minum",
		Date:     calendar.NewDate(2026, time.December, 2),
	}
	if got := CorrectedText(r); !strings.HasPrefix(got, "✏️ Diubah · 2 item · Rp27.000\nteh Rp12.000") {
		t.Fatalf("corrected %q", got)
	}
	got := NotChanged([]Problem{{Text: `kategori "jajan" tidak ada`, Choices: []string{"Makan & Minum", "Belanja"}}})
	if got != "Belum diubah:\n• kategori \"jajan\" tidak ada Pilihan: Makan & Minum, Belanja" {
		t.Fatalf("not changed %q", got)
	}
}
