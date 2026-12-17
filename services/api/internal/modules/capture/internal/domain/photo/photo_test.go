package photo

import (
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

var today = calendar.NewDate(2026, time.December, 17)

// OCR texts as returned by ocr-struk (RapidOCR) for the sample images of ADR-0035:
// labels and values on separate lines, some spaces lost.
const (
	ocrQRIS     = "Pembayaran Berhasil\nRp100.000\nSPBUPERTAMINA34.123\nTanggal\n17 Des 2026,14:03\nTotal Bayar\nRp100.000\nBiaya Admin\nRp0\nNo. Referensi\n202612171403221234"
	ocrTransfer = "Transfer Berhasil\nRp 150.000,00\n17Desember202609:12:45WlB\nPenerima\nBUDISANTOSO\nBank\nBCA-1234567890\nBerita\narisan\nBiaya\nRp 0"
	ocrReceipt  = "INDOMARETCIPUTAT\n17.12.2026-19:20\nTELURAYAM1KG\n28.500\nBERAS 5KG\n72.000\nMINYAK 2L\n38.900\nTOTAL\n139.400\nTUNAI\n150.000\nKEMBALI\n10.600"
)

func TestImageType_SRS_PHO_001(t *testing.T) {
	cases := []struct {
		name string
		b    []byte
		want string
	}{
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}, "image/jpeg"},
		{"png", []byte("\x89PNG\r\n\x1a\nrest"), "image/png"},
		{"webp", []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), "image/webp"},
		{"gif", []byte("GIF89a......"), ""},
		{"pdf", []byte("%PDF-1.7"), ""},
		{"empty", nil, ""},
		{"riff not webp", []byte("RIFF\x00\x00\x00\x00WAVEfmt "), ""},
	}
	for _, c := range cases {
		got, ok := ImageType(c.b)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s: %q %v", c.name, got, ok)
		}
	}
}

// PH-01..: BR-039 rule 1.
func TestAmount_Rule1(t *testing.T) {
	cases := []struct {
		tok  string
		want int64
		ok   bool
	}{
		{"Rp100.000", 100000, true},
		{"rp.25.500", 25500, true},
		{"IDR150,000.00", 150000, true},
		{"Rp150.000,00", 150000, true},
		{"28.500", 28500, true},
		{"1.250.000", 1250000, true},
		{"Rp0", 0, true},
		{"Rp5000", 5000, true},
		{"5000", 0, false},               // plain digits: not a photo amount
		{"202612171403221234", 0, false}, // reference number
		{"34.12", 0, false},
		{"Rp", 0, false},
		{"abc", 0, false},
		{"(Rp5.000)", 5000, true},
	}
	for _, c := range cases {
		v, ok := Amount(c.tok)
		if ok != c.ok || (ok && v != money.IDR(c.want)) {
			t.Errorf("%q: %d %v; want %d %v", c.tok, v, ok, c.want, c.ok)
		}
	}
	if got := amountsIn("Total Bayar Rp 150.000,00 -Rp5.000"); len(got) != 1 || got[0].value != 150000 || !got[0].prefix {
		t.Errorf("amountsIn: %+v", got)
	}
}

