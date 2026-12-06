package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// Income by chat (M12.2; BR-036, SRS-INC-005, US-039). Runs in HandleUpdate's unit of
// work like expense recording: the ledger joins it.

// incomeEntry serves `+5jt gaji` (recorded at once, BR-036 rule 1) and income words
// without `+` (asked about first, rule 2). ok is false for any other text.
func (c *convo) incomeEntry(ctx context.Context, text string) (result, bool, error) {
	h, err := c.uc.History.Income(ctx, c.a.HouseholdID, c.a.UserID)
	if err != nil {
		return result{}, true, err
	}
	if in, ok := parser.ParseIncome(text, c.ref, h); ok {
		if err := c.supersedeDraft(ctx); err != nil {
			return result{}, true, err
		}
		r, err := c.recordIncome(ctx, in, h, nil, 0)
		return r, true, err
	}
	if !parser.LooksLikeIncome(text) {
		return result{}, false, nil
	}
	if err := c.supersedeDraft(ctx); err != nil {
		return result{}, true, err
	}
	dr := ChatDraft{
		ID: c.uc.NewID(), UserID: c.a.UserID, HouseholdID: c.a.HouseholdID, ChatID: c.in.ChatID, UpdateID: c.in.UpdateID,
		Text: text, Ref: c.ref, Rev: 1, AskedAt: c.now, ExpiresAt: c.now.Add(DraftTTL),
	}
	if err := c.uc.State.InsertDraft(ctx, dr); err != nil {
		return result{}, true, err
	}
	question := text
	if in, ok := parser.ParseIncomeWords(text, c.ref, h); ok {
		question = in.Description + " " + chat.Rp(in.Amount)
	}
	buttons := [][]Button{{
		{Text: chat.ButtonIncome, Data: "i:" + dr.ID.String()},
		{Text: chat.ButtonExpense, Data: "e:" + dr.ID.String()},
	}}
	return c.one(OutcomeDraft, c.send(chat.IncomeQuestion(question), buttons, dr.ID)), true, nil
}

