package policy

// G3-10 Growth Gate drift test: the proposal template must retain
// all eight criteria and the owner-approval path. Removing or
// renaming a criterion is governance drift and fails this test —
// the deterministic companion to the human approval path.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGrowthGateTemplateComplete(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(exRepoRoot(t), "docs", "architecture", "growth-gate-template.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	required := []string{
		"Criterion 1 — Generic framework responsibility",
		"Criterion 2 — Evidence of repeated need",
		"Criterion 3 — Existing-mechanism search",
		"Criterion 4 — Minimal public surface and explicit exclusions",
		"Criterion 5 — Authority, enforcement, and proof",
		"Criterion 6 — Correct placement",
		"Criterion 7 — Versioning, compatibility, and rollback",
		"Criterion 8 — Complete implementation plan",
		"## §A Approval path",
		"Explicit owner approval recorded",
		"may **not** self-approve",
		"task framework:check",
	}
	for _, want := range required {
		if !strings.Contains(s, want) {
			t.Fatalf("growth gate template missing %q (governance drift)", want)
		}
	}
}
