package policy

// G3-06 conformance suite registry: the ten V3 conformance families
// mapped to executable tests that already exist in the canonical
// lanes (no new harness, no new container manager, no duplicate
// execution machinery). Each family states what it proves and what
// it cannot prove; hosted Fly/Neon behavior stays NOT RUN. The
// validator fail-closes on missing families, dangling test
// references, unknown lanes, or unknown EX policy references, so
// `task framework:check` (G3-09) composes suites whose coverage
// claims are machine-checked.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed conformance.json
var conformanceBytes []byte

// ConformanceFamily is one suite family record.
type ConformanceFamily struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Proves      string   `json:"proves"`
	CannotProve string   `json:"cannot_prove"`
	Lane        string   `json:"lane"` // hermetic | pg18 | mixed
	Tests       []string `json:"tests"`
	PolicyIDs   []string `json:"policy_ids"`
}

// ConformanceSuites is the versioned registry document.
type ConformanceSuites struct {
	Version  int                 `json:"version"`
	Families []ConformanceFamily `json:"families"`
}

var conformanceFamilyIDs = map[string]bool{
	"restart-recovery": true, "fencing": true, "lease-concurrency": true,
	"residue-cleanup": true, "egress": true, "credential-rotation": true,
	"upgrade-compat": true, "capability-pos-neg": true,
	"apiv3-admission-derived": true, "runtime-policy": true,
}

var conformanceLanes = map[string]bool{"hermetic": true, "pg18": true, "mixed": true}

// LoadConformanceSuites parses the embedded registry.
func LoadConformanceSuites() (ConformanceSuites, error) {
	var s ConformanceSuites
	if err := json.Unmarshal(conformanceBytes, &s); err != nil {
		return ConformanceSuites{}, fmt.Errorf("policy: conformance registry does not parse: %w", err)
	}
	return s, nil
}

// ValidateConformanceSuites fail-closed validates the registry.
// With repoRoot != "" every test reference must resolve and every
// policy_id must exist in the canonical EX registry.
func ValidateConformanceSuites(s ConformanceSuites, repoRoot string) []string {
	var errs []string
	errf := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	if s.Version != 1 {
		errf("conformance registry schema version = %d, want 1", s.Version)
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
	for _, f := range s.Families {
		if seen[f.ID] {
			errf("%s: duplicate conformance family", f.ID)
		}
		seen[f.ID] = true
		if !conformanceFamilyIDs[f.ID] {
			errf("%s: unknown conformance family ID", f.ID)
			continue
		}
		if strings.TrimSpace(f.Name) == "" || strings.TrimSpace(f.Proves) == "" {
			errf("%s: name and proves are required", f.ID)
		}
		if strings.TrimSpace(f.CannotProve) == "" {
			errf("%s: cannot_prove is required (every suite states its limits)", f.ID)
		}
		if !conformanceLanes[f.Lane] {
			errf("%s: lane %q not in {hermetic,pg18,mixed}", f.ID, f.Lane)
		}
		if len(f.Tests) == 0 {
			errf("%s: at least one executable test is required", f.ID)
		}
		if len(f.PolicyIDs) == 0 {
			errf("%s: at least one EX policy binding is required", f.ID)
		}
		if exIDs != nil {
			for _, pid := range f.PolicyIDs {
				if !exIDs[pid] {
					errf("%s: policy_id %q is not a canonical EX policy", f.ID, pid)
				}
			}
		}
		if repoRoot == "" {
			continue
		}
		for _, nt := range f.Tests {
			file, test, ok := strings.Cut(nt, "#")
			if !ok || file == "" || test == "" {
				errf("%s: test reference %q must be <path>#<TestName>", f.ID, nt)
				continue
			}
			data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(file)))
			if err != nil {
				errf("%s: test file %q does not resolve: %v", f.ID, file, err)
				continue
			}
			if !strings.Contains(string(data), "func "+test+"(") {
				errf("%s: test %s not found in %s", f.ID, test, file)
			}
		}
	}
	for id := range conformanceFamilyIDs {
		if !seen[id] {
			errf("conformance family %s missing (all ten families required)", id)
		}
	}
	sort.Strings(errs)
	return errs
}
