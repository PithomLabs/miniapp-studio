package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Provenance is the load record for a snapshot: which schema
// version the artifact implements, which env/profile the values
// belong to, which launcher/toolchain projected them, and a
// digest over the non-secret rendering. The digest NEVER covers
// secret values (it binds Redacted output), so provenance is
// safe to log, ship to evidence, and compare across hosts.
type Provenance struct {
	SchemaVersion string `json:"schema_version"`
	Env           string `json:"env"`
	Source        string `json:"source"`
	Digest        string `json:"digest"`
}

// Provenance returns the snapshot's load record. Legacy snapshots
// loaded without a spec carry empty schema/source fields and a
// digest over their redacted values.
func (s Snapshot) Provenance() Provenance {
	return s.prov
}

// digestSnapshot binds prefix + schema version + the redacted
// rendering (sorted keys). Secret values cannot affect the
// digest: refs render masked before hashing.
func digestSnapshot(prefix, version string, redacted map[string]string) string {
	keys := make([]string, 0, len(redacted))
	for k := range redacted {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n%s\n", prefix, version)
	for _, k := range keys {
		fmt.Fprintf(&sb, "%s=%s\n", k, redacted[k])
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}
