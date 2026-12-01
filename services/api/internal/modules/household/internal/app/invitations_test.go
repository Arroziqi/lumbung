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
func (s *invStore) CountPendingLocked(_ context.Context, hid ids.ID, now time.Time) (int, error) {
	n := 0
	for _, r := range s.rows {
		if r.HouseholdID == hid && r.Usable(now) {
			n++
		}
	}
	return n, nil
}
func (s *invStore) Get(ctx context.Context, hid, id ids.ID) (domain.Invitation, error) {
	return s.ForUpdate(ctx, hid, id)
}
func (s *invStore) Reissue(_ context.Context, _, id ids.ID, hash string, exp time.Time) error {
	n, _ := s.find(func(n NewInvitation) bool { return n.ID == id })
	n.TokenHash, n.ExpiresAt = hash, exp
	return nil
}
func (s *invStore) MarkSent(_ context.Context, id ids.ID, at time.Time) error {
	n, _ := s.find(func(n NewInvitation) bool { return n.ID == id })
	n.LastSentAt = &at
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

// US-004 AC-004-1, AC-004-4, SRS-HH-006 (link kind), SRS-HH-007, SRS-HH-008.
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
	bad := "budi"
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{Email: &bad}); kindCode(err) != "validation_failed" {
		t.Fatalf("bad email: %v", err)
	}
	got, err := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{})
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(got.URL, "http://localhost:3000/invite#t=")
	if token == got.URL || got.Kind != "link" || got.Delivery != DeliveryNotApplicable || got.Status != "pending" || !got.ExpiresAt.Equal(c.t.Add(72*time.Hour)) || got.InvitedBy != f.owner.UserID {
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

func tokenIn(url string) string { return url[strings.Index(url, "#t=")+3:] }

// US-005, SRS-HH-006 (email kind): AC-005-1 (email sent), AC-005-2 (send fails, invitation stays), AC-005-3
// (other address), AC-005-4 (resend), SRS-HH-012 (email hint), SRS-HH-016 (limit).
func TestEmailInvitations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f, _, c := withInvitations(t)
	budi, cici := ids.New(), ids.New()
	dir := f.d.Users.(directory)
	dir[budi] = UserInfo{FullName: "Budi", Email: "BUDI@mail.test"}
	dir[cici] = UserInfo{FullName: "Cici", Email: "cici@mail.test"}
	sending := true
	f.p.onIssue = func(e Issued) {
		if sending {
			_ = (RecordInvitationSent{f.d}).Execute(ctx, e.InvitationID)
		}
	}

	email := " budi@mail.test "
	got, err := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{Email: &email})
	if err != nil || got.Kind != "email" || *got.Email != "budi@mail.test" || got.Delivery != DeliverySent || got.LastSentAt == nil {
		t.Fatalf("created = %+v, %v", got, err)
	}
	mail := f.p.issued[0]
	if mail.Email != "budi@mail.test" || mail.InviterName != "Ani Lestari" || mail.HouseholdName != "Keluarga Ani" || mail.URL != got.URL || !mail.ExpiresAt.Equal(got.ExpiresAt) {
		t.Fatalf("issued = %+v", mail)
	}
	p, err := PreviewInvitation{f.d}.Execute(ctx, tokenIn(got.URL), ip)
	if err != nil || p.Kind != "email" || p.EmailHint == nil || *p.EmailHint != "b***@mail.test" {
		t.Fatalf("preview = %+v, %v", p, err)
	}

	if _, err := (AcceptInvitation{f.d}).Execute(ctx, cici, tokenIn(got.URL), ip); kindCode(err) != "invitation_email_mismatch" {
		t.Fatalf("other address: %v", err)
	}

	// Resend: new token, old one stops working, expiry 72 h from now.
	c.t = c.t.Add(10 * time.Hour)
	re, err := ResendInvitation{f.d}.Execute(ctx, f.owner, got.ID)
	if err != nil || re.URL == got.URL || re.Delivery != DeliverySent || !re.ExpiresAt.Equal(c.t.Truncate(time.Microsecond).Add(72*time.Hour)) || len(f.p.issued) != 2 {
		t.Fatalf("resend = %+v, %v", re, err)
	}
	if _, err := (PreviewInvitation{f.d}).Execute(ctx, tokenIn(got.URL), ip); kindCode(err) != "invitation_invalid" {
		t.Fatalf("old token after resend: %v", err)
	}

	// The provider fails: the invitation stays, delivery failed (AC-005-2).
	sending = false
	c.t = c.t.Add(time.Minute)
	re2, err := ResendInvitation{f.d}.Execute(ctx, f.owner, got.ID)
	if err != nil || re2.Delivery != DeliveryFailed {
		t.Fatalf("failed resend = %+v, %v", re2, err)
	}
	other := "dede@mail.test"
	failed, err := CreateInvitation{f.d}.Execute(ctx, f.owner, CreateInvitationCmd{Email: &other})
	if err != nil || failed.Delivery != DeliveryFailed || failed.LastSentAt != nil {
		t.Fatalf("failed create = %+v, %v", failed, err)
	}

	// SRS-HH-016: 3 resends per hour per invitation.
	if _, err := (ResendInvitation{f.d}).Execute(ctx, f.owner, got.ID); err != nil {
		t.Fatalf("third resend: %v", err)
	}
	if _, err := (ResendInvitation{f.d}).Execute(ctx, f.owner, got.ID); kindCode(err) != "rate_limited" {
		t.Fatalf("fourth resend: %v", err)
	}

	// Accepted with a matching address in another letter case (SRS-HH-009).
	sending = true
	c.t = c.t.Add(2 * time.Hour)
	fresh, _ := ResendInvitation{f.d}.Execute(ctx, f.owner, got.ID)
	if m, err := (AcceptInvitation{f.d}).Execute(ctx, budi, tokenIn(fresh.URL), ip); err != nil || m.Household.ID != f.hid {
		t.Fatalf("accept = %+v, %v", m, err)
	}
	if _, err := (ResendInvitation{f.d}).Execute(ctx, f.owner, got.ID); kindCode(err) != "invitation_not_pending" {
		t.Fatalf("resend accepted: %v", err)
	}
	if _, err := (ResendInvitation{f.d}).Execute(ctx, f.member, got.ID); kindCode(err) != "forbidden" {
		t.Fatalf("member resends: %v", err)
	}
	if _, err := (ResendInvitation{f.d}).Execute(ctx, f.owner, ids.New()); kindCode(err) != "not_found" {
		t.Fatalf("unknown: %v", err)
	}
}

// SRS-HH-015: at most 20 pending unexpired invitations.
func TestInvitationLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f, _, c := withInvitations(t)
	for i := 0; i < 20; i++ {
		if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{}); err != nil {
			t.Fatalf("invitation %d: %v", i+1, err)
		}
	}
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{}); kindCode(err) != "invitation_limit" {
		t.Fatalf("21st: %v", err)
	}
	c.t = c.t.Add(73 * time.Hour) // expired ones no longer count
	if _, err := (CreateInvitation{f.d}).Execute(ctx, f.owner, CreateInvitationCmd{}); err != nil {
		t.Fatalf("after expiry: %v", err)
	}
}
