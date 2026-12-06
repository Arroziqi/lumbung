package capture_test

import (
	"context"
	"sort"
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
)

// Chat authorization gate (M11.1; SRS MVP 2 §4, testing strategy §4). The HTTP operations
// are gated from the contract (contracttest); chat paths are not in the contract, so
// this test lists them with the roles §4 gives them and fails when a path lacks a row.
//
// Roles: owner and member of the household; "no household" is a linked user without
// one (§4 "non-member": the chat answers with the onboarding link, as the web's 404);
// "unlinked" is a Telegram user with no link (instructions only, SRS-CHN-008).

const (
	roleOwner       = "owner"
	roleMember      = "member"
	roleNoHousehold = "no household"
	roleUnlinked    = "unlinked"
)

// chatMatrix is §4 for chat paths: path → the roles it must be tested with.
var chatMatrix = map[string][]string{
	"record":         {roleOwner, roleMember, roleNoHousehold, roleUnlinked},
	"question":       {roleOwner, roleMember, roleNoHousehold, roleUnlinked},
	"cancel own":     {roleOwner, roleMember, roleNoHousehold, roleUnlinked},
	"correct own":    {roleOwner, roleMember, roleNoHousehold, roleUnlinked},
	"cancel others":  {roleOwner, roleMember},
	"correct others": {roleOwner, roleMember},
	"button":         {roleOwner, roleMember, roleUnlinked},
	"recap switch":   {roleOwner, roleMember, roleUnlinked},
	"unlink":         {roleOwner, roleMember, roleNoHousehold},
}

type chatGate struct {
	t    *testing.T
	seen map[string]map[string]bool
}

// row asserts one chat path for a role and records it.
func (g *chatGate) row(path, role string, ok bool, detail string) {
	g.t.Helper()
	if !ok {
		g.t.Errorf("%s as %s: %s", path, role, detail)
	}
	if g.seen[path] == nil {
		g.seen[path] = map[string]bool{}
	}
	g.seen[path][role] = true
}

