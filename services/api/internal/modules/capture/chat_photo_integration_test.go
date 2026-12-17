package capture_test

import (
	"strings"
	"testing"

	"lumbung/services/api/internal/modules/capture"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// Photos by chat (M17.2, SRS-PHO-006, BR-039, US-050): the fake Bot API serves the
// photo (getFile and the download) and the fake OCR answers by file name.
func TestChat_Photo_SRSPHO006(t *testing.T) {
	w := newChatWorldAt(t, fixed{}, capture.OCRConfig{Fake: true})
	w.link(t, w.member, 701, "Budi")
	w.record(t, "Transportasi", "2026-11-20", "bensin", "pcs", 50000)
	photo := func(name, caption string, want int) []fakebot.Sent {
		t.Helper()
		return w.act(t, fakebot.Inject{FromID: 701, PhotoName: name, Text: caption}, want)
	}

	// a QRIS proof with a caption whose category is known: recorded at once with
	// Batalkan, the payee as the description (as on the web, AC-050-1)
	r := photo("qris-bensin", "bensin", 1)[0]
	wantText(t, r, "Tercatat", "Rp100.000", "Transportasi")
	id := txID(t, r)
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE id = $1 AND total_amount = 100000 AND description = 'SPBUPERTAMINA34.123'`, id); n != 1 {
		t.Fatalf("transaction %s not stored as read", id)
	}

	// a SeaBank QRIS proof with an unknown tag: a draft with quick fixes; a category button
	// records it and keeps the payee (the draft kept the description)
	q := photo("seabank-qris", "cilok #zzz", 1)[0]
	b := buttons(t, q)
	pick := ""
	for label, data := range b {
		if label != chat.ButtonDiscard && strings.HasPrefix(data, "f:") {
			pick = data
		}
	}
	if _, ok := b[chat.ButtonDiscard]; !ok || pick == "" {
		t.Fatalf("draft %q %v", q.Text, b)
	}
	calls := w.act(t, fakebot.Inject{FromID: 701, CallbackData: pick, MessageID: q.MessageID}, 2)
	wantText(t, calls[1], "Tercatat", "cilok", "Rp3.500")
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE total_amount = 3500 AND description IS NOT NULL AND description <> ''`); n != 1 {
		t.Fatal("seabank proof not recorded with its payee")
	}

	// a receipt without a caption: its items; its printed date is after the test clock,
	// so it is asked about like typed text, and a typed fix records it (AC-050-2, BR-025)
	q = photo("struk", "", 1)[0]
	wantText(t, q, "tanggal")
	wantText(t, w.tell(t, 701, "tanggal kemarin"), "Tercatat", "Rp139.400")

	// nothing read, an undecodable image, one over 1 MiB, the OCR service down
	for _, c := range []struct{ name, want string }{
		{"no-amount", chat.PhotoUnread},
		{"unreadable", chat.PhotoBadImage},
		{"huge", chat.PhotoBadImage},
		{"offline", chat.PhotoUnavailable},
	} {
		if got := photo(c.name, "bensin", 1)[0]; got.Text != c.want {
			t.Fatalf("%s: %q", c.name, got.Text)
		}
	}
	if n := w.count(t, `SELECT count(*) FROM capture.telegram_updates WHERE from_id = 701 AND outcome IN ('photo_unread', 'photo_unavailable')`); n != 4 {
		t.Fatalf("photo outcomes %d", n)
	}

	// SRS-PHO-002: neither the image nor the OCR text is kept; a draft keeps only the
	// composed parser text
	if n := w.count(t, `SELECT count(*) FROM capture.telegram_updates WHERE text LIKE '%bensin%' OR text LIKE '%cilok%' OR text LIKE '%Pembayaran%'`); n != 0 {
		t.Fatalf("photo text logged: %d", n)
	}
	if n := w.count(t, `SELECT count(*) FROM capture.chat_drafts WHERE text LIKE '%Bukti Transaksi%' OR text LIKE '%SeaBank%'`); n != 0 {
		t.Fatal("OCR text stored in a draft")
	}

	// an unlinked sender's photo is not read: the link instructions
	if got := w.act(t, fakebot.Inject{FromID: 799, PhotoName: "qris-bensin", Text: "bensin"}, 1)[0]; got.Text != chat.NotLinked {
		t.Fatalf("unlinked %q", got.Text)
	}
}
