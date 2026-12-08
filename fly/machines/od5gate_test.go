package machines

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOD5ConstructorConfined mechanically fences the proof-
// bypass constructor: NewOD5LiveClient may be referenced
// ONLY from its definition (client.go) and the OD-5 probe
// (cmd/od5prove). Any production use elsewhere fails the
// build here, not in review. Test files are out of scope
// (they never ship).
func TestOD5ConstructorConfined(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	var violations []string
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			top := strings.Split(filepath.ToSlash(rel), "/")[0]
			if rel != "." && strings.HasPrefix(top, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		slash := filepath.ToSlash(rel)
		if slash == "fly/machines/client.go" || strings.HasPrefix(slash, "cmd/od5prove/") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(src), "NewOD5LiveClient") {
			violations = append(violations, slash)
		}
		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}
	if len(violations) != 0 {
		t.Fatalf("NewOD5LiveClient referenced outside cmd/od5prove: %v (production code must use NewLiveClient + proof)", violations)
	}
}
