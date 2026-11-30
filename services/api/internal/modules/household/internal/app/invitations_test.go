package app

import (
	"context"
	"net/netip"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/domain"
	"lumbung/services/api/internal/platform/ratelimit"
)

type invStore struct {
	r    *repo
	rows []NewInvitation
}

func (s *invStore) Create(_ context.Context, n NewInvitation) error {
	s.rows = append(s.rows, n)
	return nil
}
func (s *invStore) List(_ context.Context, hid ids.ID) ([]domain.Invitation, error) {
	var out []domain.Invitation
	for i := len(s.rows) - 1; i >= 0; i-- {
		if s.rows[i].HouseholdID == hid {
			out = append(out, s.rows[i].Invitation)
		}
	}
	return out, nil
}
func (s *invStore) find(match func(NewInvitation) bool) (*NewInvitation, error) {
	for i := range s.rows {
		if match(s.rows[i]) {
			return &s.rows[i], nil
		}
	}
	return nil, ErrNotFound
}
func (s *invStore) ForUpdate(_ context.Context, hid, id ids.ID) (domain.Invitation, error) {
	n, err := s.find(func(n NewInvitation) bool { return n.ID == id && n.HouseholdID == hid })
	if err != nil {
		return domain.Invitation{}, err
	}
	return n.Invitation, nil
}
func (s *invStore) ByTokenHash(_ context.Context, h string) (domain.Invitation, string, error) {
	n, err := s.find(func(n NewInvitation) bool { return n.TokenHash == h })
	if err != nil {
		return domain.Invitation{}, "", err
	}
	return n.Invitation, s.r.households[n.HouseholdID].Name, nil
}
func (s *invStore) ByTokenHashForUpdate(ctx context.Context, h string) (domain.Invitation, error) {
	i, _, err := s.ByTokenHash(ctx, h)
	return i, err
}
func (s *invStore) Revoke(_ context.Context, _, id ids.ID, _ time.Time) error {
	n, _ := s.find(func(n NewInvitation) bool { return n.ID == id })
	n.Status = domain.StatusRevoked
	return nil
}
func (s *invStore) MarkAccepted(_ context.Context, id, _ ids.ID, _ time.Time) error {
	n, _ := s.find(func(n NewInvitation) bool { return n.ID == id })
	n.Status = domain.StatusAccepted
	return nil
}
func (s *invStore) IsActiveMember(ctx context.Context, hid, uid ids.ID) (bool, error) {
	_, err := s.r.ForMember(ctx, hid, uid)
	return err == nil, nil
}

func withInvitations(t *testing.T) (fixture, *invStore, *fakeClock) {
	t.Helper()
	f := newHousehold(t)
	s := &invStore{r: f.r}
	c := f.d.Clock.(*fakeClock)
	n := 0
	f.d.Invitations, f.d.Limiter, f.d.WebBaseURL = s, ratelimit.New(c), "http://localhost:3000/"
	f.d.NewToken = func() string { n++; return strings.Repeat("t", 40) + string(rune('a'+n)) }
	return f, s, c
}

var ip = netip.MustParseAddr("192.0.2.7")

// US-004 AC-004-1, AC-004-4, SRS-HH-007, SRS-HH-008.
func TestCreateAndListInvitations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f, s, c := withInvitations(t)
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.member, CreateInvitationCmd{}); kindCode(err) != "forbidden" {
		t.Fatalf("member creates: %v", err)
	}
	h := 200
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{ExpiresInHours: &h}); kindCode(err) != "validation_failed" {
		t.Fatalf("200 h: %v", err)
	}
	email := "budi@mail.test"
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{Email: &email}); kindCode(err) != "validation_failed" {
		t.Fatalf("email kind before it exists: %v", err)
	}
	got, err := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{})
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(got.URL, "http://localhost:3000/invite#t=")
	if token == got.URL || got.Kind != "link" || got.Status != "pending" || !got.ExpiresAt.Equal(c.t.Add(72*time.Hour)) || got.InvitedBy != f.owner.UserID {
		t.Fatalf("created = %+v", got)
	}
	if s.rows[0].TokenHash != domain.HashToken(token) || strings.Contains(s.rows[0].TokenHash, token) {
		t.Fatal("only the token hash may be stored")
	}

	c.t = c.t.Add(73 * time.Hour) // the first one expires (BR-012, listed lazily)
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{}); err != nil {
		t.Fatal(err)
	}
	all, _ := ListInvitations{f.d}.Execute(ctx, f.owner, "")
	if len(all) != 2 || all[0].Status != "pending" || all[1].Status != "expired" {
		t.Fatalf("list = %+v", all)
	}
	if exp, _ := (ListInvitations{f.d}).Execute(ctx, f.owner, "expired"); len(exp) != 1 || exp[0].ID != got.ID {
		t.Fatalf("expired filter = %+v", exp)
	}
	if _, err := (ListInvitations{f.d}).Execute(ctx, f.owner, "bogus"); kindCode(err) != "validation_failed" {
		t.Fatalf("bad filter: %v", err)
	}
	if _, err := (ListInvitations{f.d}).Execute(ctx, f.member, ""); kindCode(err) != "forbidden" {
		t.Fatalf("member lists: %v", err)
	}
}

