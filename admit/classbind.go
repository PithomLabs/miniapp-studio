package admit

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// checkClassBinding cross-checks execution class across four legs —
// MiniappSpec operation declarations, miniapp.json workflow classes,
// Go-source runtime usage, and the proven runtime per class:
//
//   - spec ↔ manifest: a B/C/D spec operation must have a same-ID
//     manifest workflow (missing registration fails closed), and a
//     spec operation sharing a manifest workflow ID must agree on
//     class. Class-A spec operations need no manifest workflow (the
//     interpreter path). Manifest-only workflows are left open (Go
//     Miniapps may predate spec linkage).
//   - manifest ↔ source ↔ runtime: a class-B workflow's files must
//     use the Class B runner (minirun Tick); class-C files must use
//     the Class C runner (minirun RunBatch); class-A files must use
//     neither (A is synchronous — runner use means the declaration
//     lies). Class-D workflows are skipped here: the existing D
//     determinism/crash-test gates govern them, and the D runtime
//     itself is WU-RTD scope (planned, not implemented).
//
// The registry leg is satisfied by construction: the tool registry
// exposes Class A tools only (the runner registers runner.invoke as
// ClassA, and the interpreter refuses non-A operations at execution);
// B/C registration evidence is the minirun usage this check requires.
//
// Runs only when CheckOptions.SpecRaw is non-empty (new gate —
// existing callers see zero behavior change).
func checkClassBinding(specRaw []byte, m Manifest, srcDir string, files []string) ([]Finding, error) {
	parsed, errs := spec.Validate(specRaw)
	if len(errs) != 0 {
		return nil, fmt.Errorf("admit: class binding spec rejected (%d errors, first: %v)", len(errs), errs[0])
	}
	var out []Finding
	byWorkflow := map[string]WorkflowDecl{}
	for _, w := range m.Workflows {
		byWorkflow[w.ID] = w
	}
	for _, op := range parsed.Capabilities.Operations {
		class := op.EffectiveAxes().ExecutionClass
		w, ok := byWorkflow[op.ID]
		if !ok {
			if class == spec.ClassA {
				continue
			}
			out = append(out, Finding{File: "miniapp.json", Rule: "class/spec-mismatch",
				Message: fmt.Sprintf("spec operation %q declares class %q but no manifest workflow registers it", op.ID, class),
				Fix:     "register the operation's workflow and class in miniapp.json, or correct the spec declaration"})
			continue
		}
		if w.Class != class {
			out = append(out, Finding{File: "miniapp.json", Rule: "class/spec-mismatch",
				Message: fmt.Sprintf("spec operation %q declares class %q but manifest workflow %q registers class %q", op.ID, class, w.ID, w.Class),
				Fix:     "align the spec declaration with the workflow class the code actually implements"})
		}
	}
	out = append(out, checkRunnerUsage(m, srcDir, files)...)
	return out, nil
}

// checkRunnerUsage enforces the manifest ↔ source ↔ runtime leg: B
// workflows must use minirun Tick, C workflows minirun RunBatch, A
// workflows neither. D workflows and invalid-class workflows are
// skipped (other gates own them). Test files are skipped (harness
// usage is not runtime registration). admit:allow escapes are
// honored like every other AST rule.
func checkRunnerUsage(m Manifest, srcDir string, files []string) []Finding {
	var out []Finding
	fset := token.NewFileSet()
	// usageCache avoids re-parsing shared files across workflows.
	type usage struct{ tick, batch bool }
	usageCache := map[string]usage{}
	uses := func(rel string) usage {
		if u, ok := usageCache[rel]; ok {
			return u
		}
		var u usage
		usageCache[rel] = u
		f, err := parseOne(fset, filepath.Join(srcDir, rel))
		if err != nil {
			return u // imports/parse already reported it
		}
		importsMinirun := false
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) == kernelModule+"/minirun" {
				importsMinirun = true
				break
			}
		}
		if !importsMinirun {
			return u // a .Tick elsewhere (time.Tick) is not the runner
		}
		allowed := allowLines(fset, f)
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			line := fset.Position(sel.Pos()).Line
			if allowed[line] {
				return true
			}
			switch sel.Sel.Name {
			case "Tick":
				u.tick = true
			case "RunBatch":
				u.batch = true
			}
			return true
		})
		usageCache[rel] = u
		return u
	}
	for i := range m.Workflows {
		w := &m.Workflows[i]
		switch w.Class {
		case "A", "B", "C":
		default:
			continue // invalid class (manifest/class) or D (D gates own it)
		}
		var tick, batch bool
		for _, rel := range files {
			if strings.HasSuffix(rel, "_test.go") || !matchAny(w.Files, rel) {
				continue
			}
			u := uses(rel)
			tick, batch = tick || u.tick, batch || u.batch
		}
		switch w.Class {
		case "B":
			if !tick {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares class B but no file uses the Class B runner (minirun Tick)", w.ID),
					Fix:     "drive the workflow through minirun Tick, or correct the declared class"})
			}
		case "C":
			if !batch {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares class C but no file uses the Class C runner (minirun RunBatch)", w.ID),
					Fix:     "drive the workflow through minirun RunBatch, or correct the declared class"})
			}
		case "A":
			if tick || batch {
				runner := "minirun Tick"
				if batch {
					runner = "minirun RunBatch"
				}
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares class A but uses the Class B/C runner (%s)", w.ID, runner),
					Fix:     "declare the class the code actually implements (B/C), or drop the runner use"})
			}
		}
	}
	return out
}
