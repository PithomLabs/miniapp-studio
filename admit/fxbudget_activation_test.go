package admit

// PH4-07 activation prerequisite (Owner R-5): no provider-calling production
// host may be enabled for agent-originated work until it binds and verifies
// the mandatory fx per-attempt budget hook. This ratchet makes forgetting the
// hook a test failure instead of a deployment surprise.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const fxImportPath = "github.com/PithomLabs/miniapp-studio/runtime/fx"

// execbImportPath is the host constructor family: NewHost builds a host
// (must bind budgets), NewGovernedHost binds them by construction.
const execbImportPath = "github.com/PithomLabs/miniapp-studio/runtime/execb"

// unboundFxHosts is the exact, reasoned exemption list. An entry MUST be
// removed as soon as its host binds fx.Driver.Budget; the test fails on stale
// entries and on any new unbound host.
var unboundFxHosts = map[string]string{}

// fxFacts reports whether the file calls fx.NewDriver (through the real import
// path, alias-resolved) and whether it binds a non-nil Budget hook.
func fxFacts(t *testing.T, path string) (calls, binds bool) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	aliases := map[string]bool{}
	execbAliases := map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		} else {
			switch p {
			case fxImportPath:
				name = "fx"
			case execbImportPath:
				name = "execb"
			}
		}
		switch p {
		case fxImportPath:
			aliases[name] = true
		case execbImportPath:
			execbAliases[name] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				id, isIdent := sel.X.(*ast.Ident)
				if sel.Sel.Name == "BindBudgets" {
					binds = true
				}
				if isIdent && aliases[id.Name] && sel.Sel.Name == "NewDriver" {
					calls = true
				}
				if isIdent && execbAliases[id.Name] {
					switch sel.Sel.Name {
					case "NewHost":
						calls = true
					case "NewGovernedHost":
						calls, binds = true, true
					}
				}
			}
		case *ast.CompositeLit:
			// A bare fx.Driver{...} literal is a host construction too.
			if sel, ok := x.Type.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && aliases[id.Name] && sel.Sel.Name == "Driver" {
					calls = true
				}
			}
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Budgets" {
					continue
				}
				for _, rhs := range x.Rhs {
					if id, ok := rhs.(*ast.Ident); !ok || id.Name != "nil" {
						binds = true
					}
				}
			}
		case *ast.KeyValueExpr:
			id, ok := x.Key.(*ast.Ident)
			if !ok || id.Name != "Budgets" {
				break
			}
			if v, ok := x.Value.(*ast.Ident); !ok || v.Name != "nil" {
				binds = true
			}
		}
		return true
	})
	return calls, binds
}

// TestProductionFxHostsBindBudgetOrAreExempt scans every non-test Go file
// outside the frozen modules for fx.NewDriver call sites.
// TestFxFactsDetectsAliasAndBinding pins the scanner itself: alias-resolved
// calls, non-nil assignments, nil assignments, struct literals and unrelated
// selectors.
func TestFxFactsDetectsAliasAndBinding(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cases := []struct {
		name                 string
		body                 string
		wantCalls, wantBinds bool
	}{
		{"plain call", `package p
import "` + fxImportPath + `"
func f() { d, _ := fx.NewDriver(nil, nil, nil, policy.Profile{}, retry.Policy{}); _ = d }`, true, false},
		{"aliased call", `package p
import f "` + fxImportPath + `"
func g() { d, _ := f.NewDriver(nil, nil, nil, policy.Profile{}, retry.Policy{}); _ = d }`, true, false},
		{"reservation assignment", `package p
import "` + fxImportPath + `"
func h(auth any) { d, _ := fx.NewDriver(nil, nil, nil, policy.Profile{}, retry.Policy{}); d.Budgets = auth.(BudgetChecker) }`, true, true},
		{"legacy hook alone does not arm", `package p
import "` + fxImportPath + `"
func i(hook func()) { d, _ := fx.NewDriver(nil, nil, nil, policy.Profile{}, retry.Policy{}); d.Budget = hook }`, true, false},
		{"host binding call", `package p
func j(h any, pool any) { h.BindBudgets(pool) }`, false, true},
		{"struct literal reservation", `package p
import "` + fxImportPath + `"
func j(hook func()) { _ = fx.Driver{Budgets: hook} }`, true, true},
		{"execb host constructor", `package p
import "` + execbImportPath + `"
func f() { h, _ := execb.NewHost(nil, nil, nil, policy.Profile{}); _ = h }`, true, false},
		{"governed host constructor", `package p
import "` + execbImportPath + `"
func f() { h, _ := execb.NewGovernedHost(nil, nil, nil, policy.Profile{}); _ = h }`, true, true},
		{"unrelated selector", `package p
type budget struct{ Budget func() }
func k(b budget) { b.Budget = nil }`, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls, binds := fxFacts(t, write(tc.name+".go", tc.body))
			if calls != tc.wantCalls || binds != tc.wantBinds {
				t.Fatalf("calls=%v binds=%v, want %v/%v", calls, binds, tc.wantCalls, tc.wantBinds)
			}
		})
	}
}

func TestProductionFxHostsBindBudgetOrAreExempt(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	skip := map[string]bool{".git": true, "kernel": true, "t1": true, "node_modules": true}
	calls := map[string]bool{}
	binds := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			if path != root && skip[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		c, b := fxFacts(t, path)
		if c {
			calls[rel] = true
		}
		if b {
			binds[rel] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) == 0 {
		// Provider-calling hosts live in Miniapps now, not in this repo.
		// The ratchet stays armed for any host added here later; the
		// scanner itself is pinned by TestFxFactsDetectsAliasAndBinding.
		t.Log("no in-repo production fx host; activation ratchet armed for future hosts")
	}
	for path, reason := range unboundFxHosts {
		if !calls[path] {
			t.Errorf("stale exemption %s (%s): no fx.NewDriver call site remains", path, reason)
			continue
		}
		if binds[path] {
			t.Errorf("%s binds the budget hook; remove its exemption (R-5)", path)
		}
	}
	for path := range calls {
		if _, exempt := unboundFxHosts[path]; exempt {
			continue
		}
		if !binds[path] {
			t.Errorf("%s builds an fx Driver without the mandatory Budget hook (R-5 activation prerequisite)", path)
		}
	}
}
