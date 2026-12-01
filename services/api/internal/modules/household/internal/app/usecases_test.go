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
	removed    map[ids.ID]bool
	failCreate error
	failRead   error
}

func (r *repo) active(hid ids.ID) []*NewMember {
	var out []*NewMember
	for i := range r.members {
		if m := &r.members[i]; m.HouseholdID == hid && !r.removed[m.ID] {
			out = append(out, m)
		}
	}
	return out
}
func (r *repo) Update(_ context.Context, hid ids.ID, name, tz *string, _ time.Time) error {
	h := r.households[hid]
	if name != nil {
		h.Name = *name
	}
	if tz != nil {
		h.Timezone = *tz
	}
	r.households[hid] = h
	return nil
}
func (r *repo) LockOwners(_ context.Context, hid ids.ID) ([]ids.ID, error) {
	var out []ids.ID
	for _, m := range r.active(hid) {
		if m.Role == actor.RoleOwner {
			out = append(out, m.UserID)
		}
	}
	return out, nil
}
func (r *repo) MemberForUpdate(_ context.Context, hid, mid ids.ID) (domain.Member, error) {
	for _, m := range r.active(hid) {
		if m.ID == mid {
			return domain.Member{ID: m.ID, HouseholdID: hid, UserID: m.UserID, Role: m.Role, JoinedAt: m.JoinedAt}, nil
		}
	}
	return domain.Member{}, ErrNotFound
}
func (r *repo) SetRole(_ context.Context, hid, mid ids.ID, role actor.Role) error {
	for _, m := range r.active(hid) {
		if m.ID == mid {
			m.Role = role
		}
	}
	return nil
}
func (r *repo) Remove(_ context.Context, _, mid, _ ids.ID, _ time.Time) error {
	r.removed[mid] = true
	return nil
}
func (r *repo) Members(_ context.Context, hid ids.ID) ([]domain.Member, error) {
	var out []domain.Member
	for _, m := range r.active(hid) {
		out = append(out, domain.Member{ID: m.ID, HouseholdID: hid, UserID: m.UserID, Role: m.Role, JoinedAt: m.JoinedAt})
	}
	return out, nil
}

func (r *repo) ShareHousehold(_ context.Context, a, b ids.ID) (bool, error) {
	for _, ma := range r.members {
		if ma.UserID != a || r.removed[ma.ID] {
			continue
		}
		for _, mb := range r.active(ma.HouseholdID) {
			if mb.UserID == b {
				return true, nil
			}
		}
	}
	return false, nil
}

type directory map[ids.ID]UserInfo

