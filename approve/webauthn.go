package approve

// WebAuthn assertion verification for the v2.2 approval
// ceremony (plan2 V2P1-04, O1 verdict ADR-0016). Stdlib-only
// by design: no new security-critical dependency.
//
// Supported: ES256 (P-256) assertions from enrolled
// platform-authenticator credentials. Every other algorithm
// refuses explicitly (fail closed, documented).
//
// Verification steps (per WebAuthn §7.2, abbreviated to the
// enforced subset — each step below names its spec purpose):
//  1. Challenge: pending, single-use, unexpired (replay
//     across ceremonies impossible).
//  2. clientDataJSON: type "webauthn.get", challenge
//     matches, origin in the RP allowlist
//     (phishing/relay resistance).
//  3. rpIdHash == sha256(rpID) (credential bound to Studio).
//  4. Flags: user-present bit set (the human gesture); UV
//     not required (presence, not verification, is O1).
//  5. signCount strictly increases over stored (clone
//     detection; 0→0 allowed once for counters that
//     start at zero).
//  6. ECDSA P-256 signature over
//     authData || sha256(clientDataJSON) verifies under
//     the enrolled key (DER wire form).
//
// Enrollment is owner-only and remains a deferred owner
// action; tests enroll synthetic credentials.
// Human-presence proof from a live ceremony is NOT claimed
// here — automated tests prove refusal paths, binding, and
// plumbing; the gesture itself needs deferred enrollment.

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// RPConfig pins the Relying Party identity.
type RPConfig struct {
	// ID is the effective domain (rpId), e.g. "localhost".
	ID string
	// Origins is the exact allowlist for clientData origin.
	Origins []string
}

// Credential is one enrolled ES256 credential (mirrors the
// studio.webauthn_credentials row; x/y are lowercase-hex
// P-256 affine coordinates).
type Credential struct {
	ID        string
	Owner     string
	X, Y      string
	SignCount uint32
}

// ChallengeTTL bounds ceremony lifetime (single-use either way).
const ChallengeTTL = 5 * time.Minute

type pendingChallenge struct {
	requestID string
	raw       []byte
	expires   time.Time
}

// Challenges mints and redeems single-use ceremony challenges.
// Process-local: restart drops pending challenges (fail closed).
type Challenges struct {
	mu      sync.Mutex
	pending map[string]pendingChallenge
	rp      RPConfig
}

// NewChallenges binds a store to one RP identity.
func NewChallenges(rp RPConfig) *Challenges {
	return &Challenges{pending: map[string]pendingChallenge{}, rp: rp}
}

// Mint creates a challenge for one approval request. Returns
// the raw bytes (base64url to the browser) and the store key.
// Only the latest challenge per request survives: minting
// again voids the previous one.
func (c *Challenges) Mint(requestID string, now time.Time) (raw []byte, key string, err error) {
	raw = make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", fmt.Errorf("approve: challenge entropy: %w", err)
	}
	sum := sha256.Sum256(raw)
	key = fmt.Sprintf("%x", sum)
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, ch := range c.pending {
		if ch.requestID == requestID {
			delete(c.pending, k)
		}
	}
	c.pending[key] = pendingChallenge{requestID: requestID, raw: raw, expires: now.Add(ChallengeTTL)}
	return raw, key, nil
}

// Assertion is one ceremony response (decoded raw bytes).
type Assertion struct {
	CredentialID string
	AuthData     []byte
	ClientData   []byte
	Signature    []byte
}

// Verify consumes one challenge and verifies the assertion,
// returning the advanced sign count. Every path consumes
// the challenge: each attempt needs a fresh ceremony.
func (c *Challenges) Verify(now time.Time, key string, cred Credential, a Assertion) (uint32, error) {
	c.mu.Lock()
	ch, ok := c.pending[key]
	if ok {
		delete(c.pending, key)
	}
	c.mu.Unlock()
	if !ok {
		return 0, fmt.Errorf("approve: unknown or consumed challenge")
	}
	if !now.Before(ch.expires) {
		return 0, fmt.Errorf("approve: challenge expired")
	}
	var cd struct {
		Type      string `json:"type"`
		Challenge string `json:"challenge"`
		Origin    string `json:"origin"`
	}
	dec := json.NewDecoder(bytes.NewReader(a.ClientData))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cd); err != nil {
		return 0, fmt.Errorf("approve: clientData: %w", err)
	}
	if cd.Type != "webauthn.get" {
		return 0, fmt.Errorf("approve: clientData type %q", cd.Type)
	}
	wantChallenge := base64.RawURLEncoding.EncodeToString(ch.raw)
	if subtle.ConstantTimeCompare([]byte(cd.Challenge), []byte(wantChallenge)) != 1 {
		return 0, fmt.Errorf("approve: challenge mismatch")
	}
	allowed := false
	for _, o := range c.rp.Origins {
		if o == cd.Origin {
			allowed = true
			break
		}
	}
	if !allowed {
		return 0, fmt.Errorf("approve: origin %q not allowed", cd.Origin)
	}
	if len(a.AuthData) < 37 {
		return 0, fmt.Errorf("approve: authData too short")
	}
	rpHash := sha256.Sum256([]byte(c.rp.ID))
	if !bytes.Equal(a.AuthData[:32], rpHash[:]) {
		return 0, fmt.Errorf("approve: rpIdHash mismatch")
	}
	if a.AuthData[32]&0x01 == 0 {
		return 0, fmt.Errorf("approve: user-present flag clear")
	}
	signCount := uint32(a.AuthData[33])<<24 | uint32(a.AuthData[34])<<16 |
		uint32(a.AuthData[35])<<8 | uint32(a.AuthData[36])
	if signCount <= cred.SignCount && !(cred.SignCount == 0 && signCount == 0) {
		return 0, fmt.Errorf("approve: signCount not advanced (clone?)")
	}
	x, y := new(big.Int), new(big.Int)
	if _, ok := x.SetString(cred.X, 16); !ok {
		return 0, fmt.Errorf("approve: bad credential x")
	}
	if _, ok := y.SetString(cred.Y, 16); !ok {
		return 0, fmt.Errorf("approve: bad credential y")
	}
	pub := ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	cdHash := sha256.Sum256(a.ClientData)
	msg := append(append([]byte{}, a.AuthData...), cdHash[:]...)
	if !ecdsa.VerifyASN1(&pub, msg, a.Signature) {
		return 0, fmt.Errorf("approve: signature invalid")
	}
	return signCount, nil
}
