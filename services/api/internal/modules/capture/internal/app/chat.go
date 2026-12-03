package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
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
	CallbackID  string // a button press
	CallbackRef string // the button's data
	SentAt      time.Time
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
	OutcomeReceived       = "received" // a linked user's message (recorded from M9.4)
)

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

// Button is an inline button (Batalkan, Simpan, Buang from M9.4).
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
	CallbackID string // answerCallbackQuery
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
	Enqueue(ctx context.Context, id ids.ID, updateID int64, r Reply, now time.Time) error
	// Due locks up to limit undelivered rows whose next attempt is due (SKIP LOCKED), oldest first.
	Due(ctx context.Context, now time.Time, limit int) ([]OutboxRow, error)
	MarkSent(ctx context.Context, id ids.ID, now time.Time) error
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

// ChatChannel sends replies (ADR-0026 rule 1, implemented by adapters/telegram).
type ChatChannel interface {
	Send(ctx context.Context, r Reply) error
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
}

// errRepeat marks an update processed before (SRS-CHT-009): its transaction rolls back.
var errRepeat = errors.New("capture: update already processed")

// Execute logs the update and queues its replies.
func (uc HandleUpdate) Execute(ctx context.Context, in Incoming) error {
	now := uc.Clock.Now()
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		row := UpdateLog{UpdateID: in.UpdateID, ChatID: in.ChatID, MessageID: in.MessageID, FromID: in.FromID, ReceivedAt: now}
		send := func(text string) []Reply { return []Reply{{Method: MethodSend, ChatID: in.ChatID, Text: text}} }
		var replies []Reply
		var err error
		switch {
		case in.CallbackID != "":
			// No buttons exist before M9.4; answer so the client stops its spinner.
			row.Outcome = OutcomeIgnored
			replies = []Reply{{Method: MethodAnswer, ChatID: in.ChatID, CallbackID: in.CallbackID}}
		case in.ChatID == 0:
			row.Outcome = OutcomeIgnored // an update kind not asked for
		case !in.Private:
			row.Outcome = OutcomePrivateOnly
			replies = send(chat.PrivateOnly)
		default:
			var text string
			row.Outcome, text, err = uc.private(ctx, in, now)
			if err != nil {
				return err
			}
			replies = send(text)
			if row.Outcome == OutcomeReceived {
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

// private serves a private chat message and returns the outcome and the reply.
func (uc HandleUpdate) private(ctx context.Context, in Incoming, now time.Time) (string, string, error) {
	cmd, arg := command(in.Text)
	link, err := uc.Links.ByTelegram(ctx, in.FromID)
	linked := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return "", "", err
	}
	switch {
	case cmd == "/start" && arg != "":
		return uc.linkWith(ctx, in, arg, now)
	case cmd == "/putus" && linked:
		if err := uc.Links.DeleteByTelegram(ctx, in.FromID); err != nil {
			return "", "", err
		}
		return OutcomeUnlinkedByUser, chat.Unlinked, nil
	case !linked:
		return OutcomeUnlinked, chat.NotLinked, nil
	}
	name, err := uc.Users.Name(ctx, link.UserID)
	if err != nil {
		return "", "", err
	}
	h, ok, err := uc.Households.Primary(ctx, link.UserID)
	switch {
	case err != nil:
		return "", "", err
	case !ok:
		return OutcomeNoHousehold, chat.NoHousehold(name, uc.OnboardingURL), nil
	case cmd == "/start":
		return OutcomeReceived, chat.Welcome(h.Name, name), nil
	}
	return OutcomeReceived, chat.ChatSoon, nil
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
			err := uc.Channel.Send(ctx, row.Reply)
			if err == nil {
				sent++
				if err := uc.Repo.MarkSent(ctx, row.ID, now); err != nil {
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