func TestRows_Rule2(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"qris", ocrQRIS, []string{
			"Pembayaran Berhasil Rp100.000", "SPBUPERTAMINA34.123", "Tanggal 17 Des 2026,14:03",
			"Total Bayar Rp100.000", "Biaya Admin Rp0", "No. Referensi 202612171403221234",
		}},
		{"transfer", ocrTransfer, []string{
			"Transfer Berhasil Rp 150.000,00", "17Desember202609:12:45WlB", "Penerima BUDISANTOSO",
			"Bank BCA-1234567890", "Berita arisan", "Biaya Rp 0",
		}},
		{"receipt", ocrReceipt, []string{
			"INDOMARETCIPUTAT", "17.12.2026-19:20", "TELURAYAM1KG 28.500", "BERAS 5KG 72.000",
			"MINYAK 2L 38.900", "TOTAL 139.400", "TUNAI 150.000", "KEMBALI 10.600",
		}},
		{"row already priced keeps its price", "Teh 5.000\n3.000", []string{"Teh 5.000", "3.000"}},
		{"labelled row takes no amount", "Tanggal 17 Des 2026\nRp5.000", []string{"Tanggal 17 Des 2026", "Rp5.000"}},
		{"first line amount", "Rp5.000\nKopi", []string{"Rp5.000", "Kopi"}},
		{"blank lines and spaces", "  Total \n\n  Rp 9.000 ", []string{"Total Rp 9.000"}},
	}
	for _, c := range cases {
		got := Rows(Lines(c.in))
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestKindOf_Rule3(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want Kind
	}{
		{"qris", ocrQRIS, KindPayment},
		{"transfer", ocrTransfer, KindPayment},
		{"receipt", ocrReceipt, KindReceipt},
		{"one item row is a payment", "Kopi 18.000", KindPayment},
		{"nothing", "Halo\nfoto kucing", KindUnknown},
		{"fees only", "Biaya Admin Rp2.500", KindUnknown},
		{"zero", "Total Rp0", KindUnknown},
		{"spaced payee is not a second item", "Pembayaran Berhasil\nRp100.000\nSPBU PERTAMINA 34.123", KindPayment},
	}
	for _, c := range cases {
		if got := KindOf(Rows(Lines(c.in))); got != c.want {
			t.Errorf("%s: %s; want %s", c.name, got, c.want)
		}
	}
}

func TestPaymentAmount_Rule4(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int64
	}{
		{"labelled total wins", "Saldo Rp2.000.000\nRp99.000\nTotal Bayar\nRp100.000", 100000},
		{"first amount", ocrTransfer, 150000},
		{"fee skipped", "Biaya Admin Rp1.000\nNominal\nRp50.000", 50000},
		{"cashback skipped", "Cashback Rp5.000\nRp45.000", 45000},
		{"total zero falls back", "Total Rp0\nRp12.000", 12000},
		{"qris", ocrQRIS, 100000},
	}
	for _, c := range cases {
		v, ok := PaymentAmount(Rows(Lines(c.in)))
		if !ok || v != money.IDR(c.want) {
			t.Errorf("%s: %d %v; want %d", c.name, v, ok, c.want)
		}
	}
	if _, ok := PaymentAmount(Rows(Lines("Biaya Rp2.500\nSaldo Rp10.000"))); ok {
		t.Error("only fees: want none")
	}
}

func TestDateIn_Rule5(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Tanggal 17 Des 2026, 14:03", "2026-12-17"},
		{"17Desember202609:12:45WlB", "2026-12-17"},
		{"5 Nov 2026", "2026-11-05"},
		{"05 November, 2026", "2026-11-05"},
		{"3 Agustus 2026", "2026-08-03"},
		{"14 May 2026", "2026-05-14"},
		{"17.12.2026-19:20", "2026-12-17"},
		{"16/12/2026 10:00", "2026-12-16"},
		{"2026-12-01", "2026-12-01"},
		{"Ref 20261217140322 lalu 01/12/2026", "2026-12-01"},
		{"30 Feb 2026", ""},   // invalid
		{"18 Des 2026", ""},   // after today
		{"Rp 150.000,00", ""}, // not a date
		{"BCA-1234567890", ""},
	}
	for _, c := range cases {
		d, ok := DateIn(c.in, today)
		got := ""
		if ok {
			got = d.String()
		}
		if got != c.want {
			t.Errorf("%q: %q; want %q", c.in, got, c.want)
		}
	}
}

func TestPayee_Rule6(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"labelled", ocrTransfer, "BUDISANTOSO"},
		{"after the amount", ocrQRIS, "SPBUPERTAMINA34.123"},
		{"merchant label", "Pembayaran Berhasil\nRp25.000\nNama Merchant\nWarung Bu Siti\nTanggal\n17 Des 2026", "Warung Bu Siti"},
		{"skips status and date", "Rp30.000\nTransaksi Berhasil\n17 Des 2026\nKopi Kenangan", "Kopi Kenangan"},
		{"none", "Rp30.000\nBerhasil", ""},
	}
	for _, c := range cases {
		if got := Payee(Rows(Lines(c.in))); got != c.want {
			t.Errorf("%s: %q; want %q", c.name, got, c.want)
		}
	}
	long := "Kepada " + strings.Repeat("a", 150)
	if got := Payee([]string{long}); len(got) != maxPayee {
		t.Errorf("clip: %d", len(got))
	}
}

