package policy

// G3-09 framework manifest tests: shipped candidate validates
// against the tree; mutations (freeze claim, removed composed
// check, tampered digest/role matrix) fail closed. The
// composed-gate-removal mutation completes G3-04's carried item.

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFrameworkManifestShippedValid(t *testing.T) {
	m, err := LoadFrameworkManifest(filepath.Join(exRepoRoot(t), "framework-contract", "v0.2.0.json"))
	if err != nil {
		t.Fatal(err)
	}
	if errs := ValidateFrameworkManifest(m, exRepoRoot(t)); len(errs) != 0 {
		t.Fatalf("shipped manifest invalid:\n%s", strings.Join(errs, "\n"))
	}
	if m.Kind != "release-contract-candidate" {
		t.Fatalf("kind = %q, want candidate (freeze is G6)", m.Kind)
	}
}

func TestFrameworkManifestMutationsFailClosed(t *testing.T) {
	base, err := LoadFrameworkManifest(filepath.Join(exRepoRoot(t), "framework-contract", "v0.2.0.json"))
	if err != nil {
		t.Fatal(err)
	}
	root := exRepoRoot(t)
	mutate := func(fn func(*FrameworkManifest)) []string {
		m := base
		fn(&m)
		return ValidateFrameworkManifest(m, root)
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
	// Freeze claim rejected.
	wantErr("freeze claim", mutate(func(m *FrameworkManifest) {
		m.Kind = "final-freeze"
		m.Digest = frameworkManifestDigest(*m)
	}), "candidate")
	// Composed check removed from manifest (G3-04 carried mutation).
	wantErr("required check removed", mutate(func(m *FrameworkManifest) {
		out := m.RequiredChecks[:0]
		for _, c := range m.RequiredChecks {
			if c != "policy:check" {
				out = append(out, c)
			}
		}
		m.RequiredChecks = out
		m.Digest = frameworkManifestDigest(*m)
	}), "policy:check")
	// Tampered content digest (stale vs tree).
	wantErr("stale registry digest", mutate(func(m *FrameworkManifest) {
		m.Digests["ex_registry"] = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
		m.Digest = frameworkManifestDigest(*m)
	}), "ex_registry")
	// Self-digest tamper.
	wantErr("self digest tamper", mutate(func(m *FrameworkManifest) {
		m.Digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	}), "digest mismatch")
	// Kernel inventory shrink.
	wantErr("kernel shrink", mutate(func(m *FrameworkManifest) {
		m.Kernel = m.Kernel[:4]
		m.Digest = frameworkManifestDigest(*m)
	}), "K1-K8")
}

// validTaskfileText renders a minimal Taskfile.framework.yml
// composing exactly the mandated checks (OBS-1/OBS-2 fixture).
func validTaskfileText() string {
	var b strings.Builder
	b.WriteString("version: \"3\"\n\ntasks:\n  check:\n    desc: composed gate\n    cmds:\n")
	for _, c := range FrameworkManifestChecks {
		if c == "framework:manifest" {
			b.WriteString("      - go run ./cmd/frameworkgen -root . -check\n")
		} else {
			b.WriteString("      - task " + c + "\n")
		}
	}
	return b.String()
}

// TestFrameworkCompositionExecutedMutations is the OBS-1 executed
// mutation leg: removing a composition LINE from the taskfile
// (not just the manifest list) fails validation, and a comment
// mentioning the token cannot mask the removal (OBS-2).
func TestFrameworkCompositionExecutedMutations(t *testing.T) {
	valid := validTaskfileText()
	if errs := ValidateFrameworkComposition([]byte(valid)); len(errs) != 0 {
		t.Fatalf("valid composition rejected: %v", errs)
	}
	// Executed mutation: delete the policy:check composition line.
	removed := strings.Replace(valid, "      - task policy:check\n", "", 1)
	if removed == valid {
		t.Fatal("mutation did not apply")
	}
	errs := ValidateFrameworkComposition([]byte(removed))
	if joined := strings.Join(errs, "\n"); !strings.Contains(joined, `"policy:check"`) {
		t.Fatalf("removed composition line not rejected: %v", errs)
	}
	// OBS-2 masking attempt: token left in a comment must NOT
	// satisfy composition.
	masked := strings.Replace(removed, "    desc: composed gate\n", "    desc: composed gate (formerly included policy:check)\n", 1)
	errs = ValidateFrameworkComposition([]byte(masked))
	if joined := strings.Join(errs, "\n"); !strings.Contains(joined, `"policy:check"`) {
		t.Fatalf("comment masking defeated validation: %v", errs)
	}
	// Duplicate composition rejected.
	dup := strings.Replace(valid, "      - task policy:check\n", "      - task policy:check\n      - task policy:check\n", 1)
	if errs := ValidateFrameworkComposition([]byte(dup)); len(errs) == 0 {
		t.Fatal("duplicate composition accepted")
	}
	// Unknown extra entry rejected (strict composition).
	extra := strings.Replace(valid, "      - task dev:check\n", "      - task dev:check\n      - echo hi\n", 1)
	if errs := ValidateFrameworkComposition([]byte(extra)); len(errs) == 0 {
		t.Fatal("unknown composition entry accepted")
	}
	// No cmds list at all.
	if errs := ValidateFrameworkComposition([]byte("version: \"3\"\n")); len(errs) == 0 {
		t.Fatal("taskfile without cmds accepted")
	}
}

// E-1/E-2 executed mutations (Prompt22 observations, hardened in
// G5): a dedented decoy line cannot compensate for a removed
// composition entry, and a foreign task's cmds block is never
// mistaken for check's composition.
func TestFrameworkCompositionDecoyAndForeignCmdsRejected(t *testing.T) {
	valid := validTaskfileText()
	removed := strings.Replace(valid, "      - task policy:check\n", "", 1)
	if removed == valid {
		t.Fatal("mutation did not apply")
	}
	// E-1: decoy item at cmds-key indentation (4 spaces, real
	// items are at 6) appended inside the list region.
	decoyIndent := strings.Replace(removed, "      - task dev:check\n", "      - task dev:check\n    - task policy:check\n", 1)
	if errs := ValidateFrameworkComposition([]byte(decoyIndent)); !strings.Contains(strings.Join(errs, "\n"), `"policy:check"`) {
		t.Fatalf("dedent decoy compensated removal (E-1): %v", errs)
	}
	// E-1b: decoy item at task-key indentation after the list.
	decoyTask := removed + "  - task policy:check\n"
	if errs := ValidateFrameworkComposition([]byte(decoyTask)); !strings.Contains(strings.Join(errs, "\n"), `"policy:check"`) {
		t.Fatalf("task-level decoy compensated removal (E-1): %v", errs)
	}
	// E-2: a dummy task BEFORE check carrying the full mandated
	// cmds must not be read as check's composition.
	foreign := "version: \"3\"\n\ntasks:\n  dummy:\n    cmds:\n"
	for _, c := range FrameworkManifestChecks {
		if c == "framework:manifest" {
			foreign += "      - go run ./cmd/frameworkgen -root . -check\n"
		} else {
			foreign += "      - task " + c + "\n"
		}
	}
	foreign += "  check:\n    desc: composed gate\n    cmds:\n      - task dev:check\n"
	if errs := ValidateFrameworkComposition([]byte(foreign)); !strings.Contains(strings.Join(errs, "\n"), `"policy:check"`) {
		t.Fatalf("foreign cmds block accepted as check composition (E-2): %v", errs)
	}
	// Sanity: the unmutated fixture still validates clean.
	if errs := ValidateFrameworkComposition([]byte(valid)); len(errs) != 0 {
		t.Fatalf("valid composition rejected after parser hardening: %v", errs)
	}
}
