package scripts

import (
	"path/filepath"
	"runtime"
	"testing"
)

// repoRoot returns the checkout root (parent of scripts/).
// (v0.2.0 G0: relocated from the removed bootstrap_test.go; shared by
// the surviving scripts suites.)
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	return filepath.Dir(filepath.Dir(file))
}
