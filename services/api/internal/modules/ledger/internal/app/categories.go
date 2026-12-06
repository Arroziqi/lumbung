package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// SeedDefaults creates the default categories of a new household (SRS-HH-003,
// SRS-CAT-001). It runs inside the household's create transaction (HouseholdCreated,
// sync-in-tx) and is idempotent: a household that has categories is left alone.
type SeedDefaults struct{ *Deps }

// Execute inserts the nine defaults when the household has none.
func (uc SeedDefaults) Execute(ctx context.Context, householdID ids.ID) error {
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		n, err := uc.Categories.Count(ctx, householdID)
		if err != nil || n > 0 {
			return err
		}
		now := uc.Clock.Now().UTC()
		for _, d := range append(append([]domain.Category{}, domain.DefaultCategories...), domain.DefaultIncomeCategories...) {
			c := d
			c.ID, c.HouseholdID = ids.New(), householdID
			if err := uc.Categories.Create(ctx, c, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// ListCategories lists a household's categories by sort order, then name (any member).
type ListCategories struct{ *Deps }

// Execute returns active categories, plus archived ones when asked.
// kind is domain.KindExpense, domain.KindIncome or "" for both (SRS-INC-002).
func (uc ListCategories) Execute(ctx context.Context, a actor.Actor, includeArchived bool, kind string) ([]domain.Category, error) {
	switch kind {
	case "", domain.KindExpense, domain.KindIncome:
	default:
		return nil, apperr.Validation(apperr.FieldError{Field: "kind", Code: "invalid_format"})
	}
	return uc.Categories.List(ctx, a.HouseholdID, includeArchived, kind)
}

// CategoryInput is the create/update payload; nil fields are not given.
type CategoryInput struct {
	Name, Icon, Color *string
	// IconSet / ColorSet tell "sent as null" apart from "not sent" on update.
	IconSet, ColorSet bool
	SortOrder         *int
	// Kind is set on create only: domain.KindExpense (default) or domain.KindIncome.
	Kind string
}

func validate(in CategoryInput, requireName bool) (name *string, icon, color *string, err error) {
	var e1, e2, e3, e4 *apperr.FieldError
	if in.Name != nil || requireName {
		var n string
		raw := ""
		if in.Name != nil {
			raw = *in.Name
		}
		n, e1 = domain.NormalizeCategoryName("name", raw)
		name = &n
	}
	icon, e2 = domain.NormalizeIcon(in.Icon)
	color, e3 = domain.NormalizeColor(in.Color)
	if in.SortOrder != nil {
		e4 = domain.ValidateSortOrder("sort_order", *in.SortOrder)
	}
	return name, icon, color, domain.Collect(e1, e2, e3, e4)
}

// CreateCategory adds a category (owner, SRS-CAT-002, AC-014-1, AC-014-2, AC-014-4).
// Without sort_order it goes after the existing ones.
type CreateCategory struct{ *Deps }

// Execute validates and stores the category; a duplicate active name is a conflict.
func (uc CreateCategory) Execute(ctx context.Context, a actor.Actor, in CategoryInput) (domain.Category, error) {
	if !a.IsOwner() {
		return domain.Category{}, apperr.Forbidden() // OQ-06: owner-only
	}
	name, icon, color, err := validate(in, true)
	if err != nil {
		return domain.Category{}, err
	}
	kind := in.Kind
	switch kind {
	case "":
		kind = domain.KindExpense
	case domain.KindExpense, domain.KindIncome:
	default:
		return domain.Category{}, apperr.Validation(apperr.FieldError{Field: "kind", Code: "invalid_format"})
	}
	c := domain.Category{ID: ids.New(), HouseholdID: a.HouseholdID, Name: *name, Icon: icon, Color: color, Kind: kind}
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		if in.SortOrder != nil {
			c.SortOrder = *in.SortOrder
		} else {
			all, err := uc.Categories.List(ctx, a.HouseholdID, true, kind)
			if err != nil {
				return err
			}
			for _, x := range all {
				c.SortOrder = max(c.SortOrder, x.SortOrder+1)
			}
			c.SortOrder = min(c.SortOrder, 999)
		}
		return uc.Categories.Create(ctx, c, uc.Clock.Now().UTC())
	})
	if errors.Is(err, ErrNameTaken) {
		return domain.Category{}, domain.CategoryNameTaken()
	}
	return c, err
}

// UpdateCategory changes name, icon, color or sort order (owner, SRS-CAT-002).
type UpdateCategory struct{ *Deps }

// Execute applies the given fields; at least one is required.
func (uc UpdateCategory) Execute(ctx context.Context, a actor.Actor, id ids.ID, in CategoryInput) (domain.Category, error) {
	if !a.IsOwner() {
		return domain.Category{}, apperr.Forbidden()
	}
	if in.Name == nil && !in.IconSet && !in.ColorSet && in.SortOrder == nil {
		return domain.Category{}, apperr.Validation(apperr.FieldError{Field: "body", Code: "required"})
	}
	name, icon, color, err := validate(in, false)
	if err != nil {
		return domain.Category{}, err
	}
	var c domain.Category
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		var err error
		c, err = uc.Categories.ForUpdate(ctx, a.HouseholdID, id)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		if name != nil {
			c.Name = *name
		}
		if in.IconSet {
			c.Icon = icon
		}
		if in.ColorSet {
			c.Color = color
		}
		if in.SortOrder != nil {
			c.SortOrder = *in.SortOrder
		}
		return uc.Categories.Update(ctx, c, uc.Clock.Now().UTC())
	})
	if errors.Is(err, ErrNameTaken) {
		return domain.Category{}, domain.CategoryNameTaken()
	}
	return c, err
}

// ArchiveCategory archives a category (owner, SRS-CAT-004, 005, AC-014-3). It is never
// deleted; archiving twice is harmless.
type ArchiveCategory struct{ *Deps }

// Execute sets archived_at when the category is active.
func (uc ArchiveCategory) Execute(ctx context.Context, a actor.Actor, id ids.ID) error {
	if !a.IsOwner() {
		return apperr.Forbidden()
	}
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		if _, err := uc.Categories.ForUpdate(ctx, a.HouseholdID, id); errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		} else if err != nil {
			return err
		}
		return uc.Categories.Archive(ctx, a.HouseholdID, id, uc.Clock.Now().UTC())
	})
}
