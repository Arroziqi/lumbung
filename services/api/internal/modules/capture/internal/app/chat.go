package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/modules/capture/internal/domain/photo"
)

// Chat processing of ADR-0025 rule 5 and ADR-0026: one update → one transaction that
// logs the update (unique update_id, BR-024) and queues the replies in the outbox; the
// outbox is delivered after commit and retried by the job runner.

// Outbox delivery limits (ADR-0025 rule 5).
const (
	ReplyTTL       = 24 * time.Hour   // a reply not delivered within this is dropped
	ReplyBaseDelay = 5 * time.Second  // first retry; doubles per attempt
	ReplyMaxDelay  = 10 * time.Minute // retry delay cap
	ReplyBatch     = 50               // rows per delivery pass
)

// Incoming is a Telegram update in channel-neutral form (adapters/telegram maps it).
type Incoming struct {
	UpdateID    int64
	ChatID      int64
	Private     bool // a private chat; groups and channels are refused (SRS-CHN-007)
	MessageID   int64
	FromID      int64
	FromName    string // Telegram first name
	FromHandle  string // Telegram username, without @
	Text        string
	Media       bool   // photo, voice, sticker, document… (SRS-CHT-008)
	FileName    string // a document's file name and MIME type (CSV/XLSX → Impor)
	FileType    string
	CallbackID  string // a button press
	CallbackRef string // the button's data
	// ReplyTo is the message this one replies to (0 = none): a reply to a bot message
	// targets what that message is about (BR-025).
	ReplyTo int64
	SentAt  time.Time
	// PhotoID is the file of a photo message, already the size to read (SRS-PHO-006);
	// Caption is its caption. Both empty for other messages.
	PhotoID string
	Caption string
	// photo is what was read from the photo before the update's transaction.
	photo *photoRead
}

// photoRead is a photo's OCR text, or why it could not be read; it lives in memory for
// the update only (SRS-PHO-002).
type photoRead struct {
	text string
	err  error
}

// PhotoFiles downloads a chat photo (adapters/telegram: getFile and the file download):
// the image bytes, at most photo.MaxImageBytes+1, and a file name.
type PhotoFiles interface {
	Photo(ctx context.Context, fileID string) ([]byte, string, error)
}

// Update outcomes stored in the update log (SRS-CHT-010).
const (
	OutcomeUnlinked       = "unlinked"
	OutcomePrivateOnly    = "private_only"
	OutcomeIgnored        = "ignored"
	OutcomeLinked         = "linked"
	OutcomeLinkInvalid    = "link_invalid"
	OutcomeLinkConflict   = "link_conflict"
	OutcomeLinkLimited    = "link_limited"
	OutcomeUnlinkedByUser = "unlinked_by_user"
	OutcomeNoHousehold    = "no_household"
	OutcomeReceived       = "received" // /start from a linked user
	// Chat recording (M9.4a).
	OutcomeRecorded      = "recorded"
	OutcomeDraft         = "draft"       // a draft with blocking issues was asked about
	OutcomeDraftFixed    = "draft_fixed" // a fix applied, issues remain
	OutcomeDiscarded     = "discarded"
	OutcomeExpired       = "expired"
	OutcomeCancelled     = "cancelled"
	OutcomeRefused       = "refused"
	OutcomeNotUnderstood = "not_understood"
	OutcomeFailed        = "failed" // the ledger refused the draft
	// M9.4b.
	OutcomeCorrected   = "corrected"
	OutcomeTooFast     = "too_fast"     // over the limit, answered once a minute
	OutcomeRateLimited = "rate_limited" // over the limit, not answered
	OutcomeMedia       = "media"
	OutcomeHelp        = "help"
	// M10.1.
	OutcomeAnswered = "answered"
	// M10.2a.
	OutcomeRecapOn  = "recap_on"
	OutcomeRecapOff = "recap_off"
	// M17.2: a photo with nothing read or an unreadable image; OCR off or failing.
	OutcomePhotoUnread      = "photo_unread"
	OutcomePhotoUnavailable = "photo_unavailable"
)

