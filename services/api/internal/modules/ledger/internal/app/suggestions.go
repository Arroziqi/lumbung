package app

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// SuggestionView is one suggestion with its category (nil when archived).
type SuggestionView struct {
	domain.Suggestion
	Category *domain.Category
}

// Suggestions is the answer of listItemSuggestions.
type Suggestions struct {
	Items            []SuggestionView
	CommonLineTotals []money.IDR
}

// ListSuggestions serves name and price suggestions for the entry form (SRS-TRX-014,
// AC-009-5): any member; items of the last 180 days in the household timezone.
type ListSuggestions struct{ *Deps }

// Execute validates q (≤ 100 characters) and limit (1–10, default 5) and ranks.
func (uc ListSuggestions) Execute(ctx context.Context, a actor.Actor, q, limit string) (Suggestions, error) {
	n := domain.DefaultSuggestions
	var errs []apperr.FieldError
	if limit != "" {
		v, err := strconv.Atoi(limit)
		if err != nil || v < 1 || v > domain.MaxSuggestions {
			errs = append(errs, apperr.FieldError{Field: "limit", Code: "out_of_range"})
		}
		n = v
	}
	if utf8.RuneCountInString(strings.TrimSpace(q)) > 100 {
		errs = append(errs, apperr.FieldError{Field: "q", Code: "too_long"})
	}
	if len(errs) > 0 {
		return Suggestions{}, apperr.Validation(errs...)
	}
	rows, err := uc.Transactions.ItemUses(ctx, a.HouseholdID, domain.SuggestionSince(today(a, uc.Clock.Now())))
	if err != nil {
		return Suggestions{}, err
	}
	cats, err := uc.Categories.List(ctx, a.HouseholdID, false, domain.KindExpense)
	if err != nil {
		return Suggestions{}, err
	}
	active := map[string]domain.Category{}
	for _, c := range cats {
		active[c.ID.String()] = c
	}
	out := Suggestions{Items: []SuggestionView{}, CommonLineTotals: domain.CommonLineTotals(rows)}
	for _, s := range domain.Suggest(rows, q, n) {
		v := SuggestionView{Suggestion: s}
		if c, ok := active[s.CategoryID.String()]; ok {
			v.Category = &c
		}
		out.Items = append(out.Items, v)
	}
	return out, nil
}
