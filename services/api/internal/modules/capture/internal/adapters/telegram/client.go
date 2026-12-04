// Package telegram is the Telegram channel adapter of ADR-0026: a small Bot API client
// on net/http and encoding/json (no third-party library), the long poller, and the
// mapping between Telegram updates and capture's channel-neutral chat input. The bot
// token is never logged and never part of an error returned upward.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/app"
)

// Client calls the Bot API methods capture needs.
type Client struct {
	base  string // TELEGRAM_API_BASE
	token string
	http  *http.Client
}

// NewClient returns a client; base has no trailing slash.
func NewClient(base, token string) *Client {
	return &Client{base: base, token: token, http: &http.Client{Timeout: 70 * time.Second}}
}

// APIError is an unsuccessful Bot API response.
type APIError struct {
	Method      string
	Code        int
	Description string
	RetryAfter  time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("telegram %s: %d %s", e.Method, e.Code, e.Description)
}

// ErrUnauthorized is a rejected token (401): polling stops (ADR-0026 rule 3).
var ErrUnauthorized = errors.New("telegram: bot token rejected")

type envelope struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	ErrorCode   int             `json:"error_code"`
	Description string          `json:"description"`
	Parameters  *struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

// call posts a JSON body to method and decodes the result into out.
func (c *Client) call(ctx context.Context, method string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/bot"+c.token+"/"+method, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("telegram %s: bad request", method) // never wrap: the URL holds the token
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // drop the URL, which holds the token
		}
		return fmt.Errorf("telegram %s: %w", method, err)
	}
	defer func() { _ = res.Body.Close() }()
	var env envelope
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&env); err != nil {
		return &APIError{Method: method, Code: res.StatusCode, Description: "unreadable response"}
	}
	if !env.OK {
		e := &APIError{Method: method, Code: env.ErrorCode, Description: env.Description}
		if e.Code == 0 {
			e.Code = res.StatusCode
		}
		if env.Parameters != nil && env.Parameters.RetryAfter > 0 {
			e.RetryAfter = time.Duration(env.Parameters.RetryAfter) * time.Second
		}
		if e.Code == http.StatusUnauthorized {
			return fmt.Errorf("%w (%s)", ErrUnauthorized, method)
		}
		return e
	}
	if out != nil {
		return json.Unmarshal(env.Result, out)
	}
	return nil
}

// User is a Telegram user or bot.
type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

// Chat is the chat a message belongs to.
type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"` // private, group, supergroup, channel
}

// Message is the part of a Telegram message capture reads. Media fields are only
// checked for presence (SRS-CHT-008).
type Message struct {
	MessageID int64           `json:"message_id"`
	From      *User           `json:"from"`
	Chat      Chat            `json:"chat"`
	Date      int64           `json:"date"`
	Text      string          `json:"text"`
	Photo     json.RawMessage `json:"photo,omitempty"`
	Document  json.RawMessage `json:"document,omitempty"`
	Voice     json.RawMessage `json:"voice,omitempty"`
	Audio     json.RawMessage `json:"audio,omitempty"`
	Video     json.RawMessage `json:"video,omitempty"`
	Sticker   json.RawMessage `json:"sticker,omitempty"`
	// ReplyTo is the message this one answers (BR-025 target).
	ReplyTo *Message `json:"reply_to_message,omitempty"`
}

// CallbackQuery is a button press.
type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

// Update is one item of getUpdates.
type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message,omitempty"`
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
}

// GetMe returns the bot (its username builds the t.me link, SRS-CHN-003).
func (c *Client) GetMe(ctx context.Context) (User, error) {
	var u User
	err := c.call(ctx, "getMe", struct{}{}, &u)
	return u, err
}

// GetUpdates long-polls for updates from offset (ADR-0026 rule 3).
func (c *Client) GetUpdates(ctx context.Context, offset int64, timeout time.Duration) ([]Update, error) {
	var out []Update
	err := c.call(ctx, "getUpdates", map[string]any{
		"offset": offset, "timeout": int(timeout.Seconds()), "allowed_updates": []string{"message", "callback_query"},
	}, &out)
	return out, err
}

