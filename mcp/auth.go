package mcp

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/tools"
)

// Environment inputs for MCP authentication. Values never appear in
// argv, logs, or errors; only file paths and fixed reason strings do.
const (
	// EnvKeysFile locates the MCP keys file (0600, owner-only).
	EnvKeysFile = "STUDIO_MCP_KEYS_FILE"
	// EnvKeyFile locates a file holding the raw client credential.
	EnvKeyFile = "STUDIO_MCP_KEY_FILE"
	// EnvKey carries the raw client credential inline. Exactly one of
	// EnvKeyFile / EnvKey may be set; both set is refused.
	EnvKey = "STUDIO_MCP_KEY"
)

// maxKeysFileBytes bounds the keys document. Large enough for any
// realistic key roster; fails closed on runaway input.
const maxKeysFileBytes = 64 << 10

// maxKeyBytes bounds one raw credential value.
const maxKeyBytes = 16 << 10

// keyEntry is one MCP credential: hash only, never the raw value.
// AgentID binds one registered worker identity to an agent-worker
// key; it is required for that class and ignored otherwise.
type keyEntry struct {
	KeySHA256 string `json:"key_sha256"`
	Tenant    string `json:"tenant"`
	Class     string `json:"class"`
	Label     string `json:"label"`
	AgentID   string `json:"agent_id"`
}

// KeyRing is the validated MCP credential set.
type KeyRing struct {
	entries []keyEntry
}

// LoadKeysFile reads and validates the MCP keys file through the
// audited secure opener (symlinks refused, owner-only perms).
func LoadKeysFile(path string) (*KeyRing, error) {
	if path == "" {
		return nil, fmt.Errorf("mcp: keys file is required")
	}
	raw, _, err := secrets.ReadSecureFile(path, maxKeysFileBytes)
	if err != nil {
		return nil, fmt.Errorf("mcp: keys file: %v", err)
	}
	var doc struct {
		Keys []keyEntry `json:"keys"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("mcp: keys file: invalid")
	}
	if len(doc.Keys) == 0 {
		return nil, fmt.Errorf("mcp: keys file: no keys defined")
	}
	seen := map[string]bool{}
	for i, e := range doc.Keys {
		where := fmt.Sprintf("keys[%d]", i)
		sum, err := hex.DecodeString(e.KeySHA256)
		if err != nil || len(sum) != 32 {
			return nil, fmt.Errorf("mcp: keys file: %s: key_sha256 must be 64 hex chars", where)
		}
		if seen[e.KeySHA256] {
			return nil, fmt.Errorf("mcp: keys file: %s: duplicate key_sha256", where)
		}
		seen[e.KeySHA256] = true
		if e.Tenant == "" {
			return nil, fmt.Errorf("mcp: keys file: %s: tenant is required", where)
		}
		switch e.Class {
		case ClassTenantRead, ClassOwnerControl, ClassAgentWorker:
		default:
			return nil, fmt.Errorf("mcp: keys file: %s: unknown class", where)
		}
		if e.Class == ClassAgentWorker {
			if !tools.ValidAgentID(e.AgentID) {
				return nil, fmt.Errorf("mcp: keys file: %s: agent_id is required for agent-worker", where)
			}
		} else if e.AgentID != "" {
			return nil, fmt.Errorf("mcp: keys file: %s: agent_id is agent-worker only", where)
		}
	}
	return &KeyRing{entries: doc.Keys}, nil
}

// ResolveCredential loads the presented raw credential from exactly
// one source. Both-sources-set and neither-set both refuse.
func ResolveCredential() (string, error) {
	fromFile, fileSet := os.LookupEnv(EnvKeyFile)
	fromEnv, envSet := os.LookupEnv(EnvKey)
	switch {
	case fileSet && fromFile != "":
		if envSet && fromEnv != "" {
			return "", fmt.Errorf("mcp: set exactly one of %s, %s", EnvKeyFile, EnvKey)
		}
		raw, _, err := secrets.ReadSecureFile(fromFile, maxKeyBytes)
		if err != nil {
			return "", fmt.Errorf("mcp: credential file: %v", err)
		}
		if v := strings.TrimSpace(string(raw)); v != "" {
			return v, nil
		}
		return "", fmt.Errorf("mcp: unauthenticated")
	case envSet && fromEnv != "":
		return fromEnv, nil
	default:
		return "", fmt.Errorf("mcp: unauthenticated")
	}
}

// Authenticate resolves raw to a principal. Unknown credentials are
// refused with a fixed message; nothing credential-shaped is ever
// echoed. Every §4.7 key class is servable; the adapter matrix gates
// each class to its tools (never silently downgraded).
func (r *KeyRing) Authenticate(raw string) (Principal, error) {
	if raw == "" {
		return Principal{}, fmt.Errorf("mcp: unauthenticated")
	}
	sum := sha256.Sum256([]byte(raw))
	var match *keyEntry
	for i := range r.entries {
		want, _ := hex.DecodeString(r.entries[i].KeySHA256)
		if len(want) == 32 && subtle.ConstantTimeCompare(sum[:], want) == 1 {
			match = &r.entries[i]
			break
		}
	}
	if match == nil {
		return Principal{}, fmt.Errorf("mcp: unauthenticated")
	}
	return Principal{Tenant: match.Tenant, Class: match.Class, Label: match.Label, AgentID: match.AgentID}, nil
}
