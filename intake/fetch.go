package intake

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-studio/orch"
)

// MaxBundleBytes caps one served bundle (manifest + all files). It
// matches the 8MB gateway response derivation: larger scans must be
// narrowed at the folder, never silently truncated.
const MaxBundleBytes = 8 << 20

// FetchClaims is the authenticated fetch reference body: exactly one
// bundle (manifest ID + digest — substitution fails verification),
// an expiry, and a single-use nonce.
type FetchClaims struct {
	Tenant   string `json:"tenant"`
	Manifest string `json:"manifest"`
	Digest   string `json:"digest"`
	Exp      int64  `json:"exp"`
	Nonce    string `json:"nonce"`
}

// IssueFetchRef mints an expiring, scope-bound fetch reference:
// v1.<base64url claims>.<base64url hmac>. The key is the Studio fetch
// secret (broker-held at runtime, passed in — never global).
func IssueFetchRef(key []byte, tenant, manifestID, digest string, ttl time.Duration, now time.Time) (string, error) {
	if len(key) < 32 {
		return "", fmt.Errorf("intake: fetch key must be ≥32 bytes")
	}
	if !orch.ValidTenantID(tenant) {
		return "", fmt.Errorf("intake: invalid tenant")
	}
	if manifestID == "" || digest == "" {
		return "", fmt.Errorf("intake: fetch ref requires manifest + digest")
	}
	if ttl <= 0 {
		return "", fmt.Errorf("intake: fetch TTL must be positive")
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	claims := FetchClaims{
		Tenant: tenant, Manifest: manifestID, Digest: digest,
		Exp: now.Add(ttl).Unix(), Nonce: hex.EncodeToString(nonce[:]),
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(raw)
	enc := base64.RawURLEncoding
	return "v1." + enc.EncodeToString(raw) + "." + enc.EncodeToString(mac.Sum(nil)), nil
}

// VerifyStateless checks signature + expiry + shape without burning
// the nonce (pure; safe to call anywhere). Single-use enforcement is
// VerifyAndBurn's job.
func VerifyStateless(key []byte, ref string, now time.Time) (FetchClaims, error) {
	var zero FetchClaims
	if len(key) < 32 {
		return zero, fmt.Errorf("intake: fetch key must be ≥32 bytes")
	}
	parts := splitRef(ref)
	if len(parts) != 3 || parts[0] != "v1" {
		return zero, fmt.Errorf("intake: malformed fetch ref")
	}
	enc := base64.RawURLEncoding
	raw, err := enc.DecodeString(parts[1])
	if err != nil {
		return zero, fmt.Errorf("intake: malformed fetch ref")
	}
	sig, err := enc.DecodeString(parts[2])
	if err != nil || len(sig) != sha256.Size {
		return zero, fmt.Errorf("intake: malformed fetch ref")
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(raw)
	if subtle.ConstantTimeCompare(mac.Sum(nil), sig) != 1 {
		return zero, fmt.Errorf("intake: fetch ref signature mismatch")
	}
	var claims FetchClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return zero, fmt.Errorf("intake: malformed fetch claims")
	}
	if !orch.ValidTenantID(claims.Tenant) || claims.Manifest == "" || claims.Digest == "" || claims.Nonce == "" {
		return zero, fmt.Errorf("intake: fetch claims lack scope")
	}
	if now.Unix() > claims.Exp {
		return zero, fmt.Errorf("intake: fetch ref expired")
	}
	return claims, nil
}

func splitRef(ref string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(ref); i++ {
		if ref[i] == '.' {
			parts = append(parts, ref[start:i])
			start = i + 1
		}
	}
	return append(parts, ref[start:])
}

// VerifyAndBurn verifies and burns the single-use nonce in orch_dedup
// (reaper-aged): a replayed ref fails closed even inside its window.
func VerifyAndBurn(ctx context.Context, db orch.DBTX, key []byte, ref string, now time.Time) (FetchClaims, error) {
	var zero FetchClaims
	claims, err := VerifyStateless(key, ref, now)
	if err != nil {
		return zero, err
	}
	receipt, _ := json.Marshal(map[string]string{"manifest": claims.Manifest})
	inserted, _, err := orch.TryInsert(ctx, db, claims.Tenant, orch.DedupKey("fetch", claims.Nonce), receipt)
	if err != nil {
		return zero, err
	}
	if !inserted {
		return zero, fmt.Errorf("intake: fetch ref already spent")
	}
	return claims, nil
}
