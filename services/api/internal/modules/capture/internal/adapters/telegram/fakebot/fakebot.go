// Package fakebot is a fake Telegram Bot API for tests and E2E (ADR-0020 amendment,
// ADR-0026): it is served inside the API only with APP_ENV=test and TELEGRAM_FAKE=true,
// and the bot is pointed at it. Tests and Playwright inject updates and read what the
// bot sent through its control endpoints. No test ever calls Telegram.
//
// Bot API (as Telegram): POST /bot<token>/<method> for getMe, getUpdates, sendMessage,
// editMessageText, answerCallbackQuery, setMyCommands, getFile; GET
// /file/bot<token>/photos/<name>.jpg downloads a photo (a tiny JPEG; the name keys the fake
// OCR's fixture, ADR-0035; the name "huge" is over 1 MiB).
// Control: POST /updates (a message or button press, returns its update_id), GET /sent
// (?chat_id=), POST /fail (make the next calls of a method fail), POST /reset, POST /recap
// (?chat_id=: run the weekly recap job now for that Telegram user).
package fakebot

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

// Username is the fake bot's username (t.me links in E2E).
const Username = "lumbung_test_bot"

// MaxWait caps a getUpdates long poll, so tests and shutdown stay quick.
const MaxWait = time.Second

// Sent is one call the bot made.
type Sent struct {
	Method      string          `json:"method"`
	ChatID      int64           `json:"chat_id"`
	MessageID   int64           `json:"message_id"`
	Text        string          `json:"text"`
	ReplyMarkup json.RawMessage `json:"reply_markup,omitempty"`
	CallbackID  string          `json:"callback_query_id,omitempty"`
}

type failure struct {
	Status     int
	RetryAfter int
}

// Server holds the fake's state.
type Server struct {
	mu       sync.Mutex
	updates  []json.RawMessage // with their ids, in order
	ids      []int64
	nextID   int64
	nextMsg  int64
	sent     []Sent
	failures map[string][]failure
	signal   chan struct{}
	now      func() time.Time
	onRecap  func(ctx context.Context, chatID int64) (int, error)
	files    map[string][]byte // photos/<name>.jpg served as these bytes (SetFile)
}

// New returns an empty fake; now stamps injected messages. Update IDs start at the wall
// clock in milliseconds, so they keep growing across API restarts as Telegram's do: a
// database that outlives the process (the E2E database) never holds a higher one.
func New(now func() time.Time) *Server {
	return &Server{nextID: time.Now().UnixMilli(), nextMsg: 1, failures: map[string][]failure{}, signal: make(chan struct{}), now: now}
}

// Handler serves the Bot API and the control endpoints.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Post("/{bot}/{method}", s.bot)
	r.Get("/file/{bot}/photos/{name}", s.file)
	r.Post("/updates", s.inject)
	r.Get("/sent", s.listSent)
	r.Post("/fail", s.fail)
	r.Post("/reset", s.reset)
	r.Post("/recap", s.recap)
	return r
}

// OnRecap sets what POST /recap?chat_id= runs: the weekly recap job once for that
// Telegram user, at the API's clock (E2E-15), and the reply delivery after it.
func (s *Server) OnRecap(run func(ctx context.Context, chatID int64) (int, error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onRecap = run
}

func (s *Server) recap(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	run := s.onRecap
	s.mu.Unlock()
	chatID, _ := strconv.ParseInt(r.URL.Query().Get("chat_id"), 10, 64)
	if run == nil || chatID == 0 {
		writeErr(w, http.StatusNotFound, "recap not configured or chat_id missing", 0)
		return
	}
	n, err := run(r.Context(), chatID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error(), 0)
		return
	}
	writeOK(w, map[string]int{"queued": n})
}

func writeOK(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
}

func writeErr(w http.ResponseWriter, status int, desc string, retryAfter int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	body := map[string]any{"ok": false, "error_code": status, "description": desc}
	if retryAfter > 0 {
		body["parameters"] = map[string]int{"retry_after": retryAfter}
	}
	_ = json.NewEncoder(w).Encode(body)
}

