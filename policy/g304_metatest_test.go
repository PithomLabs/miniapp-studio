package policy

// G3-04 CI meta-tests: deliberate divergence must FAIL the gates.
// All mutations operate on in-memory copies or temp-root copies —
// the canonical tree is never modified (hermetic, restored by
// construction). Clean-tree green is asserted by the shipped-valid
// tests in exregistry_test.go / catalog_test.go / skillsgen_test.go;
// these tests prove the negative direction at the filesystem level
// (registry JSON mutation, catalog JSON mutation, skill digest
// tamper). The composed-gate mutation (a check removed from
// framework:check) lands with G3-09, which builds that gate.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetaRegistryJSONMutationsFail(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(exRepoRoot(t), "policy", "exregistry.json"))
	if err != nil {
		t.Fatal(err)
	}
	load := func(mut func(*EXRegistry)) []string {
		var reg EXRegistry
		if err := json.Unmarshal(raw, &reg); err != nil {
			t.Fatal(err)
		}
		mut(&reg)
		return ValidateEXRegistry(reg, exRepoRoot(t))
	}
	// Enforcement binding removed from an enforced record.
	errs := load(func(r *EXRegistry) {
		for i := range r.Policies {
			if r.Policies[i].ID == "EX-01" {
				r.Policies[i].Enforcement.Mechanism = ""
			}
		}
	})
	if joined := strings.Join(errs, "\n"); !strings.Contains(joined, "EX-01") || !strings.Contains(joined, "binding") {
		t.Fatalf("binding removal not rejected: %v", errs)
	}
	// Negative-test reference dangling.
	errs = load(func(r *EXRegistry) {
		for i := range r.Policies {
			if r.Policies[i].ID == "EX-02" {
				r.Policies[i].NegativeTests = []string{"runtime/fx/credential_test.go#TestGone"}
			}
		}
	})
	if joined := strings.Join(errs, "\n"); !strings.Contains(joined, "not found") {
		t.Fatalf("dangling negative test not rejected: %v", errs)
	}
	// Record silently dropped (completeness).
	errs = load(func(r *EXRegistry) {
		out := r.Policies[:0]
		for _, p := range r.Policies {
			if p.ID != "EX-07" {
				out = append(out, p)
			}
		}
		r.Policies = out
	})
	if joined := strings.Join(errs, "\n"); !strings.Contains(joined, "EX-07") {
		t.Fatalf("dropped record not rejected: %v", errs)
	}
}

func TestMetaCatalogJSONMutationFails(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(exRepoRoot(t), "policy", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cat CapabilityCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		t.Fatal(err)
	}
	for i := range cat.Entries {
		if cat.Entries[i].ID == "security.credential-broker" {
			cat.Entries[i].NegativeTests = nil
		}
	}
	errs := ValidateCatalog(cat, exRepoRoot(t))
	if joined := strings.Join(errs, "\n"); !strings.Contains(joined, "credential-broker") {
		t.Fatalf("supported-without-proof catalog mutation not rejected: %v", errs)
	}
}

func TestMetaSkillDigestTamperDetected(t *testing.T) {
	src := filepath.Join(exRepoRoot(t), "skills", "catalog", "miniapp.scaffold")
	root := t.TempDir()
	dst := filepath.Join(root, "skills", "catalog", "miniapp.scaffold")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"SKILL.md", "skill.json"} {
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Tamper ONLY the generated registry digest: a registry change
	// without regenerating Skills must drift.
	raw, _ := os.ReadFile(filepath.Join(dst, "skill.json"))
	tampered := strings.Replace(string(raw), `"registry_digest": "`, `"registry_digest": "deadbeef`, 1)
	if tampered == string(raw) {
		t.Fatal("tamper did not apply")
	}
	if err := os.WriteFile(filepath.Join(dst, "skill.json"), []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := ApplySkillGeneration(root, false)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range changed {
		if strings.HasSuffix(c, "skill.json") {
			found = true
		}
	}
	if !found {
		t.Fatalf("digest tamper not detected (changed=%v)", changed)
	}
}
