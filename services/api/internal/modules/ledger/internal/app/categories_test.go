package app

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

type uow struct{}

func (uow) Do(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type cats struct{ rows map[ids.ID]domain.Category }

func (s *cats) taken(c domain.Category) bool {
	for _, x := range s.rows {
		if x.ID != c.ID && x.HouseholdID == c.HouseholdID && x.IsIncome() == c.IsIncome() && !x.Archived() && strings.EqualFold(x.Name, c.Name) {
			return true
		}
	}
	return false
}
func (s *cats) Create(_ context.Context, c domain.Category, _ time.Time) error {
	if s.taken(c) {
		return ErrNameTaken
	}
	s.rows[c.ID] = c
	return nil
}
func (s *cats) List(_ context.Context, hid ids.ID, all bool, kind string) ([]domain.Category, error) {
	var out []domain.Category
	for _, c := range s.rows {
		k := c.Kind
		if k == "" {
			k = domain.KindExpense
		}
		if c.HouseholdID == hid && (all || !c.Archived()) && (kind == "" || kind == k) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SortOrder < out[j].SortOrder })
	return out, nil
}
func (s *cats) ForUpdate(_ context.Context, hid, id ids.ID) (domain.Category, error) {
	c, ok := s.rows[id]
	if !ok || c.HouseholdID != hid {
		return domain.Category{}, ErrNotFound
	}
	return c, nil
}
func (s *cats) ForShare(ctx context.Context, hid, id ids.ID) (domain.Category, error) {
	return s.ForUpdate(ctx, hid, id)
}
func (s *cats) Update(_ context.Context, c domain.Category, _ time.Time) error {
	if s.taken(c) {
		return ErrNameTaken
	}
	s.rows[c.ID] = c
	return nil
}
func (s *cats) Archive(_ context.Context, _, id ids.ID, now time.Time) error {
	c := s.rows[id]
	if c.ArchivedAt == nil {
		c.ArchivedAt = &now
	}
	s.rows[id] = c
	return nil
}
func (s *cats) Count(_ context.Context, hid ids.ID) (int, error) {
	n := 0
	for _, c := range s.rows {
		if c.HouseholdID == hid {
			n++
		}
	}
	return n, nil
}

func setup() (*Deps, *cats, actor.Actor, actor.Actor) {
	s := &cats{rows: map[ids.ID]domain.Category{}}
	d := &Deps{UoW: uow{}, Categories: s, Clock: &fakeClock{t: time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)}}
	hid := ids.New()
	return d, s, actor.Actor{UserID: ids.New(), HouseholdID: hid, Role: actor.RoleOwner}, actor.Actor{UserID: ids.New(), HouseholdID: hid, Role: actor.RoleMember}
}

func codeOf(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := apperr.As(err); ok {
		return e.Code
	}
	return "internal"
}

func sp(s string) *string { return &s }

