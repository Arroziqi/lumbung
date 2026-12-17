package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/photo"
)

// Chat recording (M9.4a; SRS-CHT-002..005, SRS-DRF-001..003, 006; BR-021, BR-024, BR-025;
// US-028..US-030). Everything runs inside HandleUpdate's unit of work: the ledger joins
// it, so the update log, the transaction, the chat state and the replies commit together.

// DraftTTL is how long a chat draft waits for a fix (SRS-DRF-006).
const DraftTTL = 24 * time.Hour

// Draft outcomes (capture.chat_drafts.outcome).
const (
	DraftRecorded   = "recorded"
	DraftDiscarded  = "discarded"
	DraftSuperseded = "superseded"
	DraftExpired    = "expired"
)

// maxCategoryChoices caps the categories offered as buttons for a category issue.
const maxCategoryChoices = 8

// ChatDraft is a chat message with blocking issues waiting for a fix. It is kept as text
// and fixes and parsed again on every use, against its reference date.
type ChatDraft struct {
	ID          ids.ID
	UserID      ids.ID
	HouseholdID ids.ID
	ChatID      int64
	UpdateID    int64
	Text        string
	// Description replaces the drafts' description (a photo's payee or caption, BR-039).
	Description   string
	Ref           calendar.Date
	Fixes         []parser.Fix
	Rev           int
	AskedAt       time.Time
	ExpiresAt     time.Time
	Closed        bool
	TransactionID *ids.ID // when recorded
}

// ChatEntry is a transaction recorded by chat (the target of `batal`, BR-025).
type ChatEntry struct {
	TransactionID ids.ID
	HouseholdID   ids.ID
	UserID        ids.ID
	ChatID        int64
	UpdateID      int64
	Summary       string
	RecordedAt    time.Time
	Cancelled     bool
}

// ChatState stores drafts, entries and reply targets (capture schema). Lookups return
// ErrNotFound; the ForUpdate and Open/Last reads lock the row.
type ChatState interface {
	// SubjectOf is the draft or transaction a sent bot message is about.
	SubjectOf(ctx context.Context, chatID, messageID int64) (ids.ID, error)
	// RetargetReplies makes replies about a draft be about its transaction.
	RetargetReplies(ctx context.Context, draftID, transactionID ids.ID) error
	UpdateEntrySummary(ctx context.Context, transactionID ids.ID, summary string) error
	InsertDraft(ctx context.Context, d ChatDraft) error
	OpenDraft(ctx context.Context, userID ids.ID) (ChatDraft, error)
	DraftForUpdate(ctx context.Context, id ids.ID) (ChatDraft, error)
	SaveFixes(ctx context.Context, id ids.ID, fixes []parser.Fix) error
	CloseDraft(ctx context.Context, id ids.ID, now time.Time, outcome string, transactionID *ids.ID) error
	InsertEntry(ctx context.Context, e ChatEntry) error
	EntryForUpdate(ctx context.Context, transactionID ids.ID) (ChatEntry, error)
	LastEntry(ctx context.Context, userID, householdID ids.ID) (ChatEntry, error)
	CancelEntry(ctx context.Context, transactionID ids.ID, now time.Time) error
}

// RecordedTx is what the ledger stored for a chat entry.
type RecordedTx struct {
	Income     bool // an income transaction (no items)
	ID         ids.ID
	Version    int
	Date       calendar.Date
	CategoryID ids.ID
	Category   string
	Total      money.IDR
	Items      []chat.RecordedItem
}

// ChatWriter records, reads, changes and deletes on behalf of the linked member
// (ledger.TransactionWriter, SRS-TRX-016, adapted in module.go). Errors are apperr errors.
type ChatWriter interface {
	Record(ctx context.Context, a actor.Actor, tx NewTransaction) (RecordedTx, error)
	Delete(ctx context.Context, a actor.Actor, id ids.ID) error
	Get(ctx context.Context, a actor.Actor, id ids.ID) (RecordedTx, error)
	Update(ctx context.Context, a actor.Actor, id ids.ID, version int, tx NewTransaction) (RecordedTx, error)
	// RecordIncome and UpdateIncome record and correct income (BR-036).
	RecordIncome(ctx context.Context, a actor.Actor, in NewIncome) (RecordedTx, error)
	UpdateIncome(ctx context.Context, a actor.Actor, id ids.ID, version int, in NewIncome) (RecordedTx, error)
}

