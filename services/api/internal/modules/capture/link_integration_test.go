package capture_test

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/modules/capture"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/contracttest"
)

// chatWorld is a world whose bot runs against the fake Bot API with the real poller.
type chatWorld struct {
	world
	bot *fakebot.Server
	clk clock.Clock
}

func newChatWorld(t *testing.T) chatWorld {
	t.Helper()
	return newChatWorldAt(t, fixed{})
}

// newChatWorldAt is newChatWorld with the modules' clock.
func newChatWorldAt(t *testing.T, clk clock.Clock, ocr ...capture.OCRConfig) chatWorld {
	t.Helper()
	bot := fakebot.New(fixed{}.Now)
	srv := httptest.NewServer(bot.Handler())
	t.Cleanup(srv.Close)
	e := newChatEnvAt(t, capture.ChatConfig{Token: "t", APIBase: srv.URL}, clk, ocr...)
	ctx, cancel := context.WithCancel(context.Background())
	wait := e.capt.Background(ctx)
	t.Cleanup(func() { cancel(); wait() })
	return chatWorld{world: worldOf(t, e), bot: bot, clk: clk}
}

// say sends the bot a message from a Telegram user and returns the bot's reply.
func (w chatWorld) say(t *testing.T, from int64, name, text string) string {
	t.Helper()
	before := len(w.bot.SentTo(from))
	w.bot.Push(fakebot.Inject{FromID: from, FirstName: name, Username: strings.ToLower(name) + "_tg", Text: text})
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got := w.bot.SentTo(from); len(got) > before {
			return got[len(got)-1].Text
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no reply to %q", text)
	return ""
}

type linkCode struct {
	Code      string
	DeepLink  string `json:"deep_link"`
	ExpiresAt string `json:"expires_at"`
}

type tgStatus struct {
	Available   bool
	BotUsername *string `json:"bot_username"`
	Link        *struct {
		Name     string
		Username *string
		LinkedAt string `json:"linked_at"`
	}
}

func (w chatWorld) code(t *testing.T, token string) string {
	t.Helper()
	rec := w.e.req("POST", "/me/telegram/link-code", token, nil, true)
	status(t, rec, 201, "")
	c := decode[linkCode](t, rec)
	u, err := url.Parse(c.DeepLink)
	if err != nil || u.Host != "t.me" || u.Path != "/"+fakebot.Username || u.Query().Get("start") != c.Code || len(c.Code) != 22 {
		t.Fatalf("deep link %+v", c)
	}
	if exp, _ := time.Parse(time.RFC3339, c.ExpiresAt); !exp.Equal(w.clk.Now().Add(10 * time.Minute)) {
		t.Fatalf("expires %s (SRS-CHN-002: 10 minutes)", c.ExpiresAt)
	}
	return c.Code
}

func (w chatWorld) status(t *testing.T, token string) tgStatus {
	t.Helper()
	rec := w.e.req("GET", "/me/telegram", token, nil, true)
	status(t, rec, 200, "")
	return decode[tgStatus](t, rec)
}

// US-024 AC-024-1, 2, 5, 7, 8 and SRS-CHN-005, 010; US-025 AC-025-1, 3.
func TestTelegramLink_Flow(t *testing.T) {
	w := newChatWorld(t)
	if st := w.status(t, w.member); !st.Available || *st.BotUsername != fakebot.Username || st.Link != nil {
		t.Fatalf("before %+v", st)
	}
	if got := w.say(t, 501, "Budi", "teh 10k"); got != chat.NotLinked {
		t.Fatalf("unlinked: %q", got)
	}

	a := w.code(t, w.member)
	b := w.code(t, w.member) // AC-024-5: only the newest code works
	if got := w.say(t, 501, "Budi", "/start "+a); got != chat.LinkInvalid {
		t.Fatalf("older code: %q", got)
	}
	if got := w.say(t, 501, "Budi", "/start "+b); got != chat.Linked("Keluarga Ani", "Budi") {
		t.Fatalf("link: %q", got)
	}
	st := w.status(t, w.member)
	if st.Link == nil || st.Link.Name != "Budi" || *st.Link.Username != "budi_tg" || st.Link.LinkedAt != (fixed{}).Now().Format(time.RFC3339) {
		t.Fatalf("linked status %+v", st.Link)
	}
	if got := w.say(t, 501, "Budi", "/start"); got != chat.Welcome("Keluarga Ani", "Budi") {
		t.Fatalf("welcome: %q", got)
	}
	// no history yet: the bot asks for the category (BR-019 rule 4); recording is tested in chat_integration_test.go
	if got := w.say(t, 501, "Budi", "teh 10k"); !strings.HasPrefix(got, "Hampir selesai") {
		t.Fatalf("linked message: %q", got)
	}
	var stored int
	_ = w.e.pool.QueryRow(context.Background(), `SELECT count(*) FROM capture.telegram_updates WHERE text = 'teh 10k'`).Scan(&stored)
	if stored != 1 { // the linked user's message only (SRS-CHT-010, SRS-CHN-008)
		t.Fatalf("stored texts: %d", stored)
	}

	// SRS-CHN-005: a new Telegram account replaces the user's old link
	if got := w.say(t, 502, "Budi2", "/start "+w.code(t, w.member)); got != chat.Linked("Keluarga Ani", "Budi") {
		t.Fatalf("relink: %q", got)
	}
	if got := w.say(t, 501, "Budi", "teh"); got != chat.NotLinked {
		t.Fatalf("old account after relink: %q", got)
	}

	// AC-024-7: /putus
	if got := w.say(t, 502, "Budi2", "/putus"); got != chat.Unlinked {
		t.Fatalf("putus: %q", got)
	}
	if got := w.say(t, 502, "Budi2", "teh 10k"); got != chat.NotLinked {
		t.Fatalf("after putus: %q", got)
	}
	if st := w.status(t, w.member); st.Link != nil {
		t.Fatalf("status after putus %+v", st.Link)
	}

	// AC-024-8: Putuskan in Profil
	_ = w.say(t, 503, "Budi3", "/start "+w.code(t, w.member))
	status(t, w.e.req("DELETE", "/me/telegram", w.member, nil, true), 204, "")
	status(t, w.e.req("DELETE", "/me/telegram", w.member, nil, true), 204, "") // idempotent
	if got := w.say(t, 503, "Budi3", "teh"); got != chat.NotLinked {
		t.Fatalf("after unlink in Profil: %q", got)
	}

	// AC-025-3: a linked user without a household
	if got := w.say(t, 504, "Cici", "/start "+w.code(t, w.stranger)); got != chat.NoHousehold("Cici", "http://web.test/onboarding") {
		t.Fatalf("no household: %q", got)
	}
	if got := w.say(t, 504, "Cici", "teh 10k"); got != chat.NoHousehold("Cici", "http://web.test/onboarding") {
		t.Fatalf("no household message: %q", got)
	}
}

// AC-024-3, 4, 6, 9 and BR-028.
func TestTelegramLink_Refusals(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()

	// AC-024-3: expired
	expired := w.code(t, w.member)
	if _, err := w.e.pool.Exec(ctx, `UPDATE capture.link_codes SET created_at = created_at - interval '11 minutes', expires_at = expires_at - interval '11 minutes'`); err != nil {
		t.Fatal(err)
	}
	if got := w.say(t, 601, "Budi", "/start "+expired); got != chat.LinkInvalid {
		t.Fatalf("expired: %q", got)
	}

	// AC-024-4: used code from another account; the first link stays
	used := w.code(t, w.member)
	_ = w.say(t, 601, "Budi", "/start "+used)
	if got := w.say(t, 602, "Eve", "/start "+used); got != chat.LinkInvalid || strings.Contains(got, "Budi") {
		t.Fatalf("reused: %q", got)
	}
	if st := w.status(t, w.member); st.Link == nil || st.Link.Name != "Budi" {
		t.Fatalf("first link changed %+v", st.Link)
	}

	// AC-024-6: Ani's code from Budi's Telegram is refused and stays usable
	ani := w.code(t, w.owner)
	if got := w.say(t, 601, "Budi", "/start "+ani); got != chat.LinkConflict {
		t.Fatalf("conflict: %q", got)
	}
	if got := w.say(t, 603, "Ani", "/start "+ani); got != chat.Linked("Keluarga Ani", "Ani Lestari") {
		t.Fatalf("Ani's code after the refusal: %q", got)
	}

	// AC-024-9: at most 5 codes per hour (2 made above by Budi)
	w.code(t, w.member)
	w.code(t, w.member)
	w.code(t, w.member)
	rec := w.e.req("POST", "/me/telegram/link-code", w.member, nil, true)
	status(t, rec, 429, "rate_limited")
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("Retry-After")
	}

	// BR-028: 10 /start attempts per Telegram user per hour
	for i := range 9 { // 1 attempt above
		_ = w.say(t, 602, "Eve", "/start bogus"+string(rune('a'+i)))
	}
	if got := w.say(t, 602, "Eve", "/start bogus"); got != chat.LinkLimited {
		t.Fatalf("11th attempt: %q", got)
	}
}

