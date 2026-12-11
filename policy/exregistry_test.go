package policy

// G3-01 registry validation tests: the shipped registry must pass
// full (repo-root) validation, and deliberate mutations must fail
// closed. Mutation fixtures here are in-memory copies only — the
// canonical file is never touched (G3-04 generalizes this pattern).

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func exRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	// policy/exregistry_test.go -> repo root is the parent of policy/.
	return filepath.Dir(filepath.Dir(file))
}

func TestEXRegistryShippedValid(t *testing.T) {
	reg, err := LoadEXRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if got := EXRegistryDigest(); len(got) != 64 {
		t.Fatalf("digest len = %d, want 64 hex", len(got))
	}
	if errs := ValidateEXRegistry(reg, exRepoRoot(t)); len(errs) != 0 {
		t.Fatalf("shipped registry invalid:\n%s", strings.Join(errs, "\n"))
	}
	// Schema-only mode (admission runtime) must also pass.
	if errs := ValidateEXRegistry(reg, ""); len(errs) != 0 {
		t.Fatalf("schema-only validation failed:\n%s", strings.Join(errs, "\n"))
	}
}

func TestEXRegistryMutationsFailClosed(t *testing.T) {
	base, err := LoadEXRegistry()
	if err != nil {
		t.Fatal(err)
	}
	root := exRepoRoot(t)
	mutate := func(fn func(*EXRegistry)) []string {
		reg := base
		reg.Policies = append([]EXRecord(nil), base.Policies...)
		fn(&reg)
		return ValidateEXRegistry(reg, root)
	}
	wantErr := func(name string, errs []string, substr string) {
		t.Helper()
		if len(errs) == 0 {
			t.Fatalf("%s: mutation accepted, want rejection", name)
		}
		if substr != "" && !strings.Contains(strings.Join(errs, "\n"), substr) {
			t.Fatalf("%s: errors %v do not mention %q", name, errs, substr)
		}
	}
	find := func(recs []EXRecord, id string) int {
		for i := range recs {
			if recs[i].ID == id {
				return i
			}
		}
		return -1
	}

	// Missing record (completeness).
	wantErr("missing EX-05", mutate(func(r *EXRegistry) {
		i := find(r.Policies, "EX-05")
		r.Policies = append(r.Policies[:i], r.Policies[i+1:]...)
	}), "missing")

	// Duplicate ID.
	wantErr("duplicate EX-01", mutate(func(r *EXRegistry) {
		r.Policies = append(r.Policies, r.Policies[0])
	}), "duplicate")

	// Enforced without negative proof.
	wantErr("EX-01 enforced without tests", mutate(func(r *EXRegistry) {
		r.Policies[find(r.Policies, "EX-01")].NegativeTests = nil
	}), "negative test")

	// Bounded-gap without follow-up.
	wantErr("EX-05 gap without follow_up", mutate(func(r *EXRegistry) {
		r.Policies[find(r.Policies, "EX-05")].FollowUp = ""
	}), "follow_up")

	// Dangling negative-test reference.
	wantErr("EX-02 dangling test", mutate(func(r *EXRegistry) {
		r.Policies[find(r.Policies, "EX-02")].NegativeTests = []string{"runtime/fx/credential_test.go#TestDoesNotExist"}
	}), "not found")

	// Unknown LC stage.
	wantErr("EX-01 unknown LC", mutate(func(r *EXRegistry) {
		r.Policies[find(r.Policies, "EX-01")].LCStages = []string{"LC-99"}
	}), "lc_stages")

	// Unresolvable enforcement file.
	wantErr("EX-03 dangling mechanism", mutate(func(r *EXRegistry) {
		r.Policies[find(r.Policies, "EX-03")].Enforcement.Mechanism = "admit/nope.go"
	}), "does not resolve")

	// Unknown Skill reference.
	wantErr("EX-09 dangling skill", mutate(func(r *EXRegistry) {
		r.Policies[find(r.Policies, "EX-09")].SkillRefs = []string{"no.such.skill"}
	}), "skill_ref")
}