// ChatPerMinute is the message limit per Telegram user (SRS-CHT-011).
const ChatPerMinute = 30

// UpdateLog is one processed update (SRS-CHT-010). Text is kept only for a linked
// user's messages (removed after 30 days, M9.4b); never for unlinked senders, commands
// or groups (SRS-CHN-008).
type UpdateLog struct {
	UpdateID   int64
	ChatID     int64
	MessageID  int64
	FromID     int64
	ReceivedAt time.Time
	Text       *string
	Outcome    string
}

// Button is an inline button (Batalkan, Buang, quick fixes; S-20).
type Button struct{ Text, Data string }

// Reply methods of the Bot API (ADR-0026 rule 2).
const (
	MethodSend   = "sendMessage"
	MethodEdit   = "editMessageText"
	MethodAnswer = "answerCallbackQuery"
)

// Reply is one Bot API call queued in the outbox.
type Reply struct {
	Method     string
	ChatID     int64
	MessageID  int64 // edit target
	Text       string
	Buttons    [][]Button
	CallbackID string // answerCallbackQuery; Text is then the toast, if any
	// Subject is the draft or transaction the reply is about (zero = none), kept with
	// the outbox row so a reply to the sent message targets it (BR-025).
	Subject ids.ID `json:"-"`
}

// OutboxRow is a queued reply with its delivery state.
type OutboxRow struct {
	ID        ids.ID
	Reply     Reply
	Attempts  int
	CreatedAt time.Time
}

// ChatRepo stores the update log and the outbox (capture schema).
type ChatRepo interface {
	// LogUpdate inserts the row; false when update_id was already processed (BR-024).
	LogUpdate(ctx context.Context, row UpdateLog) (bool, error)
	// LastUpdateID is the highest processed update_id (0 when none).
	LastUpdateID(ctx context.Context) (int64, error)
	// RecentFrom counts a Telegram user's logged updates since a time, and how many of
	// them were answered "terlalu cepat" (SRS-CHT-011).
	RecentFrom(ctx context.Context, fromID int64, since time.Time) (total, warned int, err error)
	Enqueue(ctx context.Context, id ids.ID, updateID int64, r Reply, now time.Time) error
	// Due locks up to limit undelivered rows whose next attempt is due (SKIP LOCKED), oldest first.
	Due(ctx context.Context, now time.Time, limit int) ([]OutboxRow, error)
	// MarkSent marks a row sent with the message ID Telegram returned (0 = none).
	MarkSent(ctx context.Context, id ids.ID, now time.Time, messageID int64) error
	Retry(ctx context.Context, id ids.ID, attempts int, next time.Time, lastErr string) error
	MarkFailed(ctx context.Context, id ids.ID, now time.Time, lastErr string) error
}

// SendError classifies a failed Bot API call (adapters/telegram).
type SendError struct {
	RetryAfter time.Duration // 429: wait at least this long
	Permanent  bool          // 400/403: the call will never succeed (chat gone, bot blocked)
	Err        error
}

func (e *SendError) Error() string { return e.Err.Error() }
func (e *SendError) Unwrap() error { return e.Err }

// ChatChannel sends replies (ADR-0026 rule 1, implemented by adapters/telegram). It
// returns the ID of the message sendMessage created (0 for other methods).
type ChatChannel interface {
	Send(ctx context.Context, r Reply) (int64, error)
}

// HandleUpdate processes one update in one transaction (ADR-0025 rule 5): a repeat of
// an update_id is a no-op (SRS-CHT-009). Private chats only (SRS-CHN-007); `/start
// <code>` links and `/putus` unlinks (SRS-CHN-004..006); an unlinked sender gets the
// instructions (SRS-CHN-008); a linked user's household is resolved per message
// (SRS-CHN-009, D2-10).
type HandleUpdate struct {
	Repo       ChatRepo
	Links      LinkRepo
	Households Households
	Users      Users
	UoW        UnitOfWork
	Clock      Clock
	NewID      func() ids.ID
	// OnboardingURL is the web page that creates or joins a household.
	OnboardingURL string
	// Chat recording (M9.4a).
	State   ChatState
	History Histories
	Writer  ChatWriter
	// Questions (M10.1).
	Overview Overviews
	// Photos (M17.2): the download and the same reading as the web (ParsePhoto.Read).
	Files  PhotoFiles
	Photos ParsePhoto
}