func TestReadCaption_Rule7(t *testing.T) {
	cases := []struct {
		in   string
		want Caption
	}{
		{"  bensin ", Caption{Text: "bensin"}},
		{"bensin\nmotor", Caption{Text: "bensin motor"}},
		{"beras 5kg 70rb\n\ntelur 28rb", Caption{Text: "beras 5kg 70rb\ntelur 28rb", List: true}},
		{"#transport bensin", Caption{Text: "#transport bensin"}},
		{"bensin 2", Caption{Text: "bensin 2"}}, // a bare number is not the member's amount
		{"", Caption{}},
	}
	for _, c := range cases {
		if got := ReadCaption(c.in); got != c.want {
			t.Errorf("%q: %+v; want %+v", c.in, got, c.want)
		}
	}
}

func TestReceiptText_Rule8b(t *testing.T) {
	got := ReceiptText([]string{"TELURAYAM1KG 28.500", "MINYAK2L 38.900", "AQUA600ML 3.500", "BERAS 5KG 72.000", "TOTAL 139.400"})
	want := "TELURAYAM 1KG 28.500\nMINYAK 2L 38.900\nAQUA 600ML 3.500\nBERAS 5KG 72.000\nTOTAL 139.400"
	if got != want {
		t.Errorf("got %q", got)
	}
}