// NewIncome is income recorded by chat (SRS-INC-005).
type NewIncome struct {
	CategoryID  ids.ID
	Date        calendar.Date
	Description string
	Amount      money.IDR
}

// convo serves one message or button press of a linked member with a household.
type convo struct {
	uc  HandleUpdate
	in  Incoming
	now time.Time
	ref calendar.Date // the day the message was sent, in the household timezone (BR-018)
	a   actor.Actor
}

func (c *convo) send(text string, buttons [][]Button, subject ids.ID) Reply {
	return Reply{Method: MethodSend, ChatID: c.in.ChatID, Text: text, Buttons: buttons, Subject: subject}
}

func (c *convo) edit(messageID int64, text string, buttons [][]Button) Reply {
	return Reply{Method: MethodEdit, ChatID: c.in.ChatID, MessageID: messageID, Text: text, Buttons: buttons}
}

// say sends text, or edits the pressed message when editID is set.
func (c *convo) say(editID int64, text string, buttons [][]Button, subject ids.ID) Reply {
	if editID != 0 {
		return c.edit(editID, text, buttons)
	}
	return c.send(text, buttons, subject)
}

func (c *convo) one(outcome string, r Reply) result {
	return result{outcome: outcome, replies: []Reply{r}, keepText: true}
}

func (c *convo) text(outcome, text string) result {
	return c.one(outcome, c.send(text, nil, ids.ID{}))
}

// serve classifies the message (SRS-CHT-002): button, command, cancel or correction,
// otherwise entry text. Questions come with M10.
func (c *convo) serve(ctx context.Context) (result, error) {
	switch {
	case c.in.CallbackID != "":
		return c.button(ctx)
	case c.in.PhotoID != "":
		return c.photo(ctx)
	case c.in.Media && importable(c.in.FileName, c.in.FileType):
		return c.text(OutcomeMedia, chat.ImportFile), nil
	case c.in.Media:
		return c.text(OutcomeMedia, chat.Media), nil
	case strings.HasPrefix(strings.TrimSpace(c.in.Text), "/"):
		return c.text(OutcomeNotUnderstood, chat.NotUnderstood), nil
	}
	// BR-026 phrases come first (`kategori bulan ini` is a question, not a correction);
	// an unknown "…?" only when the text is no cancel or correction (SRS-CHT-002).
	ask, isQuestion := chat.ParseQuestion(c.in.Text)
	if isQuestion && ask != chat.AskUnknown {
		return c.answer(ctx, ask)
	}
	if cmd, ok := chat.ParseCommand(c.in.Text, c.in.ReplyTo != 0); ok {
		return c.correct(ctx, cmd)
	}
	if isQuestion {
		return c.text(OutcomeAnswered, chat.UnknownQuestion), nil
	}
	return c.entry(ctx)
}

func (c *convo) snapshot(ctx context.Context, ref calendar.Date) (parser.History, error) {
	return c.uc.History.Snapshot(ctx, c.a.HouseholdID, c.a.UserID, ref.AddDays(-HistoryWindowDays))
}

// entry parses entry text into one transaction (D2-09): recorded at once when nothing
// blocks it (SRS-CHT-003), otherwise kept as a draft and asked about (SRS-CHT-004).
func (c *convo) entry(ctx context.Context) (result, error) {
	text := c.in.Text
	if utf8.RuneCountInString(text) > parser.MaxTextLen {
		return c.text(OutcomeNotUnderstood, chat.TooLong), nil
	}
	if r, ok, err := c.incomeEntry(ctx, text); ok || err != nil {
		return r, err
	}
	return c.parseEntry(ctx, text, "", false)
}

// photo serves a photo message (SRS-PHO-006): its OCR text, read before the
// transaction, is composed with the caption by BR-039, as on the web, then recorded or
// asked about like entry text. Kind unknown asks the member to write it; an unreadable
// image or OCR off or failing gets a clear reply. Nothing of the image or its OCR text is
// stored or logged (SRS-PHO-002); a draft keeps only the composed parser text.
func (c *convo) photo(ctx context.Context) (result, error) {
	p := c.in.photo
	if p == nil {
		return c.text(OutcomePhotoUnavailable, chat.PhotoUnavailable), nil
	}
	if p.err != nil {
		if e, ok := apperr.As(p.err); ok && e.Kind == apperr.KindValidation {
			return c.text(OutcomePhotoUnread, chat.PhotoBadImage), nil
		}
		return c.text(OutcomePhotoUnavailable, chat.PhotoUnavailable), nil
	}
	r := photo.Compose(photo.Input{OCRText: p.text, Caption: c.in.Caption, Today: c.ref})
	text := fitText(r.Text)
	if text == "" {
		return c.text(OutcomePhotoUnread, chat.PhotoUnread), nil
	}
	return c.parseEntry(ctx, text, r.Description, true)
}

