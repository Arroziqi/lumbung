package app

import (
	"bytes"
	"context"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

type avatarStore map[ids.ID]Avatar

func (s avatarStore) Put(_ context.Context, userID ids.ID, b []byte, etag string, _ time.Time) error {
	s[userID] = Avatar{Bytes: b, ETag: etag}
	return nil
}
func (s avatarStore) Delete(_ context.Context, userID ids.ID) error { delete(s, userID); return nil }
func (s avatarStore) Get(_ context.Context, userID ids.ID) (Avatar, error) {
	a, ok := s[userID]
	if !ok {
		return Avatar{}, ErrNotFound
	}
	return a, nil
}

// fakeImages "re-encodes" by prefixing the bytes; "bad" input is rejected like the
// real normalizer rejects a non-WebP body.
type fakeImages struct{ out []byte }

func (f fakeImages) Normalize(b []byte) ([]byte, error) {
	if string(b) == "bad" {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Code: "invalid_format"})
	}
	if f.out != nil {
		return f.out, nil
	}
	return append([]byte("clean:"), b...), nil
}

type peerSet map[[2]ids.ID]bool

func (p peerSet) ShareHousehold(_ context.Context, a, b ids.ID) (bool, error) {
	return p[[2]ids.ID{a, b}] || p[[2]ids.ID{b, a}], nil
}

func avatarHarness(t *testing.T) (*harness, avatarStore, peerSet, domain.User) {
	t.Helper()
	h := newHarness()
	store, peers := avatarStore{}, peerSet{}
	h.deps.Avatars, h.deps.Images, h.deps.Peers = store, fakeImages{}, peers
	return h, store, peers, register(t, h, "ani@mail.com", "rahasia123").User
}

// SRS-PRF-003: the normalized image is stored with its content hash; the user gets a
// versioned avatar URL (ADR-0016).
func TestPutAvatar(t *testing.T) {
	h, store, _, me := avatarHarness(t)
	u, err := PutAvatar{h.deps}.Execute(ctx, me.ID, []byte("webp"))
	if err != nil {
		t.Fatal(err)
	}
	stored := store[me.ID]
	if !bytes.Equal(stored.Bytes, []byte("clean:webp")) || stored.ETag != domain.AvatarETag([]byte("clean:webp")) {
		t.Fatalf("stored = %q / %s", stored.Bytes, stored.ETag)
	}
	if u.AvatarURL() == nil || *u.AvatarURL() != "/api/v1/users/"+me.ID.String()+"/avatar?v="+stored.ETag {
		t.Fatalf("avatar url = %v", u.AvatarURL())
	}

	_, err = PutAvatar{h.deps}.Execute(ctx, me.ID, []byte("bad"))
	wantField(t, err, "body", "invalid_format")
	_, err = PutAvatar{h.deps}.Execute(ctx, me.ID, make([]byte, domain.AvatarMaxBytes+1))
	wantField(t, err, "body", "too_long")
	h.deps.Images = fakeImages{out: make([]byte, domain.AvatarMaxBytes+1)}
	_, err = PutAvatar{h.deps}.Execute(ctx, me.ID, []byte("webp"))
	wantField(t, err, "body", "too_long")
	if !bytes.Equal(store[me.ID].Bytes, []byte("clean:webp")) {
		t.Fatal("a rejected upload must keep the previous photo")
	}

	h.deps.Images = fakeImages{}
	_, err = PutAvatar{h.deps}.Execute(ctx, ids.New(), []byte("webp"))
	wantCode(t, err, "unauthenticated")
}

// SRS-PRF-004, AC-023-5: the owner and household peers see the photo; anyone else,
// and anyone asking for a user without a photo, gets not_found. AC-023-4: removal.
func TestGetAndDeleteAvatar(t *testing.T) {
	h, store, peers, me := avatarHarness(t)
	peer, stranger := ids.New(), ids.New()
	peers[[2]ids.ID{me.ID, peer}] = true
	if _, err := (PutAvatar{h.deps}).Execute(ctx, me.ID, []byte("webp")); err != nil {
		t.Fatal(err)
	}
	get := GetAvatar{h.deps}
	for _, caller := range []ids.ID{me.ID, peer} {
		if a, err := get.Execute(ctx, caller, me.ID); err != nil || a.ETag != store[me.ID].ETag {
			t.Fatalf("caller %v: %+v, %v", caller, a, err)
		}
	}
	_, err := get.Execute(ctx, stranger, me.ID)
	wantCode(t, err, "not_found")
	_, err = get.Execute(ctx, me.ID, peer) // a peer without a photo
	wantCode(t, err, "not_found")

	if err := (DeleteAvatar{h.deps}).Execute(ctx, me.ID); err != nil {
		t.Fatal(err)
	}
	_, err = get.Execute(ctx, me.ID, me.ID)
	wantCode(t, err, "not_found")
	if err := (DeleteAvatar{h.deps}).Execute(ctx, me.ID); err != nil {
		t.Fatalf("deleting a missing photo: %v", err)
	}
}
