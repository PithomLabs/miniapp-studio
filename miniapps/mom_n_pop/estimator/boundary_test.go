package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoStudioImports enforces the handoff boundary at the source
// level: no file in this module (any package, including tests) may
// import Studio packages. The module boundary already guarantees
// it — this module has no Studio requirement — but the test fails
// loudly if anyone adds one. Recursive: a root-only scan would
// miss subpackage violations.
func TestNoStudioImports(t *testing.T) {
	fset := token.NewFileSet()
	var files int
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		files++
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			return nil
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if strings.HasPrefix(p, "github.com/PithomLabs/miniapp-studio") {
				t.Errorf("%s imports Studio package %s", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("no Go files scanned")
	}
	t.Logf("scanned %d files", files)
}
