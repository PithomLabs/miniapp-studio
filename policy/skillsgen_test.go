package policy

// G3-02 generation tests: shipped skills carry no drift against the
// canonical registry/catalog, bindings render the right EX IDs, and
// a tampered copy is detected then repaired by regeneration.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillsGenShippedNoDrift(t *testing.T) {
	changed, err := ApplySkillGeneration(exRepoRoot(t), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("shipped skills drifted:\n%s", strings.Join(changed, "\n"))
	}
}

func TestSkillsGenBindingsContent(t *testing.T) {
	reg, err := LoadEXRegistry()
	if err != nil {
		t.Fatal(err)
	}
	block := RenderBindingsBlock(reg, "miniapp.security.prepare")
	for _, want := range []string{"EX-01", "EX-02", "EX-09"} {
		if !strings.Contains(block, want) {
			t.Fatalf("security.prepare block missing %s:\n%s", want, block)
		}
	}
	if got := PoliciesForSkill(reg, "no.such.skill"); len(got) != 0 {
		t.Fatalf("unknown skill policies = %v, want none", got)
	}
}

func TestSkillsGenTamperDetectedAndRepaired(t *testing.T) {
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
	// Tamper: corrupt the generated block in the copy.
	mdPath := filepath.Join(dst, "SKILL.md")
	md, _ := os.ReadFile(mdPath)
	tampered := strings.Replace(string(md), "Generated framework bindings", "Tampered bindings", 1)
	if tampered == string(md) {
		t.Fatal("tamper did not apply (no generated block in shipped skill?)")
	}
	if err := os.WriteFile(mdPath, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := ApplySkillGeneration(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) == 0 {
		t.Fatal("tampered skill copy accepted as clean")
	}
	// Repair, then clean.
	if _, err := ApplySkillGeneration(root, true); err != nil {
		t.Fatal(err)
	}
	changed, err = ApplySkillGeneration(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("after repair still drifted: %v", changed)
	}
}
