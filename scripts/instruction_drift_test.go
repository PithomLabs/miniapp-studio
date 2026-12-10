package scripts

// Instruction drift gate (G0-08/V3): the canonical instruction
// sources must never re-contradict the v0.2.0 architecture — no
// legacy hosted control-plane/Builder/agent-Gateway premises, no
// PG19-as-target claims, no third-role language, no stale API
// versions. Banned phrases fail closed; the anchored exceptions
// below are the ONLY allowed mentions (negations, historical
// pointers, version notes, illustrative lists), each with its
// reason. Amend deliberately: fix the text, or justify a new
// exception here — never silence the gate.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// instructionSources are the canonical agent instruction files
// (V3 G0-08). Every entry must exist — a deleted source fails
// (removal is itself a deliberate amendment).
var instructionSources = []string{
	"AGENTS.md",
	"AGENTS_GUIDELINES.md",
	"AGENTS_PROTOCOL.md",
	"AGENTS_TODO.md",
	"AGENTS_ZERO_CLI.md",
	"PRINCIPLES.md",
	"SKILLS.md",
	"README.md",
	"Taskfile.yml",
	"Taskfile.dev.yml",
	"Taskfile.kernel.yml",
	"Taskfile.live.yml",
	"Taskfile.op.yml",
	"Taskfile.policy.yml",
	"Taskfile.release.yml",
	"Taskfile.runtime.yml",
	"Taskfile.sdk.yml",
	"Taskfile.t1.yml",
	".agents/skills/studio-ops/SKILL.md",
	".agents/skills/todo/SKILL.md",
	"docs/dev-contract.md",
	"docs/taskfile.md",
	"docs/secrets.md",
	"docs/broker.md",
}

// driftNeedles are banned case-insensitive phrases, by V3 class.
var driftNeedles = []string{
	// Legacy hosted agency.
	"builder",
	"agent gateway",
	"agent-gateway",
	"control plane",
	"sprite workspace",
	"sprite-workspace",
	"opencode",
	"gateway process",
	"builder/sprite",
	// PG19 asserted as a target (deferral framing is fine and
	// does not match these: "PG19 is deferred", "PG19-deferred").
	"postgres:19",
	"127.0.0.1:5434",
	"postgresql 19 at",
	"equivalent pg19",
	"pg19 verification",
	"pg19 lane",
	"pg19 digest",
	"pg19 ci",
	"pg19 matrix",
	"pg19 test",
	"pg19 hosted",
	"pg19 gate",
	"pg19 job",
	"pg19 row",
	"pg19 leg",
	"pg19 requirement",
	"pg19 compatibility",
	"pg19 support",
	// Role contradictions (two roles, no third, no Role 1).
	"role 1",
	"role-1",
	"third role",
	"1a/1b",
	"three roles",
	// Stale API versions (v3 is current).
	"api v1",
	"api v2",
}

// driftExceptions anchors every allowed (file, needle) pair with
// its justification. Key form: file + "\x00" + needle.
var driftExceptions = map[string]string{
	"AGENTS.md\x00control plane":            "v1 retirement transition note",
	"AGENTS.md\x00127.0.0.1:5434":           "deliberate historical pointer (supersedes note)",
	"AGENTS_GUIDELINES.md\x00control plane": "negation (NOT a hosted control plane)",
	"AGENTS_GUIDELINES.md\x00builder":       "negation (no Builder)",
	"AGENTS_GUIDELINES.md\x00agent gateway": "negation (no Agent Gateway)",
	"AGENTS_PROTOCOL.md\x00control plane":   "version note (retired premises)",
	"AGENTS_PROTOCOL.md\x00builder":         "version note (retired premises)",
	"AGENTS_PROTOCOL.md\x00agent-gateway":   "version note (retired premises)",
	"SKILLS.md\x00control plane":            "negation (framework, not a hosted control plane)",
	"SKILLS.md\x00opencode":                 "illustrative tool-examples list, not architectural binding",
	"README.md\x00control plane":            "negation + v1 retirement notes",
	"docs/taskfile.md\x00control plane":     "retirement transition notes",
}

func TestInstructionSourcesExist(t *testing.T) {
	root := repoRoot(t)
	for _, f := range instructionSources {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Errorf("canonical instruction source missing: %s (%v)", f, err)
		}
	}
}

func TestInstructionDrift(t *testing.T) {
	root := repoRoot(t)
	seen := map[string]bool{}
	for _, f := range instructionSources {
		raw, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue // existence gate reports it
		}
		lowered := strings.ToLower(string(raw))
		for _, n := range driftNeedles {
			if !strings.Contains(lowered, n) {
				continue
			}
			key := f + "\x00" + n
			seen[key] = true
			if _, ok := driftExceptions[key]; !ok {
				t.Errorf("%s: banned phrase %q (reconcile the text or justify a new anchored exception)", f, n)
			}
		}
	}
	// Positive control: every exception must still match, so stale
	// exceptions cannot accumulate silently (remove the entry with
	// the text it justified).
	for key, reason := range driftExceptions {
		if !seen[key] {
			parts := strings.SplitN(key, "\x00", 2)
			t.Errorf("stale exception %s %q (%s): remove it", parts[0], parts[1], reason)
		}
	}
}