func (d directory) Users(_ context.Context, userIDs []ids.ID) (map[ids.ID]UserInfo, error) {
	out := map[ids.ID]UserInfo{}
	for _, id := range userIDs {
		if u, ok := d[id]; ok {
			out[id] = u
		}
	}
	return out, nil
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
	for _, m := range r.active(hid) {
		if m.UserID == uid {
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
	removed []ids.ID
	joined  []ids.ID
	issued  []Issued
	// onIssue simulates the email subscriber (after commit in production).
	onIssue func(Issued)
	err     error
}

func (p *publisher) InvitationIssued(_ context.Context, e Issued) error {
	p.issued = append(p.issued, e)
	if p.onIssue != nil {
		p.onIssue(e)
	}
	return nil
}

func (p *publisher) MemberJoined(_ context.Context, _, uid ids.ID, _ actor.Role) error {
	p.joined = append(p.joined, uid)
	return nil
}

func (p *publisher) MemberRemoved(_ context.Context, _, uid ids.ID) error {
	p.removed = append(p.removed, uid)
	return nil
}

func (p *publisher) HouseholdCreated(_ context.Context, e Created) error {
	p.created = append(p.created, e)
	return p.err
}

var t0 = time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)

func newDeps() (*Deps, *repo, *publisher, *fakeClock) {
	r := &repo{households: map[ids.ID]domain.Household{}, removed: map[ids.ID]bool{}}
	p := &publisher{}
	c := &fakeClock{t: t0}
	return &Deps{UoW: uow{}, Households: r, Events: p, Users: directory{}, Clock: c}, r, p, c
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

type fixture struct {
	d             *Deps
	r             *repo
	p             *publisher
	hid           ids.ID
	owner, member actor.Actor
	ownerM, memM  ids.ID
}

// newHousehold: Ani owns a household, Budi is a member.
func newHousehold(t *testing.T) fixture {
	t.Helper()
	d, r, p, c := newDeps()
	ani, budi := ids.New(), ids.New()
	d.Users = directory{ani: {FullName: "Ani Lestari", Email: "ani@mail.test"}, budi: {FullName: "Budi", Email: "budi@mail.test"}}
	m, err := CreateHousehold{d}.Execute(context.Background(), CreateCmd{UserID: ani, Name: "Keluarga Ani"})
	if err != nil {
		t.Fatal(err)
	}
	hid := m.Household.ID
	c.t = t0.Add(time.Hour)
	budiM := ids.New()
	r.members = append(r.members, NewMember{ID: budiM, HouseholdID: hid, UserID: budi, Role: actor.RoleMember, JoinedAt: c.t})
	return fixture{d: d, r: r, p: p, hid: hid, ownerM: r.members[0].ID, memM: budiM,
		owner: actor.Actor{UserID: ani, HouseholdID: hid, Role: actor.RoleOwner}, member: actor.Actor{UserID: budi, HouseholdID: hid, Role: actor.RoleMember}}
}

func kindCode(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := apperr.As(err); ok {
		return e.Code
	}
	return "internal"
}

// AC-007-1.
func TestListMembers(t *testing.T) {
	t.Parallel()
	f := newHousehold(t)
	got, err := ListMembers{f.d}.Execute(context.Background(), f.member)
	if err != nil || len(got) != 2 || got[0].User.FullName != "Ani Lestari" || got[0].Role != actor.RoleOwner || got[1].User.Email != "budi@mail.test" {
		t.Fatalf("members = %+v, %v", got, err)
	}
	f.d.Users = directory{}
	if _, err := (ListMembers{f.d}).Execute(context.Background(), f.member); err == nil {
		t.Fatal("a member without a user must be an error")
	}
}

// AC-007-2, AC-007-3, SRS §4.
func TestChangeMemberRole(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHousehold(t)
	uc := ChangeMemberRole{f.d}
	if _, err := uc.Execute(ctx, f.owner, ChangeRoleCmd{MemberID: f.ownerM, Role: "member"}); kindCode(err) != "last_owner" {
		t.Fatalf("only owner demotes self: %v", err)
	}
	if _, err := uc.Execute(ctx, f.member, ChangeRoleCmd{MemberID: f.memM, Role: "owner"}); kindCode(err) != "forbidden" {
		t.Fatalf("member promotes self: %v", err)
	}
	if _, err := uc.Execute(ctx, f.owner, ChangeRoleCmd{MemberID: f.memM, Role: "admin"}); kindCode(err) != "validation_failed" {
		t.Fatalf("bad role: %v", err)
	}
	if _, err := uc.Execute(ctx, f.owner, ChangeRoleCmd{MemberID: ids.New(), Role: "owner"}); kindCode(err) != "not_found" {
		t.Fatalf("unknown member: %v", err)
	}
	v, err := uc.Execute(ctx, f.owner, ChangeRoleCmd{MemberID: f.memM, Role: "owner"})
	if err != nil || v.Role != actor.RoleOwner || v.User.FullName != "Budi" {
		t.Fatalf("promote: %+v, %v", v, err)
	}
	// Two owners now: Ani may step down. A stale actor role is re-read under lock.
	if _, err := uc.Execute(ctx, f.owner, ChangeRoleCmd{MemberID: f.ownerM, Role: "member"}); err != nil {
		t.Fatalf("demote self with another owner: %v", err)
	}
	if _, err := uc.Execute(ctx, f.owner, ChangeRoleCmd{MemberID: f.memM, Role: "member"}); kindCode(err) != "forbidden" {
		t.Fatalf("demoted owner with a stale actor must be forbidden: %v", err)
	}
}

// AC-007-3, AC-007-4, AC-008-2.
func TestRemoveMember(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHousehold(t)
	uc := RemoveMember{f.d}
	if err := uc.Execute(ctx, f.member, f.ownerM); kindCode(err) != "forbidden" {
		t.Fatalf("member removes owner: %v", err)
	}
	if err := uc.Execute(ctx, f.owner, f.ownerM); kindCode(err) != "last_owner" {
		t.Fatalf("only owner leaves: %v", err)
	}
	if err := uc.Execute(ctx, f.member, f.memM); err != nil {
		t.Fatalf("member leaves: %v", err)
	}
	if len(f.p.removed) != 1 || f.p.removed[0] != f.member.UserID {
		t.Fatalf("MemberRemoved = %v", f.p.removed)
	}
	if err := uc.Execute(ctx, f.owner, f.memM); kindCode(err) != "not_found" {
		t.Fatalf("removing twice: %v", err)
	}
	if _, ok, _ := (ResolveMembership{f.d}).Execute(ctx, f.member.UserID, f.hid); ok {
		t.Fatal("a removed member must lose access (AC-007-4)")
	}
}

// AC-008-1, AC-008-3, SRS-HH-014.
func TestUpdateHousehold(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newHousehold(t)
	uc := UpdateHousehold{f.d}
	if _, err := uc.Execute(ctx, f.member, UpdateCmd{Name: ptr("Baru")}); kindCode(err) != "forbidden" {
		t.Fatalf("member edits: %v", err)
	}
	if _, err := uc.Execute(ctx, f.owner, UpdateCmd{}); kindCode(err) != "validation_failed" {
		t.Fatalf("empty update: %v", err)
	}
	if _, err := uc.Execute(ctx, f.owner, UpdateCmd{Name: ptr("A"), Timezone: ptr("Nope/Zone")}); kindCode(err) != "validation_failed" {
		t.Fatalf("invalid update: %v", err)
	}
	m, err := uc.Execute(ctx, f.owner, UpdateCmd{Timezone: ptr("Asia/Makassar")})
	if err != nil || m.Household.Name != "Keluarga Ani" || m.Household.Timezone != "Asia/Makassar" {
		t.Fatalf("tz only: %+v, %v", m, err)
	}
	m, err = uc.Execute(ctx, f.owner, UpdateCmd{Name: ptr("  Rumah   Ani ")})
	if err != nil || m.Household.Name != "Rumah Ani" || m.Household.Timezone != "Asia/Makassar" {
		t.Fatalf("name only: %+v, %v", m, err)
	}
}
