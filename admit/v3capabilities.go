package admit

// Capability-declaration contract helpers. Extraction itself is
// type-aware and lives in capability_load.go; this file owns the
// deterministic normalization used by both admission and derivation, the
// declared-vs-derived comparison, and the semantic fingerprint.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

func printFingerprint(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// DerivedCapability is one statically extracted provider declaration.
// Enum fields carry resolved canonical names (from go/types constant
// values), never source text: `Kind` via a constant alias and a literal
// enum must produce the SAME record. Print fingerprints the resolved
// content so any semantic edit surfaces as a contract change.
type DerivedCapability struct {
	Name         string `json:"name"`
	Kind         string `json:"kind,omitempty"`      // read_only | mutating_effect | unspecified
	IdemMode     string `json:"idem_mode,omitempty"` // none | effect_id | not_applicable | unspecified
	IdemScope    string `json:"idem_scope,omitempty"`
	Retention    string `json:"retention,omitempty"` // finite | never | not_applicable | unspecified
	RetainWindow int64  `json:"retention_window,omitempty"`

	LimitsScope    string `json:"limits_scope,omitempty"`
	MaxConcState   string `json:"max_conc_state,omitempty"` // unspecified | finite | no_provider_limit
	MaxConcurrency uint64 `json:"max_concurrency,omitempty"`
	RateState      string `json:"rate_state,omitempty"`
	RateRequests   uint64 `json:"rate_requests,omitempty"`
	RatePerNanos   int64  `json:"rate_per_nanos,omitempty"`

	RequestType  string `json:"request_type,omitempty"`
	ResponseType string `json:"response_type,omitempty"`
	// Projection lists top-level JSON wire field names of the bound response
	// type. Descriptive; excluded from Print so declaration fingerprints do
	// not churn, but included in the AgentContract digest.
	Projection []string `json:"projection,omitempty"`
	Print      string   `json:"print,omitempty"`
	File       string   `json:"file,omitempty"`
}

// normalizeCapabilities sorts declarations deterministically and rejects a
// name declared twice with different content (one capability, one contract).
func normalizeCapabilities(decls []DerivedCapability) ([]DerivedCapability, []Finding) {
	sorted := append([]DerivedCapability{}, decls...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Name != sorted[j].Name {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].Print < sorted[j].Print
	})
	var out []DerivedCapability
	var findings []Finding
	for i, d := range sorted {
		if i > 0 && d.Name != "" && sorted[i-1].Name == d.Name {
			if sorted[i-1].Print != d.Print {
				findings = append(findings, Finding{File: d.File, Rule: "v3/capability-decl",
					Message: fmt.Sprintf("capability %q declared twice with different content", d.Name),
					Fix:     "keep exactly one declaration per capability name"})
			}
			continue
		}
		out = append(out, d)
	}
	return out, findings
}

// compareCapabilityDecls diffs declared against derived. Absence tolerates
// (old manifests predate the section); a present declaration is compared
// field by field, and an unexplained fingerprint change is itself a finding.
func compareCapabilityDecls(declared *DeclaredContract, derived DerivedContract) []Finding {
	if declared == nil || len(declared.Capabilities) == 0 {
		return nil
	}
	var out []Finding
	emit := func(msg, fix string) {
		out = append(out, Finding{File: "miniapp.json", Rule: "derived/capability-mismatch", Message: msg, Fix: fix})
	}
	byName := map[string]DerivedCapability{}
	for _, d := range declared.Capabilities {
		byName[d.Name] = d
	}
	seen := map[string]bool{}
	for _, d := range derived.Capabilities {
		seen[d.Name] = true
		w, ok := byName[d.Name]
		if !ok {
			emit(fmt.Sprintf("capability %q derived from source but not declared", d.Name),
				"declare it or remove the declaration")
			continue
		}
		diff := false
		check := func(field, a, b string) {
			if a != "" && b != "" && a != b {
				diff = true
				emit(fmt.Sprintf("capability %q %s declared %q, derived %q", d.Name, field, a, b),
					"capability declaration edits are contract changes: re-declare deliberately")
			}
		}
		check("kind", w.Kind, d.Kind)
		check("idempotency mode", w.IdemMode, d.IdemMode)
		check("idempotency scope", w.IdemScope, d.IdemScope)
		check("retention", w.Retention, d.Retention)
		check("limits scope", w.LimitsScope, d.LimitsScope)
		check("max-concurrency state", w.MaxConcState, d.MaxConcState)
		check("rate state", w.RateState, d.RateState)
		check("request type", w.RequestType, d.RequestType)
		check("response type", w.ResponseType, d.ResponseType)
		if w.MaxConcurrency != d.MaxConcurrency || w.RateRequests != d.RateRequests ||
			w.RatePerNanos != d.RatePerNanos || w.RetainWindow != d.RetainWindow {
			diff = true
			emit(fmt.Sprintf("capability %q numeric limits/retention changed", d.Name),
				"capability declaration edits are contract changes: re-declare deliberately")
		}
		if !diff && w.Print != "" && d.Print != "" && w.Print != d.Print {
			emit(fmt.Sprintf("capability %q changed (fingerprint mismatch)", d.Name),
				"re-declare deliberately")
		}
	}
	for _, w := range declared.Capabilities {
		if !seen[w.Name] {
			emit(fmt.Sprintf("capability %q declared but absent from source", w.Name),
				"remove the stale declaration or restore the capability")
		}
	}
	return out
}
