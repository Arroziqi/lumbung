package smtp

import (
	"bufio"
	"bytes"
	"context"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/modules/notification/internal/domain"
)

func TestNew_Validation(t *testing.T) {
	t.Parallel()
	for _, u := range []string{"http://x:25", "smtp://:25", "smtp://host", "::"} {
		if _, err := New(u, "a@b.co"); err == nil {
			t.Errorf("New(%q) must fail", u)
		}
	}
	if _, err := New("smtp://localhost:1025", ""); err == nil {
		t.Error("MAIL_FROM must be required")
	}
	m, err := New("smtp://u%40gmail.com:pw@smtp.gmail.com:587", "u@gmail.com")
	if err != nil || m.auth == nil || m.addr != "smtp.gmail.com:587" {
		t.Fatalf("New = %+v, %v", m, err)
	}
}

// fakeSMTP accepts one message and returns its DATA.
func fakeSMTP(t *testing.T) (addr string, data chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	data = make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		w := func(s string) { _, _ = c.Write([]byte(s + "\r\n")) }
		w("220 fake")
		var buf bytes.Buffer
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					data <- buf.String()
					w("250 ok")
					continue
				}
				buf.WriteString(line)
				continue
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				w("250 fake")
			case cmd == "DATA":
				inData = true
				w("354 go")
			case cmd == "QUIT":
				w("221 bye")
				return
			default:
				w("250 ok")
			}
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return ln.Addr().String(), data
}

func TestSend_PlainTextUTF8(t *testing.T) {
	t.Parallel()
	addr, data := fakeSMTP(t)
	m, err := New("smtp://"+addr, "lumbung@mail.test")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(context.Background(), domain.Message{To: "ani@mail.com", Subject: "Atur ulang kata sandi", Body: "Halo Ani\nTautan: x"}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	got := <-data
	for _, want := range []string{"To: ani@mail.com", "Content-Type: text/plain; charset=utf-8", "Halo Ani\r\nTautan: x"} {
		if !strings.Contains(got, want) {
			t.Errorf("message misses %q:\n%s", want, got)
		}
	}
}

// SRS-NTF-001..003: SMTP errors never carry the message body (the link).
func TestSend_ErrorHidesContent(t *testing.T) {
	t.Parallel()
	m, _ := New("smtp://127.0.0.1:1", "a@b.co")
	err := m.Send(context.Background(), domain.Message{To: "a@b.co", Body: "secret-link"})
	if err == nil || strings.Contains(err.Error(), "secret-link") {
		t.Fatalf("err = %v", err)
	}
}

func TestDisabled_LogsWithoutBody(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	d := Disabled{Log: slog.New(slog.NewTextHandler(&buf, nil))}
	_ = d.Send(context.Background(), domain.Message{To: "a@b.co", Subject: "S", Body: "secret-link"})
	if strings.Contains(buf.String(), "secret-link") || strings.Contains(buf.String(), "a@b.co") || !strings.Contains(buf.String(), "SMTP_URL") {
		t.Fatalf("log = %s", buf.String())
	}
}

// A server that accepts the connection but never answers must not hold the caller
// beyond the context deadline (invitation email is sent during the request).
func TestSend_HonoursDeadline(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err == nil {
			t.Cleanup(func() { _ = c.Close() }) // silent: no 220 greeting
		}
	}()
	m, _ := New("smtp://"+ln.Addr().String(), "a@b.co")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = m.Send(ctx, domain.Message{To: "a@b.co", Body: "x"})
	if err == nil || time.Since(start) > 2*time.Second {
		t.Fatalf("Send = %v after %v; want an error near the deadline", err, time.Since(start))
	}
}
