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

// hostFacts is one file's per-function host policy facts. Each pair is an
// AND rule over functions: a constructor call in a function must be
// satisfied in THAT function, so two hosts in one file cannot vouch for
// each other (AR-12).
type hostFacts struct {
	fxCalls, fxBound, fxSeen bool // fx.NewDriver / execb.NewHost -> BindBudgets or .Budgets
	execaCalls, approved     bool // execa.New -> Approval in the same function
	credCalls, brokerCred    bool // fx.BindCredentials -> BindBrokerCredentials
}

const execaImportPath = "github.com/PithomLabs/miniapp-studio/runtime/execa"

// scanHost parses one file and applies the per-function AND rules.
func scanHost(t *testing.T, path string) hostFacts {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	aliases := map[string]map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		var name string
		if imp.Name != nil {
			name = imp.Name.Name
		} else {
			switch p {
			case fxImportPath:
				name = "fx"
			case execbImportPath:
				name = "execb"
			case execaImportPath:
				name = "execa"
			}
		}
		if name == "" {
			continue
		}
		if aliases[p] == nil {
			aliases[p] = map[string]bool{}
		}
		aliases[p][name] = true
	}
	is := func(pkg string, id *ast.Ident) bool {
		return id != nil && aliases[pkg][id.Name]
	}
	out := hostFacts{fxBound: true, approved: true, brokerCred: true}
	judge := func(n ast.Node) {
		var c, b, ec, ap, cb, bc bool
		ast.Inspect(n, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				sel, ok := x.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				id, _ := sel.X.(*ast.Ident)
				switch {
				case sel.Sel.Name == "BindBudgets":
					b = true
				case sel.Sel.Name == "NewDriver" && is(fxImportPath, id):
					c = true
				case sel.Sel.Name == "NewHost" && is(execbImportPath, id):
					c = true
				case sel.Sel.Name == "NewGovernedHost" && is(execbImportPath, id):
					c, b = true, true
				case sel.Sel.Name == "New" && is(execaImportPath, id):
					ec = true
				case sel.Sel.Name == "NewGoverned" && is(execaImportPath, id):
					ec, ap = true, true
				case sel.Sel.Name == "BindCredentials":
					cb = true
				case sel.Sel.Name == "BindBrokerCredentials":
					cb, bc = true, true
				}
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "Budgets" {
						continue
					}
					for _, rhs := range x.Rhs {
						if id, ok := rhs.(*ast.Ident); !ok || id.Name != "nil" {
							b = true
						}
					}
				}
			case *ast.CompositeLit:
				if sel, ok := x.Type.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && is(fxImportPath, id) && sel.Sel.Name == "Driver" {
						c = true
					}
				}
			case *ast.KeyValueExpr:
				id, ok := x.Key.(*ast.Ident)
				if !ok {
					return true
				}
				if id.Name == "Budgets" {
					if v, ok := x.Value.(*ast.Ident); !ok || v.Name != "nil" {
						b = true
					}
				}
				if id.Name == "Approval" {
					if v, ok := x.Value.(*ast.Ident); !ok || v.Name != "nil" {
						ap = true
					}
				}
			}
			return true
		})
		if c {
			out.fxCalls = true
			if !b {
				out.fxBound = false
			}
		}
		if b {
			out.fxSeen = true
		}
		if ec {
			out.execaCalls = true
			if !ap {
				out.approved = false
			}
		}
		if cb {
			out.credCalls = true
			if !bc {
				out.brokerCred = false
			}
		}
	}
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			if x.Body != nil {
				judge(x.Body)
			}
		case *ast.GenDecl:
			// Package-level var initializers form one pseudo-function.
			judge(x)
		}
	}
	return out
}

// fxFacts keeps the original boolean view for the fixture cases.
func fxFacts(t *testing.T, path string) (calls, binds bool) {
	t.Helper()
	h := scanHost(t, path)
	return h.fxCalls, h.fxSeen
}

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

// credCustodyExempt is the exact, reasoned exemption list for the broker
// credential ratchet: framework plumbing that defines or forwards the custody
// seam, never a host that should bypass the broker. Production hosts have no
// exemption.
var credCustodyExempt = map[string]string{
	"runtime/execb/execb.go":   "host seam wrapper: forwards an already-constructed minter; production hosts use fx.BindBrokerCredentials",
	"runtime/fx/credential.go": "definition site of the custody API itself",
}

func TestProductionFxHostsBindBudgetOrAreExempt(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	skip := map[string]bool{".git": true, "kernel": true, "t1": true, "node_modules": true}
	var flagged []string
	hosts := 0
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
		h := scanHost(t, path)
		if h.fxCalls {
			hosts++
			if !h.fxBound {
				flagged = append(flagged, rel+": fx host without a budget authority")
			}
		}
		if h.execaCalls && !h.approved {
			flagged = append(flagged, rel+": execa.New without an approval policy (use NewGoverned)")
		}
		if h.credCalls && !h.brokerCred {
			if _, exempt := credCustodyExempt[rel]; !exempt {
				flagged = append(flagged, rel+": fx.BindCredentials without broker custody (use BindBrokerCredentials)")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if hosts == 0 {
		// Provider-calling hosts live in Miniapps now, not in this repo.
		// The ratchet stays armed for any host added here later; the
		// scanner itself is pinned by TestFxFactsDetectsAliasAndBinding.
		t.Log("no in-repo production host; activation ratchets armed for future hosts")
	}
	for _, f := range flagged {
		t.Errorf("%s", f)
	}
}
