package envelope

// Intent Contract freeze/hash for the v2.2 framework (plan2
// V2P1-02). The contract is the immutable, canonical form of
// a submitted intent: freeze renders canonical bytes, hash
// digests them. Canonicality: encoding/json over a fixed
// struct (field order fixed, map keys sorted by the
// encoder) — byte-identical input always yields
// byte-identical output, so equal intents hash equal and any
// material change flips the digest. Stdlib-only, like the
// rest of this package.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Intent contract bounds mirror mcp.IntentSubmitRequest
// validation: the envelope refuses what the contract
// refuses, so freeze never succeeds on unsubmittable input.
const (
	MaxIntentTitleBytes     = 200
	MaxIntentNarrativeBytes = 32 * 1024
)

// IntentContract is the frozen form of one intent submission.
// BusinessContext carries caller-supplied JSON (already
// sanitized by the caller via spec mapping); nil encodes as
// null and hashes distinctly from {}.
type IntentContract struct {
	SchemaVersion   string         `json:"schemaVersion"`
	TenantID        string         `json:"tenantId"`
	ProjectID       string         `json:"projectId"`
	IntentID        string         `json:"intentId"`
	Version         int64          `json:"version"`
	Title           string         `json:"title"`
	Narrative       string         `json:"narrative"`
	BusinessContext map[string]any `json:"businessContext"`
}

// ValidateIntent enforces the contract bounds on a candidate.
func ValidateIntent(c IntentContract) error {
	if c.SchemaVersion != PlanSchemaVersion {
		return fmt.Errorf("envelope: schemaVersion %q, want %q", c.SchemaVersion, PlanSchemaVersion)
	}
	if c.TenantID == "" || c.ProjectID == "" || c.IntentID == "" {
		return fmt.Errorf("envelope: tenant, project, and intent ids required")
	}
	if c.Version < 1 {
		return fmt.Errorf("envelope: version must be >= 1")
	}
	if c.Title == "" || len(c.Title) > MaxIntentTitleBytes {
		return fmt.Errorf("envelope: title required (<=200 bytes)")
	}
	if len(c.Narrative) > MaxIntentNarrativeBytes {
		return fmt.Errorf("envelope: narrative over 32KiB")
	}
	return nil
}

// FreezeIntent validates and renders canonical contract bytes.
func FreezeIntent(c IntentContract) ([]byte, error) {
	if err := ValidateIntent(c); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("envelope: freeze: %w", err)
	}
	return raw, nil
}

// HashIntent digests canonical bytes (lowercase hex SHA-256,
// per package digest rules).
func HashIntent(canonical []byte) string {
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])
}
