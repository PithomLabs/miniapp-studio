package deploy

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// FindApproval locates the unconsumed approval record for an operation:
// the newest record without a .consumed marker. Zero matches or
// multiple matches both refuse — authorization must never guess.
func FindApproval(workspace, operation string) (string, error) {
	dir := filepath.Join(workspace, ".studio", "approvals")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("deploy: no approvals for %q", operation)
	}
	type cand struct {
		path string
		mod  time.Time
	}
	var found []cand
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") ||
			strings.HasSuffix(name, ".consumed") ||
			!strings.HasPrefix(name, operation+"-") {
			continue
		}
		full := filepath.Join(dir, name)
		if _, err := os.Lstat(full + ".consumed"); err == nil {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		found = append(found, cand{full, fi.ModTime()})
	}
	if len(found) == 0 {
		return "", fmt.Errorf("deploy: no unconsumed approval for %q", operation)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].mod.After(found[j].mod) })
	if len(found) > 1 {
		return "", fmt.Errorf("deploy: %d unconsumed approvals for %q; pass --approval to disambiguate", len(found), operation)
	}
	return found[0].path, nil
}
