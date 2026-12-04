package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database/dbtest"
)

// The whole chat path in one process, as E2E runs it (ADR-0020 amendment): APP_ENV=test
// with TELEGRAM_FAKE serves the fake Bot API, the poller polls it, the reply comes back
// through the outbox. The control endpoints inject updates and read the replies.
func TestApp_TelegramFake(t *testing.T) {
	pool := dbtest.New(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	cfg := config.Config{
		Env: config.EnvTest, HTTPAddr: addr, DatabaseURL: pool.Config().ConnString(), LogLevel: "error",
		ShutdownTimeout: 5 * time.Second, RequestTimeout: 5 * time.Second, MigrateOnStart: true,
		TelegramFake: true, TelegramAPIBase: "https://api.telegram.org",
	}
	app, err := New(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(app.Jobs.Names(), ","); got != "capture.cleanup,capture.reply-retry,capture.weekly-recap" {
		t.Fatalf("jobs %q", got)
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

	base := "http://" + addr + "/api/v1/_test/telegram"
	post := func(path, body string) *http.Response {
		t.Helper()
		var res *http.Response
		for range 50 { // the server may still be starting
			res, err = http.Post(base+path, "application/json", bytes.NewBufferString(body))
			if err == nil {
				return res
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal(err)
		return nil
	}
	if res := post("/updates", `{"from_id": 501, "text": "teh 10k"}`); res.StatusCode != 200 {
		t.Fatalf("inject %d", res.StatusCode)
	}
	if res := post("/updates", `{"text": "no sender"}`); res.StatusCode != 400 {
		t.Fatalf("bad inject %d", res.StatusCode)
	}
	if res := post("/fail", `{"method": "x"}`); res.StatusCode != 400 {
		t.Fatalf("bad fail %d", res.StatusCode)
	}
	if res := post("/fail", `{"method": "setMyCommands", "status": 500}`); res.StatusCode != 200 {
		t.Fatalf("fail %d", res.StatusCode)
	}
	type sent struct {
		Result []struct{ Method, Text string } `json:"result"`
	}
	var got sent
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		res, err := http.Get(base + "/sent?chat_id=501")
		if err != nil {
			t.Fatal(err)
		}
		got = sent{}
		_ = json.NewDecoder(res.Body).Decode(&got)
		_ = res.Body.Close()
		if len(got.Result) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(got.Result) != 1 || got.Result[0].Method != "sendMessage" || !strings.Contains(got.Result[0].Text, "Hubungkan dulu akun Telegram") {
		t.Fatalf("reply %+v", got)
	}
	if res := post("/reset", `{}`); res.StatusCode != 200 {
		t.Fatalf("reset %d", res.StatusCode)
	}
	// without the fake the routes do not exist
	res, err := http.Get("http://" + addr + "/api/v1/_test/nope")
	if err != nil || res.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown test route: %v %v", res, err)
	}
}

// SRS-CHN-011: without a token the API starts with chat disabled and no fake routes.
func TestApp_ChatDisabled(t *testing.T) {
	pool := dbtest.New(t)
	app, err := New(t.Context(), config.Config{
		Env: config.EnvTest, HTTPAddr: "127.0.0.1:0", DatabaseURL: pool.Config().ConnString(), LogLevel: "error",
		ShutdownTimeout: time.Second, RequestTimeout: time.Second, MigrateOnStart: true, TelegramAPIBase: "https://api.telegram.org",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Pool.Close()
	if got := strings.Join(app.Jobs.Names(), ","); got != "capture.cleanup" { // retention runs without chat too
		t.Fatalf("jobs without chat: %v", got)
	}
	if selfURL(":8080") != "http://127.0.0.1:8080" || selfURL("127.0.0.1:8082") != "http://127.0.0.1:8082" {
		t.Fatal("selfURL")
	}
}
