package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/app"
)

const token = "123456:SECRET-token"

func fake(t *testing.T) (*fakebot.Server, *Client) {
	t.Helper()
	f := fakebot.New(time.Now)
	srv := httptest.NewServer(f.Handler())
	t.Cleanup(srv.Close)
	return f, NewClient(srv.URL, token)
}

// ADR-0026 rule 2: the methods capture needs, against the fake Bot API.
func TestClient_Methods(t *testing.T) {
	ctx := context.Background()
	f, c := fake(t)
	me, err := c.GetMe(ctx)
	if err != nil || me.Username != fakebot.Username || !me.IsBot {
		t.Fatalf("getMe %+v %v", me, err)
	}
	first := f.Push(fakebot.Inject{FromID: 77, Text: "teh 10k"})
	f.Push(fakebot.Inject{FromID: 77, CallbackData: "batal:1", MessageID: 9})
	ups, err := c.GetUpdates(ctx, 0, time.Second)
	if err != nil || len(ups) != 2 || ups[0].UpdateID != first || ups[0].Message.Text != "teh 10k" || ups[1].CallbackQuery.Data != "batal:1" {
		t.Fatalf("updates %+v %v", ups, err)
	}
	// the offset confirms: earlier updates are gone
	ups, err = c.GetUpdates(ctx, first+1, time.Second)
	if err != nil || len(ups) != 1 {
		t.Fatalf("after offset %+v %v", ups, err)
	}
	start := time.Now()
	if ups, err = c.GetUpdates(ctx, first+2, 5*time.Second); err != nil || len(ups) != 0 || time.Since(start) < fakebot.MaxWait/2 {
		t.Fatalf("long poll %+v %v", ups, err)
	}

	for _, r := range []app.Reply{
		{Method: app.MethodSend, ChatID: 77, Text: "✅ Tercatat", Buttons: [][]app.Button{{{Text: "Batalkan", Data: "batal:1"}}}},
		{Method: app.MethodEdit, ChatID: 77, MessageID: 5, Text: "↩️ Dibatalkan"},
		{Method: app.MethodAnswer, ChatID: 77, CallbackID: "cb1"},
	} {
		if _, err := c.Send(ctx, r); err != nil {
			t.Fatalf("%s: %v", r.Method, err)
		}
	}
	if id, err := c.Send(ctx, app.Reply{Method: app.MethodSend, ChatID: 77, Text: "x"}); err != nil || id == 0 {
		t.Fatalf("sendMessage returns its message_id: %d %v", id, err)
	}
	sent := f.SentTo(0)[:3] // answerCallbackQuery has no chat_id
	if len(sent) != 3 || sent[0].Text != "✅ Tercatat" || !strings.Contains(string(sent[0].ReplyMarkup), `"callback_data":"batal:1"`) ||
		sent[1].MessageID != 5 || sent[2].Method != app.MethodAnswer {
		t.Fatalf("sent %+v", sent)
	}
	var se *app.SendError
	if _, err := c.Send(ctx, app.Reply{Method: "sendPhoto"}); !errors.As(err, &se) || !se.Permanent {
		t.Fatalf("unknown method: %v", err)
	}
}

// ADR-0026 rule 4: errors tell the outbox what to do; the token never leaks.
func TestClient_Errors(t *testing.T) {
	ctx := context.Background()
	f, c := fake(t)
	reply := app.Reply{Method: app.MethodSend, ChatID: 1, Text: "x"}
	var se *app.SendError

	f.Fail(app.MethodSend, http.StatusTooManyRequests, 7, 1)
	if _, err := c.Send(ctx, reply); !errors.As(err, &se) || se.Permanent || se.RetryAfter != 7*time.Second {
		t.Fatalf("429: %v", err)
	}
	f.Fail(app.MethodSend, http.StatusForbidden, 0, 1)
	if _, err := c.Send(ctx, reply); !errors.As(err, &se) || !se.Permanent {
		t.Fatalf("403: %v", err)
	}
	f.Fail(app.MethodSend, http.StatusBadGateway, 0, 1)
	if _, err := c.Send(ctx, reply); !errors.As(err, &se) || se.Permanent || se.RetryAfter != 0 {
		t.Fatalf("502: %v", err)
	}
	f.Fail("getUpdates", http.StatusUnauthorized, 0, 1)
	if _, err := c.GetUpdates(ctx, 0, time.Second); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("401: %v", err)
	}
	var ae *APIError
	if _, err := c.GetUpdates(ctx, 0, time.Second); err != nil {
		t.Fatal(err)
	}
	f.Fail("getMe", http.StatusInternalServerError, 0, 1)
	if _, err := c.GetMe(ctx); !errors.As(err, &ae) || ae.Code != 500 || !strings.Contains(ae.Error(), "telegram getMe: 500") {
		t.Fatalf("500: %v", err)
	}

	// a network error carries no URL, so no token (SRS-CHN-011)
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	down := NewClient(srv.URL, token)
	_, err := down.Send(ctx, reply)
	if err == nil || strings.Contains(err.Error(), token) || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("network error leaks the token or is nil: %v", err)
	}
	junk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }))
	defer junk.Close()
	if _, err := NewClient(junk.URL, token).GetMe(ctx); !errors.As(err, &ae) || ae.Description != "unreadable response" {
		t.Fatalf("junk: %v", err)
	}
	if _, err := NewClient("http://bad host", token).GetMe(ctx); err == nil || strings.Contains(err.Error(), token) {
		t.Fatalf("bad base: %v", err)
	}
}

