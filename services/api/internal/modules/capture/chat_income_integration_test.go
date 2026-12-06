package capture_test

import (
	"context"
	"strings"
	"testing"

	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

func (w chatWorld) txType(t *testing.T, id string) string {
	t.Helper()
	var typ string
	if err := w.e.pool.QueryRow(context.Background(), `SELECT type FROM ledger.transactions WHERE id = $1`, id).Scan(&typ); err != nil {
		t.Fatal(err)
	}
	return typ
}

// US-039 AC-039-1..5 (BR-036, SRS-INC-005): income by chat; today is 2 Dec 2026.
func TestChat_Income_US039(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.link(t, w.owner, 602, "Ani")
	income := func() int {
		return w.count(t, `SELECT count(*) FROM ledger.transactions WHERE type = 'income' AND deleted_at IS NULL`)
	}

	// AC-039-1: `+5jt gaji` is recorded at once, with Batalkan
	r := w.tell(t, 601, "+5jt gaji")
	if r.Text != "✅ Pemasukan tercatat · Rp5.000.000 · Gaji · 2 Des 2026" {
		t.Fatalf("AC-039-1 %q", r.Text)
	}
	id := txID(t, r)
	if tx := w.tx(t, id); tx.Source != "telegram" || tx.Total != 5_000_000 || tx.Items != 0 || tx.Category != "Gaji" || tx.Date != "2026-12-02" || w.txType(t, id) != "income" {
		t.Fatalf("stored %+v", tx)
	}

	// AC-039-4: `batal` deletes it
	if got := w.tell(t, 601, "batal"); got.Text != chat.Cancelled("pemasukan Rp5.000.000 · Gaji") || !w.tx(t, id).Deleted {
		t.Fatalf("AC-039-4 %q", got.Text)
	}

	// AC-039-2: income words without `+` are asked about; nothing recorded yet
	q := w.tell(t, 601, "gaji 5jt")
	if q.Text != "Ini pemasukan? gaji Rp5.000.000" || income() != 0 {
		t.Fatalf("AC-039-2 %q, %d recorded", q.Text, income())
	}
	bs := buttons(t, q)
	if !strings.HasPrefix(bs[chat.ButtonIncome], "i:") || !strings.HasPrefix(bs[chat.ButtonExpense], "e:") {
		t.Fatalf("buttons %v", bs)
	}
	// AC-039-3: Pemasukan records it as income and edits the question
	calls := w.act(t, fakebot.Inject{FromID: 601, CallbackData: bs[chat.ButtonIncome], MessageID: q.MessageID}, 2)
	if calls[1].Method != "editMessageText" || calls[1].Text != "✅ Pemasukan tercatat · Rp5.000.000 · Gaji · 2 Des 2026" || income() != 1 {
		t.Fatalf("AC-039-3 %+v", calls)
	}
	// a second press is stale
	calls = w.act(t, fakebot.Inject{FromID: 601, CallbackData: bs[chat.ButtonIncome], MessageID: q.MessageID}, 1)
	if calls[0].Text != chat.Stale || income() != 1 {
		t.Fatalf("again %+v", calls)
	}

	// Pengeluaran makes it an expense entry
	q = w.tell(t, 601, "bonus teh 10k #makan")
	calls = w.act(t, fakebot.Inject{FromID: 601, CallbackData: buttons(t, q)[chat.ButtonExpense], MessageID: q.MessageID}, 2)
	if !strings.HasPrefix(calls[1].Text, "✅ Tercatat · 1 item · Rp10.000") || income() != 1 {
		t.Fatalf("Pengeluaran %+v", calls)
	}

	// AC-039-5: a bare number is read as thousands, with the note; the last used income
	// category applies (BR-036 rule 1)
	r = w.tell(t, 601, "+500 arisan")
	wantText(t, r, "✅ Pemasukan tercatat · Rp500.000 · Gaji · 2 Des 2026", "ℹ️ 500 dibaca Rp500.000", "kategori terakhir dipakai")
	arisan := txID(t, r)

	// BR-036 rule 3: corrections apply to income; item commands do not
	if got := w.tell(t, 601, "harga 600k"); got.Text != "✏️ Pemasukan diubah · Rp600.000 · Gaji · 2 Des 2026" || w.tx(t, arisan).Total != 600_000 {
		t.Fatalf("amount %q", got.Text)
	}
	if got := w.tell(t, 601, "kategori lain"); !strings.Contains(got.Text, "· Lainnya ·") || w.tx(t, arisan).Category != "Lainnya" {
		t.Fatalf("category %q", got.Text)
	}
	if got := w.tell(t, 601, "tanggal kemarin"); !strings.Contains(got.Text, "1 Des 2026") || w.tx(t, arisan).Date != "2026-12-01" {
		t.Fatalf("date %q", got.Text)
	}
	if got := w.tell(t, 601, "kategori makan"); !strings.HasPrefix(got.Text, "Kategori pemasukan \"makan\" tidak ada.") {
		t.Fatalf("expense category %q", got.Text)
	}
	if got := w.tell(t, 601, "hapus teh"); got.Text != chat.IncomeItemCommand {
		t.Fatalf("item command %q", got.Text)
	}
	// `batal` as a reply cancels the income that message is about (BR-025)
	got := w.act(t, fakebot.Inject{FromID: 601, Text: "batal", ReplyTo: r.MessageID}, 1)[0]
	if got.Text != chat.Cancelled("pemasukan Rp600.000 · Lainnya") {
		t.Fatalf("batal by reply %q", got.Text)
	}

	// unknown tag and a future date are not recorded
	if got := w.tell(t, 602, "+1jt #sewa"); !strings.HasPrefix(got.Text, "Kategori pemasukan \"sewa\" tidak ada. Pilihan: Gaji, Usaha, Lainnya.") {
		t.Fatalf("unknown tag %q", got.Text)
	}
	if got := w.tell(t, 602, "+1jt usaha besok"); got.Text != chat.IncomeFutureDate || income() != 1 {
		t.Fatalf("future %q", got.Text)
	}
	if got := w.tell(t, 602, "+1jt jualan #usaha"); got.Text != "✅ Pemasukan tercatat · Rp1.000.000 · Usaha · 2 Des 2026" {
		t.Fatalf("owner %q", got.Text)
	}
}

// US-041 AC-041-2, AC-041-3 (SRS-CHT-015, SRS-INC-006): `sisa uang` by chat.
func TestChat_SavingsQuestion_US041(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.record(t, "Belanja Dapur", "2026-12-01", "beras", "kg", 1_950_000)

	// AC-041-3: no income → sisa "—", no rate
	if got := w.tell(t, 601, "sisa uang"); got.Text != "Periode 1–31 Des: belum ada pemasukan, pengeluaran Rp1.950.000, sisa —" {
		t.Fatalf("AC-041-3 %q", got.Text)
	}
	w.tell(t, 601, "+5jt gaji")
	w.tell(t, 601, "+2,5jt #usaha kemarin")
	// AC-041-2: the dashboard's figures
	want := "Periode 1–31 Des: pemasukan Rp7.500.000, pengeluaran Rp1.950.000, sisa Rp5.550.000 (74,0%)"
	for _, q := range []string{"sisa uang", "Pemasukan bulan ini?"} {
		if got := w.tell(t, 601, q); got.Text != want {
			t.Fatalf("%s: %q", q, got.Text)
		}
	}
	// the month question still answers spending only
	if got := w.tell(t, 601, "bulan ini habis berapa"); got.Text != "Desember 2026: terpakai Rp1.950.000. Anggaran Desember belum diatur." {
		t.Fatalf("month %q", got.Text)
	}
}
