package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

// Channel link rules (SRS-CHN-001..006, BR-028).
const (
	LinkCodeTTL       = 10 * time.Minute
	LinkCodeBytes     = 16 // 128 bits (SRS-CHN-002)
	LinkCodesPerHour  = 5
	LinkStartsPerHour = 10
)

// Link is a user's linked Telegram account.
type Link struct {
	UserID         ids.ID
	TelegramUserID int64
	Name           string // Telegram first name (display)
	Username       string // without @, may be empty
	LinkedAt       time.Time
	RecapEnabled   bool // weekly recap (SRS-RCP-004)
}

// LinkRepo stores link codes and links (capture schema).
type LinkRepo interface {
	CountCodesSince(ctx context.Context, userID ids.ID, since time.Time) (int, error)
	// ReplaceCode revokes the user's unused codes and stores a new one (SRS-CHN-001).
	ReplaceCode(ctx context.Context, userID ids.ID, sum [32]byte, now, expires time.Time) error
	// PeekCode returns the owner of a valid code, or ErrNotFound.
	PeekCode(ctx context.Context, sum [32]byte, now time.Time) (ids.ID, error)
	// UseCode marks a valid code used and returns its owner, or ErrNotFound.
	UseCode(ctx context.Context, sum [32]byte, now time.Time) (ids.ID, error)
	ByUser(ctx context.Context, userID ids.ID) (Link, error)
	ByTelegram(ctx context.Context, telegramUserID int64) (Link, error)
	// Save links the user, replacing an earlier link of that user (SRS-CHN-005).
	Save(ctx context.Context, l Link) error
	DeleteByUser(ctx context.Context, userID ids.ID) error
	DeleteByTelegram(ctx context.Context, telegramUserID int64) error
	CountStartsSince(ctx context.Context, telegramUserID int64, since time.Time) (int, error)
	// SetRecap turns the user's recap on or off; ErrNotFound when not linked.
	SetRecap(ctx context.Context, userID ids.ID, enabled bool) error
}

// HouseholdRef is the household a chat user acts in (household.Primary, D2-10).
type HouseholdRef struct {
	ID       ids.ID
	Name     string
	Timezone string
	Role     actor.Role // the user's role there (owners may cancel others' entries)
}

// Households picks a user's household for chat (household.Primary, adapted in module.go).
type Households interface {
	Primary(ctx context.Context, userID ids.ID) (HouseholdRef, bool, error)
}

// Users gives a user's display name (identity.UserDirectory, adapted in module.go).
type Users interface {
	Name(ctx context.Context, userID ids.ID) (string, error)
}

// Bot is the running bot, nil when chat is disabled (SRS-CHN-011).
type Bot interface {
	Username(ctx context.Context) (string, error)
}

// ErrChatUnavailable is returned when chat is disabled.
var ErrChatUnavailable = apperr.Conflict("chat_unavailable", "Telegram chat is not configured")

func codeSum(code string) [32]byte { return sha256.Sum256([]byte(code)) }

// TelegramStatus is what Profil shows (SRS-CHN-010, 011).
type TelegramStatus struct {
	Available   bool
	BotUsername string
	Link        *Link
}

// GetTelegramStatus reads the user's link. Any signed-in user.
type GetTelegramStatus struct {
	Links LinkRepo
	Bot   Bot // nil: chat disabled
}

// Execute returns whether chat runs, the bot and the user's link.
func (uc GetTelegramStatus) Execute(ctx context.Context, userID ids.ID) (TelegramStatus, error) {
	if uc.Bot == nil {
		return TelegramStatus{}, nil
	}
	name, err := uc.Bot.Username(ctx)
	if err != nil {
		return TelegramStatus{}, err
	}
	st := TelegramStatus{Available: true, BotUsername: name}
	l, err := uc.Links.ByUser(ctx, userID)
	switch {
	case err == nil:
		st.Link = &l
	case !errors.Is(err, ErrNotFound):
		return TelegramStatus{}, err
	}
	return st, nil
}

// LinkCode is a fresh code with its deep link (SRS-CHN-003).
type LinkCode struct {
	Code      string
	DeepLink  string
	ExpiresAt time.Time
}

// CreateLinkCode creates a code (SRS-CHN-001, 002): 128 random bits, URL-safe, stored
// as its hash, 10 minutes, at most 5 per hour (BR-028).
type CreateLinkCode struct {
	Links LinkRepo
	Bot   Bot
	UoW   UnitOfWork
	Clock Clock
}

// Execute returns the code once; only its hash is kept.
func (uc CreateLinkCode) Execute(ctx context.Context, userID ids.ID) (LinkCode, error) {
	if uc.Bot == nil {
		return LinkCode{}, ErrChatUnavailable
	}
	bot, err := uc.Bot.Username(ctx)
	if err != nil {
		return LinkCode{}, err
	}
	raw := make([]byte, LinkCodeBytes)
	if _, err := rand.Read(raw); err != nil {
		return LinkCode{}, err
	}
	code := base64.RawURLEncoding.EncodeToString(raw) // [A-Za-z0-9_-], 22 characters
	now := uc.Clock.Now()
	out := LinkCode{Code: code, DeepLink: "https://t.me/" + bot + "?start=" + code, ExpiresAt: now.Add(LinkCodeTTL)}
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		n, err := uc.Links.CountCodesSince(ctx, userID, now.Add(-time.Hour))
		if err != nil {
			return err
		}
		if n >= LinkCodesPerHour {
			return apperr.RateLimitedFor(time.Hour)
		}
		return uc.Links.ReplaceCode(ctx, userID, codeSum(code), now, out.ExpiresAt)
	})
	if err != nil {
		return LinkCode{}, err
	}
	return out, nil
}

// Unlink removes the user's Telegram link (SRS-CHN-006); idempotent.
type Unlink struct{ Links LinkRepo }

// Execute deletes the link; the next message gets the linking instructions.
func (uc Unlink) Execute(ctx context.Context, userID ids.ID) error {
	return uc.Links.DeleteByUser(ctx, userID)
}

// command splits "/start abc" into ("/start", "abc"); "/start@bot" is "/start".
func command(text string) (string, string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", ""
	}
	cmd, arg, _ := strings.Cut(text, " ")
	cmd, _, _ = strings.Cut(cmd, "@")
	return strings.ToLower(cmd), strings.TrimSpace(arg)
}

// SetRecap turns the caller's weekly recap on or off from Profil (SRS-RCP-004) and
// returns the status; 404 when not linked.
type SetRecap struct {
	Links  LinkRepo
	Status GetTelegramStatus
}

// Execute switches the recap.
func (uc SetRecap) Execute(ctx context.Context, userID ids.ID, enabled bool) (TelegramStatus, error) {
	if err := uc.Links.SetRecap(ctx, userID, enabled); errors.Is(err, ErrNotFound) {
		return TelegramStatus{}, apperr.NotFound()
	} else if err != nil {
		return TelegramStatus{}, err
	}
	return uc.Status.Execute(ctx, userID)
}