// Updates map to capture's channel-neutral input (ADR-0026 rule 1).
func TestIncoming(t *testing.T) {
	parse := func(raw string) Update {
		var u Update
		if err := json.Unmarshal([]byte(raw), &u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	in := Incoming(parse(`{"update_id":5,"message":{"message_id":3,"from":{"id":77},"chat":{"id":77,"type":"private"},"date":1764633600,"text":"teh 10k"}}`))
	if in.UpdateID != 5 || in.ChatID != 77 || !in.Private || in.FromID != 77 || in.Text != "teh 10k" || in.Media || in.SentAt.Year() != 2025 {
		t.Fatalf("message %+v", in)
	}
	in = Incoming(parse(`{"update_id":6,"message":{"message_id":4,"from":{"id":77},"chat":{"id":-100,"type":"group"},"date":1,"photo":[{"file_id":"x"}]}}`))
	if in.Private || !in.Media || in.ChatID != -100 {
		t.Fatalf("group photo %+v", in)
	}
	in = Incoming(parse(`{"update_id":7,"callback_query":{"id":"cb","from":{"id":77},"data":"batal:x","message":{"message_id":9,"chat":{"id":77,"type":"private"},"date":1}}}`))
	if in.CallbackID != "cb" || in.CallbackRef != "batal:x" || in.MessageID != 9 || in.ChatID != 77 || !in.Private {
		t.Fatalf("callback %+v", in)
	}
	if in = Incoming(parse(`{"update_id":8}`)); in.ChatID != 0 || in.UpdateID != 8 {
		t.Fatalf("other kind %+v", in)
	}
}

// SRS-PHO-006: the size closest to 1600 px within 1 MiB.
func TestPickPhoto(t *testing.T) {
	sizes := []PhotoSize{
		{FileID: "s", Width: 90, Height: 160, FileSize: 2000},
		{FileID: "m", Width: 720, Height: 1280, FileSize: 90000},
		{FileID: "l", Width: 1080, Height: 1920, FileSize: 400000},
		{FileID: "xl", Width: 2160, Height: 3840, FileSize: 2 << 20},
	}
	if p, _ := PickPhoto(sizes); p.FileID != "l" { // 1920 is 320 from 1600, 1280 is 320 too: the larger
		t.Fatalf("got %s", p.FileID)
	}
	sizes[2].FileSize = 3 << 20
	if p, _ := PickPhoto(sizes); p.FileID != "m" {
		t.Fatalf("over 1 MiB: got %s", p.FileID)
	}
	if p, _ := PickPhoto([]PhotoSize{{FileID: "a", Width: 4000, FileSize: 5 << 20}, {FileID: "b", Width: 3000, FileSize: 4 << 20}}); p.FileID != "b" {
		t.Fatalf("all too large: got %s", p.FileID)
	}
	if _, ok := PickPhoto(nil); ok {
		t.Fatal("no sizes")
	}
}

// The download never puts the token in an error (ADR-0026).
func TestClient_PhotoKeepsTokenOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			_, _ = w.Write([]byte(`{"ok":true,"result":{"file_path":"photos/a.jpg"}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	_, _, err := NewClient(srv.URL, "SECRET123").Photo(context.Background(), "a")
	if err == nil || strings.Contains(err.Error(), "SECRET123") {
		t.Fatalf("err %v", err)
	}
	srv.Close()
	_, _, err = NewClient(srv.URL, "SECRET123").Photo(context.Background(), "a")
	if err == nil || strings.Contains(err.Error(), "SECRET123") {
		t.Fatalf("closed: %v", err)
	}
}
