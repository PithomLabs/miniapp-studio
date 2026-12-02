package orch

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// EmptyScopeNamespace scopes identities that belong to no tenant. It is a
// real namespace, never an empty string that could collide.
const EmptyScopeNamespace = "global"

// StudioID derives a stable 128-bit identity for (namespace, kind, name):
// the first 16 bytes of SHA-256 over NUL-joined parts, lowercase hex.
// Deterministic: the same triple always yields the same ID on every
// instance and every restart, with no table to consult.
//
// Migration/alias plan for existing builder Sprites (G14): there is no
// backfill and no alias table. Existing names resolve through this same
// function on first touch (namespace = owning tenant, kind = "sprite",
// name = Sprite name); empty-scope callers pass EmptyScopeNamespace.
// Stability comes from the hash, not from stored rows.
func StudioID(namespace, kind, name string) (string, error) {
	if namespace == "" || kind == "" || name == "" {
		return "", fmt.Errorf("orch: identity needs namespace, kind, and name")
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{namespace, kind, name}, "\x00")))
	return hex.EncodeToString(sum[:16]), nil
}
