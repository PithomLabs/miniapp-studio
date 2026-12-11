package policy

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEXMatricesNoDrift pins the generated traceability matrices to
// the committed document (regenerate deliberately via
// policy/cmd/exregistry -write when the registry changes).
func TestEXMatricesNoDrift(t *testing.T) {
	reg, err := LoadEXRegistry()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(exRepoRoot(t), "docs", "architecture", "ex-traceability.md"))
	if err != nil {
		t.Fatalf("traceability doc missing (generate: go run ./policy/cmd/exregistry -root . -write): %v", err)
	}
	if got := RenderEXMatrices(reg); got != string(want) {
		t.Fatal("docs/architecture/ex-traceability.md drifted from policy/exregistry.json — regenerate deliberately")
	}
}
