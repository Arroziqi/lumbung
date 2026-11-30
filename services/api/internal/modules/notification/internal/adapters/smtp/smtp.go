// Package smtp sends email over SMTP (STARTTLS when the server offers it). SMTP_URL:
// smtp://[user:password@]host:port — e.g. smtp://localhost:1025 (Mailpit) or
// smtp://you%40gmail.com:app-password@smtp.gmail.com:587 (ADR-0013).
package smtp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"lumbung/services/api/internal/modules/notification/internal/domain"
)

// Mailer sends through one SMTP server.
type Mailer struct {
	addr, host string
	auth       smtp.Auth
	from       string
}

// New parses SMTP_URL. from is the MAIL_FROM address.
func New(rawURL, from string) (*Mailer, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "smtp" || u.Hostname() == "" || u.Port() == "" {
		return nil, errors.New("SMTP_URL must look like smtp://[user:password@]host:port")
	}
	if from == "" {
		return nil, errors.New("MAIL_FROM is required when SMTP_URL is set")
	}
	m := &Mailer{addr: u.Host, host: u.Hostname(), from: from}
	if u.User != nil {
		pw, _ := u.User.Password()
		m.auth = smtp.PlainAuth("", u.User.Username(), pw, m.host)
	}
	return m, nil
}

// Send delivers m as text/plain UTF-8. The connection honours ctx's deadline, so a slow
// or silent server cannot hold the caller longer than it allows.
func (s *Mailer) Send(ctx context.Context, m domain.Message) error {
	var b strings.Builder
	fmt.Fprintf(&b, "From: Lumbung <%s>\r\n", s.from)
	fmt.Fprintf(&b, "To: %s\r\n", m.To)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", m.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(m.Body, "\n", "\r\n"))
	if err := s.send(ctx, m.To, []byte(b.String())); err != nil {
		var ne net.Error
		if errors.As(err, &ne) || errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("smtp %s: network error", s.addr)
		}
		return fmt.Errorf("smtp %s: send failed", s.addr) // no message content in errors
	}
	return nil
}

// send is smtp.SendMail with a context: dial with ctx, and a connection deadline from it.
func (s *Mailer) send(ctx context.Context, to string, msg []byte) error {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return err
	}
	if dl, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(dl); err != nil {
			_ = conn.Close()
			return err
		}
	}
	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = c.Close() }()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.auth != nil {
		if ok, _ := c.Extension("AUTH"); ok {
			if err := c.Auth(s.auth); err != nil {
				return err
			}
		}
	}
	if err := c.Mail(s.from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// Disabled is used when SMTP_URL is empty: it logs that no email was sent, without the
// recipient's full address or the message body.
type Disabled struct{ Log *slog.Logger }

// Send logs and drops the message.
func (d Disabled) Send(_ context.Context, m domain.Message) error {
	d.Log.Warn("email not sent: SMTP_URL is not set", "subject", m.Subject)
	return nil
}
