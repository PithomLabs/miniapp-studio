package admit

// R12 runtime-policy check (v3 §3.3/§17.1, plan AP1-0-03): a Class A
// deployment MUST present a finite transaction policy. This is a
// standalone function over profile BYTES (not Miniapp source):
// the Verify runner and Miniapp executor startup call it with the
// deployment's profile document; wiring lands in AP1-A with the
// executor. Miniapp-side reference implementation is sdk/policy
// (Validate); this reader enforces the same five rules so a
// deployment that fails here can never reach an executor. The
// profile DOCUMENT is the single authority; two readers of one
// doc is not a second authority.
// Rule ID: v3/tx-policy.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// runtimeProfile mirrors sdk/policy.Profile (see note above).
type runtimeProfile struct {
	Version             int           `json:"version"`
	ClassATxDefault     time.Duration `json:"class_a_tx_default"`
	ClassATxMax         time.Duration `json:"class_a_tx_max"`
	ClassAStatementMax  time.Duration `json:"class_a_statement_max"`
	ClassALockMax       time.Duration `json:"class_a_lock_max"`
	MaxResultBytes      int64         `json:"max_result_bytes"`
	TombstoneRetainDays int           `json:"tombstone_retain_days"`
}

// CheckRuntimePolicy validates a deployment profile document.
// Empty input fails closed (no policy available). Findings carry
// Rule v3/tx-policy; an empty slice means a valid finite policy.
func CheckRuntimePolicy(profileJSON []byte) []Finding {
	fail := func(msg, fix string) []Finding {
		return []Finding{{File: "<runtime-policy>", Rule: "v3/tx-policy", Message: msg, Fix: fix}}
	}
	if len(profileJSON) == 0 {
		return fail("no finite Class A transaction policy available",
			"provide the versioned runtime policy profile (sdk/policy/profile.json)")
	}
	var p runtimeProfile
	dec := json.NewDecoder(bytes.NewReader(profileJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return fail("runtime policy unparseable: "+err.Error(), "fix the profile document")
	}
	if p.Version != 1 {
		return fail("runtime policy version not accepted", "use profile version 1")
	}
	for name, d := range map[string]time.Duration{
		"class_a_tx_default": p.ClassATxDefault,
		"class_a_tx_max":     p.ClassATxMax,
		"class_a_statement":  p.ClassAStatementMax,
		"class_a_lock":       p.ClassALockMax,
	} {
		if d <= 0 {
			return fail("runtime policy "+name+" must be finite positive",
				"set a finite bound (unbounded/zero rejected)")
		}
	}
	if p.ClassATxDefault > p.ClassATxMax {
		return fail("runtime policy default exceeds max", "default must be <= max")
	}
	if p.ClassAStatementMax > p.ClassATxDefault {
		return fail("runtime policy statement bound exceeds tx default",
			"statement bound must be <= tx default")
	}
	if p.MaxResultBytes <= 0 || p.TombstoneRetainDays <= 0 {
		return fail("runtime policy size/retention must be positive", "set finite values")
	}
	return nil
}

// ResolveRuntimeProfile returns the effective deployment policy profile
// (R-9): an explicit Miniapp workspace profile wins over an explicitly
// configured deployment default, and there is never an implicit permissive
// fallback. Two different workspace profiles are ambiguous and refused.
func ResolveRuntimeProfile(srcDir string, deploymentDefault []byte) ([]byte, string, error) {
	var found []byte
	source := ""
	for _, rel := range []string{"sdk/policy/profile.json", "policy/profile.json"} {
		raw, err := os.ReadFile(filepath.Join(srcDir, rel))
		if err != nil {
			continue
		}
		if found != nil && string(found) != string(raw) {
			return nil, "", fmt.Errorf("admit: ambiguous runtime profile: %s and an earlier profile disagree", rel)
		}
		found, source = raw, rel
	}
	if found != nil {
		return found, source, nil
	}
	if len(deploymentDefault) > 0 {
		return deploymentDefault, "deployment-default", nil
	}
	return nil, "none", nil
}

// RuntimeProfileDigest names the effective profile in evidence
// ("" when no profile is available).
func RuntimeProfileDigest(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}