type inlineButton struct {
	Text string `json:"text"`
	Data string `json:"callback_data"`
}

func markup(rows [][]app.Button) any {
	if len(rows) == 0 {
		return nil
	}
	out := make([][]inlineButton, len(rows))
	for i, r := range rows {
		for _, b := range r {
			out[i] = append(out[i], inlineButton{Text: b.Text, Data: b.Data})
		}
	}
	return map[string]any{"inline_keyboard": out}
}

// Send implements app.ChatChannel: one Bot API call per reply. Errors are app.SendError
// so the outbox knows whether to retry (ADR-0026 rule 4).
func (c *Client) Send(ctx context.Context, r app.Reply) (int64, error) {
	var body map[string]any
	switch r.Method {
	case app.MethodSend:
		body = map[string]any{"chat_id": r.ChatID, "text": r.Text}
	case app.MethodEdit:
		body = map[string]any{"chat_id": r.ChatID, "message_id": r.MessageID, "text": r.Text}
	case app.MethodAnswer:
		body = map[string]any{"callback_query_id": r.CallbackID}
		if r.Text != "" {
			body["text"] = r.Text
		}
	default:
		return 0, &app.SendError{Permanent: true, Err: fmt.Errorf("telegram: unknown method %q", r.Method)}
	}
	if m := markup(r.Buttons); m != nil {
		body["reply_markup"] = m
	}
	var sent struct {
		MessageID int64 `json:"message_id"`
	}
	var out any
	if r.Method == app.MethodSend {
		out = &sent // editMessageText may answer true; answerCallbackQuery does
	}
	err := c.call(ctx, r.Method, body, out)
	if err == nil {
		return sent.MessageID, nil
	}
	var ae *APIError
	switch {
	case errors.As(err, &ae) && ae.Code == http.StatusTooManyRequests:
		return 0, &app.SendError{RetryAfter: ae.RetryAfter, Err: err}
	case errors.As(err, &ae) && (ae.Code == http.StatusBadRequest || ae.Code == http.StatusForbidden):
		return 0, &app.SendError{Permanent: true, Err: err} // chat gone, bot blocked, message too old
	default:
		return 0, &app.SendError{Err: err}
	}
}

// Incoming maps an update to capture's chat input. An update kind capture does not
// handle has no chat; it is still logged so its offset advances.
func Incoming(u Update) app.Incoming {
	in := app.Incoming{UpdateID: u.UpdateID}
	switch {
	case u.Message != nil:
		m := u.Message
		in.ChatID, in.Private, in.MessageID, in.Text = m.Chat.ID, m.Chat.Type == "private", m.MessageID, m.Text
		in.SentAt = time.Unix(m.Date, 0).UTC()
		if m.From != nil {
			in.FromID, in.FromName, in.FromHandle = m.From.ID, m.From.FirstName, m.From.Username
		}
		if m.ReplyTo != nil {
			in.ReplyTo = m.ReplyTo.MessageID
		}
		if len(m.Document) > 0 {
			var doc struct {
				FileName string `json:"file_name"`
				MimeType string `json:"mime_type"`
			}
			_ = json.Unmarshal(m.Document, &doc)
			in.FileName, in.FileType = doc.FileName, doc.MimeType
		}
		in.Media = len(m.Photo) > 0 || len(m.Document) > 0 || len(m.Voice) > 0 || len(m.Audio) > 0 || len(m.Video) > 0 || len(m.Sticker) > 0
	case u.CallbackQuery != nil:
		q := u.CallbackQuery
		in.CallbackID, in.CallbackRef, in.FromID, in.FromName, in.FromHandle = q.ID, q.Data, q.From.ID, q.From.FirstName, q.From.Username
		if q.Message != nil {
			in.ChatID, in.Private, in.MessageID = q.Message.Chat.ID, q.Message.Chat.Type == "private", q.Message.MessageID
		}
	}
	return in
}