func (s *Server) bot(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(chi.URLParam(r, "bot"), "bot") {
		writeErr(w, http.StatusNotFound, "Not Found", 0)
		return
	}
	method := chi.URLParam(r, "method")
	var body map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "Bad Request: invalid JSON", 0)
		return
	}
	s.mu.Lock()
	if f := s.failures[method]; len(f) > 0 {
		s.failures[method] = f[1:]
		s.mu.Unlock()
		writeErr(w, f[0].Status, http.StatusText(f[0].Status), f[0].RetryAfter)
		return
	}
	s.mu.Unlock()
	switch method {
	case "getMe":
		writeOK(w, map[string]any{"id": 1, "is_bot": true, "first_name": "Lumbung", "username": Username})
	case "getUpdates":
		s.getUpdates(w, r, body)
	case "sendMessage", "editMessageText", "answerCallbackQuery":
		s.record(w, method, body)
	case "setMyCommands":
		writeOK(w, true)
	case "getFile":
		var id string
		_ = json.Unmarshal(body["file_id"], &id)
		if id == "" || strings.ContainsAny(id, "/\\") {
			writeErr(w, http.StatusBadRequest, "Bad Request: invalid file_id", 0)
			return
		}
		writeOK(w, map[string]any{"file_id": id, "file_path": "photos/" + id + ".jpg"})
	default:
		writeErr(w, http.StatusNotFound, "Not Found: method not found", 0)
	}
}

func num(raw json.RawMessage) int64 {
	n, _ := strconv.ParseInt(strings.Trim(string(raw), `"`), 10, 64)
	return n
}

func (s *Server) getUpdates(w http.ResponseWriter, r *http.Request, body map[string]json.RawMessage) {
	offset := num(body["offset"])
	wait := min(time.Duration(num(body["timeout"]))*time.Second, MaxWait)
	deadline := time.Now().Add(wait)
	for {
		s.mu.Lock()
		// Telegram forgets updates below the offset: they are confirmed.
		var out []json.RawMessage
		keepU, keepI := s.updates[:0], s.ids[:0]
		for i, id := range s.ids {
			if id < offset {
				continue
			}
			keepU, keepI = append(keepU, s.updates[i]), append(keepI, id)
			out = append(out, s.updates[i])
		}
		s.updates, s.ids = keepU, keepI
		signal := s.signal
		s.mu.Unlock()
		left := time.Until(deadline)
		if len(out) > 0 || left <= 0 {
			if out == nil {
				out = []json.RawMessage{}
			}
			writeOK(w, out)
			return
		}
		select {
		case <-signal:
		case <-time.After(left):
		case <-r.Context().Done():
			return
		}
	}
}

func (s *Server) record(w http.ResponseWriter, method string, body map[string]json.RawMessage) {
	var text string
	_ = json.Unmarshal(body["text"], &text)
	var cb string
	_ = json.Unmarshal(body["callback_query_id"], &cb)
	x := Sent{Method: method, ChatID: num(body["chat_id"]), MessageID: num(body["message_id"]), Text: text, ReplyMarkup: body["reply_markup"], CallbackID: cb}
	s.mu.Lock()
	if method == "sendMessage" {
		s.nextMsg++
		x.MessageID = s.nextMsg
	}
	s.sent = append(s.sent, x)
	s.mu.Unlock()
	if method == "answerCallbackQuery" {
		writeOK(w, true)
		return
	}
	writeOK(w, map[string]any{"message_id": x.MessageID, "chat": map[string]any{"id": x.ChatID, "type": "private"}, "date": s.now().Unix(), "text": text})
}

// jpeg is the start of a JPEG file: enough for the image type check (SRS-PHO-001).
var jpeg = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F', 0}

func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(chi.URLParam(r, "bot"), "bot") {
		http.NotFound(w, r)
		return
	}
	name := chi.URLParam(r, "name")
	s.mu.Lock()
	body, ok := s.files[strings.TrimSuffix(name, ".jpg")]
	s.mu.Unlock()
	if !ok {
		body = jpeg
	}
	if name == "huge.jpg" {
		body = append(append([]byte{}, jpeg...), make([]byte, 1<<20)...)
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(body)
}

// SetFile makes the photo named name download as data (a real image, for a check with
// the real OCR service).
func (s *Server) SetFile(name string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.files == nil {
		s.files = map[string][]byte{}
	}
	s.files[name] = data
}

// Inject is the body of POST /updates: a text message (chat_type defaults to private,
// chat_id to from_id) or, with callback_data, a press of a button on message_id;
// reply_to makes the message a reply.
type Inject struct {
	FromID   int64  `json:"from_id"`
	ChatID   int64  `json:"chat_id"`
	ChatType string `json:"chat_type"`
	Text     string `json:"text"`
	Photo    bool   `json:"photo"`
	// PhotoName sends a photo whose file is named so (photos/<name>.jpg: the fake OCR
	// reads fixtures/<name>.txt), with Text as its caption (SRS-PHO-006).
	PhotoName string `json:"photo_name"`
	// Document sends a file with this name (SRS-CHT-008).
	Document     string `json:"document"`
	CallbackData string `json:"callback_data"`
	MessageID    int64  `json:"message_id"`
	FirstName    string `json:"first_name"`
	Username     string `json:"username"`
	// ReplyTo makes the message a reply to that message of the chat (BR-025 targets).
	ReplyTo int64 `json:"reply_to"`
	// Date is when the message was sent (Unix seconds; 0 = now), for messages that
	// waited while the API was off (AC-028-9).
	Date int64 `json:"date"`
}

