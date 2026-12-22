// Package agentchannel is the authenticated Sprite→Core turn transport for
// Role 2a (v0.2.4, V24-P2-01). It is deliberately NOT the general channel
// adapter contract (GG-24-3 is not approved): only the Sprite turn is
// implemented.
//
// Trust model: the Core (Role 2b) mints a short-lived opaque turn token and
// hands it to the Sprite per turn. The Sprite presents it back on its
// callback; it never holds the signing key, a database handle, provider
// credentials or business authority. A leaked Sprite token is bounded by
// expiry, audience and one-time use (K6 replay claim). The token is
// AUTHENTICATION only: grants and fx still decide authorization afterwards.
//
// The token is compact: v1.<kid>.<base64url(claims)>.<base64url(HMAC)>.
// Key rotation keeps previous keys verifiable by kid. Claim values are never
// read from a request body.
package agentchannel

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Version is the token format version.
const Version = 1

// Bounds on token lifetime and size.
const (
	DefaultTTL = 2 * time.Minute
	MaxTTL     = 10 * time.Minute
	ClockSkew  = time.Minute
	MaxToken   = 8 << 10
	MinKeyLen  = 32
)

// Named refusals (match with errors.Is; never parse messages).
var (
	ErrMalformed = errors.New("agentchannel: malformed token")
	ErrSignature = errors.New("agentchannel: bad signature")
	ErrExpired   = errors.New("agentchannel: token expired")
	ErrAudience  = errors.New("agentchannel: audience mismatch")
	ErrClaims    = errors.New("agentchannel: invalid claims")
	ErrReplay    = errors.New("agentchannel: token replayed")
	ErrKeyring   = errors.New("agentchannel: invalid keyring")
)

// Claims is the verified turn identity. Every field is Core-minted.
// Sprite names the execution target the token was issued for; it is
// recorded evidence, not a network binding (the token is bearer: whoever
// presents it before expiry and first use is authenticated).
type Claims struct {
	Version      int    `json:"v"`
	TokenID      string `json:"jti"`
	Tenant       string `json:"tenant"`
	Principal    string `json:"principal"`
	Audience     string `json:"aud"`
	Sprite       string `json:"sprite"`
	Operation    string `json:"operation,omitempty"`
	AuthStrength string `json:"auth_strength,omitempty"`
	IssuedAt     int64  `json:"iat"`
	ExpiresAt    int64  `json:"exp"`
}

// Expiry returns the claim expiry as a time.
func (c Claims) Expiry() time.Time { return time.Unix(c.ExpiresAt, 0).UTC() }

// Validate checks structural claims and the time window.
func (c Claims) Validate(now time.Time, audience string) error {
	if c.Version != Version {
		return fmt.Errorf("%w: version %d", ErrClaims, c.Version)
	}
	for _, f := range []struct{ name, v string }{
		{"jti", c.TokenID}, {"tenant", c.Tenant}, {"principal", c.Principal},
		{"aud", c.Audience}, {"sprite", c.Sprite},
	} {
		if strings.TrimSpace(f.v) == "" || strings.ContainsRune(f.v, 0) {
			return fmt.Errorf("%w: %s required", ErrClaims, f.name)
		}
	}
	if c.Audience != audience {
		return fmt.Errorf("%w: got %q want %q", ErrAudience, c.Audience, audience)
	}
	if c.ExpiresAt <= c.IssuedAt {
		return fmt.Errorf("%w: expiry not after issue", ErrClaims)
	}
	if c.ExpiresAt-c.IssuedAt > int64(MaxTTL/time.Second) {
		return fmt.Errorf("%w: lifetime exceeds %s", ErrClaims, MaxTTL)
	}
	if !now.Before(time.Unix(c.ExpiresAt, 0)) {
		return fmt.Errorf("%w: expired at %s", ErrExpired, c.Expiry().Format(time.RFC3339))
	}
	if now.Add(ClockSkew).Before(time.Unix(c.IssuedAt, 0)) {
		return fmt.Errorf("%w: issued in the future", ErrClaims)
	}
	return nil
}

// Key is one HMAC signing key generation.
type Key struct {
	ID     string
	Secret []byte
}

// Keyring is the current key plus previous generations kept for rotation.
type Keyring struct {
	Current  Key
	Previous []Key
}

func (k Keyring) validate() error {
	if len(k.Current.Secret) < MinKeyLen || k.Current.ID == "" {
		return fmt.Errorf("%w: current key needs an id and >=%d bytes", ErrKeyring, MinKeyLen)
	}
	seen := map[string]bool{k.Current.ID: true}
	for _, p := range k.Previous {
		if len(p.Secret) < MinKeyLen || p.ID == "" {
			return fmt.Errorf("%w: previous key needs an id and >=%d bytes", ErrKeyring, MinKeyLen)
		}
		if seen[p.ID] {
			return fmt.Errorf("%w: duplicate key id %q", ErrKeyring, p.ID)
		}
		seen[p.ID] = true
	}
	return nil
}

func (k Keyring) key(id string) (Key, bool) {
	if k.Current.ID == id {
		return k.Current, true
	}
	for _, p := range k.Previous {
		if p.ID == id {
			return p, true
		}
	}
	return Key{}, false
}

