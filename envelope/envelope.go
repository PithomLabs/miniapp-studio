// Package envelope implements executable validators for the frozen W0
// contracts (plans/w0/contracts.md): studio-task/v1, studio-plan/v1,
// approval commands, the Slack event envelope, and the receipt envelope.
//
// This package is intentionally a stdlib-only leaf: no runtime component
// may depend on a contract until its tests pass, and the leaf position
// enforces that direction structurally.
//
// Uniform rules (documented once, applied everywhere): strict decode with
// unknown fields rejected and exactly one document accepted; exact
// schemaVersion values; strings required non-empty unless noted; arrays
// accept nil as empty with non-empty elements when present; timestamps
// are RFC 3339 UTC (ordering safety); digests are lowercase hex SHA-256.
//
// COMPLETIONS (draft-silent areas given explicit rules here; nothing
// approved was altered — each is flagged for architect confirmation):
//   - budget key sets: expiry + the four I-S6 canonical units;
//     task budgets require expiry, plan budgets carry none (per tables).
//   - retryPolicy: {name, maxRetries} from "bounded + named".
//   - taskDag/design elements: objects required, inner schema deferred.
//   - bundle/repo/skill/proof key names and scalar shapes as commented.
//   - trust label, signature-result, channel (receipt) vocabularies open.
//   - parentRevision, requestId, non-plan targets: optional as commented.
package envelope

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// Code names one envelope failure class; Path locates the value.
type Code string

const (
	// ESchema covers structure, type, presence, and value failures.
	ESchema Code = "E_ENVELOPE_SCHEMA"
	// ESchemaVersion covers schema version mismatch only.
	ESchemaVersion Code = "E_ENVELOPE_SCHEMA_VERSION"
)

// Error is one validation failure.
type Error struct {
	Code    Code
	Path    string
	Message string
}

func (e Error) Error() string {
	return fmt.Sprintf("%s %s: %s", e.Code, e.Path, e.Message)
}

// MaxEnvelopeBytes caps decode input. House standard (mirrors
// spec.MaxSpecBytes, which this leaf cannot import): 1 MiB.
const MaxEnvelopeBytes = 1048576

// decodeStrict decodes exactly one JSON document, refusing oversize input,
// duplicate keys (recursively), unknown fields (recursively), and trailing
// data. Dup-key and size enforcement extend the frozen drafts per W1-P3a
// (house standard for high-stakes envelopes); flagged for architect
// confirmation, never silently assumed.
func decodeStrict(raw []byte, v any) error {
	if len(raw) > MaxEnvelopeBytes {
		return fmt.Errorf("document exceeds %d bytes", MaxEnvelopeBytes)
	}
	if err := rejectDuplicateKeys(raw); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("trailing data after JSON document")
	}
	return nil
}

// rejectDuplicateKeys reports any duplicate object key in raw. Mirrors the
// spec token walk (house standard); encoding/json cannot detect these, so
// malformed input stays silent here and strict decode reports it instead.
func rejectDuplicateKeys(raw []byte) error {
	type level struct {
		obj       bool
		keys      map[string]struct{}
		expectKey bool
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var stack []level
	valueDone := func() {
		if n := len(stack); n > 0 && stack[n-1].obj {
			stack[n-1].expectKey = true
		}
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return nil
		}
		switch t := tok.(type) {
		case json.Delim:
			switch t {
			case '{', '[':
				valueDone()
				l := level{keys: map[string]struct{}{}, expectKey: true}
				l.obj = (t == '{')
				stack = append(stack, l)
			default:
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
				valueDone()
			}
		case string:
			if n := len(stack); n > 0 && stack[n-1].obj && stack[n-1].expectKey {
				if _, dup := stack[n-1].keys[t]; dup {
					return fmt.Errorf("duplicate object key %q", t)
				}
				stack[n-1].keys[t] = struct{}{}
				stack[n-1].expectKey = false
			} else {
				valueDone()
			}
		default:
			valueDone()
		}
	}
}

type failFunc func(Code, string, string, ...any)

// isHex64 reports lowercase hex SHA-256 (I-S6 exact form).
func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// isUUID7 reports RFC 9562 version-7 UUID shape (lowercase hex).
func isUUID7(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		case 14:
			if c != '7' {
				return false
			}
		case 19:
			if c != '8' && c != '9' && c != 'a' && c != 'b' {
				return false
			}
		default:
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				return false
			}
		}
	}
	return true
}

// isRFC3339UTC reports strict UTC timestamps (Z or +00:00 only).
func isRFC3339UTC(s string) bool {
	if _, err := time.Parse(time.RFC3339, s); err != nil {
		return false
	}
	return strings.HasSuffix(s, "Z") || strings.HasSuffix(s, "+00:00")
}

// isSHA reports a lowercase hex commit SHA of plausible length.
// COMPLETION: drafts require exact binding but pin no length; full-40
// recommended, short SHAs (≥7) accepted until a v2 rule lands.
func isSHA(s string) bool {
	if len(s) < 7 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func requireString(fail failFunc, path, v string) {
	if v == "" {
		fail(ESchema, path, "required non-empty string")
	}
}

// checkStringArray enforces element hygiene; nil counts as empty.
func checkStringArray(fail failFunc, path string, vs []string) {
	for i, v := range vs {
		if v == "" {
			fail(ESchema, fmt.Sprintf("%s[%d]", path, i), "empty element refused")
		}
	}
}

// checkBudgetUnit enforces non-negative integer ceilings when present.
// Fractional/exponent JSON numbers already fail struct decoding.
func checkBudgetUnit(fail failFunc, path string, v *int64) {
	if v != nil && *v < 0 {
		fail(ESchema, path, "budget ceiling must be >= 0")
	}
}
