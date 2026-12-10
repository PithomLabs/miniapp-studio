package t1

// Cross-T1 import allowlist (G1-05/B2 slot 5): Tier 1 packages are
// narrow and app-meaning-free; cross-package imports inside t1 are
// forbidden by default. The two allowlisted edges below carry their
// justification; any new edge fails closed until dispositioned here
// with reason. Test files are exempt (fixture reuse, not product
// coupling).

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// allowedT1Edges maps importer -> imported -> justification.
var allowedT1Edges = map[string]map[string]string{
	// approvals evaluates proposal rules through the shared
	// expression evaluator (no forked evaluator).
	"approvals": {"evalkit": "shared expression evaluation"},
	// river's resume/sweep workers drive durable workflow turns
	// through the durable runtime interface.
	"river": {"durable": "durable-turn drivers"},
}

func TestCrossT1Allowlist(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	root := filepath.Dir(file)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	seen := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		src := e.Name()
		files, err := os.ReadDir(filepath.Join(root, src))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			name := f.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			astFile, err := parser.ParseFile(fset, filepath.Join(root, src, name), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range astFile.Imports {
				p, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				const prefix = "github.com/PithomLabs/miniapp-studio/t1/"
				if !strings.HasPrefix(p, prefix) {
					continue
				}
				dst := strings.TrimPrefix(p, prefix)
				if dst == src || strings.Contains(dst, "/") {
					continue // self-import or nested path (none today)
				}
				seen[src+"\x00"+dst] = true
				allowed, ok := allowedT1Edges[src]
				if !ok || allowed[dst] == "" {
					t.Errorf("t1/%s imports t1/%s: undispositioned cross-tier edge (forbidden by default; justify here deliberately)", src, dst)
				}
			}
		}
	}
	// Positive control: every allowlisted edge must still exist.
	for src, dsts := range allowedT1Edges {
		for dst, reason := range dsts {
			if !seen[src+"\x00"+dst] {
				t.Errorf("stale edge t1/%s -> t1/%s (%s): remove it", src, dst, reason)
			}
		}
	}
}