func TestCompose_Rule8(t *testing.T) {
	cases := []struct {
		name    string
		ocr     string
		caption string
		want    Reading
	}{
		{"payment with caption (AC-050-1)", ocrQRIS, "bensin",
			Reading{Kind: KindPayment, Text: "bensin 100000 2026-12-17", Description: "SPBUPERTAMINA34.123"}},
		{"payment without caption: payee as name", ocrQRIS, "",
			Reading{Kind: KindPayment, Text: "SPBUPERTAMINA 100000 2026-12-17"}},
		{"transfer without payee", "Transfer Berhasil\nRp 50.000", "",
			Reading{Kind: KindPayment, Text: "Transfer 50000"}},
		{"payment without payee", "Pembayaran Berhasil\nRp 50.000", "",
			Reading{Kind: KindPayment, Text: "Pembayaran 50000"}},
		{"caption list checks the total (AC-050-3)", ocrTransfer, "beras 5kg 100rb\ntelur 1kg 50rb",
			Reading{Kind: KindPayment, Text: "beras 5kg 100rb\ntelur 1kg 50rb\ntotal 150000\n2026-12-17"}},
		{"receipt (AC-050-2)", ocrReceipt, "",
			Reading{Kind: KindReceipt, Text: "INDOMARETCIPUTAT\n17.12.2026-19:20\nTELURAYAM 1KG 28.500\nBERAS 5KG 72.000\nMINYAK 2L 38.900\nTOTAL 139.400\nTUNAI 150.000\nKEMBALI 10.600"}},
		{"receipt caption is the description", ocrReceipt, "belanja mingguan",
			Reading{Kind: KindReceipt, Text: "INDOMARETCIPUTAT\n17.12.2026-19:20\nTELURAYAM 1KG 28.500\nBERAS 5KG 72.000\nMINYAK 2L 38.900\nTOTAL 139.400\nTUNAI 150.000\nKEMBALI 10.600", Description: "belanja mingguan"}},
		{"nothing read (AC-050-4)", "foto kucing", "bensin", Reading{Kind: KindUnknown}},
		{"nothing read but the caption has an amount", "", "bensin 20rb",
			Reading{Kind: KindUnknown, Text: "bensin 20rb"}},
		{"future date ignored", "Total Rp10.000\n20 Des 2026", "parkir",
			Reading{Kind: KindPayment, Text: "parkir 10000"}},
	}
	for _, c := range cases {
		got := Compose(Input{OCRText: c.ocr, Caption: c.caption, Today: today})
		if got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

// The Product Owner's SeaBank QRIS proof (2026-12-17), names and numbers replaced: OCR
// glued the labels (JumlahTotal, NominalTransaksi) and read the store icon as 思. It is
// one payment of its total, never a list of items (BR-039 rules 2, 3).
const ocrSeaBank = "SeaBank\nBukti Transaksi\nRp 3.500\nDari\nBudiSantoso\nSeaBank:********4321\nKe\n思\nwarungjajan,WRGJJN\nJAKARTA UTARA\nNama Acquirer\nGoPay\n9360-0000-1111-2222-333\nNominalTransaksi\nRp 3.500\nBiayaTransaksi\nGRATIS\nJumlahTotal\nRp 3.500\nNo. Transaksi\n2026121600000000000000001\nNo.Referensi\n00000000AB1C\nTerminal ID\nA01\nMetodeTransaksi\nQRIS\nWaktu Transaksi\n16 Des 2026,15:12\nResi ini merupakanbukti transaksi yang sah"

func TestSeaBankProof_IsOnePayment(t *testing.T) {
	rows := Rows(Lines(ocrSeaBank))
	if KindOf(rows) != KindPayment || ItemRows(rows) != 0 {
		t.Fatalf("kind %s, item rows %d: %q", KindOf(rows), ItemRows(rows), rows)
	}
	if v, _ := PaymentAmount(rows); v != 3500 {
		t.Fatalf("amount %d", v)
	}
	if p := Payee(rows); p != "warungjajan,WRGJJN" {
		t.Fatalf("payee %q", p)
	}
	got := Compose(Input{OCRText: ocrSeaBank, Caption: "jajan", Today: today})
	want := Reading{Kind: KindPayment, Text: "jajan 3500 2026-12-16", Description: "warungjajan,WRGJJN"}
	if got != want {
		t.Fatalf("got %+v", got)
	}
	// without a caption the payee is the name, without the comma the parser splits on
	if got := Compose(Input{OCRText: ocrSeaBank, Today: today}); got.Text != "warungjajan WRGJJN 3500 2026-12-16" {
		t.Fatalf("no caption: %+v", got)
	}
}

func TestLabels_GluedAndBoundaries_Rule2(t *testing.T) {
	cases := []struct {
		row, label, rest string
		ok               bool
	}{
		{"JumlahTotal Rp 3.500", "jumlah total", "Rp 3.500", true},
		{"No.Referensi 00000000AB1C", "no referensi", "00000000AB1C", true},
		{"Total PembayaranRp27.500", "total pembayaran", "Rp27.500", true},
		{"Ke: Warung Bu Siti", "ke", "Warung Bu Siti", true},
		{"Kecap 5.000", "", "", false},
		{"Totalan 5.000", "", "", false},
		{"Bank BCA-1234567890", "bank", "BCA-1234567890", true},
	}
	for _, c := range cases {
		l, rest, ok := anyLabel(c.row)
		if ok != c.ok || l != c.label || rest != c.rest {
			t.Errorf("%q: %q %q %v", c.row, l, rest, ok)
		}
	}
	if got := Lines("Ke\n思\n  \nwarung"); strings.Join(got, "|") != "Ke|warung" {
		t.Errorf("noise: %q", got)
	}
}

func TestKindOf_ProofAndCashReceipt_Rule3(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want Kind
	}{
		{"proof with number rows stays one payment", "Transaksi Berhasil\nQRIS\nRp27.500\nKode Merchant 123456\nTerminal 2 001\nTotal Pembayaran Rp27.500", KindPayment},
		{"proof without amount", "Transfer Berhasil\nBUDI", KindUnknown},
		{"cash receipt paid by QRIS is a receipt", "TOKO A\nTEH 3.500\nROTI 12.000\nTOTAL 15.500\nQRIS 15.500\nKEMBALI 0", KindReceipt},
		{"receipt without proof words", "TEH 3.500\nROTI 12.000\nTOTAL 15.500", KindReceipt},
	}
	for _, c := range cases {
		if got := KindOf(Rows(Lines(c.in))); got != c.want {
			t.Errorf("%s: %s; want %s", c.name, got, c.want)
		}
	}
}