// errRepeat marks an update processed before (SRS-CHT-009): its transaction rolls back.
var errRepeat = errors.New("capture: update already processed")

// Execute logs the update and queues its replies.
func (uc HandleUpdate) Execute(ctx context.Context, in Incoming) error {
	in.photo = uc.readPhoto(ctx, in)
	now := uc.Clock.Now()
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		row := UpdateLog{UpdateID: in.UpdateID, ChatID: in.ChatID, MessageID: in.MessageID, FromID: in.FromID, ReceivedAt: now}
		var replies []Reply
		switch {
		case in.ChatID == 0:
			row.Outcome = OutcomeIgnored // an update kind not asked for
		case !in.Private && in.CallbackID != "":
			row.Outcome = OutcomeIgnored
			replies = []Reply{{Method: MethodAnswer, ChatID: in.ChatID, CallbackID: in.CallbackID}}
		case !in.Private:
			row.Outcome = OutcomePrivateOnly
			replies = []Reply{{Method: MethodSend, ChatID: in.ChatID, Text: chat.PrivateOnly}}
		default:
			res, err := uc.limit(ctx, in, now)
			if err == nil && res.outcome == "" {
				res, err = uc.private(ctx, in, now)
			}
			if err != nil {
				return err
			}
			row.Outcome, replies = res.outcome, res.replies
			if res.keepText && in.Text != "" {
				t := in.Text
				row.Text = &t
			}
		}
		fresh, err := uc.Repo.LogUpdate(ctx, row)
		if err != nil {
			return err
		}
		if !fresh {
			return errRepeat // roll back whatever this repeat did (a link, an unlink)
		}
		for _, r := range replies {
			if err := uc.Repo.Enqueue(ctx, uc.NewID(), in.UpdateID, r, now); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errRepeat) {
		return nil
	}
	return err
}

// readPhoto downloads and reads a linked member's private photo before the update's
// transaction, so the slow OCR call (up to 10 s, SRS-PHO-004) holds no database
// transaction open. Nil for anything else; the chat then answers per its rules.
func (uc HandleUpdate) readPhoto(ctx context.Context, in Incoming) *photoRead {
	if in.PhotoID == "" || !in.Private || in.CallbackID != "" {
		return nil
	}
	if _, err := uc.Links.ByTelegram(ctx, in.FromID); err != nil {
		return nil // unlinked (answered with the instructions) or a read error (retried)
	}
	if uc.Photos.OCR == nil || uc.Files == nil {
		return &photoRead{err: apperr.Unavailable("ocr_unavailable", errors.New("OCR_URL not set"))}
	}
	image, name, err := uc.Files.Photo(ctx, in.PhotoID)
	if err != nil {
		return &photoRead{err: apperr.Unavailable("ocr_unavailable", err)}
	}
	caption := in.Caption
	if r := []rune(caption); len(r) > photo.MaxCaptionLen {
		caption = string(r[:photo.MaxCaptionLen])
	}
	text, err := uc.Photos.Read(ctx, image, name, caption)
	return &photoRead{text: text, err: err}
}

// limit applies SRS-CHT-011: past 30 updates a minute a Telegram user gets one
// "terlalu cepat" a minute and is otherwise ignored (a button press is still answered so
// the client stops waiting). An empty outcome lets the update through.
func (uc HandleUpdate) limit(ctx context.Context, in Incoming, now time.Time) (result, error) {
	total, warned, err := uc.Repo.RecentFrom(ctx, in.FromID, now.Add(-time.Minute))
	if err != nil || total < ChatPerMinute {
		return result{}, err
	}
	var replies []Reply
	if in.CallbackID != "" {
		replies = append(replies, Reply{Method: MethodAnswer, ChatID: in.ChatID, CallbackID: in.CallbackID})
	}
	if warned > 0 {
		return result{outcome: OutcomeRateLimited, replies: replies}, nil
	}
	return result{outcome: OutcomeTooFast, replies: append(replies, Reply{Method: MethodSend, ChatID: in.ChatID, Text: chat.TooFast})}, nil
}