// parseEntry parses expense text (typed, or composed from a photo with desc replacing
// the description) and records it or keeps it as a draft.
func (c *convo) parseEntry(ctx context.Context, text, desc string, fromPhoto bool) (result, error) {
	h, err := c.snapshot(ctx, c.ref)
	if err != nil {
		return result{}, err
	}
	d := parser.ParseMessage(text, c.ref, h)
	if desc != "" {
		d.Description = desc
	}
	if len(d.Items) == 0 && len(d.Issues) == 0 {
		if fromPhoto {
			return c.text(OutcomePhotoUnread, chat.PhotoUnread), nil
		}
		return c.text(OutcomeNotUnderstood, chat.NotUnderstood), nil
	}
	// a new entry supersedes an open draft (one per user)
	if open, err := c.uc.State.OpenDraft(ctx, c.a.UserID); err == nil {
		if err := c.uc.State.CloseDraft(ctx, open.ID, c.now, DraftSuperseded, nil); err != nil {
			return result{}, err
		}
	} else if !errors.Is(err, ErrNotFound) {
		return result{}, err
	}
	if !d.Blocking() {
		if err := markDuplicate(ctx, c.uc.History, c.a.HouseholdID, &d); err != nil {
			return result{}, err
		}
		return c.record(ctx, d, nil, 0)
	}
	dr := ChatDraft{
		ID: c.uc.NewID(), UserID: c.a.UserID, HouseholdID: c.a.HouseholdID, ChatID: c.in.ChatID, UpdateID: c.in.UpdateID,
		Text: text, Description: desc, Ref: c.ref, Rev: 1, AskedAt: c.now, ExpiresAt: c.now.Add(DraftTTL),
	}
	if err := c.uc.State.InsertDraft(ctx, dr); err != nil {
		return result{}, err
	}
	q, buttons := question(d, h, dr.ID, dr.Rev)
	return c.one(OutcomeDraft, c.send(q, buttons, dr.ID)), nil
}

// record records d through the ledger (SRS-DRF-001) and replies with the transaction
// and Batalkan. From a draft, it is closed; editID edits the pressed question.
func (c *convo) record(ctx context.Context, d parser.Draft, dr *ChatDraft, editID int64) (result, error) {
	updateID := c.in.UpdateID
	rec, err := c.uc.Writer.Record(ctx, c.a, toNew(d))
	if e, ok := apperr.As(err); ok && e.Kind != apperr.KindInternal {
		return c.one(OutcomeFailed, c.say(editID, chat.RecordFailed, nil, ids.ID{})), nil
	}
	if err != nil {
		return result{}, err
	}
	view := recordedView(rec, d)
	if err := c.uc.State.InsertEntry(ctx, ChatEntry{
		TransactionID: rec.ID, HouseholdID: c.a.HouseholdID, UserID: c.a.UserID, ChatID: c.in.ChatID,
		UpdateID: updateID, Summary: chat.Summary(view), RecordedAt: c.now,
	}); err != nil {
		return result{}, err
	}
	if dr != nil {
		id := rec.ID
		if err := c.uc.State.CloseDraft(ctx, dr.ID, c.now, DraftRecorded, &id); err != nil {
			return result{}, err
		}
		if err := c.uc.State.RetargetReplies(ctx, dr.ID, rec.ID); err != nil {
			return result{}, err
		}
	}
	buttons := [][]Button{{{Text: chat.ButtonCancel, Data: "x:" + rec.ID.String()}}}
	return c.one(OutcomeRecorded, c.say(editID, chat.RecordedText(view), buttons, rec.ID)), nil
}

