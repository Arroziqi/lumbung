package capture_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// M9.4b: corrections of recorded transactions (US-031, BR-025, SRS-CHT-006), the rate
// limit (SRS-CHT-011), media replies (SRS-CHT-008), /bantuan (SRS-CHT-014) and the
// cleanup job (SRS-CHT-010).

func (w chatWorld) items(t *testing.T, id string) map[string]int64 {
	t.Helper()
	rows, err := w.e.pool.Query(context.Background(), `SELECT name, subtotal FROM ledger.transaction_items WHERE transaction_id = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var n string
		var v int64
		if err := rows.Scan(&n, &v); err != nil {
			t.Fatal(err)
		}
		out[n] = v
	}
	return out
}

// US-031 AC-031-1..7, 9, 10.
func TestChat_Corrections_US031(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.record(t, "Makan & Minum", "2026-11-20", "teh", "pcs", 9000)

	// AC-031-1: one item, `harga 12k` as a reply
	r := w.tell(t, 601, "teh 10k")
	id := txID(t, r)
	got := w.act(t, fakebot.Inject{FromID: 601, Text: "harga 12k", ReplyTo: r.MessageID}, 1)[0]
	wantText(t, got, "Diubah · 1 item · Rp12.000", "\nteh Rp12.000")
	if txID(t, got) != id || w.tx(t, id).Total != 12000 {
		t.Fatalf("price %+v", w.tx(t, id))
	}

	// AC-031-2: two items, no name → asks which
	r = w.tell(t, 601, "teh 10k, gula 15k")
	id = txID(t, r)
	if got := w.tell(t, 601, "harga 12k"); !strings.HasPrefix(got.Text, "Harga barang yang mana?") || w.tx(t, id).Total != 25000 {
		t.Fatalf("which item %q", got.Text)
	}
	// AC-031-3: `gula 17k` as a reply (the bare form needs a reply)
	got = w.act(t, fakebot.Inject{FromID: 601, Text: "gula 17k", ReplyTo: r.MessageID}, 1)[0]
	wantText(t, got, "2 item · Rp27.000", "\ngula Rp17.000")
	if w.tx(t, id).Total != 27000 || w.items(t, id)["gula"] != 17000 {
		t.Fatalf("named price %+v", w.items(t, id))
	}
	// AC-031-4: `hapus teh` without a reply targets the last chat entry
	w.tell(t, 601, "hapus teh")
	if it := w.items(t, id); len(it) != 1 || w.tx(t, id).Total != 17000 {
		t.Fatalf("remove %+v", it)
	}
	// AC-031-5: removing the last item suggests batal
	if got := w.tell(t, 601, "hapus gula"); got.Text != chat.LastItemEntry || w.tx(t, id).Deleted {
		t.Fatalf("last item %q", got.Text)
	}
	// AC-031-6: tambah
	w.tell(t, 601, "tambah es batu 5k")
	if w.tx(t, id).Total != 22000 || w.items(t, id)["es batu"] != 5000 {
		t.Fatalf("add %+v", w.items(t, id))
	}
	// rename keeps the price
	w.tell(t, 601, "ganti es batu jadi es kristal")
	if w.items(t, id)["es kristal"] != 5000 {
		t.Fatalf("rename %+v", w.items(t, id))
	}
	// AC-031-7: tanggal kemarin
	w.tell(t, 601, "tanggal kemarin")
	if got := w.tx(t, id); got.Date != "2026-12-01" {
		t.Fatalf("date %+v", got)
	}
	// AC-031-8 (date into this month): a last-month entry moved to 2 Dec; the budget
	// side follows from ledger's TransactionChanged as for any web edit (MVP 1).
	old := txID(t, w.tell(t, 601, "bakso 25k 20/11"))
	w.tell(t, 601, "tanggal 2/12")
	if got := w.tx(t, old); got.Date != "2026-12-02" {
		t.Fatalf("month move %+v", got)
	}

	// category: `kategori` and a tag; AC-031-10 unknown → closest names, nothing changes
	r = w.tell(t, 601, "susu 8k")
	id = txID(t, r)
	w.tell(t, 601, "kategori belanja dapur")
	if got := w.tx(t, id); got.Category != "Belanja Dapur" {
		t.Fatalf("category %+v", got)
	}
	got = w.tell(t, 601, "kategori jajan")
	wantText(t, got, "Belum diubah", "kategori \"jajan\"", "Makan & Minum")
	if w.tx(t, id).Category != "Belanja Dapur" {
		t.Fatal("unknown category changed it")
	}

	// AC-031-9: changed on the web meanwhile → applied on the latest version
	r = w.tell(t, 601, "roti 12k")
	id = txID(t, r)
	if _, err := w.e.pool.Exec(context.Background(), `UPDATE ledger.transactions SET version = version + 1 WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	got = w.act(t, fakebot.Inject{FromID: 601, Text: "harga 13k", ReplyTo: r.MessageID}, 1)[0]
	if !strings.Contains(got.Text, "Rp13.000") || w.tx(t, id).Total != 13000 {
		t.Fatalf("latest version %q", got.Text)
	}
	// the corrected reply can itself be replied to, and Batalkan uses the new summary
	got = w.act(t, fakebot.Inject{FromID: 601, Text: "batal", ReplyTo: got.MessageID}, 1)[0]
	if got.Text != chat.Cancelled("roti Rp13.000") || !w.tx(t, id).Deleted {
		t.Fatalf("cancel after correction %q", got.Text)
	}
	// a correction of a cancelled entry changes nothing
	if got := w.tell(t, 601, "harga 1k"); got.Text != chat.AlreadyCancelled {
		t.Fatalf("cancelled %q", got.Text)
	}

	// a recorded draft: replying to its question corrects the transaction
	q := w.tell(t, 601, "kopi 18k #b")
	rec := w.tell(t, 601, "#belanja")
	id = txID(t, rec)
	got = w.act(t, fakebot.Inject{FromID: 601, Text: "harga 20k", ReplyTo: q.MessageID}, 1)[0]
	if !strings.Contains(got.Text, "Diubah") || w.tx(t, id).Total != 20000 {
		t.Fatalf("reply to a recorded draft %q", got.Text)
	}
}

// SRS-CHT-011: 30 messages a minute; one "terlalu cepat", then silence.
func TestChat_RateLimit_SRSCHT011(t *testing.T) {
	w := newChatWorld(t)
	const from = 777
	for range 31 {
		w.bot.Push(fakebot.Inject{FromID: from, Text: "halo"})
	}
	deadline := time.Now().Add(10 * time.Second)
	for len(w.bot.SentTo(from)) < 31 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	sent := w.bot.SentTo(from)
	if len(sent) != 31 || sent[29].Text != chat.NotLinked || sent[30].Text != chat.TooFast {
		t.Fatalf("%d replies, last %q", len(sent), sent[len(sent)-1].Text)
	}
	w.bot.Push(fakebot.Inject{FromID: from, Text: "halo"})
	deadline = time.Now().Add(5 * time.Second)
	for w.count(t, `SELECT count(*) FROM capture.telegram_updates WHERE from_id = $1`, from) < 32 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	if n := len(w.bot.SentTo(from)); n != 31 {
		t.Fatalf("answered while limited: %d", n)
	}
	if n := w.count(t, `SELECT count(*) FROM capture.telegram_updates WHERE from_id = $1 AND outcome = 'rate_limited'`, from); n != 1 {
		t.Fatalf("rate_limited %d", n)
	}
}

// SRS-CHT-008, SRS-CHT-014.
func TestChat_MediaAndHelp(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	// without OCR_URL a photo is answered, not read (SRS-PHO-004, SRS-PHO-006)
	if got := w.act(t, fakebot.Inject{FromID: 601, Photo: true}, 1)[0]; got.Text != chat.PhotoUnavailable {
		t.Fatalf("photo %q", got.Text)
	}
	if got := w.act(t, fakebot.Inject{FromID: 601, Document: "Belanja Nov.xlsx"}, 1)[0]; got.Text != chat.ImportFile {
		t.Fatalf("xlsx %q", got.Text)
	}
	if got := w.act(t, fakebot.Inject{FromID: 601, Document: "struk.pdf"}, 1)[0]; got.Text != chat.Media {
		t.Fatalf("pdf %q", got.Text)
	}
	if got := w.tell(t, 601, "/bantuan"); got.Text != chat.Help {
		t.Fatalf("help %q", got.Text)
	}
	if got := w.tell(t, 601, "/apa"); got.Text != chat.NotUnderstood {
		t.Fatalf("unknown command %q", got.Text)
	}
}

// SRS-CHT-010, SRS-IMP-011: the cleanup job keeps texts at most 30 days.
func TestCleanupJob_SRSCHT010(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	now := fixed{}.Now()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.e.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	user, hid := ids.New(), ids.New()
	for i, age := range []time.Duration{31 * 24 * time.Hour, 29 * 24 * time.Hour} {
		exec(`INSERT INTO capture.telegram_updates (update_id, chat_id, from_id, received_at, text, outcome) VALUES ($1, 1, 1, $2, 'teh 10k', 'recorded')`, i+1, now.Add(-age))
		exec(`INSERT INTO capture.outbox (id, method, chat_id, payload, created_at, next_attempt_at, sent_at) VALUES ($1, 'sendMessage', 1, '{}', $2, $2, $2)`, ids.New(), now.Add(-age))
		exec(`INSERT INTO capture.chat_entries (transaction_id, household_id, user_id, chat_id, update_id, summary, recorded_at) VALUES ($1, $2, $3, 1, 1, 'teh Rp10.000', $4)`, ids.New(), hid, user, now.Add(-age))
	}
	exec(`INSERT INTO capture.outbox (id, method, chat_id, payload, created_at, next_attempt_at) VALUES ($1, 'sendMessage', 1, '{}', $2, $2)`, ids.New(), now.Add(-40*24*time.Hour)) // never delivered: kept until marked
	for _, age := range []time.Duration{8 * 24 * time.Hour, 6 * 24 * time.Hour} {
		exec(`INSERT INTO capture.chat_drafts (id, user_id, household_id, chat_id, update_id, text, ref_date, asked_at, expires_at, closed_at, outcome)
		      VALUES ($1, $2, $3, 1, 1, 'gula', '2026-11-20', $4, $5, $5, 'expired')`, ids.New(), ids.New(), hid, now.Add(-age), now.Add(-age+24*time.Hour))
	}
	for _, age := range []time.Duration{25 * time.Hour, time.Hour} {
		exec(`INSERT INTO capture.link_codes (code_sha256, user_id, created_at, expires_at) VALUES (sha256($1::bytea), $2, $3, $4)`, []byte(age.String()), user, now.Add(-age), now.Add(-age+10*time.Minute))
	}
	var run func(context.Context) error
	for _, j := range w.e.capt.Jobs() {
		if j.Name == "capture.cleanup" {
			run = j.Run
		}
	}
	if run == nil {
		t.Fatal("no capture.cleanup job")
	}
	for range 2 { // idempotent
		if err := run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM capture.telegram_updates WHERE text IS NOT NULL`: 1,
		`SELECT count(*) FROM capture.telegram_updates`:                        2,
		`SELECT count(*) FROM capture.outbox`:                                  2,
		`SELECT count(*) FROM capture.chat_entries`:                            1,
		`SELECT count(*) FROM capture.chat_drafts`:                             1,
		`SELECT count(*) FROM capture.link_codes`:                              1,
	} {
		if n := w.count(t, sql); n != want {
			t.Errorf("%s = %d, want %d", sql, n, want)
		}
	}
}
