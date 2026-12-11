package policy

// G3-01 canonical EX policy registry (V3 §15): one versioned,
// machine-readable source of truth for EX-01..EX-13, consumed by
// admission (admit/), Skill generation (G3-02), the Capability
// catalog (G3-08), the framework manifest (G3-09), and validated by
// task policy:check. Home is policy/ by dependency analysis: policy
// must not import admit (layering, boundary.go), so an admit-homed
// registry could not be validated by policy:check composition.
//
// Honesty rule (enforced by ValidateEXRegistry): a record claiming
// enforced=true MUST carry a resolvable enforcement binding and at
// least one resolvable executable negative test; anything less must
// be enforced=false with guarantee=bounded, a concrete gap, and a
// named follow-up card. No entry without proof is represented as
// enforced. See plans/prompt82/g3-01-exregistry-design.md.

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

//go:embed exregistry.json
var exRegistryBytes []byte

// EXEnforcement binds a policy to its authoritative mechanism.
type EXEnforcement struct {
	Layer     string `json:"layer"`
	Mechanism string `json:"mechanism"` // repo-relative file path
	Symbol    string `json:"symbol,omitempty"`
}

// EXRecord is one canonical policy record.
type EXRecord struct {
	ID             string        `json:"id"`
	Version        int           `json:"version"`
	Invariant      string        `json:"invariant"`
	Purpose        string        `json:"purpose"`
	LCStages       []string      `json:"lc_stages"`
	Roles          []string      `json:"roles"`
	Targets        []string      `json:"targets"`
	Factors        []string      `json:"factors"`
	Severity       string        `json:"severity"`
	Guarantee      string        `json:"guarantee"`
	Enforced       bool          `json:"enforced"`
	Gap            string        `json:"gap,omitempty"`
	FollowUp       string        `json:"follow_up,omitempty"`
	Enforcement    EXEnforcement `json:"enforcement"`
	NegativeTests  []string      `json:"negative_tests"`
	SkillRefs      []string      `json:"skill_refs"`
	Remediation    string        `json:"remediation"`
	ExceptionOwner string        `json:"exception_owner"`
	Rollout        string        `json:"rollout"`
}

// EXRegistry is the versioned registry document.
type EXRegistry struct {
	Version  int        `json:"version"`
	Policies []EXRecord `json:"policies"`
}

// LoadEXRegistry parses the embedded canonical registry.
func LoadEXRegistry() (EXRegistry, error) {
	var reg EXRegistry
	if err := json.Unmarshal(exRegistryBytes, &reg); err != nil {
		return EXRegistry{}, fmt.Errorf("policy: EX registry does not parse: %w", err)
	}
	return reg, nil
}

// EXRegistryDigest is the SHA-256 of the canonical registry bytes
// (the hashed input is the committed file bytes; no self-referential
// digest field exists inside the document).
func EXRegistryDigest() string {
	sum := sha256.Sum256(exRegistryBytes)
	return hex.EncodeToString(sum[:])
}

// EXRecordByID returns the record for id, if present.
func (r EXRegistry) EXRecordByID(id string) (EXRecord, bool) {
	for _, p := range r.Policies {
		if p.ID == id {
			return p, true
		}
	}
	return EXRecord{}, false
}

var (
	exLCStages   = setOf("LC-1", "LC-2", "LC-3", "LC-4", "LC-5", "LC-6", "LC-7", "LC-8", "LC-9", "LC-10")
	exRoles      = setOf("2a", "2b", "ui-edge", "framework")
	exTargets    = setOf("sprite", "machine", "local")
	exFactors    = setOf("I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII")
	exSeverities = setOf("critical", "high", "medium", "low")
	exGuarantees = setOf("typed", "detected", "bounded")
	exLayers     = setOf("admission", "runtime", "infrastructure", "framework")
	exRollout    = setOf("warn", "block-new", "rebuild-required", "bounded-grandfather", "revoke-stop")
)

func setOf(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}

