package policy

// G3-08 canonical Capability catalog (V3 §25 eight areas): one
// versioned machine-readable inventory of what the framework
// actually supplies today, built from surviving code — not directory
// names or aspirations. Honesty rules (ValidateCatalog): a
// `supported` entry MUST resolve a real implementation, reference
// canonical EX policy IDs (policy registry is the only policy
// source; catalog entries never copy policy semantics), and carry
// at least one resolvable executable negative test. Absent
// capabilities are `deferred`/`unsupported` with a concrete gap and
// named follow-up — never dressed up as supported. At G2 closeout
// there were zero production Layer-2 provider-Capability
// implementations; this catalog records that fact instead of
// concealing it (see execution.provider-operations).

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed catalog.json
var catalogBytes []byte

// Catalog areas (V3 §25.2 eight-area inventory axis).
var catalogAreas = map[string]bool{
	"Foundation": true, "Database": true, "Background execution": true,
	"Security": true, "Infrastructure": true, "Execution": true,
	"Observability": true, "Developer experience": true,
}

var catalogLayers = map[string]bool{"1": true, "2": true, "3": true}
var catalogRoles = map[string]bool{"2a": true, "2b": true, "ui-edge": true, "framework": true}
var catalogTargets = map[string]bool{"sprite": true, "machine": true, "local": true}
var catalogLC = map[string]bool{
	"LC-1": true, "LC-2": true, "LC-3": true, "LC-4": true, "LC-5": true,
	"LC-6": true, "LC-7": true, "LC-8": true, "LC-9": true, "LC-10": true,
}
var catalogEffects = map[string]bool{
	"none": true, "pure-local": true, "bounded-sync": true,
	"read-only-external": true, "durable-uncertain": true,
}
var catalogStatuses = map[string]bool{"supported": true, "deferred": true, "unsupported": true}

// CatalogEntry is one inventory record.
type CatalogEntry struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Area           string   `json:"area"`
	Layers         []string `json:"layers"`
	Purpose        string   `json:"purpose"`
	Responsibility string   `json:"responsibility"`
	Implementation string   `json:"implementation"` // <path>#<symbol> or ""
	OwnerPackage   string   `json:"owner_package"`
	Roles          []string `json:"roles"`
	Targets        []string `json:"targets"`
	PolicyIDs      []string `json:"policy_ids"`
	LCStages       []string `json:"lc_stages"`
	EffectClass    string   `json:"effect_class"`
	Lifecycle      string   `json:"lifecycle"`
	Tests          []string `json:"tests"`
	NegativeTests  []string `json:"negative_tests"`
	Status         string   `json:"status"`
	Gap            string   `json:"gap,omitempty"`
	FollowUp       string   `json:"follow_up,omitempty"`
	Evidence       string   `json:"evidence"`
	Card           string   `json:"card"`
}

// CapabilityCatalog is the versioned catalog document.
type CapabilityCatalog struct {
	Version int            `json:"version"`
	Entries []CatalogEntry `json:"entries"`
}

// LoadCatalog parses the embedded canonical catalog.
func LoadCatalog() (CapabilityCatalog, error) {
	var cat CapabilityCatalog
	if err := json.Unmarshal(catalogBytes, &cat); err != nil {
		return CapabilityCatalog{}, fmt.Errorf("policy: catalog does not parse: %w", err)
	}
	return cat, nil
}

// CatalogDigest is the SHA-256 of the canonical catalog bytes.
func CatalogDigest() string {
	sum := sha256.Sum256(catalogBytes)
	return hex.EncodeToString(sum[:])
}