// ReplayStore claims a token id exactly once per tenant. Implementations must
// be atomic; KernelReplay uses the canonical K6 store.
type ReplayStore interface {
	Claim(ctx context.Context, tenant, tokenID string) (held bool, err error)
}

// MemoryReplay is the test ReplayStore. It is concurrency-safe.
type MemoryReplay struct {
	mu   sync.Mutex
	seen map[string]bool
}

// NewMemoryReplay returns an empty in-memory replay store.
func NewMemoryReplay() *MemoryReplay { return &MemoryReplay{seen: map[string]bool{}} }

// Claim implements ReplayStore.
func (m *MemoryReplay) Claim(_ context.Context, tenant, tokenID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := tenant + "\x00" + tokenID
	if m.seen[k] {
		return false, nil
	}
	m.seen[k] = true
	return true, nil
}

// Minter issues turn tokens. The Core owns it; the Sprite never sees it.
type Minter struct {
	Keyring  Keyring
	Audience string
	TTL      time.Duration
	Now      func() time.Time
	NewID    func() (string, error)
}

func (m Minter) now() time.Time {
	if m.Now != nil {
		return m.Now().UTC()
	}
	return time.Now().UTC()
}

func (m Minter) newID() (string, error) {
	if m.NewID != nil {
		return m.NewID()
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Mint issues one token for a turn and returns it with its claims. Sprite is
// required: a token that names no execution target is refused.
func (m Minter) Mint(tenant, principal, sprite, operation, authStrength string) (string, Claims, error) {
	if err := m.Keyring.validate(); err != nil {
		return "", Claims{}, err
	}
	if m.Audience == "" {
		return "", Claims{}, fmt.Errorf("agentchannel: audience required")
	}
	for _, f := range []struct{ name, v string }{{"tenant", tenant}, {"principal", principal}, {"sprite", sprite}} {
		if strings.TrimSpace(f.v) == "" || strings.ContainsRune(f.v, 0) {
			return "", Claims{}, fmt.Errorf("%w: %s required", ErrClaims, f.name)
		}
	}
	ttl := m.TTL
	if ttl == 0 {
		ttl = DefaultTTL
	}
	if ttl < 0 || ttl > MaxTTL {
		return "", Claims{}, fmt.Errorf("agentchannel: ttl %s outside (0,%s]", ttl, MaxTTL)
	}
	id, err := m.newID()
	if err != nil {
		return "", Claims{}, err
	}
	now := m.now()
	c := Claims{
		Version: Version, TokenID: id, Tenant: tenant, Principal: principal,
		Audience: m.Audience, Sprite: sprite, Operation: operation,
		AuthStrength: authStrength,
		IssuedAt:     now.Unix(), ExpiresAt: now.Add(ttl).Unix(),
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return "", Claims{}, err
	}
	body := "v" + fmt.Sprint(Version) + "." + m.Keyring.Current.ID + "." + base64.RawURLEncoding.EncodeToString(payload)
	sig := sign(m.Keyring.Current.Secret, body)
	return body + "." + base64.RawURLEncoding.EncodeToString(sig), c, nil
}

// Verifier authenticates turn tokens on the Core. Replay is REQUIRED: a
// verifier without a replay store refuses to verify (fail closed).
type Verifier struct {
	Keyring  Keyring
	Audience string
	Now      func() time.Time
	Replay   ReplayStore
}

func (v Verifier) now() time.Time {
	if v.Now != nil {
		return v.Now().UTC()
	}
	return time.Now().UTC()
}

// Verify authenticates one token and claims it once. It performs no
// authorization: callers pass the returned identity to grants/fx.
func (v Verifier) Verify(ctx context.Context, token string) (Claims, error) {
	if v.Replay == nil {
		return Claims{}, fmt.Errorf("agentchannel: verifier requires a replay store (fail closed)")
	}
	if err := v.Keyring.validate(); err != nil {
		return Claims{}, err
	}
	if len(token) > MaxToken {
		return Claims{}, fmt.Errorf("%w: token too large", ErrMalformed)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 4 || parts[0] != "v"+fmt.Sprint(Version) {
		return Claims{}, ErrMalformed
	}
	key, ok := v.Keyring.key(parts[1])
	if !ok {
		return Claims{}, fmt.Errorf("%w: unknown key id", ErrSignature)
	}
	want := sign(key.Secret, parts[0]+"."+parts[1]+"."+parts[2])
	got, err := base64.RawURLEncoding.Strict().DecodeString(parts[3])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	if !hmac.Equal(got, want) {
		return Claims{}, ErrSignature
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(parts[2])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return Claims{}, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if err := c.Validate(v.now(), v.Audience); err != nil {
		return Claims{}, err
	}
	held, err := v.Replay.Claim(ctx, c.Tenant, c.TokenID)
	if err != nil {
		return Claims{}, fmt.Errorf("agentchannel: replay claim: %w", err)
	}
	if !held {
		return Claims{}, fmt.Errorf("%w: token %s", ErrReplay, c.TokenID)
	}
	return c, nil
}

func sign(secret []byte, body string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(body))
	return m.Sum(nil)
}
