// Package auth issues and verifies access tokens (ADR-0009, cross-cutting concerns §1):
// EdDSA (Ed25519) JWTs, 15 minutes, claims sub/sid/iat/exp/iss/aud, signing keys
// identified by kid; the verifier accepts the current and the previous key.
package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/platform/clock"
)

const (
	// AccessTTL is the lifetime of an access token (SRS-AUTH-004).
	AccessTTL = 15 * time.Minute
	issuer    = "lumbung-api"
	audience  = "lumbung-web"
)

// ErrInvalidToken is returned for any token that does not verify.
var ErrInvalidToken = errors.New("auth: invalid access token")

type key struct {
	kid  string
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
}

// Keyring holds the current signing key and the keys accepted for verification.
type Keyring struct {
	current key
	byKID   map[string]ed25519.PublicKey
}

// GenerateKey returns a new signing key as base64 of a 32-byte Ed25519 seed (the format of
// JWT_SIGNING_KEY_CURRENT / JWT_SIGNING_KEY_PREVIOUS).
func GenerateKey() string {
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		panic(err) // the system random source failed
	}
	return base64.StdEncoding.EncodeToString(seed)
}

func parseKey(b64 string) (key, error) {
	seed, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(seed) != ed25519.SeedSize {
		return key{}, errors.New("signing key must be base64 of a 32-byte Ed25519 seed")
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	sum := sha256.Sum256(pub)
	return key{kid: hex.EncodeToString(sum[:8]), priv: priv, pub: pub}, nil
}

// NewKeyring builds a keyring from the current key and an optional previous key.
func NewKeyring(current, previous string) (*Keyring, error) {
	cur, err := parseKey(current)
	if err != nil {
		return nil, fmt.Errorf("JWT_SIGNING_KEY_CURRENT: %w", err)
	}
	kr := &Keyring{current: cur, byKID: map[string]ed25519.PublicKey{cur.kid: cur.pub}}
	if previous != "" {
		prev, err := parseKey(previous)
		if err != nil {
			return nil, fmt.Errorf("JWT_SIGNING_KEY_PREVIOUS: %w", err)
		}
		kr.byKID[prev.kid] = prev.pub
	}
	return kr, nil
}

// Claims are the verified contents of an access token.
type Claims struct {
	UserID    ids.ID
	SessionID ids.ID
}

type jwtClaims struct {
	jwt.RegisteredClaims
	SID string `json:"sid"`
}

// Tokens issues and verifies access tokens.
type Tokens struct {
	keys  *Keyring
	clock clock.Clock
}

// NewTokens returns a token service.
func NewTokens(keys *Keyring, c clock.Clock) *Tokens { return &Tokens{keys: keys, clock: c} }

// Issue returns a signed access token for the user's session and its lifetime.
func (t *Tokens) Issue(userID, sessionID ids.ID) (string, time.Duration, error) {
	now := t.clock.Now()
	c := jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTTL)),
		},
		SID: sessionID.String(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, c)
	tok.Header["kid"] = t.keys.current.kid
	s, err := tok.SignedString(t.keys.current.priv)
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}
	return s, AccessTTL, nil
}

// Verify checks signature, kid, issuer, audience and expiry.
func (t *Tokens) Verify(token string) (Claims, error) {
	var c jwtClaims
	_, err := jwt.ParseWithClaims(token, &c, func(tok *jwt.Token) (any, error) {
		kid, _ := tok.Header["kid"].(string)
		pub, ok := t.keys.byKID[kid]
		if !ok {
			return nil, ErrInvalidToken
		}
		return pub, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience),
		jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
		jwt.WithTimeFunc(t.clock.Now))
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	uid, err1 := ids.Parse(c.Subject)
	sid, err2 := ids.Parse(c.SID)
	if err1 != nil || err2 != nil {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: uid, SessionID: sid}, nil
}