// CatalogEntryByID returns the entry for id, if present.
func (c CapabilityCatalog) CatalogEntryByID(id string) (CatalogEntry, bool) {
	for _, e := range c.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

// ValidateCatalog fail-closed validates cat. With repoRoot != "" it
// additionally resolves implementation files/symbols, tests, and
// cross-checks policy_ids against the canonical EX registry
// (policy.LoadEXRegistry). Returns nil when valid.
func ValidateCatalog(cat CapabilityCatalog, repoRoot string) []string {
	var errs []string
	errf := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	if cat.Version != 1 {
		errf("catalog schema version = %d, want 1", cat.Version)
	}
	var exIDs map[string]bool
	if repoRoot != "" {
		reg, err := LoadEXRegistry()
		if err != nil {
			errf("EX registry load for cross-check: %v", err)
		} else {
			exIDs = map[string]bool{}
			for _, p := range reg.Policies {
				exIDs[p.ID] = true
			}
		}
	}
	seen := map[string]bool{}
	areas := map[string]bool{}
	for _, e := range cat.Entries {
		if seen[e.ID] {
			errf("%s: duplicate catalog ID", e.ID)
		}
		seen[e.ID] = true
		areas[e.Area] = true
		validateCatalogEntry(e, repoRoot, exIDs, errf)
	}
	for area := range catalogAreas {
		if !areas[area] {
			errf("catalog area %q has no entries (eight-area inventory incomplete)", area)
		}
	}
	sort.Strings(errs)
	return errs
}

func validateCatalogEntry(e CatalogEntry, repoRoot string, exIDs map[string]bool, errf func(string, ...any)) {
	id := e.ID
	if !strings.Contains(id, ".") {
		errf("%s: catalog ID must be namespaced (domain.area.operation)", id)
	}
	if !catalogAreas[e.Area] {
		errf("%s: unknown area %q", id, e.Area)
	}
	if len(e.Layers) == 0 {
		errf("%s: layers must be non-empty", id)
	}
	for _, l := range e.Layers {
		if !catalogLayers[l] {
			errf("%s: unknown layer %q", id, l)
		}
	}
	for field, v := range map[string]string{
		"name": e.Name, "purpose": e.Purpose, "responsibility": e.Responsibility,
		"owner_package": e.OwnerPackage, "lifecycle": e.Lifecycle,
		"evidence": e.Evidence, "card": e.Card,
	} {
		if strings.TrimSpace(v) == "" {
			errf("%s: %s is required", id, field)
		}
	}
	checkVocab := func(field string, vals []string, vocab map[string]bool) {
		if len(vals) == 0 {
			errf("%s: %s must be non-empty", id, field)
			return
		}
		for _, v := range vals {
			if !vocab[v] {
				errf("%s: %s value %q not in vocabulary", id, field, v)
			}
		}
	}
	checkVocab("roles", e.Roles, catalogRoles)
	checkVocab("targets", e.Targets, catalogTargets)
	checkVocab("lc_stages", e.LCStages, catalogLC)
	if !catalogEffects[e.EffectClass] {
		errf("%s: effect_class %q not in vocabulary", id, e.EffectClass)
	}
	if !catalogStatuses[e.Status] {
		errf("%s: status %q not in {supported,deferred,unsupported}", id, e.Status)
	}
	if len(e.PolicyIDs) == 0 {
		errf("%s: policy_ids must reference at least one canonical EX policy", id)
	}
	if exIDs != nil {
		for _, pid := range e.PolicyIDs {
			if !exIDs[pid] {
				errf("%s: policy_id %q is not a canonical EX policy", id, pid)
			}
		}
	}
	switch e.Status {
	case "supported":
		if e.Implementation == "" {
			errf("%s: supported requires a real implementation reference", id)
		}
		if len(e.NegativeTests) == 0 {
			errf("%s: supported requires at least one executable negative test", id)
		}
	case "deferred", "unsupported":
		if strings.TrimSpace(e.Gap) == "" {
			errf("%s: %s requires a concrete gap statement", id, e.Status)
		}
		if strings.TrimSpace(e.FollowUp) == "" {
			errf("%s: %s requires a named follow_up", id, e.Status)
		}
	}
	if repoRoot == "" {
		return
	}
	if e.Implementation != "" {
		file, sym, _ := strings.Cut(e.Implementation, "#")
		data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(file)))
		if err != nil {
			errf("%s: implementation %q does not resolve: %v", id, e.Implementation, err)
		} else if sym != "" && !strings.Contains(string(data), sym) {
			errf("%s: implementation symbol %q not found in %s", id, sym, file)
		}
	}
	for _, nt := range append(append([]string{}, e.Tests...), e.NegativeTests...) {
		file, test, ok := strings.Cut(nt, "#")
		if !ok || file == "" || test == "" {
			errf("%s: test reference %q must be <path>#<TestName>", id, nt)
			continue
		}
		data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(file)))
		if err != nil {
			errf("%s: test file %q does not resolve: %v", id, file, err)
			continue
		}
		if !strings.Contains(string(data), "func "+test+"(") {
			errf("%s: test %s not found in %s", id, test, file)
		}
	}
}
