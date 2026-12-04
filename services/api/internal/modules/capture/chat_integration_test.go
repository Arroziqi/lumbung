package capture_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// Chat recording (M9.4a) end to end: the real poller and modules against the fake Bot
// API. US-028, US-029, US-030.

// act pushes an update and returns the bot calls it caused (want of them). Delivery is
// at least once (ADR-0025 rule 5), so an exact repeat of an earlier call is not counted.
func (w chatWorld) act(t *testing.T, in fakebot.Inject, want int) []fakebot.Sent {
	t.Helper()
	before := len(w.bot.SentTo(0))
	w.bot.Push(in)
	fresh := func() []fakebot.Sent {
		all := w.bot.SentTo(0)
		var out []fakebot.Sent
		for i, s := range all[before:] {
			dup := false
			for _, p := range all[:before+i] {
				if p.Method == s.Method && p.ChatID == s.ChatID && p.Text == s.Text && string(p.ReplyMarkup) == string(s.ReplyMarkup) && p.CallbackID == s.CallbackID && (s.Method != "editMessageText" || p.MessageID == s.MessageID) {
					dup = true
				}
			}
			if !dup {
				out = append(out, s)
			}
		}
		return out
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got := fresh(); len(got) >= want {
			time.Sleep(20 * time.Millisecond) // nothing more is expected
			got = fresh()
			if len(got) != want {
				t.Fatalf("%+v: %d calls, want %d: %+v", in, len(got), want, got)
			}
			return got
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%+v: no reply", in)
	return nil
}

// tell sends text from a linked Telegram user and returns the one reply.
func (w chatWorld) tell(t *testing.T, from int64, text string) fakebot.Sent {
	t.Helper()
	return w.act(t, fakebot.Inject{FromID: from, Text: text}, 1)[0]
}

func (w chatWorld) link(t *testing.T, token string, from int64, name string) {
	t.Helper()
	if got := w.say(t, from, name, "/start "+w.code(t, token)); !strings.HasPrefix(got, "Terhubung") {
		t.Fatalf("link %s: %q", name, got)
	}
}

// buttons lists a reply's inline buttons as text → callback data.
func buttons(t *testing.T, s fakebot.Sent) map[string]string {
	t.Helper()
	var m struct {
		InlineKeyboard [][]struct {
			Text string `json:"text"`
			Data string `json:"callback_data"`
		} `json:"inline_keyboard"`
	}
	out := map[string]string{}
	if len(s.ReplyMarkup) == 0 {
		return out
	}
	if err := json.Unmarshal(s.ReplyMarkup, &m); err != nil {
		t.Fatal(err)
	}
	for _, row := range m.InlineKeyboard {
		for _, b := range row {
			out[b.Text] = b.Data
		}
	}
	return out
}

func wantText(t *testing.T, s fakebot.Sent, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(s.Text, p) {
			t.Fatalf("%q not in %q", p, s.Text)
		}
	}
}

type txRow struct {
	Source, Date string
	Total        int64
	Items        int
	Deleted      bool
	Category     string
}

func (w chatWorld) tx(t *testing.T, id string) txRow {
	t.Helper()
	var r txRow
	err := w.e.pool.QueryRow(context.Background(), `
		SELECT t.source, t.transaction_date::text, t.total_amount, (SELECT count(*) FROM ledger.transaction_items i WHERE i.transaction_id = t.id),
		       t.deleted_at IS NOT NULL, c.name
		FROM ledger.transactions t JOIN ledger.categories c ON c.id = t.category_id WHERE t.id = $1`, id).
		Scan(&r.Source, &r.Date, &r.Total, &r.Items, &r.Deleted, &r.Category)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (w chatWorld) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := w.e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func txID(t *testing.T, s fakebot.Sent) string {
	t.Helper()
	data := buttons(t, s)[chat.ButtonCancel]
	if !strings.HasPrefix(data, "x:") {
		t.Fatalf("no Batalkan on %q", s.Text)
	}
	return strings.TrimPrefix(data, "x:")
}

// US-028 AC-028-1..7, 9; SRS-CHT-003, SRS-TRX-015, 016.
func TestChat_Record_US028(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.record(t, "Makan & Minum", "2026-11-20", "teh", "pcs", 9000)

	// AC-028-1: recorded at once with Batalkan, source telegram, created by Budi
	r := w.tell(t, 601, "teh 10k")
	wantText(t, r, "Tercatat · 1 item · Rp10.000", "\nteh Rp10.000", "Makan & Minum · 2 Des 2026", "📈 teh naik Rp1.000 (Rp9.000 → Rp10.000)")
	id := txID(t, r)
	if got := w.tx(t, id); got.Source != "telegram" || got.Total != 10000 || got.Date != "2026-12-02" || got.Category != "Makan & Minum" {
		t.Fatalf("transaction %+v", got)
	}
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions t JOIN identity.users u ON u.id = t.created_by WHERE t.id = $1 AND u.full_name = 'Budi'`, id); n != 1 {
		t.Fatal("not created by Budi")
	}
	// AC-028-2: one transaction, two items
	r = w.tell(t, 601, "teh 10k, gula 15k")
	if got := w.tx(t, txID(t, r)); got.Items != 2 || got.Total != 25000 {
		t.Fatalf("two items %+v", got)
	}
	// AC-028-3: the PV-024 receipt with its discount note
	r = w.tell(t, 601, "INDOMARET CIPUTAT\nTEH PUCUK 2 3.500 7.000\nROTI 1 12.000 12.000\nDISKON -2.000\nTOTAL 17.000\nTUNAI 20.000\nKEMBALI 3.000")
	wantText(t, r, "2 item · Rp17.000", "diskon Rp2.000 untuk ROTI")
	if got := w.tx(t, txID(t, r)); got.Items != 2 || got.Total != 17000 {
		t.Fatalf("receipt %+v", got)
	}
	// AC-028-4: a weekday is the latest such day
	r = w.tell(t, 601, "bakso 25k senin")
	if got := w.tx(t, txID(t, r)); got.Date != "2026-11-30" {
		t.Fatalf("senin %+v", got)
	}
	// AC-028-5: no history → the last used category, with the note
	r = w.tell(t, 601, "ayam setengah kilo 24k")
	wantText(t, r, "kategori terakhir dipakai")
	// AC-028-9: a message sent on 1 Dec at 22:00 (WIB) while the API was off is dated 1 Dec
	sent := time.Date(2026, time.December, 1, 22, 0, 0, 0, time.FixedZone("WIB", 7*3600)).Unix()
	r = w.act(t, fakebot.Inject{FromID: 601, Text: "nasi goreng 20k", Date: sent}, 1)[0]
	if got := w.tx(t, txID(t, r)); got.Date != "2026-12-01" {
		t.Fatalf("sent date %+v", got)
	}
	// AC-028-7: the web sees it (the dashboard reads the same ledger rows)
	list := w.e.req("GET", "/households/"+w.hid+"/transactions?from=2026-11-01&to=2026-12-31", w.owner, nil, true)
	status(t, list, 200, "")
	if !strings.Contains(list.Body.String(), id) {
		t.Fatal("chat transaction not listed on the web")
	}
	// every text message of a linked user is logged with its text (SRS-CHT-010)
	if n := w.count(t, `SELECT count(*) FROM capture.telegram_updates WHERE from_id = 601 AND outcome = 'recorded' AND text IS NOT NULL`); n != 6 {
		t.Fatalf("logged recorded updates %d", n)
	}
}

// AC-028-6, SRS-CHT-009: a redelivered update records once and replies once.
func TestChat_RedeliveredUpdate_AC0286(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.record(t, "Makan & Minum", "2026-11-20", "teh", "pcs", 9000)
	id := w.bot.Push(fakebot.Inject{FromID: 601, Text: "teh 10k"})
	deadline := time.Now().Add(5 * time.Second)
	for w.count(t, `SELECT count(*) FROM capture.chat_entries`) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	raw, _ := json.Marshal(map[string]any{"update_id": id, "message": map[string]any{
		"message_id": 1, "from": map[string]any{"id": 601, "first_name": "Budi"}, "chat": map[string]any{"id": 601, "type": "private"},
		"date": fixed{}.Now().Unix(), "text": "teh 10k",
	}})
	w.bot.Redeliver(raw, id)
	w.tell(t, 601, "kopi 5k") // processed after the repeat
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE source = 'telegram'`); n != 2 {
		t.Fatalf("telegram transactions %d, want 2", n)
	}
}

// US-029 AC-029-1..5; SRS-CHT-004, SRS-DRF-002, 006.
func TestChat_Drafts_US029(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.record(t, "Makan & Minum", "2026-11-20", "teh", "pcs", 9000)
	telegram := func() int {
		return w.count(t, `SELECT count(*) FROM ledger.transactions WHERE source = 'telegram' AND deleted_at IS NULL`)
	}

	// AC-029-1: no price → asked, nothing recorded
	q := w.tell(t, 601, "gula")
	wantText(t, q, "Hampir selesai", "gula: harganya berapa?")
	if _, ok := buttons(t, q)[chat.ButtonDiscard]; !ok || telegram() != 0 {
		t.Fatalf("question %+v, recorded %d", q, telegram())
	}
	// a typed fix records it (no Simpan) — the only item
	r := w.tell(t, 601, "harga 15k")
	wantText(t, r, "Tercatat · 1 item · Rp15.000")
	if telegram() != 1 {
		t.Fatal("not recorded after the fix")
	}

	// AC-029-2: #b matches two categories → asked with both as buttons
	q = w.tell(t, 601, "kopi 18k #b")
	bs := buttons(t, q)
	if _, ok := bs["Belanja Dapur"]; !ok {
		t.Fatalf("buttons %v", bs)
	}
	if _, ok := bs["Belanja"]; !ok || telegram() != 1 {
		t.Fatalf("buttons %v", bs)
	}
	// AC-029-3: `#belanja dapur` fixes it and records at once with Batalkan
	r = w.tell(t, 601, "#belanja dapur")
	wantText(t, r, "Tercatat", "Belanja Dapur · 2 Des 2026")
	if got := w.tx(t, txID(t, r)); got.Category != "Belanja Dapur" {
		t.Fatalf("category %+v", got)
	}

	// a quick-fix button edits the question into the recorded reply (S-20 "Fixed, saved")
	q = w.tell(t, 601, "susu 18k #b")
	calls := w.act(t, fakebot.Inject{FromID: 601, CallbackData: buttons(t, q)["Belanja"], MessageID: q.MessageID}, 2)
	if calls[0].Method != "answerCallbackQuery" || calls[1].Method != "editMessageText" || calls[1].MessageID != q.MessageID {
		t.Fatalf("quick fix calls %+v", calls)
	}
	wantText(t, calls[1], "Tercatat", "Belanja · 2 Des 2026")
	// pressing it again no longer applies
	calls = w.act(t, fakebot.Inject{FromID: 601, CallbackData: buttons(t, q)["Belanja"], MessageID: q.MessageID}, 1)
	if calls[0].Text != chat.Stale {
		t.Fatalf("stale %+v", calls)
	}

	// AC-029-4: Buang
	before := telegram()
	q = w.tell(t, 601, "garam")
	calls = w.act(t, fakebot.Inject{FromID: 601, CallbackData: buttons(t, q)[chat.ButtonDiscard], MessageID: q.MessageID}, 2)
	if calls[1].Method != "editMessageText" || calls[1].Text != chat.Discarded || telegram() != before {
		t.Fatalf("discard %+v", calls)
	}

	// a new entry supersedes an open draft
	w.tell(t, 601, "merica")
	w.tell(t, 601, "kecap 9k")
	if n := w.count(t, `SELECT count(*) FROM capture.chat_drafts WHERE outcome = 'superseded'`); n != 1 {
		t.Fatalf("superseded %d", n)
	}

	// AC-029-5: a draft asked 25 hours ago has expired
	q = w.tell(t, 601, "tepung")
	if _, err := w.e.pool.Exec(context.Background(), `UPDATE capture.chat_drafts SET asked_at = asked_at - interval '25 hours', expires_at = expires_at - interval '25 hours' WHERE closed_at IS NULL`); err != nil {
		t.Fatal(err)
	}
	if r := w.tell(t, 601, "harga 12k"); r.Text != chat.Expired {
		t.Fatalf("expired %q", r.Text)
	}
	if n := w.count(t, `SELECT count(*) FROM capture.chat_drafts WHERE outcome = 'expired'`); n != 1 {
		t.Fatal("draft not closed as expired")
	}
	_ = q
}

// US-030 AC-030-1..5; SRS-CHT-005, BR-025 targets, §4 authorization rows.
func TestChat_Cancel_US030(t *testing.T) {
	w := newChatWorld(t)
	w.link(t, w.member, 601, "Budi")
	w.link(t, w.owner, 602, "Ani")
	w.record(t, "Makan & Minum", "2026-11-20", "teh", "pcs", 9000)

	// AC-030-1: Batalkan deletes and edits the reply
	r := w.tell(t, 601, "teh 10k")
	id := txID(t, r)
	calls := w.act(t, fakebot.Inject{FromID: 601, CallbackData: "x:" + id, MessageID: r.MessageID}, 2)
	if calls[1].Method != "editMessageText" || calls[1].MessageID != r.MessageID || calls[1].Text != chat.Cancelled("teh Rp10.000") {
		t.Fatalf("cancel %+v", calls)
	}
	if !w.tx(t, id).Deleted {
		t.Fatal("not deleted")
	}
	// AC-030-2: again → "Sudah dibatalkan", nothing else
	calls = w.act(t, fakebot.Inject{FromID: 601, CallbackData: "x:" + id, MessageID: r.MessageID}, 1)
	if calls[0].Method != "answerCallbackQuery" || calls[0].Text != chat.AlreadyCancelled {
		t.Fatalf("twice %+v", calls)
	}

	// AC-030-3: `batal` without a reply cancels the last chat entry
	r = w.tell(t, 601, "kopi 5k")
	id = txID(t, r)
	if got := w.tell(t, 601, "batal"); got.Text != chat.Cancelled("kopi Rp5.000") || !w.tx(t, id).Deleted {
		t.Fatalf("batal %q", got.Text)
	}
	if got := w.tell(t, 601, "batal"); got.Text != chat.AlreadyCancelled {
		t.Fatalf("batal twice %q", got.Text)
	}

	// `batal` as a reply targets the replied-to message, not the latest entry
	first := w.tell(t, 601, "susu 8k")
	second := w.tell(t, 601, "roti 12k")
	got := w.act(t, fakebot.Inject{FromID: 601, Text: "batal", ReplyTo: first.MessageID}, 1)[0]
	if got.Text != chat.Cancelled("susu Rp8.000") || !w.tx(t, txID(t, first)).Deleted || w.tx(t, txID(t, second)).Deleted {
		t.Fatalf("reply batal %q", got.Text)
	}

	// a bot message in each chat about the other's transaction (a forwarded reply)
	about := func(chatID int64, msgID int64, tx string) {
		if _, err := w.e.pool.Exec(context.Background(), `
			INSERT INTO capture.outbox (id, method, chat_id, payload, created_at, next_attempt_at, sent_at, subject_id, sent_message_id)
			VALUES ($1, 'sendMessage', $2, '{}', now(), now(), now(), $3, $4)`, ids.New(), chatID, tx, msgID); err != nil {
			t.Fatal(err)
		}
	}
	ani := txID(t, w.tell(t, 602, "bensin 30k #transportasi"))
	budi := txID(t, second)
	about(601, 9001, ani)
	about(602, 9002, budi)
	// AC-030-4: a member cannot cancel the owner's transaction
	got = w.act(t, fakebot.Inject{FromID: 601, Text: "batal", ReplyTo: 9001}, 1)[0]
	if got.Text != chat.Refused || w.tx(t, ani).Deleted {
		t.Fatalf("member refused %q", got.Text)
	}
	// AC-030-5: the owner can cancel the member's transaction
	got = w.act(t, fakebot.Inject{FromID: 602, Text: "batal", ReplyTo: 9002}, 1)[0]
	if got.Text != chat.Cancelled("roti Rp12.000") || !w.tx(t, budi).Deleted {
		t.Fatalf("owner cancel %q", got.Text)
	}

	// a correction of a recorded transaction waits for M9.4b; nothing changes
	r = w.tell(t, 601, "gula 15k")
	if got := w.act(t, fakebot.Inject{FromID: 601, Text: "harga 17k", ReplyTo: r.MessageID}, 1)[0]; got.Text != chat.CorrectionSoon || w.tx(t, txID(t, r)).Total != 15000 {
		t.Fatalf("correction %q", got.Text)
	}
	// a stranger's button press for a transaction of another household is stale
	if got := w.act(t, fakebot.Inject{FromID: 601, CallbackData: fmt.Sprintf("x:%s", ids.New()), MessageID: 1}, 1)[0]; got.Text != chat.Stale {
		t.Fatalf("unknown entry %+v", got)
	}
}
