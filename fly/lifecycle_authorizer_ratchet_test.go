package fly

// AR-04b ratchet: DecisionAuthorizer validates the SHAPE of an approval, not
// the authority behind it. Production wiring must use a real Authorizer (and
// NewGovernedLifecycle). This scan makes that a test failure instead of a
// convention.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lifecycleUsesShapeAuthorizer reports whether one file calls NewLifecycle
// with DecisionAuthorizer as an argument.
func lifecycleUsesShapeAuthorizer(t *testing.T, path string) bool {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := ""
		switch fn := call.Fun.(type) {
		case *ast.Ident:
			name = fn.Name
		case *ast.SelectorExpr:
			name = fn.Sel.Name
		}
		if name != "NewLifecycle" {
			return true
		}
		for _, a := range call.Args {
			switch x := a.(type) {
			case *ast.CompositeLit:
				if id, ok := x.Type.(*ast.Ident); ok && id.Name == "DecisionAuthorizer" {
					found = true
				}
			case *ast.UnaryExpr:
				if cl, ok := x.X.(*ast.CompositeLit); ok {
					if id, ok := cl.Type.(*ast.Ident); ok && id.Name == "DecisionAuthorizer" {
						found = true
					}
				}
			}
		}
		return true
	})
	return found
}

func TestProductionLifecycleDoesNotUseShapeAuthorizer(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "kernel", "t1", "node_modules":
				if path != root {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if lifecycleUsesShapeAuthorizer(t, path) {
			rel, _ := filepath.Rel(root, path)
			t.Errorf("%s wires DecisionAuthorizer into a production Lifecycle; use a real Authorizer via NewGovernedLifecycle", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestShapeAuthorizerScannerDetects(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.go")
	if err := os.WriteFile(bad, []byte(`package p
func f(p any, r any, c any) { _ = NewLifecycle(p, DecisionAuthorizer{}, r, c) }`), 0o644); err != nil {
		t.Fatal(err)
	}
	if !lifecycleUsesShapeAuthorizer(t, bad) {
		t.Fatal("scanner missed a DecisionAuthorizer wiring")
	}
	good := filepath.Join(dir, "good.go")
	if err := os.WriteFile(good, []byte(`package p
type realAuth struct{}
func (realAuth) Authorize(context.Context, AuthRequest) error { return nil }
func f(p any, r any, c any) { _ = NewLifecycle(p, realAuth{}, r, c) }`), 0o644); err != nil {
		t.Fatal(err)
	}
	if lifecycleUsesShapeAuthorizer(t, good) {
		t.Fatal("scanner flagged a real authorizer")
	}
}