// target resolves what a cancel or correction is about (BR-025): the subject of the
// replied-to bot message; without a reply, the open draft, else the sender's last chat
// entry. A draft recorded since stands for its transaction.
func (c *convo) target(ctx context.Context) (*ChatDraft, *ChatEntry, error) {
	st := c.uc.State
	entry := func(id ids.ID) (*ChatEntry, error) {
		e, err := st.EntryForUpdate(ctx, id)
		if errors.Is(err, ErrNotFound) || err == nil && e.HouseholdID != c.a.HouseholdID {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return &e, nil
	}
	if c.in.ReplyTo != 0 {
		subj, err := st.SubjectOf(ctx, c.in.ChatID, c.in.ReplyTo)
		if errors.Is(err, ErrNotFound) {
			return nil, nil, nil
		}
		if err != nil {
			return nil, nil, err
		}
		dr, err := st.DraftForUpdate(ctx, subj)
		switch {
		case err == nil && dr.UserID != c.a.UserID:
			return nil, nil, nil
		case err == nil && dr.TransactionID != nil:
			e, err := entry(*dr.TransactionID)
			return nil, e, err
		case err == nil:
			return &dr, nil, nil
		case !errors.Is(err, ErrNotFound):
			return nil, nil, err
		}
		e, err := entry(subj)
		return nil, e, err
	}
	dr, err := st.OpenDraft(ctx, c.a.UserID)
	if err == nil {
		return &dr, nil, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, nil, err
	}
	e, err := st.LastEntry(ctx, c.a.UserID, c.a.HouseholdID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return nil, &e, nil
}

// correct applies a cancel or correction (BR-025). Corrections of recorded transactions
// come with M9.4b.
func (c *convo) correct(ctx context.Context, cmd chat.Command) (result, error) {
	dr, e, err := c.target(ctx)
	switch {
	case err != nil:
		return result{}, err
	case dr != nil && cmd.Kind == chat.KindCancel:
		return c.discard(ctx, dr, 0)
	case dr != nil:
		return c.fixTyped(ctx, dr, cmd)
	case e != nil && cmd.Kind == chat.KindCancel:
		return c.cancel(ctx, e, 0)
	case e != nil:
		return c.correctEntry(ctx, e, cmd)
	}
	return c.text(OutcomeNotUnderstood, chat.NothingToFix), nil
}

// rebuild parses a stored draft again and replays its fixes.
func (c *convo) rebuild(ctx context.Context, dr *ChatDraft) (parser.Draft, parser.History, error) {
	h, err := c.snapshot(ctx, dr.Ref)
	if err != nil {
		return parser.Draft{}, parser.History{}, err
	}
	d := parser.ParseMessage(dr.Text, dr.Ref, h)
	if dr.Description != "" {
		d.Description = dr.Description
	}
	for _, f := range dr.Fixes {
		if next, ok := parser.Apply(d, f, dr.Ref, h); ok {
			d = next
		}
	}
	return d, h, nil
}

// expired closes a draft past its 24 hours (SRS-DRF-006, AC-029-5).
func (c *convo) expired(ctx context.Context, dr *ChatDraft, editID int64) (result, bool, error) {
	if !c.now.After(dr.ExpiresAt) {
		return result{}, false, nil
	}
	if err := c.uc.State.CloseDraft(ctx, dr.ID, c.now, DraftExpired, nil); err != nil {
		return result{}, true, err
	}
	return c.one(OutcomeExpired, c.say(editID, chat.Expired, nil, ids.ID{})), true, nil
}

// fixTyped turns a typed correction into a draft fix.
func (c *convo) fixTyped(ctx context.Context, dr *ChatDraft, cmd chat.Command) (result, error) {
	if r, done, err := c.expired(ctx, dr, 0); done || err != nil {
		return r, err
	}
	d, h, err := c.rebuild(ctx, dr)
	if err != nil {
		return result{}, err
	}
	f, problem := fixOf(d, cmd)
	if problem != "" {
		return c.text(OutcomeNotUnderstood, problem), nil
	}
	return c.applyFix(ctx, dr, d, h, f, 0)
}

// applyFix stores a fix and records the draft once nothing blocks it (SRS-CHT-004).
func (c *convo) applyFix(ctx context.Context, dr *ChatDraft, d parser.Draft, h parser.History, f parser.Fix, editID int64) (result, error) {
	next, ok := parser.Apply(d, f, dr.Ref, h)
	if !ok {
		msg := chat.FixUnreadable
		if f.Kind == parser.FixRemove {
			msg = chat.LastItem
		}
		return c.one(OutcomeNotUnderstood, c.say(0, msg, nil, ids.ID{})), nil
	}
	dr.Fixes = append(dr.Fixes, f)
	if err := c.uc.State.SaveFixes(ctx, dr.ID, dr.Fixes); err != nil {
		return result{}, err
	}
	dr.Rev++
	if !next.Blocking() {
		return c.record(ctx, next, dr, editID)
	}
	q, buttons := question(next, h, dr.ID, dr.Rev)
	return c.one(OutcomeDraftFixed, c.say(editID, q, buttons, dr.ID)), nil
}

// discard closes a draft without recording (Buang, AC-029-4).
func (c *convo) discard(ctx context.Context, dr *ChatDraft, editID int64) (result, error) {
	if err := c.uc.State.CloseDraft(ctx, dr.ID, c.now, DraftDiscarded, nil); err != nil {
		return result{}, err
	}
	return c.one(OutcomeDiscarded, c.say(editID, chat.Discarded, nil, ids.ID{})), nil
}

// cancel deletes a chat entry's transaction with MVP 1 rules (SRS-CHT-005): creator or
// owner (SRS-TRX-010); a second time answers "Sudah dibatalkan".
func (c *convo) cancel(ctx context.Context, e *ChatEntry, editID int64) (result, error) {
	already := func() result {
		if c.in.CallbackID != "" {
			return result{outcome: OutcomeIgnored, keepText: true, replies: []Reply{{Method: MethodAnswer, ChatID: c.in.ChatID, CallbackID: c.in.CallbackID, Text: chat.AlreadyCancelled}}}
		}
		return c.text(OutcomeIgnored, chat.AlreadyCancelled)
	}
	if e.Cancelled {
		return already(), nil
	}
	err := c.uc.Writer.Delete(ctx, c.a, e.TransactionID)
	if ae, ok := apperr.As(err); ok {
		switch ae.Kind {
		case apperr.KindForbidden:
			return c.one(OutcomeRefused, c.send(chat.Refused, nil, ids.ID{})), nil
		case apperr.KindNotFound: // deleted on the web meanwhile
			if err := c.uc.State.CancelEntry(ctx, e.TransactionID, c.now); err != nil {
				return result{}, err
			}
			return already(), nil
		default: // other kinds are returned below
		}
	}
	if err != nil {
		return result{}, err
	}
	if err := c.uc.State.CancelEntry(ctx, e.TransactionID, c.now); err != nil {
		return result{}, err
	}
	return c.one(OutcomeCancelled, c.say(editID, chat.Cancelled(e.Summary), nil, ids.ID{})), nil
}

// button serves a press: x:<transaction> Batalkan, b:<draft> Buang,
// f:<draft>:<rev>:<issue>:<choice> a quick fix. Every press is answered; a press that no
// longer applies gets a short notice (BR-024: a repeat repeats the first result).
func (c *convo) button(ctx context.Context) (result, error) {
	answer := Reply{Method: MethodAnswer, ChatID: c.in.ChatID, CallbackID: c.in.CallbackID}
	stale := func() (result, error) {
		a := answer
		a.Text = chat.Stale
		return result{outcome: OutcomeIgnored, replies: []Reply{a}}, nil
	}
	withAnswer := func(r result, err error) (result, error) {
		if err != nil {
			return r, err
		}
		if len(r.replies) > 0 && r.replies[0].Method == MethodAnswer {
			return r, nil
		}
		r.replies = append([]Reply{answer}, r.replies...)
		r.keepText = false
		return r, nil
	}
	parts := strings.Split(c.in.CallbackRef, ":")
	if len(parts) < 2 {
		return result{outcome: OutcomeIgnored, replies: []Reply{answer}}, nil
	}
	id, err := ids.Parse(parts[1])
	if err != nil {
		return result{outcome: OutcomeIgnored, replies: []Reply{answer}}, nil
	}
	if parts[0] == "x" && len(parts) == 2 {
		e, err := c.uc.State.EntryForUpdate(ctx, id)
		if errors.Is(err, ErrNotFound) || err == nil && e.HouseholdID != c.a.HouseholdID {
			return stale()
		}
		if err != nil {
			return result{}, err
		}
		return withAnswer(c.cancel(ctx, &e, c.in.MessageID))
	}
	dr, err := c.uc.State.DraftForUpdate(ctx, id)
	if errors.Is(err, ErrNotFound) || err == nil && (dr.UserID != c.a.UserID || dr.Closed) {
		return stale()
	}
	if err != nil {
		return result{}, err
	}
	switch {
	case parts[0] == "b" && len(parts) == 2:
		return withAnswer(c.discard(ctx, &dr, c.in.MessageID))
	case (parts[0] == "i" || parts[0] == "e") && len(parts) == 2:
		if r, done, err := c.expired(ctx, &dr, c.in.MessageID); done || err != nil {
			return withAnswer(r, err)
		}
		if parts[0] == "i" {
			r, ok, err := c.incomeAnswered(ctx, &dr)
			if err == nil && !ok {
				return stale()
			}
			return withAnswer(r, err)
		}
		return withAnswer(c.expenseAnswered(ctx, &dr))
	case parts[0] == "f" && len(parts) == 5:
		rev, e1 := strconv.Atoi(parts[2])
		i, e2 := strconv.Atoi(parts[3])
		k, e3 := strconv.Atoi(parts[4])
		if e1 != nil || e2 != nil || e3 != nil || rev != dr.Rev {
			return stale()
		}
		if r, done, err := c.expired(ctx, &dr, c.in.MessageID); done || err != nil {
			return withAnswer(r, err)
		}
		d, h, err := c.rebuild(ctx, &dr)
		if err != nil {
			return result{}, err
		}
		f, ok := choiceFix(d, h, i, k)
		if !ok {
			return stale()
		}
		return withAnswer(c.applyFix(ctx, &dr, d, h, f, c.in.MessageID))
	}
	return result{outcome: OutcomeIgnored, replies: []Reply{answer}}, nil
}

// fixOf maps a typed correction to a draft fix, or returns the reply explaining why it
// cannot apply (BR-025).
func fixOf(d parser.Draft, cmd chat.Command) (parser.Fix, string) {
	named := func() (int, string) {
		i := parser.ItemIndex(d, cmd.Item)
		if i < 0 {
			return -1, chat.ItemNotFound(cmd.Item)
		}
		return i, ""
	}
	switch cmd.Kind {
	case chat.KindPrice:
		if cmd.Item != "" {
			i, msg := named()
			return parser.Fix{Kind: parser.FixPrice, Item: i, Amount: cmd.Amount}, msg
		}
		if len(d.Items) == 1 {
			return parser.Fix{Kind: parser.FixPrice, Item: 0, Amount: cmd.Amount}, ""
		}
		// the only item whose price is in question
		target, n := -1, 0
		for _, is := range d.Issues {
			if is.Item >= 0 && is.Field == "price" && is.Item != target {
				target, n = is.Item, n+1
			}
		}
		if n == 1 {
			return parser.Fix{Kind: parser.FixPrice, Item: target, Amount: cmd.Amount}, ""
		}
		names := make([]string, 0, len(d.Items))
		for _, it := range d.Items {
			if it.Name != "" {
				names = append(names, it.Name)
			}
		}
		if len(names) == 0 {
			return parser.Fix{}, chat.FixUnreadable
		}
		return parser.Fix{}, chat.WhichItem(names)
	case chat.KindCategory:
		return parser.Fix{Kind: parser.FixCategory, Item: -1, Text: cmd.Text}, ""
	case chat.KindDate:
		return parser.Fix{Kind: parser.FixDate, Item: -1, Text: cmd.Text}, ""
	case chat.KindRemove:
		i, msg := named()
		if msg == "" && len(d.Items) == 1 {
			return parser.Fix{}, chat.LastItem
		}
		return parser.Fix{Kind: parser.FixRemove, Item: i}, msg
	case chat.KindAdd:
		return parser.Fix{Kind: parser.FixAdd, Item: -1, Text: cmd.Text}, ""
	case chat.KindRename:
		i, msg := named()
		return parser.Fix{Kind: parser.FixRename, Item: i, Text: cmd.Text}, msg
	}
	return parser.Fix{}, chat.FixUnreadable
}

// activeCategories are the categories offered for a category issue without choices.
func activeCategories(h parser.History) [][2]string {
	var out [][2]string
	for _, c := range h.Categories {
		if !c.Archived && len(out) < maxCategoryChoices {
			out = append(out, [2]string{c.ID.String(), c.Name})
		}
	}
	return out
}

func categoryNames(h parser.History) func(string) string {
	return func(id string) string {
		for _, c := range h.Categories {
			if c.ID.String() == id {
				return c.Name
			}
		}
		return id
	}
}

func isCategoryIssue(is parser.Issue) bool {
	return is.Code == parser.IssueUnknownCategory || is.Code == parser.IssueMissingCategory
}

// choiceFix is the fix of quick-fix button k of issue i (the order Describe lists).
func choiceFix(d parser.Draft, h parser.History, i, k int) (parser.Fix, bool) {
	if i < 0 || i >= len(d.Issues) || k < 0 {
		return parser.Fix{}, false
	}
	is := d.Issues[i]
	choices := is.Choices
	if isCategoryIssue(is) && len(choices) == 0 {
		for _, c := range activeCategories(h) {
			choices = append(choices, c[0])
		}
	}
	if k >= len(choices) {
		return parser.Fix{}, false
	}
	v := choices[k]
	switch {
	case is.Code == parser.IssueAmbiguousAmount:
		n, err := strconv.ParseInt(v, 10, 64)
		return parser.Fix{Kind: parser.FixPrice, Item: is.Item, Amount: money.IDR(n)}, err == nil
	case is.Code == parser.IssueAmbiguousUnit:
		return parser.Fix{Kind: parser.FixUnit, Item: is.Item, Text: v}, true
	case is.Code == parser.IssueAmbiguousDate:
		return parser.Fix{Kind: parser.FixDate, Item: -1, Text: v}, true
	case isCategoryIssue(is):
		return parser.Fix{Kind: parser.FixCategory, Item: -1, Text: v}, true
	}
	return parser.Fix{}, false
}

// question is the "Needs a fix" message with its quick-fix buttons and Buang (S-20).
func question(d parser.Draft, h parser.History, draftID ids.ID, rev int) (string, [][]Button) {
	cats := activeCategories(h)
	name := categoryNames(h)
	problems := make([]chat.Problem, 0, len(d.Issues))
	var rows [][]Button
	for i, is := range d.Issues {
		p := chat.Describe(d, is, name, cats)
		problems = append(problems, p)
		var row []Button
		for k, label := range p.Choices {
			row = append(row, Button{Text: label, Data: fmt.Sprintf("f:%s:%d:%d:%d", draftID, rev, i, k)})
			if len(row) == 3 {
				rows, row = append(rows, row), nil
			}
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}
	rows = append(rows, []Button{{Text: chat.ButtonDiscard, Data: "b:" + draftID.String()}})
	return chat.NeedsFix(problems), rows
}

// toNew turns a draft without blocking issues into a ledger input (its category is set:
// a draft without one has a blocking issue, BR-019).
func toNew(d parser.Draft) NewTransaction {
	desc := d.Description
	if r := []rune(desc); len(r) > MaxDescription {
		desc = string(r[:MaxDescription])
	}
	tx := NewTransaction{CategoryID: *d.CategoryID, Date: d.Date, Description: desc}
	for _, it := range d.Items {
		price := it.Price
		x := NewItem{Name: it.Name, Quantity: it.Qty, Unit: it.Unit}
		if it.Basis == parser.BasisTotal {
			x.LineTotal = &price
		} else {
			x.UnitPrice = &price
		}
		tx.Items = append(tx.Items, x)
	}
	return tx
}

// recordedView combines what the ledger stored with the draft's notes (S-20).
func recordedView(rec RecordedTx, d parser.Draft) chat.Recorded {
	v := chat.Recorded{Items: rec.Items, Total: rec.Total, Category: rec.Category, Date: rec.Date}
	for _, n := range d.Notes {
		if n.Code == parser.NoteCategoryLastUsed {
			v.LastUsedCategory = true
		}
	}
	for _, it := range d.Items {
		for _, n := range it.Notes {
			switch n.Code {
			case parser.NoteReadAsThousands:
				v.ReadAsThousands = append(v.ReadAsThousands, chat.NamedAmount{Name: it.Name, Amount: n.Amount})
			case parser.NoteDiscount:
				v.Discounts = append(v.Discounts, chat.NamedAmount{Name: it.Name, Amount: n.Amount})
			}
		}
	}
	for _, w := range d.Warnings {
		switch {
		case w.Code == parser.WarningTotalMismatch:
			s := w.Stated
			v.Stated = &s
		case w.Code == parser.WarningPossibleDuplicate && w.Duplicate != nil:
			v.Duplicate = &chat.NamedAmount{Name: w.Duplicate.Title, Amount: w.Duplicate.Total}
		}
	}
	return v
}

// importable reports a CSV or spreadsheet document (SRS-CHT-008: pointed to Impor).
func importable(name, mime string) bool {
	n := strings.ToLower(name)
	for _, ext := range []string{".csv", ".xlsx", ".xls", ".tsv"} {
		if strings.HasSuffix(n, ext) {
			return true
		}
	}
	return mime == "text/csv" || strings.Contains(mime, "spreadsheet") || strings.Contains(mime, "ms-excel")
}

// correctEntry applies a correction to a recorded transaction through the ledger's update
// with its current version; a version conflict is retried once with the fresh version,
// then reported (SRS-CHT-006, BR-025, AC-031-9).
func (c *convo) correctEntry(ctx context.Context, e *ChatEntry, cmd chat.Command) (result, error) {
	if e.Cancelled {
		return c.text(OutcomeIgnored, chat.AlreadyCancelled), nil
	}
	h, err := c.snapshot(ctx, c.ref)
	if err != nil {
		return result{}, err
	}
	for attempt := 0; ; attempt++ {
		rec, err := c.uc.Writer.Get(ctx, c.a, e.TransactionID)
		if ae, ok := apperr.As(err); ok && ae.Kind == apperr.KindNotFound {
			if err := c.uc.State.CancelEntry(ctx, e.TransactionID, c.now); err != nil {
				return result{}, err
			}
			return c.text(OutcomeIgnored, chat.Deleted), nil
		}
		if err != nil {
			return result{}, err
		}
		if rec.Income {
			r, retry, err := c.correctIncome(ctx, e, cmd, rec, attempt)
			if retry {
				continue
			}
			return r, err
		}
		d := draftOf(rec)
		if cmd.Kind == chat.KindRemove && len(d.Items) == 1 {
			return c.text(OutcomeNotUnderstood, chat.LastItemEntry), nil
		}
		f, problem := fixOf(d, cmd)
		if problem != "" {
			return c.text(OutcomeNotUnderstood, problem), nil
		}
		next, ok := parser.Apply(d, f, c.ref, h)
		if !ok {
			return c.text(OutcomeNotUnderstood, chat.FixUnreadable), nil
		}
		if next.Blocking() { // e.g. an unknown category (AC-031-10): nothing changes
			cats, name := activeCategories(h), categoryNames(h)
			problems := make([]chat.Problem, 0, len(next.Issues))
			for _, is := range next.Issues {
				problems = append(problems, chat.Describe(next, is, name, cats))
			}
			return c.text(OutcomeNotUnderstood, chat.NotChanged(problems)), nil
		}
		upd, err := c.uc.Writer.Update(ctx, c.a, e.TransactionID, rec.Version, toNew(next))
		if ae, ok := apperr.As(err); ok {
			switch {
			case ae.Kind == apperr.KindConflict && attempt == 0:
				continue // changed meanwhile (on the web): once more on the latest version
			case ae.Kind == apperr.KindForbidden:
				return c.text(OutcomeRefused, chat.Refused), nil
			case ae.Kind == apperr.KindNotFound:
				return c.text(OutcomeIgnored, chat.Deleted), nil
			case ae.Kind != apperr.KindInternal:
				return c.text(OutcomeFailed, chat.UpdateFailed), nil
			}
		}
		if err != nil {
			return result{}, err
		}
		view := recordedView(upd, parser.Draft{})
		if err := c.uc.State.UpdateEntrySummary(ctx, upd.ID, chat.Summary(view)); err != nil {
			return result{}, err
		}
		buttons := [][]Button{{{Text: chat.ButtonCancel, Data: "x:" + upd.ID.String()}}}
		return c.one(OutcomeCorrected, c.send(chat.CorrectedText(view), buttons, upd.ID)), nil
	}
}

// draftOf turns a stored transaction into a draft without issues, so the draft fixes
// apply to it (BR-025 keeps each item's price basis).
func draftOf(rec RecordedTx) parser.Draft {
	d := parser.Draft{Date: rec.Date, Total: rec.Total}
	cat := rec.CategoryID
	d.CategoryID = &cat
	for _, it := range rec.Items {
		q, err := quantity.Parse(it.Qty)
		if err != nil {
			q = quantity.One
		}
		x := parser.Item{Name: it.Name, Qty: q, Unit: it.Unit, Basis: it.Basis, HasPrice: true, UnitPrice: it.UnitPrice, Subtotal: it.Subtotal}
		if it.Basis == parser.BasisUnit {
			x.Price = it.UnitPrice
		} else {
			x.Price = it.Subtotal
		}
		d.Items = append(d.Items, x)
	}
	return d
}