// result is what one update produced: the logged outcome, the replies, and whether the
// message text is kept in the update log (a linked user's message, SRS-CHT-010).
type result struct {
	outcome  string
	replies  []Reply
	keepText bool
}

// private serves a private chat message or button press.
func (uc HandleUpdate) private(ctx context.Context, in Incoming, now time.Time) (result, error) {
	send := func(outcome, text string) (result, error) {
		r := result{outcome: outcome, replies: []Reply{{Method: MethodSend, ChatID: in.ChatID, Text: text}}}
		if in.CallbackID != "" {
			r.replies = append([]Reply{{Method: MethodAnswer, ChatID: in.ChatID, CallbackID: in.CallbackID}}, r.replies...)
		}
		return r, nil
	}
	cmd, arg := command(in.Text)
	if in.CallbackID != "" {
		cmd, arg = "", ""
	}
	link, err := uc.Links.ByTelegram(ctx, in.FromID)
	linked := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return result{}, err
	}
	switch {
	case cmd == "/start" && arg != "":
		outcome, text, err := uc.linkWith(ctx, in, arg, now)
		if err != nil {
			return result{}, err
		}
		return send(outcome, text)
	case cmd == "/putus" && linked:
		if err := uc.Links.DeleteByTelegram(ctx, in.FromID); err != nil {
			return result{}, err
		}
		return send(OutcomeUnlinkedByUser, chat.Unlinked)
	case !linked && in.CallbackID != "":
		return result{outcome: OutcomeIgnored, replies: []Reply{{Method: MethodAnswer, ChatID: in.ChatID, CallbackID: in.CallbackID}}}, nil
	case !linked:
		return send(OutcomeUnlinked, chat.NotLinked)
	case cmd == "/rekap":
		return uc.recapSwitch(ctx, link, arg, send)
	}
	name, err := uc.Users.Name(ctx, link.UserID)
	if err != nil {
		return result{}, err
	}
	h, ok, err := uc.Households.Primary(ctx, link.UserID)
	switch {
	case err != nil:
		return result{}, err
	case !ok:
		return send(OutcomeNoHousehold, chat.NoHousehold(name, uc.OnboardingURL))
	case cmd == "/start":
		return send(OutcomeReceived, chat.Welcome(h.Name, name))
	case cmd == "/bantuan" || cmd == "/help":
		return send(OutcomeHelp, chat.Help)
	}
	loc, err := time.LoadLocation(h.Timezone)
	if err != nil || h.Timezone == "" {
		loc = time.UTC
	}
	sent := in.SentAt
	if sent.IsZero() {
		sent = now
	}
	c := &convo{
		uc: uc, in: in, now: now, ref: calendar.Today(sent, loc),
		a: actor.Actor{UserID: link.UserID, HouseholdID: h.ID, Role: h.Role, Timezone: loc},
	}
	return c.serve(ctx)
}

// recapSwitch serves /rekap nyala|mati (SRS-RCP-004); /rekap alone explains it.
func (uc HandleUpdate) recapSwitch(ctx context.Context, link Link, arg string, send func(string, string) (result, error)) (result, error) {
	var on bool
	switch strings.ToLower(arg) {
	case "nyala", "on", "hidup":
		on = true
	case "mati", "off":
	default:
		return send(OutcomeHelp, chat.RecapStatus)
	}
	if err := uc.Links.SetRecap(ctx, link.UserID, on); err != nil {
		return result{}, err
	}
	if on {
		return send(OutcomeRecapOn, chat.RecapOn)
	}
	return send(OutcomeRecapOff, chat.RecapOff)
}