func (g *chatGate) assertComplete() {
	g.t.Helper()
	var missing []string
	for path, roles := range chatMatrix {
		for _, r := range roles {
			if !g.seen[path][r] {
				missing = append(missing, path+" / "+r)
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		g.t.Fatalf("chat authorization matrix rows missing: %s", strings.Join(missing, ", "))
	}
}

func TestChat_AuthorizationMatrix_SRS4(t *testing.T) {
	w := newChatWorld(t)
	g := &chatGate{t: t, seen: map[string]map[string]bool{}}
	const ani, budi, cici, stranger = 602, 601, 603, 709
	w.link(t, w.owner, ani, "Ani")
	w.link(t, w.member, budi, "Budi")
	if got := w.say(t, cici, "Cici", "/start "+w.code(t, w.stranger)); !strings.Contains(got, "belum punya rumah tangga") {
		t.Fatalf("Cici links without a household: %q", got)
	}
	noHousehold := func(s fakebot.Sent) bool { return strings.Contains(s.Text, "belum punya rumah tangga") }

	// record
	for _, c := range []struct {
		role string
		from int64
	}{{roleOwner, ani}, {roleMember, budi}} {
		r := w.tell(t, c.from, "teh 10k #makan")
		g.row("record", c.role, strings.HasPrefix(r.Text, "✅ Tercatat"), r.Text)
	}
	r := w.tell(t, cici, "teh 10k")
	g.row("record", roleNoHousehold, noHousehold(r), r.Text)
	r = w.tell(t, stranger, "teh 10k")
	g.row("record", roleUnlinked, r.Text == chat.NotLinked, r.Text)
	if n := w.count(t, `SELECT count(*) FROM ledger.transactions WHERE source = 'telegram'`); n != 2 {
		t.Fatalf("recorded %d, want 2 (owner and member only)", n)
	}

	// question
	for _, c := range []struct {
		role string
		from int64
	}{{roleOwner, ani}, {roleMember, budi}} {
		r := w.tell(t, c.from, "hari ini habis berapa")
		g.row("question", c.role, r.Text == "Hari ini: Rp20.000", r.Text)
	}
	r = w.tell(t, cici, "hari ini habis berapa")
	g.row("question", roleNoHousehold, noHousehold(r), r.Text)
	r = w.tell(t, stranger, "hari ini habis berapa")
	g.row("question", roleUnlinked, r.Text == chat.NotLinked, r.Text)

	// correct own and cancel own (the last chat entry of each)
	for _, c := range []struct {
		role string
		from int64
	}{{roleOwner, ani}, {roleMember, budi}} {
		r := w.tell(t, c.from, "harga 12k")
		g.row("correct own", c.role, strings.HasPrefix(r.Text, "✏️ Diubah") && strings.Contains(r.Text, "Rp12.000"), r.Text)
		r = w.tell(t, c.from, "batal")
		g.row("cancel own", c.role, r.Text == chat.Cancelled("teh Rp12.000"), r.Text)
	}
	for _, c := range []struct {
		role string
		from int64
		ok   func(fakebot.Sent) bool
	}{
		{roleNoHousehold, cici, noHousehold},
		{roleUnlinked, stranger, func(s fakebot.Sent) bool { return s.Text == chat.NotLinked }},
	} {
		r := w.tell(t, c.from, "harga 12k")
		g.row("correct own", c.role, c.ok(r), r.Text)
		r = w.tell(t, c.from, "batal")
		g.row("cancel own", c.role, c.ok(r), r.Text)
	}

	// others' transactions: a bot message in each chat about the other's transaction
	aniTx := txID(t, w.tell(t, ani, "bensin 30k #transportasi"))
	budiTx := txID(t, w.tell(t, budi, "roti 15k #makan"))
	about := func(chatID, msgID int64, tx string) {
		t.Helper()
		if _, err := w.e.pool.Exec(context.Background(), `
			INSERT INTO capture.outbox (id, method, chat_id, payload, created_at, next_attempt_at, sent_at, subject_id, sent_message_id)
			VALUES ($1, 'sendMessage', $2, '{}', now(), now(), now(), $3, $4)`, ids.New(), chatID, tx, msgID); err != nil {
			t.Fatal(err)
		}
	}
	about(budi, 9101, aniTx)
	about(ani, 9102, budiTx)
	r = w.act(t, fakebot.Inject{FromID: budi, Text: "harga 31k", ReplyTo: 9101}, 1)[0]
	g.row("correct others", roleMember, r.Text == chat.Refused && w.tx(t, aniTx).Total == 30000, r.Text)
	r = w.act(t, fakebot.Inject{FromID: budi, Text: "batal", ReplyTo: 9101}, 1)[0]
	g.row("cancel others", roleMember, r.Text == chat.Refused && !w.tx(t, aniTx).Deleted, r.Text)
	r = w.act(t, fakebot.Inject{FromID: ani, Text: "harga 16k", ReplyTo: 9102}, 1)[0]
	g.row("correct others", roleOwner, strings.HasPrefix(r.Text, "✏️ Diubah") && w.tx(t, budiTx).Total == 16000, r.Text)
	r = w.act(t, fakebot.Inject{FromID: ani, Text: "batal", ReplyTo: 9102}, 1)[0]
	g.row("cancel others", roleOwner, r.Text == chat.Cancelled("roti Rp16.000") && w.tx(t, budiTx).Deleted, r.Text)

	// buttons: Batalkan of one's own reply; an unlinked press is only answered
	for _, c := range []struct {
		role string
		from int64
	}{{roleOwner, ani}, {roleMember, budi}} {
		rec := w.tell(t, c.from, "kopi 5k #makan")
		calls := w.act(t, fakebot.Inject{FromID: c.from, CallbackData: "x:" + txID(t, rec), MessageID: rec.MessageID}, 2)
		g.row("button", c.role, calls[1].Text == chat.Cancelled("kopi Rp5.000"), calls[1].Text)
	}
	calls := w.act(t, fakebot.Inject{FromID: stranger, CallbackData: "x:" + aniTx, MessageID: 1}, 1)
	g.row("button", roleUnlinked, calls[0].Method == "answerCallbackQuery" && !w.tx(t, aniTx).Deleted, calls[0].Method)

	// recap switch
	for _, c := range []struct {
		role string
		from int64
	}{{roleOwner, ani}, {roleMember, budi}} {
		r := w.tell(t, c.from, "/rekap mati")
		g.row("recap switch", c.role, r.Text == chat.RecapOff, r.Text)
	}
	r = w.tell(t, stranger, "/rekap mati")
	g.row("recap switch", roleUnlinked, r.Text == chat.NotLinked, r.Text)

	// unlink: anyone linked, with or without a household
	for _, c := range []struct {
		role string
		from int64
	}{{roleOwner, ani}, {roleMember, budi}, {roleNoHousehold, cici}} {
		r := w.tell(t, c.from, "/putus")
		g.row("unlink", c.role, r.Text == chat.Unlinked, r.Text)
	}

	g.assertComplete()
}
