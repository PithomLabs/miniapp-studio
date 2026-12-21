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
	// The decoy makes the file invalid YAML for a strict parser
	// (fail-closed unparsable) or is ignored with the removal
	// still detected — either way it must NOT validate clean.
	if errs := ValidateFrameworkComposition([]byte(decoyIndent)); len(errs) == 0 {
		t.Fatalf("dedent decoy compensated removal (E-1): %v", errs)
	}
	// E-1b: decoy item at task-key indentation after the list.
	decoyTask := removed + "  - task policy:check\n"
	if errs := ValidateFrameworkComposition([]byte(decoyTask)); len(errs) == 0 {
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

// R-2 executed mutations (Prompt30): a duplicated `check:` task
// definition is rejected in every completeness combination —
// `task` executes the last definition, so validating only the
// first would vouch for a command list that never runs.
func TestFrameworkCompositionDuplicateCheckRejected(t *testing.T) {
	valid := validTaskfileText()
	checkBlock := "  check:\n    desc: composed gate\n    cmds:\n"
	// Variant A: first complete, second incomplete (the reviewer's
	// reproduced evasion — previously ACCEPTED).
	a := valid + "  check:\n    cmds:\n      - task dev:check\n"
	if errs := ValidateFrameworkComposition([]byte(a)); !strings.Contains(strings.Join(errs, "\n"), "duplicate check:") {
		t.Fatalf("first-complete/second-incomplete duplicate accepted: %v", errs)
	}
	// Variant B: first incomplete, second complete.
	head := valid[:strings.Index(valid, checkBlock)]
	incompleteFirst := head + "  check:\n    cmds:\n      - task dev:check\n" + valid[strings.Index(valid, checkBlock):]
	if errs := ValidateFrameworkComposition([]byte(incompleteFirst)); !strings.Contains(strings.Join(errs, "\n"), "duplicate check:") {
		t.Fatalf("first-incomplete/second-complete duplicate accepted: %v", errs)
	}
	// Variant C: both complete (duplicate-complete).
	c := valid + valid[strings.Index(valid, checkBlock):]
	if errs := ValidateFrameworkComposition([]byte(c)); !strings.Contains(strings.Join(errs, "\n"), "duplicate check:") {
		t.Fatalf("duplicate-complete accepted: %v", errs)
	}
	// Sanity: single check still validates clean.
	if errs := ValidateFrameworkComposition([]byte(valid)); len(errs) != 0 {
		t.Fatalf("single check rejected after dup hardening: %v", errs)
	}
	_ = checkBlock
}

// Prompt33 executed mutations: YAML spelling variants of the
// check key (quoted, commented) count as the same semantic key
// for duplicate detection; strings/comments/nesting never do;
// unsupported shapes (aliases) fail closed.
func TestFrameworkCompositionQuotedAndCommentSpellings(t *testing.T) {
	valid := validTaskfileText()
	// Quoted check key alone still validates (same semantic key).
	quoted := strings.Replace(valid, "  check:\n", "  \"check\":\n", 1)
	if errs := ValidateFrameworkComposition([]byte(quoted)); len(errs) != 0 {
		t.Fatalf("quoted check key rejected: %v", errs)
	}
	// Comment after check: key still validates.
	commented := strings.Replace(valid, "  check:\n", "  check: # the composed gate\n", 1)
	if errs := ValidateFrameworkComposition([]byte(commented)); len(errs) != 0 {
		t.Fatalf("commented check key rejected: %v", errs)
	}
	// Duplicate across spellings: quoted first (complete) +
	// plain second (incomplete) -> duplicate rejected.
	dupQuoted := quoted + "  check:\n    cmds:\n      - task dev:check\n"
	if errs := ValidateFrameworkComposition([]byte(dupQuoted)); !strings.Contains(strings.Join(errs, "\n"), "duplicate check:") {
		t.Fatalf("quoted+plain duplicate accepted: %v", errs)
	}
	// Duplicate across spellings reversed: plain first
	// (incomplete) + single-quoted second (complete body).
	head := "version: \"3\"\n\ntasks:\n  check:\n    cmds:\n      - task dev:check\n"
	tail := valid[strings.Index(valid, "  check:\n"):]
	tail = strings.Replace(tail, "  check:\n", "  'check':\n", 1)
	dupSingle := head + tail
	if errs := ValidateFrameworkComposition([]byte(dupSingle)); !strings.Contains(strings.Join(errs, "\n"), "duplicate check:") {
		t.Fatalf("plain+single-quoted duplicate accepted: %v", errs)
	}
	// Duplicate-complete across spellings.
	dupBoth := quoted + "  'check': # second definition\n" + valid[strings.Index(valid, "    cmds:\n"):]
	if errs := ValidateFrameworkComposition([]byte(dupBoth)); !strings.Contains(strings.Join(errs, "\n"), "duplicate check:") {
		t.Fatalf("duplicate-complete across spellings accepted: %v", errs)
	}
}

func TestFrameworkCompositionStringsNestingAndUnsupported(t *testing.T) {
	valid := validTaskfileText()
	// String decoy: desc mentions check: — not a task key.
	withDesc := strings.Replace(valid, "    desc: composed gate\n", "    desc: \"check: not a task\"\n", 1)
	if errs := ValidateFrameworkComposition([]byte(withDesc)); len(errs) != 0 {
		t.Fatalf("string decoy broke validation: %v", errs)
	}
	// Nested check: under another task is not the gate task.
	nested := "version: \"3\"\n\ntasks:\n  other:\n    check:\n      cmds:\n        - task policy:check\n" + valid[strings.Index(valid, "  check:\n"):]
	if errs := ValidateFrameworkComposition([]byte(nested)); len(errs) != 0 {
		t.Fatalf("nested check confused parser: %v", errs)
	}
	// Anchor/alias cmds shape fails closed (unsupported).
	alias := strings.Replace(valid, "    cmds:\n", "    cmds: &shared\n", 1)
	// Build flow-style alias usage: replace items with alias ref.
	lines := strings.Split(alias, "\n")
	var kept []string
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "- task ") || strings.HasPrefix(strings.TrimSpace(l), "- go run") {
			continue
		}
		kept = append(kept, l)
	}
	aliasText := strings.Join(kept, "\n") + "  other:\n    cmds: *shared\n"
	if errs := ValidateFrameworkComposition([]byte(aliasText)); len(errs) == 0 {
		t.Fatalf("alias-shaped cmds accepted (must fail closed)")
	}
	// Flow-style cmds sequence with the full mandated list validates.
	var flow strings.Builder
	flow.WriteString("version: \"3\"\n\ntasks:\n  check:\n    cmds: [")
	for i, c := range FrameworkManifestChecks {
		if i > 0 {
			flow.WriteString(", ")
		}
		if c == "framework:manifest" {
			flow.WriteString("go run ./cmd/frameworkgen -root . -check")
		} else {
			flow.WriteString("task " + c)
		}
	}
	flow.WriteString("]\n")
	if errs := ValidateFrameworkComposition([]byte(flow.String())); len(errs) != 0 {
		t.Fatalf("flow-style complete composition rejected: %v", errs)
	}
}

// TestFrameworkManifestV023Frozen: the Owner-approved v0.2.3 artifact is a
// frozen release contract (the historical v0.2.0 candidate stays valid).
func TestFrameworkManifestV023Frozen(t *testing.T) {
	root := exRepoRoot(t)
	m, err := LoadFrameworkManifest(filepath.Join(root, "framework-contract", "v0.2.3.json"))
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != "release-contract" || m.Release != "v0.2.3" {
		t.Fatalf("kind/release = %q/%q, want release-contract/v0.2.3", m.Kind, m.Release)
	}
	if errs := ValidateFrameworkManifest(m, root); len(errs) != 0 {
		t.Fatalf("frozen manifest invalid:\n%s", strings.Join(errs, "\n"))
	}
}
