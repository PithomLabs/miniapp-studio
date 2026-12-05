package testdb

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

var (
	createTableRe = regexp.MustCompile(`(?i)CREATE TABLE\s+(?:IF NOT EXISTS\s+)?(app|studio)\.([a-z_0-9]+)`)
	alterTableRe  = regexp.MustCompile(`(?i)ALTER TABLE\s+(?:IF EXISTS\s+)?(?:ONLY\s+)?(app|studio)\.([a-z_0-9]+)`)
	referencesRe  = regexp.MustCompile(`(?i)REFERENCES\s+(app|studio)\.([a-z_0-9]+)`)
)

// TestTruncateSetClosed guards ConversationTables against schema
// drift: the set must be FK-closed over store/migrations (every
// table referencing a listed table is listed) and every listed
// table must actually exist. No database needed: pure file scan,
// so it fails fast in CI before any Neon leg runs.
func TestTruncateSetClosed(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate package source")
	}
	migDir := filepath.Join(filepath.Dir(thisFile), "..", "store", "migrations")
	entries, err := os.ReadDir(migDir)
	if err != nil {
		t.Fatal(err)
	}
	// refs[X] = tables X references; created = all tables.
	refs := map[string]map[string]bool{}
	created := map[string]bool{}
	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		files = append(files, filepath.Join(migDir, e.Name()))
	}
	sort.Strings(files)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var current string
		for _, line := range strings.Split(string(raw), "\n") {
			if m := createTableRe.FindStringSubmatch(line); m != nil {
				current = m[1] + "." + m[2]
				created[current] = true
			}
			if m := alterTableRe.FindStringSubmatch(line); m != nil {
				current = m[1] + "." + m[2]
			}
			for _, m := range referencesRe.FindAllStringSubmatch(line, -1) {
				if current == "" {
					continue
				}
				target := m[1] + "." + m[2]
				if refs[current] == nil {
					refs[current] = map[string]bool{}
				}
				refs[current][target] = true
			}
		}
	}
	inSet := map[string]bool{}
	for _, tbl := range ConversationTables {
		inSet[tbl] = true
		if !created[tbl] {
			t.Errorf("listed table %s is not created in store/migrations (stale entry)", tbl)
		}
	}
	for from, targets := range refs {
		for to := range targets {
			if inSet[to] && !inSet[from] {
				t.Errorf("FK %s → %s escapes the truncate set: add %s to ConversationTables", from, to, from)
			}
		}
	}
}
