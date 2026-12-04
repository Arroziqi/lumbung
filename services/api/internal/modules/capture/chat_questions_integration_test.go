package capture_test

import (
	"strings"
	"testing"

	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// US-035 AC-035-1..8 (BR-026, SRS-CHT-007): answers come from reporting's overview, as
// of 2 Dec 2026 (the fixed clock) in the household timezone.
func TestChat_Questions_US035(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.record(t, "Belanja Dapur", "2026-12-01", "beras", "kg", 50000)
	w.record(t, "Makan & Minum", "2026-12-02", "teh", "pcs", 15000)

	// AC-035-8: no December budget yet → actual only
	if got := w.tell(t, 601, "sisa minggu ini"); got.Text != "Minggu ini (30 Nov – 6 Des): terpakai Rp65.000. Anggaran Desember belum diatur." {
		t.Fatalf("no budget %q", got.Text)
	}
	status(t, w.e.req("PUT", "/households/"+w.hid+"/budgets/2026-12", w.owner, map[string]any{"amount": 2_500_000}, false), 201, "")

	// AC-035-1: the week's target, actual and remaining from the dashboard
	got := w.tell(t, 601, "sisa budget minggu ini berapa?")
	wantText(t, got, "Minggu ini (30 Nov – 6 Des): target Rp", ", terpakai Rp65.000, sisa Rp", " · Sesuai rencana")
	// AC-035-2, 3
	if got := w.tell(t, 601, "hari ini habis berapa"); got.Text != "Hari ini: Rp15.000" {
		t.Fatalf("today %q", got.Text)
	}
	if got := w.tell(t, 601, "bulan ini habis berapa"); got.Text != "Desember 2026: terpakai Rp65.000 dari anggaran Rp2.500.000, sisa Rp2.435.000." {
		t.Fatalf("month %q", got.Text)
	}
	// AC-035-4: top categories (a question, not a category correction)
	if got := w.tell(t, 601, "kategori bulan ini"); got.Text != "Kategori terbesar Desember 2026:\n1. Belanja Dapur Rp50.000\n2. Makan & Minum Rp15.000" {
		t.Fatalf("categories %q", got.Text)
	}
	// AC-035-5: the last transactions with who recorded them
	if got := w.tell(t, 601, "transaksi terakhir"); got.Text != "Transaksi terakhir:\n• 2 Des · teh · Rp15.000 · Budi\n• 1 Des · beras · Rp50.000 · Budi" {
		t.Fatalf("recent %q", got.Text)
	}
	// AC-035-6: an amount makes it an entry
	got = w.tell(t, 601, "bakso 15k hari ini")
	wantText(t, got, "Tercatat · 1 item · Rp15.000")
	if got := w.tell(t, 601, "hari ini habis berapa"); got.Text != "Hari ini: Rp30.000" {
		t.Fatalf("today after recording %q", got.Text)
	}
	// AC-035-7: unknown question
	if got := w.tell(t, 601, "kapan gajian?"); got.Text != chat.UnknownQuestion {
		t.Fatalf("unknown %q", got.Text)
	}
	if n := w.count(t, `SELECT count(*) FROM capture.telegram_updates WHERE outcome = 'answered'`); n != 8 {
		t.Fatalf("answered %d", n)
	}
}

// AC-028-8, BR-010: this week's target already exceeded → a chat entry is still recorded,
// and the week answer says so.
func TestChat_RecordsOverTarget_AC0288(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	status(t, w.e.req("PUT", "/households/"+w.hid+"/budgets/2026-12", w.owner, map[string]any{"amount": 100_000}, false), 201, "")
	w.record(t, "Belanja", "2026-12-02", "kompor", "pcs", 500_000)
	if got := w.tell(t, 601, "sisa minggu ini"); !strings.HasSuffix(got.Text, "· Di atas target") {
		t.Fatalf("week %q", got.Text)
	}
	got := w.tell(t, 601, "teh 10k #makan")
	wantText(t, got, "Tercatat · 1 item · Rp10.000")
	if tx := w.tx(t, txID(t, got)); tx.Total != 10000 || tx.Deleted {
		t.Fatalf("not recorded %+v", tx)
	}
}
