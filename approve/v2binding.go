package approve

// v2.2 approval bindings and presence proofs (plan2 V2P1-04).
// Extends this package's Binding/Record/Verify patterns — never
// replaces them. The v2.2 binding pins Studio-derived facts
// (subject digests), rendered by Studio, never agent prose.
//
// Presence proofs: CompleteApproval accepts ONLY a proof minted
// by a completed ceremony (WebAuthn assertion verified, or the
// documented companion fallback). Proofs are HMACs under a
// process-ephemeral secret: unguessable, unforgeable without
// process memory, and invalidated by restart (fail closed —
// pending requests survive, proofs do not). No MCP path, agent
// tool, or file record can mint one; the red-team battery
// proves forged/absent proofs fail.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

// V2Binding pins one approval subject to Studio-derived facts.
type V2Binding struct {
	ProjectID     string   `json:"projectId"`
	SubjectType   string   `json:"subjectType"`
	SubjectID     string   `json:"subjectId"`
	SubjectDigest string   `json:"subjectDigest"`
	Scopes        []string `json:"scopes"`
	ExpiresAt     string   `json:"expiresAt"`
}

// Fingerprint binds every field (order-stable, unambiguous).
func (b V2Binding) Fingerprint() string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		b.ProjectID, b.SubjectType, b.SubjectID, b.SubjectDigest,
		strings.Join(b.Scopes, ","), b.ExpiresAt,
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}

var (
	processSecret     []byte
	processSecretOnce sync.Once
)

// ProcessSecret returns the process-ephemeral ceremony secret,
// generated once per process from crypto/rand. It never touches
// disk, logs, or tool results; restart rotates it.
func ProcessSecret() []byte {
	processSecretOnce.Do(func() {
		processSecret = make([]byte, 32)
		if _, err := rand.Read(processSecret); err != nil {
			panic("approve: ceremony entropy failure: " + err.Error())
		}
	})
	return processSecret
}

// MintProof mints a presence proof for an approved ceremony.
// Only ceremony completions call this (after verification);
// CompleteApproval verifies before recording anything.
func MintProof(requestID, fingerprint string, expiresAt time.Time) string {
	msg := requestID + "\x00" + fingerprint + "\x00" + expiresAt.UTC().Format(time.RFC3339)
	mac := hmac.New(sha256.New, ProcessSecret())
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyProof checks a presence proof against the live binding.
// Wrong request, wrong facts, wrong secret, or expiry all fail.
func VerifyProof(proof, requestID string, b V2Binding, now time.Time) error {
	exp, err := time.Parse(time.RFC3339, b.ExpiresAt)
	if err != nil {
		return fmt.Errorf("approve: bad binding expiry")
	}
	if !now.Before(exp) {
		return fmt.Errorf("approve: approval expired")
	}
	want := MintProof(requestID, b.Fingerprint(), exp)
	got, err := hex.DecodeString(proof)
	if err != nil {
		return fmt.Errorf("approve: malformed proof")
	}
	wantRaw, _ := hex.DecodeString(want)
	if subtle.ConstantTimeCompare(got, wantRaw) != 1 {
		return fmt.Errorf("approve: proof rejected")
	}
	return nil
}