// SRS-HH-003, AC-003-2: nine expense defaults, once; SRS-INC-002: three income defaults.
func TestSeedDefaults(t *testing.T) {
	t.Parallel()
	d, s, owner, _ := setup()
	for range 2 {
		if err := (SeedDefaults{d}).Execute(context.Background(), owner.HouseholdID); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := ListCategories{d}.Execute(context.Background(), owner, false, domain.KindExpense)
	if len(list) != 9 || len(s.rows) != 12 || list[0].Name != "Makan & Minum" || !list[0].IsDefault || list[0].HouseholdID != owner.HouseholdID {
		t.Fatalf("defaults = %+v", list)
	}
	income, _ := ListCategories{d}.Execute(context.Background(), owner, false, domain.KindIncome)
	if len(income) != 3 || income[0].Name != "Gaji" || !income[0].IsIncome() || income[2].Name != "Lainnya" {
		t.Fatalf("income defaults = %+v", income)
	}
	if _, err := (ListCategories{d}).Execute(context.Background(), owner, false, "x"); err == nil {
		t.Fatal("unknown kind accepted")
	}
}

// AC-014-1, AC-014-2, AC-014-3, AC-014-4, SRS-CAT-002..005.
func TestCategoryLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, _, owner, member := setup()
	_ = SeedDefaults{d}.Execute(ctx, owner.HouseholdID)

	if _, err := (CreateCategory{d}).Execute(ctx, member, CategoryInput{Name: sp("Jajan")}); codeOf(err) != "forbidden" {
		t.Fatalf("member creates: %v", err)
	}
	if _, err := (CreateCategory{d}).Execute(ctx, owner, CategoryInput{}); codeOf(err) != "validation_failed" {
		t.Fatalf("no name: %v", err)
	}
	if _, err := (CreateCategory{d}).Execute(ctx, owner, CategoryInput{Name: sp(" hiburan ")}); codeOf(err) != "category_name_taken" {
		t.Fatalf("duplicate: %v", err)
	}
	jajan, err := CreateCategory{d}.Execute(ctx, owner, CategoryInput{Name: sp("  Jajan   Anak "), Color: sp("#EA580C")})
	if err != nil || jajan.Name != "Jajan Anak" || jajan.SortOrder != 10 || jajan.IsDefault || *jajan.Color != "#EA580C" || jajan.Icon != nil {
		t.Fatalf("created = %+v, %v", jajan, err)
	}
	five := 5
	fixed, _ := CreateCategory{d}.Execute(ctx, owner, CategoryInput{Name: sp("Arisan"), SortOrder: &five})
	if fixed.SortOrder != 5 {
		t.Fatalf("explicit sort = %d", fixed.SortOrder)
	}

	if _, err := (UpdateCategory{d}).Execute(ctx, owner, jajan.ID, CategoryInput{}); codeOf(err) != "validation_failed" {
		t.Fatalf("empty update: %v", err)
	}
	if _, err := (UpdateCategory{d}).Execute(ctx, member, jajan.ID, CategoryInput{Name: sp("X")}); codeOf(err) != "forbidden" {
		t.Fatalf("member updates: %v", err)
	}
	if _, err := (UpdateCategory{d}).Execute(ctx, owner, ids.New(), CategoryInput{Name: sp("X")}); codeOf(err) != "not_found" {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := (UpdateCategory{d}).Execute(ctx, owner, jajan.ID, CategoryInput{Name: sp("Belanja")}); codeOf(err) != "category_name_taken" {
		t.Fatalf("rename to taken: %v", err)
	}
	up, err := UpdateCategory{d}.Execute(ctx, owner, jajan.ID, CategoryInput{IconSet: true, Icon: sp("cookie"), ColorSet: true})
	if err != nil || up.Name != "Jajan Anak" || *up.Icon != "cookie" || up.Color != nil {
		t.Fatalf("partial update = %+v, %v", up, err)
	}

	var hiburan domain.Category
	all, _ := ListCategories{d}.Execute(ctx, owner, false, domain.KindExpense)
	for _, c := range all {
		if c.Name == "Hiburan" {
			hiburan = c
		}
	}
	if err := (ArchiveCategory{d}).Execute(ctx, member, hiburan.ID); codeOf(err) != "forbidden" {
		t.Fatalf("member archives: %v", err)
	}
	if err := (ArchiveCategory{d}).Execute(ctx, owner, ids.New()); codeOf(err) != "not_found" {
		t.Fatalf("archive unknown: %v", err)
	}
	for range 2 {
		if err := (ArchiveCategory{d}).Execute(ctx, owner, hiburan.ID); err != nil {
			t.Fatalf("archive: %v", err)
		}
	}
	active, _ := ListCategories{d}.Execute(ctx, member, false, domain.KindExpense)
	withArchived, _ := ListCategories{d}.Execute(ctx, member, true, domain.KindExpense)
	if len(active) != 10 || len(withArchived) != 11 {
		t.Fatalf("active %d, all %d", len(active), len(withArchived))
	}
	// The name of an archived category is free again (SRS-CAT-003 counts active only).
	if _, err := (CreateCategory{d}).Execute(ctx, owner, CategoryInput{Name: sp("Hiburan")}); err != nil {
		t.Fatalf("reuse archived name: %v", err)
	}
}
