package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database/dbtest"
)

// NFR-12, SRS-CHT-012: the bot replies within 2 s of receiving an update while the API
// runs. Measured end to end inside the API in fake mode (ADR-0029): a message is queued
// in the fake Bot API, the real poller takes it, capture parses it against the history
// snapshot of a household with 10k transactions, the ledger records it, and the reply is
// delivered back to the fake. Telegram's own delivery time is excluded, as the SRS says.
// Runs only with PERF=1 (`make perf`); PERF_FACTOR loosens the limit.
const (
	// warmup + samples stay under the 30 messages a minute of SRS-CHT-011
	chatSamples  = 24
	chatWarmup   = 5
	chatReplyP95 = 2 * time.Second
)

func TestPerf_NFR12(t *testing.T) {
	if os.Getenv("PERF") != "1" {
		t.Skip("set PERF=1 (make perf) to run the NFR-12 performance check")
	}
	factor := 1.0
	if f, err := strconv.ParseFloat(os.Getenv("PERF_FACTOR"), 64); err == nil && f > 0 {
		factor = f
	}
	pool := dbtest.New(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	app, err := New(t.Context(), config.Config{
		Env: config.EnvTest, HTTPAddr: addr, DatabaseURL: pool.Config().ConnString(), LogLevel: "error",
		ShutdownTimeout: 5 * time.Second, RequestTimeout: 10 * time.Second, MigrateOnStart: true,
		TelegramFake: true, TelegramAPIBase: "https://api.telegram.org",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Run: %v", err)
		}
	}()

	api := "http://" + addr + "/api/v1"
	call := func(method, path, token string, body, out any) {
		t.Helper()
		raw, _ := json.Marshal(body)
		var res *http.Response
		for range 100 { // the server may still be starting
			req, _ := http.NewRequest(method, api+path, bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			if res, err = http.DefaultClient.Do(req); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode/100 != 2 {
			t.Fatalf("%s %s: %d", method, path, res.StatusCode)
		}
		if out != nil {
			if err := json.NewDecoder(res.Body).Decode(out); err != nil {
				t.Fatal(err)
			}
		}
	}

	var reg struct {
		User        struct{ ID string }
		AccessToken string `json:"access_token"`
	}
	call("POST", "/auth/register", "", map[string]string{"email": "chat-perf@mail.test", "password": "rahasia123", "full_name": "Uji Chat"}, &reg)
	var hh struct{ ID string }
	call("POST", "/households", reg.AccessToken, map[string]string{"name": "Rumah Uji"}, &hh)
	var cats struct{ Data []struct{ ID string } }
	call("GET", "/households/"+hh.ID+"/categories", reg.AccessToken, nil, &cats)
	catIDs := make([]string, len(cats.Data))
	for i, c := range cats.Data {
		catIDs[i] = c.ID
	}
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	seedTransactions(t, app, hh.ID, reg.User.ID, time.Now().In(jkt), catIDs)
	const tg = 501
	if _, err := app.Pool.Exec(t.Context(), `INSERT INTO capture.channel_links (user_id, telegram_user_id, telegram_name, linked_at) VALUES ($1, $2, 'Uji', now())`, reg.User.ID, tg); err != nil {
		t.Fatal(err)
	}

	sentCount := func() (int, string) {
		var got struct {
			Result []struct{ Text string } `json:"result"`
		}
		call("GET", fmt.Sprintf("/_test/telegram/sent?chat_id=%d", tg), "", nil, &got)
		if len(got.Result) == 0 {
			return 0, ""
		}
		return len(got.Result), got.Result[len(got.Result)-1].Text
	}
	var d []time.Duration
	for i := range chatWarmup + chatSamples {
		before, _ := sentCount()
		start := time.Now()
		call("POST", "/_test/telegram/updates", "", map[string]any{"from_id": tg, "text": fmt.Sprintf("teh %dk, gula %dk", 10+i%5, 15+i%3)}, nil)
		for {
			n, text := sentCount()
			if n > before {
				if !strings.HasPrefix(text, "✅ Tercatat · 2 item") {
					t.Fatalf("reply %q", text)
				}
				break
			}
			if time.Since(start) > 10*time.Second {
				t.Fatalf("no reply to message %d", i)
			}
			time.Sleep(2 * time.Millisecond)
		}
		if i >= chatWarmup {
			d = append(d, time.Since(start))
		}
	}
	slices.Sort(d)
	p50, p95, max := d[len(d)/2], d[len(d)*95/100-1], d[len(d)-1]
	allowed := time.Duration(float64(chatReplyP95) * factor)
	t.Logf("NFR-12 chat reply: p50 %v, p95 %v, max %v (limit p95 %v, allowed %v, %d samples, history %d transactions)",
		p50.Round(100*time.Microsecond), p95.Round(100*time.Microsecond), max.Round(100*time.Microsecond), chatReplyP95, allowed, len(d), perfTransactions)
	if p95 > allowed {
		t.Errorf("chat reply p95 %v exceeds %v", p95, allowed)
	}
}