// SRS-CHN-011: without a bot token the web hides linking and no code is made.
func TestTelegramLink_Unavailable(t *testing.T) {
	w := newWorld(t)
	st := decode[tgStatus](t, w.e.req("GET", "/me/telegram", w.member, nil, true))
	if st.Available || st.BotUsername != nil || st.Link != nil {
		t.Fatalf("status %+v", st)
	}
	status(t, w.e.req("POST", "/me/telegram/link-code", w.member, nil, true), 409, "chat_unavailable")
}

// SRS MVP 2 §4: the link operations are the caller's own; anonymous gets 401.
func TestTelegramLink_Authorization(t *testing.T) {
	w := newChatWorld(t)
	for _, c := range []struct{ method, path string }{
		{"GET", "/me/telegram"}, {"DELETE", "/me/telegram"}, {"POST", "/me/telegram/link-code"},
	} {
		rec := w.e.req(c.method, c.path, "", nil, true)
		status(t, rec, 401, "unauthenticated")
		contracttest.Row(t, c.method, c.path, "anonymous "+c.path, rec.Code)
		rec = w.e.req(c.method, c.path, w.member, nil, true)
		if rec.Code >= 300 {
			t.Fatalf("%s %s as member: %d", c.method, c.path, rec.Code)
		}
	}
	// updateTelegramLink: anonymous 401; a signed-in user without a link 404 (SRS-RCP-004)
	body := map[string]any{"recap_enabled": false}
	rec := w.e.req("PATCH", "/me/telegram", "", body, true)
	status(t, rec, 401, "unauthenticated")
	contracttest.Row(t, "PATCH", "/me/telegram", "anonymous /me/telegram", rec.Code)
	rec = w.e.req("PATCH", "/me/telegram", w.member, body, true)
	status(t, rec, 404, "")
	contracttest.Row(t, "PATCH", "/me/telegram", "not linked", rec.Code)
}