// Push queues an update and returns its update_id.
func (s *Server) Push(in Inject) int64 {
	if in.ChatID == 0 {
		in.ChatID = in.FromID
	}
	if in.ChatType == "" {
		in.ChatType = "private"
	}
	if in.FirstName == "" {
		in.FirstName = "Tester"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	s.nextMsg++
	from := map[string]any{"id": in.FromID, "is_bot": false, "first_name": in.FirstName, "username": in.Username}
	date := in.Date
	if date == 0 {
		date = s.now().Unix()
	}
	msg := map[string]any{"message_id": s.nextMsg, "from": from, "chat": map[string]any{"id": in.ChatID, "type": in.ChatType}, "date": date}
	u := map[string]any{"update_id": s.nextID}
	switch {
	case in.CallbackData != "":
		msg["message_id"] = in.MessageID
		u["callback_query"] = map[string]any{"id": "cb" + strconv.FormatInt(s.nextID, 10), "from": from, "message": msg, "data": in.CallbackData}
	case in.Photo || in.PhotoName != "":
		name := in.PhotoName
		if name == "" {
			name = "f"
		}
		// three sizes as Telegram sends them; the 1280 px one is the one to read
		msg["photo"] = []map[string]any{
			{"file_id": name + "-s", "width": 90, "height": 160, "file_size": 2000},
			{"file_id": name, "width": 720, "height": 1280, "file_size": 90000},
			{"file_id": name + "-xl", "width": 2160, "height": 3840, "file_size": 2 << 20},
		}
		if in.Text != "" {
			msg["caption"] = in.Text
		}
		u["message"] = msg
	case in.Document != "":
		msg["document"] = map[string]any{"file_id": "d", "file_name": in.Document}
		u["message"] = msg
	default:
		msg["text"] = in.Text
		if in.ReplyTo != 0 {
			msg["reply_to_message"] = map[string]any{"message_id": in.ReplyTo, "chat": map[string]any{"id": in.ChatID, "type": in.ChatType}, "date": s.now().Unix()}
		}
		u["message"] = msg
	}
	raw, _ := json.Marshal(u)
	s.updates = append(s.updates, raw)
	s.ids = append(s.ids, s.nextID)
	close(s.signal)
	s.signal = make(chan struct{})
	return s.nextID
}

// Redeliver queues an update again with the same update_id (a lost acknowledgement).
func (s *Server) Redeliver(raw json.RawMessage, id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.updates = append(s.updates, raw)
	s.ids = append(s.ids, id)
	close(s.signal)
	s.signal = make(chan struct{})
}

// SentTo lists the calls the bot made to chatID (0 = all), in order.
func (s *Server) SentTo(chatID int64) []Sent {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Sent
	for _, x := range s.sent {
		if chatID == 0 || x.ChatID == chatID {
			out = append(out, x)
		}
	}
	return out
}

// Fail makes the next `times` calls of method fail with status (and retry_after).
func (s *Server) Fail(method string, status, retryAfter, times int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for range times {
		s.failures[method] = append(s.failures[method], failure{Status: status, RetryAfter: retryAfter})
	}
}

func (s *Server) inject(w http.ResponseWriter, r *http.Request) {
	var in Inject
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil || (in.FromID == 0 && in.ChatID == 0) {
		writeErr(w, http.StatusBadRequest, "from_id or chat_id required", 0)
		return
	}
	writeOK(w, map[string]int64{"update_id": s.Push(in)})
}

func (s *Server) listSent(w http.ResponseWriter, r *http.Request) {
	chatID, _ := strconv.ParseInt(r.URL.Query().Get("chat_id"), 10, 64)
	out := s.SentTo(chatID)
	if out == nil {
		out = []Sent{}
	}
	writeOK(w, out)
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Method     string `json:"method"`
		Status     int    `json:"status"`
		RetryAfter int    `json:"retry_after"`
		Times      int    `json:"times"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Method == "" || in.Status < 400 {
		writeErr(w, http.StatusBadRequest, "method and status ≥ 400 required", 0)
		return
	}
	s.Fail(in.Method, in.Status, in.RetryAfter, max(in.Times, 1))
	writeOK(w, true)
}

func (s *Server) reset(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	s.updates, s.ids, s.sent, s.failures = nil, nil, nil, map[string][]failure{}
	s.mu.Unlock()
	writeOK(w, true)
}