// supersedeDraft closes the sender's open draft: a new entry replaces it (one per user).
func (c *convo) supersedeDraft(ctx context.Context) error {
	open, err := c.uc.State.OpenDraft(ctx, c.a.UserID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return c.uc.State.CloseDraft(ctx, open.ID, c.now, DraftSuperseded, nil)
}

// activeIncomeNames lists the active income categories for a reply.
func activeIncomeNames(h parser.IncomeHistory) []string {
	var out []string
	for _, x := range h.Categories {
		if !x.Archived {
			out = append(out, x.Name)
		}
	}
	return out
}

// recordIncome records in through the ledger and replies with Batalkan (AC-039-1). From
// the "Ini pemasukan?" question, the draft is closed; editID edits the question.
func (c *convo) recordIncome(ctx context.Context, in parser.Income, h parser.IncomeHistory, dr *ChatDraft, editID int64) (result, error) {
	switch {
	case in.FutureDate:
		return c.one(OutcomeNotUnderstood, c.say(editID, chat.IncomeFutureDate, nil, ids.ID{})), nil
	case in.CategoryID == nil && in.Tag != "":
		return c.one(OutcomeNotUnderstood, c.say(editID, chat.IncomeUnknownCategory(in.Tag, activeIncomeNames(h)), nil, ids.ID{})), nil
	case in.CategoryID == nil:
		return c.one(OutcomeNotUnderstood, c.say(editID, chat.NoIncomeCategory, nil, ids.ID{})), nil
	}
	desc := in.Description
	if r := []rune(desc); len(r) > MaxDescription {
		desc = string(r[:MaxDescription])
	}
	rec, err := c.uc.Writer.RecordIncome(ctx, c.a, NewIncome{CategoryID: *in.CategoryID, Date: in.Date, Description: desc, Amount: in.Amount})
	if e, ok := apperr.As(err); ok && e.Kind != apperr.KindInternal {
		return c.one(OutcomeFailed, c.say(editID, chat.RecordFailed, nil, ids.ID{})), nil
	}
	if err != nil {
		return result{}, err
	}
	view := chat.IncomeRecorded{Amount: rec.Total, Category: rec.Category, Date: rec.Date, LastUsed: in.LastUsed}
	if in.ReadAsThousands {
		view.Bare = in.Amount / 1000
	}
	if err := c.uc.State.InsertEntry(ctx, ChatEntry{
		TransactionID: rec.ID, HouseholdID: c.a.HouseholdID, UserID: c.a.UserID, ChatID: c.in.ChatID,
		UpdateID: c.in.UpdateID, Summary: chat.IncomeSummary(view), RecordedAt: c.now,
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
	return c.one(OutcomeRecorded, c.say(editID, chat.IncomeRecordedText(view), buttons, rec.ID)), nil
}

// incomeAnswered serves Pemasukan on "Ini pemasukan?" (AC-039-3). ok is false when the
// draft no longer reads as income.
func (c *convo) incomeAnswered(ctx context.Context, dr *ChatDraft) (result, bool, error) {
	h, err := c.uc.History.Income(ctx, c.a.HouseholdID, c.a.UserID)
	if err != nil {
		return result{}, true, err
	}
	in, ok := parser.ParseIncomeWords(dr.Text, dr.Ref, h)
	if !ok {
		return result{}, false, nil
	}
	r, err := c.recordIncome(ctx, in, h, dr, c.in.MessageID)
	return r, true, err
}

// expenseAnswered serves Pengeluaran on "Ini pemasukan?": the text is an expense entry,
// recorded when nothing blocks it, else asked about like any draft (SRS-CHT-003, 004).
func (c *convo) expenseAnswered(ctx context.Context, dr *ChatDraft) (result, error) {
	d, h, err := c.rebuild(ctx, dr)
	if err != nil {
		return result{}, err
	}
	if !d.Blocking() {
		if err := markDuplicate(ctx, c.uc.History, c.a.HouseholdID, &d); err != nil {
			return result{}, err
		}
		return c.record(ctx, d, dr, c.in.MessageID)
	}
	q, buttons := question(d, h, dr.ID, dr.Rev)
	return c.one(OutcomeDraft, c.say(c.in.MessageID, q, buttons, dr.ID)), nil
}

// correctIncome applies a correction to a recorded income (BR-036 rule 3): amount
// (`harga 6jt`), category (against income categories) and date; item commands are
// refused. retry asks the caller to read the income again after a version conflict.
func (c *convo) correctIncome(ctx context.Context, e *ChatEntry, cmd chat.Command, rec RecordedTx, attempt int) (result, bool, error) {
	next := NewIncome{CategoryID: rec.CategoryID, Date: rec.Date, Amount: rec.Total}
	switch {
	case cmd.Kind == chat.KindPrice && cmd.Item == "":
		next.Amount = cmd.Amount
	case cmd.Kind == chat.KindCategory:
		h, err := c.uc.History.Income(ctx, c.a.HouseholdID, c.a.UserID)
		if err != nil {
			return result{}, false, err
		}
		id, ok := parser.ResolveCategory(cmd.Text, h.Categories)
		if !ok {
			return c.text(OutcomeNotUnderstood, chat.IncomeUnknownCategory(cmd.Text, activeIncomeNames(h))), false, nil
		}
		next.CategoryID = id
	case cmd.Kind == chat.KindDate:
		d, ok := parser.DateOf(cmd.Text, c.ref)
		if !ok {
			return c.text(OutcomeNotUnderstood, chat.FixUnreadable), false, nil
		}
		if d.After(c.ref) {
			return c.text(OutcomeNotUnderstood, chat.IncomeFutureDate), false, nil
		}
		next.Date = d
	default:
		return c.text(OutcomeNotUnderstood, chat.IncomeItemCommand), false, nil
	}
	upd, err := c.uc.Writer.UpdateIncome(ctx, c.a, e.TransactionID, rec.Version, next)
	if ae, ok := apperr.As(err); ok {
		switch {
		case ae.Kind == apperr.KindConflict && attempt == 0:
			return result{}, true, nil
		case ae.Kind == apperr.KindForbidden:
			return c.text(OutcomeRefused, chat.Refused), false, nil
		case ae.Kind == apperr.KindNotFound:
			return c.text(OutcomeIgnored, chat.Deleted), false, nil
		case ae.Kind != apperr.KindInternal:
			return c.text(OutcomeFailed, chat.UpdateFailed), false, nil
		}
	}
	if err != nil {
		return result{}, false, err
	}
	view := chat.IncomeRecorded{Amount: upd.Total, Category: upd.Category, Date: upd.Date}
	if err := c.uc.State.UpdateEntrySummary(ctx, upd.ID, chat.IncomeSummary(view)); err != nil {
		return result{}, false, err
	}
	buttons := [][]Button{{{Text: chat.ButtonCancel, Data: "x:" + upd.ID.String()}}}
	return c.one(OutcomeCorrected, c.send(chat.IncomeCorrectedText(view), buttons, upd.ID)), false, nil
}