// ValidateEXRegistry fail-closed validates reg. When repoRoot is
// non-empty, enforcement files/symbols, negative tests, and Skill
// references are additionally resolved against the tree (CI mode,
// used by policy:check and tests). With an empty repoRoot only
// schema/completeness/honesty-shape rules run (admission-runtime
// mode: filesystem resolution is CI's job, documented in the design
// note). Returns nil when valid.
func ValidateEXRegistry(reg EXRegistry, repoRoot string) []string {
	var errs []string
	errf := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}
	if reg.Version != 1 {
		errf("EX registry schema version = %d, want 1", reg.Version)
	}
	want := map[string]bool{}
	for i := 1; i <= 13; i++ {
		want[fmt.Sprintf("EX-%02d", i)] = true
	}
	seen := map[string]bool{}
	for _, p := range reg.Policies {
		if seen[p.ID] {
			errf("%s: duplicate policy ID", p.ID)
		}
		seen[p.ID] = true
		if !want[p.ID] {
			errf("%s: unknown policy ID (registry is exactly EX-01..EX-13)", p.ID)
			continue
		}
		validateEXRecord(p, repoRoot, errf)
	}
	for id := range want {
		if !seen[id] {
			errf("%s: missing from registry (completeness: EX-01..EX-13 required)", id)
		}
	}
	sort.Strings(errs)
	return errs
}

func validateEXRecord(p EXRecord, repoRoot string, errf func(string, ...any)) {
	id := p.ID
	if p.Version < 1 {
		errf("%s: version must be >= 1", id)
	}
	for field, v := range map[string]string{
		"invariant": p.Invariant, "purpose": p.Purpose,
		"remediation": p.Remediation, "exception_owner": p.ExceptionOwner,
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
	checkVocab("lc_stages", p.LCStages, exLCStages)
	checkVocab("roles", p.Roles, exRoles)
	checkVocab("targets", p.Targets, exTargets)
	checkVocab("factors", p.Factors, exFactors)
	if !exSeverities[p.Severity] {
		errf("%s: severity %q not in vocabulary", id, p.Severity)
	}
	if !exGuarantees[p.Guarantee] {
		errf("%s: guarantee %q not in vocabulary", id, p.Guarantee)
	}
	if !exRollout[p.Rollout] {
		errf("%s: rollout %q not in tightening vocabulary", id, p.Rollout)
	}
	if !exLayers[p.Enforcement.Layer] {
		errf("%s: enforcement.layer %q not in vocabulary", id, p.Enforcement.Layer)
	}
	if p.Enforcement.Mechanism == "" {
		errf("%s: enforcement binding (mechanism) is required — unbound entries cannot be represented as enforced", id)
	}
	if p.Enforced {
		if len(p.NegativeTests) == 0 {
			errf("%s: enforced=true requires at least one executable negative test", id)
		}
	} else {
		if p.Guarantee != "bounded" {
			errf("%s: enforced=false requires guarantee=bounded", id)
		}
		if strings.TrimSpace(p.Gap) == "" {
			errf("%s: enforced=false requires a concrete gap statement", id)
		}
		if strings.TrimSpace(p.FollowUp) == "" {
			errf("%s: enforced=false requires a named follow_up card", id)
		}
	}
	if repoRoot == "" {
		return
	}
	// Filesystem resolution (CI mode).
	if p.Enforcement.Mechanism != "" {
		path := filepath.Join(repoRoot, filepath.FromSlash(p.Enforcement.Mechanism))
		data, err := os.ReadFile(path)
		if err != nil {
			errf("%s: enforcement mechanism %q does not resolve: %v", id, p.Enforcement.Mechanism, err)
		} else if p.Enforcement.Symbol != "" && !strings.Contains(string(data), p.Enforcement.Symbol) {
			errf("%s: enforcement symbol %q not found in %s", id, p.Enforcement.Symbol, p.Enforcement.Mechanism)
		}
	}
	for _, nt := range p.NegativeTests {
		file, test, ok := strings.Cut(nt, "#")
		if !ok || file == "" || test == "" {
			errf("%s: negative test reference %q must be <path>#<TestName>", id, nt)
			continue
		}
		data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(file)))
		if err != nil {
			errf("%s: negative test file %q does not resolve: %v", id, file, err)
			continue
		}
		if !strings.Contains(string(data), "func "+test+"(") {
			errf("%s: negative test %s not found in %s", id, test, file)
		}
	}
	for _, sk := range p.SkillRefs {
		dir := filepath.Join(repoRoot, "skills", "catalog", filepath.FromSlash(sk))
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			errf("%s: skill_ref %q does not resolve to skills/catalog/%s", id, sk, sk)
		}
	}
}
