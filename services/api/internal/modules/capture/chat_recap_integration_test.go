package capture_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/platform/database"
)

// movingClock is a clock the test sets (the weekly recap's Mondays).
type movingClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *movingClock) Now() time.Time  { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *movingClock) set(t time.Time) { c.mu.Lock(); c.t = t; c.mu.Unlock() }

var wib = time.FixedZone("WIB", 7*3600)

// recapNow runs the weekly recap job once in a transaction, as the job runner does, and
// returns the recaps sent to each chat since the last call.
func (w chatWorld) recapNow(t *testing.T, chats ...int64) map[int64][]string {
	t.Helper()
	var run func(context.Context) error
	for _, j := range w.e.capt.Jobs() {
		if j.Name == "capture.weekly-recap" {
			run = j.Run
		}
	}
	if run == nil {
		t.Fatal("no capture.weekly-recap job")
	}
	before := map[int64]int{}
	for _, c := range chats {
		before[c] = len(w.bot.SentTo(c))
	}
	if err := database.NewUnitOfWork(w.e.pool).Do(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	// delivery: the reply-retry job, run now
	for _, j := range w.e.capt.Jobs() {
		if j.Name == "capture.reply-retry" {
			if err := j.Run(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
	}
	out := map[int64][]string{}
	for _, c := range chats {
		for _, s := range w.bot.SentTo(c)[before[c]:] {
			out[c] = append(out[c], s.Text)
		}
	}
	return out
}

// US-036 AC-036-1..7; SRS-RCP-001..005, D2-11.
func TestChat_WeeklyRecap_US036(t *testing.T) {
	clk := &movingClock{t: time.Date(2026, time.December, 5, 12, 0, 0, 0, wib)}
	w := newChatWorldAt(t, clk)
	const ani, budi = 602, 601
	w.link(t, w.member, budi, "Budi")
	w.link(t, w.owner, ani, "Ani")
	w.record(t, "Belanja Dapur", "2026-11-25", "beras", "kg", 70000)
	status(t, w.e.req("PUT", "/households/"+w.hid+"/budgets/2026-12", w.owner, map[string]any{"amount": 2_500_000}, false), 201, "")
	w.record(t, "Belanja Dapur", "2026-12-01", "telur", "kg", 56000)
	w.record(t, "Makan & Minum", "2026-12-02", "teh", "pcs", 10000)
	w.record(t, "Transportasi", "2026-12-03", "bensin", "pcs", 30000)
	w.record(t, "Hiburan", "2026-12-04", "bioskop", "pcs", 5000)
	w.record(t, "Makan & Minum", "2026-12-05", "teh", "pcs", 12000) // AC-037-7: teh rose by Rp2.000 in the week

	// linked mid-week: the recap of the week before is caught up within the week (D2-11);
	// November has no budget, so that week is not tracked (AC-036-7)
	got := w.recapNow(t, ani, budi)
	for _, c := range []int64{ani, budi} {
		if len(got[c]) != 1 || !strings.HasPrefix(got[c][0], "📊 Rekap 23 Nov – 29 Nov\nTerpakai Rp70.000 · target tidak dilacak") ||
			!strings.Contains(got[c][0], "Terbanyak: Belanja Dapur Rp70.000") {
			t.Fatalf("chat %d catch-up %q", c, got[c])
		}
	}

	// AC-036-1: Monday 7 Dec, not before 07:00 WIB, then the recap of 30 Nov – 6 Dec
	clk.set(time.Date(2026, time.December, 7, 6, 59, 0, 0, wib))
	if got := w.recapNow(t, ani, budi); len(got[ani])+len(got[budi]) != 0 {
		t.Fatalf("before 07:00 %v", got)
	}
	clk.set(time.Date(2026, time.December, 7, 7, 0, 0, 0, wib))
	got = w.recapNow(t, ani, budi)
	for _, c := range []int64{ani, budi} {
		if len(got[c]) != 1 {
			t.Fatalf("chat %d: %v", c, got[c])
		}
		r := got[c][0]
		for _, want := range []string{
			"📊 Rekap 30 Nov – 6 Des", "\nTerpakai Rp113.000 dari target Rp", "· Sesuai target",
			"\nTerbanyak: Belanja Dapur Rp56.000, Transportasi Rp30.000, Makan & Minum Rp22.000", "\nHarga naik: teh +Rp2.000\nTarget minggu ini: Rp",
		} {
			if !strings.Contains(r, want) {
				t.Fatalf("chat %d: %q not in %q", c, want, r)
			}
		}
	}
	// AC-036-4: never twice, also after a restart (the claim is in the database)
	clk.set(time.Date(2026, time.December, 7, 9, 30, 0, 0, wib))
	if got := w.recapNow(t, ani, budi); len(got[ani])+len(got[budi]) != 0 {
		t.Fatalf("sent twice %v", got)
	}

	// AC-036-5: Budi turns it off
	if r := w.tell(t, budi, "/rekap mati"); r.Text != chat.RecapOff {
		t.Fatalf("off %q", r.Text)
	}
	// AC-036-3: the API was off the whole week of 14 Dec; it starts on Monday 21 Dec →
	// the recap of 14–20 Dec, the one of 7–13 Dec is skipped
	clk.set(time.Date(2026, time.December, 21, 8, 0, 0, 0, wib))
	got = w.recapNow(t, ani, budi)
	if len(got[ani]) != 1 || !strings.HasPrefix(got[ani][0], "📊 Rekap 14 Des – 20 Des") || len(got[budi]) != 0 {
		t.Fatalf("catch-up after a week off %v", got)
	}
	// AC-036-6: switched on in Profil → he gets the current one
	rec := w.e.req("PATCH", "/me/telegram", w.member, map[string]any{"recap_enabled": true}, true)
	status(t, rec, 200, "")
	if st := decode[struct {
		Link struct {
			RecapEnabled bool `json:"recap_enabled"`
		}
	}](t, rec); !st.Link.RecapEnabled {
		t.Fatal("recap not on in the status")
	}
	got = w.recapNow(t, ani, budi)
	if len(got[budi]) != 1 || !strings.HasPrefix(got[budi][0], "📊 Rekap 14 Des – 20 Des") || len(got[ani]) != 0 {
		t.Fatalf("after on %v", got)
	}
	if r := w.tell(t, budi, "/rekap nyala"); r.Text != chat.RecapOn {
		t.Fatalf("on %q", r.Text)
	}
	// SRS-RCP-004 errors: not linked → 404; a body without the switch → 422
	status(t, w.e.req("PATCH", "/me/telegram", w.stranger, map[string]any{"recap_enabled": false}, true), 404, "")
	status(t, w.e.req("PATCH", "/me/telegram", w.member, map[string]any{}, true), 422, "")
}