// linkWith links the sender with a code (SRS-CHN-004, 005; BR-028).
func (uc HandleUpdate) linkWith(ctx context.Context, in Incoming, code string, now time.Time) (string, string, error) {
	n, err := uc.Links.CountStartsSince(ctx, in.FromID, now.Add(-time.Hour))
	if err != nil {
		return "", "", err
	}
	if n >= LinkStartsPerHour {
		return OutcomeLinkLimited, chat.LinkLimited, nil
	}
	sum := codeSum(code)
	owner, err := uc.Links.PeekCode(ctx, sum, now)
	if errors.Is(err, ErrNotFound) {
		return OutcomeLinkInvalid, chat.LinkInvalid, nil
	}
	if err != nil {
		return "", "", err
	}
	if other, err := uc.Links.ByTelegram(ctx, in.FromID); err == nil && other.UserID != owner {
		return OutcomeLinkConflict, chat.LinkConflict, nil // the code stays usable
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return "", "", err
	}
	if _, err := uc.Links.UseCode(ctx, sum, now); errors.Is(err, ErrNotFound) {
		return OutcomeLinkInvalid, chat.LinkInvalid, nil // used by a concurrent /start
	} else if err != nil {
		return "", "", err
	}
	if err := uc.Links.Save(ctx, Link{UserID: owner, TelegramUserID: in.FromID, Name: in.FromName, Username: in.FromHandle, LinkedAt: now}); err != nil {
		return "", "", err
	}
	name, err := uc.Users.Name(ctx, owner)
	if err != nil {
		return "", "", err
	}
	h, ok, err := uc.Households.Primary(ctx, owner)
	switch {
	case err != nil:
		return "", "", err
	case !ok:
		return OutcomeLinked, chat.NoHousehold(name, uc.OnboardingURL), nil
	}
	return OutcomeLinked, chat.Linked(h.Name, name), nil
}

// DeliverReplies sends due outbox rows (after each processed batch and every 5 s from
// the job runner, ADR-0027). Rows are locked while sent, so two deliverers never send
// one row twice; a crash between sending and marking can repeat a reply (at least once).
type DeliverReplies struct {
	Repo    ChatRepo
	Channel ChatChannel
	UoW     UnitOfWork
	Clock   Clock
	Log     *slog.Logger
}

// Execute delivers one batch and reports how many were sent.
func (uc DeliverReplies) Execute(ctx context.Context) (int, error) {
	sent := 0
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		now := uc.Clock.Now()
		rows, err := uc.Repo.Due(ctx, now, ReplyBatch)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if now.Sub(row.CreatedAt) > ReplyTTL {
				if err := uc.Repo.MarkFailed(ctx, row.ID, now, "expired"); err != nil {
					return err
				}
				continue
			}
			msgID, err := uc.Channel.Send(ctx, row.Reply)
			if err == nil {
				sent++
				if err := uc.Repo.MarkSent(ctx, row.ID, now, msgID); err != nil {
					return err
				}
				continue
			}
			var se *SendError
			attempts := row.Attempts + 1
			switch {
			case errors.As(err, &se) && se.Permanent:
				uc.Log.Warn("chat reply dropped", "outbox_id", row.ID, "method", row.Reply.Method, "err", err)
				if err := uc.Repo.MarkFailed(ctx, row.ID, now, err.Error()); err != nil {
					return err
				}
			default:
				wait := backoff(attempts)
				if se != nil && se.RetryAfter > wait {
					wait = se.RetryAfter
				}
				if err := uc.Repo.Retry(ctx, row.ID, attempts, now.Add(wait), err.Error()); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return sent, fmt.Errorf("deliver replies: %w", err)
	}
	return sent, nil
}

// backoff is 5 s × 2^(attempts−1), at most 10 minutes.
func backoff(attempts int) time.Duration {
	d := ReplyBaseDelay
	for i := 1; i < attempts && d < ReplyMaxDelay; i++ {
		d *= 2
	}
	return min(d, ReplyMaxDelay)
}
