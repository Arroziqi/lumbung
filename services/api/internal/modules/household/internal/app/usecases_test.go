package app

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/domain"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

type uow struct{}

func (uow) Do(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type repo struct {
	households map[ids.ID]domain.Household
	members    []NewMember
	failCreate error
	failRead   error
}

func (r *repo) Create(_ context.Context, h domain.Household) error {
	if r.failCreate != nil {
		return r.failCreate
	}
	r.households[h.ID] = h
	return nil
}
func (r *repo) AddMember(_ context.Context, m NewMember) error {
	r.members = append(r.members, m)
	return nil
}
func (r *repo) ForMember(_ context.Context, hid, uid ids.ID) (domain.Membership, error) {
	if r.failRead != nil {
		return domain.Membership{}, r.failRead
	}
	for _, m := range r.members {
		if m.HouseholdID == hid && m.UserID == uid {
			return domain.Membership{Household: r.households[hid], Role: m.Role}, nil
		}
	}
	return domain.Membership{}, ErrNotFound
}
func (r *repo) ListForUser(_ context.Context, uid ids.ID) ([]domain.Membership, error) {
	var out []domain.Membership
	ms := append([]NewMember(nil), r.members...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].JoinedAt.Before(ms[j].JoinedAt) })
	for _, m := range ms {
		if m.UserID == uid {
			out = append(out, domain.Membership{Household: r.households[m.HouseholdID], Role: m.Role})
		}
	}
	return out, nil
}

type publisher struct {
	created []Created
	err     error
}

func (p *publisher) HouseholdCreated(_ context.Context, e Created) error {
	p.created = append(p.created, e)
	return p.err
}

var t0 = time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)

func newDeps() (*Deps, *repo, *publisher, *fakeClock) {
	r := &repo{households: map[ids.ID]domain.Household{}}
	p := &publisher{}
	c := &fakeClock{t: t0}
	return &Deps{UoW: uow{}, Households: r, Events: p, Clock: c}, r, p, c
}

func ptr(s string) *string { return &s }

// US-003 AC-003-1, AC-003-4; SRS-HH-002, SRS-HH-003.
func TestCreateHousehold(t *testing.T) {
	t.Parallel()
	d, r, p, _ := newDeps()
	uid := ids.New()
	m, err := CreateHousehold{d}.Execute(context.Background(), CreateCmd{UserID: uid, Name: " Keluarga  Ani "})
	if err != nil {
		t.Fatal(err)
	}
	h := m.Household
	if m.Role != actor.RoleOwner || h.Name != "Keluarga Ani" || h.Timezone != "Asia/Jakarta" || h.Currency != "IDR" || h.CreatedBy != uid || !h.CreatedAt.Equal(t0) {
		t.Fatalf("membership = %+v", m)
	}
	if len(r.members) != 1 || r.members[0].UserID != uid || r.members[0].Role != actor.RoleOwner || r.members[0].HouseholdID != h.ID {
		t.Fatalf("members = %+v; want the creator as owner", r.members)
	}
	if len(p.created) != 1 || p.created[0] != (Created{HouseholdID: h.ID, CreatedBy: uid, Timezone: "Asia/Jakarta"}) {
		t.Fatalf("events = %+v", p.created)
	}
}

// AC-003-3 and an invalid timezone: nothing is stored or published.
func TestCreateHousehold_Validation(t *testing.T) {
	t.Parallel()
	d, r, p, _ := newDeps()
	_, err := CreateHousehold{d}.Execute(context.Background(), CreateCmd{UserID: ids.New(), Name: "A", Timezone: ptr("Mars/Olympus")})
	e, ok := apperr.As(err)
	if !ok || e.Kind != apperr.KindValidation || len(e.Fields) != 2 || e.Fields[0].Field != "name" || e.Fields[1].Code != "invalid_timezone" {
		t.Fatalf("err = %v", err)
	}
	if len(r.households)+len(r.members)+len(p.created) != 0 {
		t.Fatal("nothing must be written on validation failure")
	}
}

// A failing sync subscriber or repository aborts the use case (SRS-HH-003 atomicity).
func TestCreateHousehold_Failures(t *testing.T) {
	t.Parallel()
	d, _, p, _ := newDeps()
	p.err = errors.New("seed failed")
	if _, err := (CreateHousehold{d}).Execute(context.Background(), CreateCmd{UserID: ids.New(), Name: "Rumah", Timezone: ptr("Asia/Makassar")}); err == nil {
		t.Fatal("publisher error must fail the use case")
	}
	d, r, _, _ := newDeps()
	r.failCreate = errors.New("db down")
	if _, err := (CreateHousehold{d}).Execute(context.Background(), CreateCmd{UserID: ids.New(), Name: "Rumah"}); err == nil || len(r.members) != 0 {
		t.Fatal("repository error must fail before adding the owner")
	}
}

// OQ-11: several households, oldest membership first; GetHousehold and the resolver
// answer only for members (SRS-HH-013).
func TestListGetResolve(t *testing.T) {
	t.Parallel()
	d, r, _, c := newDeps()
	ctx := context.Background()
	ani, budi := ids.New(), ids.New()
	first, _ := CreateHousehold{d}.Execute(ctx, CreateCmd{UserID: ani, Name: "Pertama", Timezone: ptr("Asia/Jayapura")})
	c.t = t0.Add(time.Hour)
	second, _ := CreateHousehold{d}.Execute(ctx, CreateCmd{UserID: ani, Name: "Kedua"})

	list, err := ListMyHouseholds{d}.Execute(ctx, ani)
	if err != nil || len(list) != 2 || list[0].Household.ID != first.Household.ID || list[1].Household.ID != second.Household.ID {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if list, _ := (ListMyHouseholds{d}).Execute(ctx, budi); len(list) != 0 {
		t.Fatalf("budi has no household, got %+v", list)
	}

	a, ok, err := ResolveMembership{d}.Execute(ctx, ani, first.Household.ID)
	if err != nil || !ok || a.Role != actor.RoleOwner || a.Timezone.String() != "Asia/Jayapura" || a.HouseholdID != first.Household.ID || a.UserID != ani {
		t.Fatalf("resolve = %+v, %v, %v", a, ok, err)
	}
	if _, ok, err := (ResolveMembership{d}).Execute(ctx, budi, first.Household.ID); ok || err != nil {
		t.Fatalf("non-member must resolve to ok=false, got %v, %v", ok, err)
	}

	got, err := GetHousehold{d}.Execute(ctx, a)
	if err != nil || got.Household.Name != "Pertama" || got.Role != actor.RoleOwner {
		t.Fatalf("get = %+v, %v", got, err)
	}
	_, err = GetHousehold{d}.Execute(ctx, actor.Actor{UserID: budi, HouseholdID: first.Household.ID})
	if e, ok := apperr.As(err); !ok || e.Kind != apperr.KindNotFound {
		t.Fatalf("get by non-member = %v; want not_found", err)
	}

	r.failRead = errors.New("db down")
	if _, _, err := (ResolveMembership{d}).Execute(ctx, ani, first.Household.ID); err == nil {
		t.Fatal("repository error must surface")
	}
	r.failRead = nil
	h := r.households[first.Household.ID]
	h.Timezone = "Bad/Zone"
	r.households[first.Household.ID] = h
	if _, _, err := (ResolveMembership{d}).Execute(ctx, ani, first.Household.ID); err == nil {
		t.Fatal("a stored invalid timezone must surface as an error")
	}
}
