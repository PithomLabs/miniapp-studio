package pr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoMergeSurface is the mechanical "Studio never merges"
// proof: the merge/approve/api subcommands must not appear
// in shipped adapter code (not even in comments — the
// strings themselves are the audit). Structured ops + the
// runner allowlist enforce it at runtime; this test pins it
// at build time.
func TestNoMergeSurface(t *testing.T) {
	banned := []string{"pr merge", "pr review", "gh api"}
	var violations []string
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range banned {
			if strings.Contains(string(src), b) {
				violations = append(violations, name+": "+b)
			}
		}
	}
	if len(violations) != 0 {
		t.Fatalf("merge surface strings in adapter code: %v", violations)
	}
}
