package kerneltest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoSilentEvidence pins M4 structurally: tick/batch/effect must
// contain no `_ =` swallow statements (every emit/Fail/save error
// propagates, joined with the operation error where one exists). A
// future `_ =` fails loudly here until routed through the rule.
// lifecycle.go joined the sweep when the DoRetry/DoReconcile denial
// paths were found discarding denyEffect (M4 clearance).
func TestNoSilentEvidence(t *testing.T) {
	for _, name := range []string{"tick.go", "batch.go", "effect.go", "lifecycle.go", "authzops.go"} {
		raw, err := os.ReadFile(filepath.Join("..", "minirun", name))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "_ =") || strings.Contains(trimmed, ", _ =") {
				t.Fatalf("%s:%d: silent discard %q (route through the M4 Join rule)", name, i+1, trimmed)
			}
		}
	}
}

// TestPurePathsJournalFree pins Row 28 structurally: the tick and
// batch runner paths reference no journal — a pure handler (one that
// never calls DoEffect) CANNOT journal, on any leg. The PG suite
// complements this with runtime row counts (TestPurePathsLeaveNoRows).
func TestPurePathsJournalFree(t *testing.T) {
	for _, name := range []string{"tick.go", "batch.go"} {
		raw, err := os.ReadFile(filepath.Join("..", "minirun", name))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, "Journal") {
				t.Fatalf("%s:%d: journal reference %q (pure paths must stay journal-free)", name, i+1, strings.TrimSpace(line))
			}
		}
	}
}