// AC-004-2, AC-004-3, AC-006-1..4, SRS-HH-010, SRS-HH-012.
func TestPreviewAcceptRevoke(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f, _, c := withInvitations(t)
	cici := ids.New()
	f.d.Users.(directory)[cici] = UserInfo{FullName: "Cici"}
	inv, _ := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{})
	token := inv.URL[strings.Index(inv.URL, "#t=")+3:]

	p, err := PreviewInvitation{f.d}.Execute(ctx, token, ip)
	if err != nil || p.HouseholdName != "Keluarga Ani" || p.InviterName != "Ani Lestari" || p.Kind != "link" {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	if _, err := (PreviewInvitation{f.d}).Execute(ctx, "x"+token, ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("unknown token: %v", err)
	}
	if _, err := (AcceptInvitation{f.d}).Execute(ctx, f.member.UserID, token, ip); kindCode(err) != "already_member" {
		t.Fatalf("member accepts: %v", err)
	}
	m, err := AcceptInvitation{f.d}.Execute(ctx, cici, token, ip)
	if err != nil || m.Role != actor.RoleMember || m.Household.ID != f.hid || len(f.p.joined) != 1 || f.p.joined[0] != cici {
		t.Fatalf("accept = %+v, %v, joined %v", m, err, f.p.joined)
	}
	if _, err := (AcceptInvitation{f.d}).Execute(ctx, ids.New(), token, ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("second use: %v", err)
	}
	if _, err := (PreviewInvitation{f.d}).Execute(ctx, token, ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("preview after use: %v", err)
	}
	if err := (RevokeInvitation{f.d}).Execute(ctx, f.owner, inv.ID); kindCode(err) != "invitation_not_pending" {
		t.Fatalf("revoke used: %v", err)
	}

	second, _ := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{})
	if err := (RevokeInvitation{f.d}).Execute(ctx, f.member, second.ID); kindCode(err) != "forbidden" {
		t.Fatalf("member revokes: %v", err)
	}
	if err := (RevokeInvitation{f.d}).Execute(ctx, f.owner, ids.New()); kindCode(err) != "not_found" {
		t.Fatalf("unknown id: %v", err)
	}
	if err := (RevokeInvitation{f.d}).Execute(ctx, f.owner, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := (PreviewInvitation{f.d}).Execute(ctx, second.URL[strings.Index(second.URL, "#t=")+3:], ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("revoked: %v", err)
	}

	third, _ := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{})
	c.t = c.t.Add(72 * time.Hour)
	if _, err := (AcceptInvitation{f.d}).Execute(ctx, ids.New(), third.URL[strings.Index(third.URL, "#t=")+3:], ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("expired: %v", err)
	}
}

// Cross-cutting concerns §8: 10 per hour per IP for preview (and accept, separately).
func TestInvitationRateLimit(t *testing.T) {
	t.Parallel()
	f, _, _ := withInvitations(t)
	for i := 0; i < 10; i++ {
		if _, err := (PreviewInvitation{f.d}).Execute(context.Background(), strings.Repeat("z", 43), ip); kindCode(err) != "invitation_invalid" {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
	if _, err := (PreviewInvitation{f.d}).Execute(context.Background(), strings.Repeat("z", 43), ip); kindCode(err) != "rate_limited" {
		t.Fatalf("11th call: %v", err)
	}
	if _, err := (AcceptInvitation{f.d}).Execute(context.Background(), ids.New(), strings.Repeat("z", 43), ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("accept has its own budget: %v", err)
	}
	if _, err := (PreviewInvitation{f.d}).Execute(context.Background(), strings.Repeat("z", 43), netip.Addr{}); kindCode(err) != "invitation_invalid" {
		t.Fatalf("unknown IP has its own bucket: %v", err)
	}
}
