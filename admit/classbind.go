package admit

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// checkClassBinding cross-checks execution class between MiniappSpec
// operation declarations and miniapp.json workflow classes:
//
//   - spec ↔ manifest: a B/C/D spec operation must have a same-ID
//     manifest workflow (missing registration fails closed), and a
//     spec operation sharing a manifest workflow ID must agree on
//     class. Class-A spec operations need no manifest workflow (the
//     interpreter path). Manifest-only workflows are left open (Go
//     Miniapps may predate spec linkage).
//
// The manifest ↔ source ↔ runtime leg lives in checkRunnerUsage, which
// CheckEx runs unconditionally (TB6/R18: production validate never passes
// SpecRaw, so gating code-consistency on spec would disable it in
// production; manifest↔source needs no spec document).
//
// The registry leg is satisfied by construction: the tool registry
// exposes Class A tools only (the runner registers runner.invoke as
// ClassA, and the interpreter refuses non-A operations at execution);
// B/C registration evidence is the minirun usage checkRunnerUsage requires.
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
	return out, nil
}

// checkRunnerUsage enforces the manifest ↔ source ↔ runtime leg: B
// workflows must use minirun Tick, C workflows minirun RunBatch, A
// workflows neither; D+pgnative workflows must show durable markers
// (studio-durable import). Engine markers (dbos-inc/riverqueue/
// studio-durable imports) must agree with the declared substrate, and
// dual markers fail as competing substrates; invalid classes are
// skipped (manifest/class owns them). Test files are skipped (harness
// usage is not runtime registration). admit:allow escapes are honored
// like every other AST rule, including on import lines.
func checkRunnerUsage(m Manifest, srcDir string, files []string) []Finding {
	var out []Finding
	fset := token.NewFileSet()
	// usageCache avoids re-parsing shared files across workflows.
	type usage struct{ tick, batch, dbos, river, durable bool }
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
		allowed := allowLines(fset, f)
		// NOTE (M8): admit:allow is honored on engine-import lines, but the
		// minirun-import line itself is never an escape: minirun presence
		// only arms selector detection below, and escapes apply to the
		// Tick/RunBatch selector lines. Asymmetric by design, fail-closed.
		for _, imp := range f.Imports {
			line := fset.Position(imp.Pos()).Line
			if allowed[line] {
				continue
			}
			p := strings.Trim(imp.Path.Value, `"`)
			switch {
			case strings.HasPrefix(p, "github.com/dbos-inc/"):
				u.dbos = true
			case strings.HasPrefix(p, "github.com/riverqueue/"),
				p == "github.com/PithomLabs/miniapp-studio/river":
				// River-delivery markers: engine SDK or the Studio adapter.
				// Both count: delivery machinery is delivery machinery.
				u.river = true
			case p == "github.com/PithomLabs/miniapp-studio/durable":
				// Durable-runtime markers: the Studio userland runtime.
				u.durable = true
			}
		}
		importsMinirun := false
		dotMinirun := false
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) == kernelModule+"/minirun" {
				importsMinirun = true
				if imp.Name != nil && imp.Name.Name == "." {
					dotMinirun = true
				}
			}
		}
		if !importsMinirun {
			usageCache[rel] = u
			return u // a .Tick elsewhere (time.Tick) is not the runner
		}
		ast.Inspect(f, func(n ast.Node) bool {
			// Dot imports turn b.Tick() into bare Tick(): match both
			// call shapes or a dot import hides runner use. Symmetric
			// over-approximation with the selector arm above (any
			// x.Tick counts when minirun is imported) — consistent
			// posture, documented.
			if dotMinirun {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && !allowed[fset.Position(call.Pos()).Line] {
						switch id.Name {
						case "Tick":
							u.tick = true
						case "RunBatch":
							u.batch = true
						}
					}
				}
			}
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
		case "A", "B", "C", "D":
		default:
			continue // invalid class (manifest/class owns it)
		}
		var tick, batch, dbos, river, durable bool
		for _, rel := range files {
			if strings.HasSuffix(rel, "_test.go") || !matchAny(w.Files, rel) {
				continue
			}
			u := uses(rel)
			tick, batch = tick || u.tick, batch || u.batch
			dbos, river = dbos || u.dbos, river || u.river
			durable = durable || u.durable
		}
		if dbos && river {
			out = append(out, Finding{File: "miniapp.json", Rule: "substrate/dual",
				Message: fmt.Sprintf("workflow %q uses both DBOS and River markers: competing authoritative substrates", w.ID),
				Fix:     "route the workload to exactly one substrate per the approved matrix"})
		}
		if dbos && durable {
			out = append(out, Finding{File: "miniapp.json", Rule: "substrate/dual",
				Message: fmt.Sprintf("workflow %q uses both DBOS and durable markers: competing authoritative substrates", w.ID),
				Fix:     "route the workload to exactly one substrate per the approved matrix"})
		}
		engineMismatch := func(have string) {
			out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
				Message: fmt.Sprintf("workflow %q declares %s+%s but code shows %s markers", w.ID, w.Class, w.Substrate, have),
				Fix:     "align the declared substrate with the code, or drop the engine use"})
		}
		dual := dbos && (river || durable)
		// Durable markers are legitimate under exactly one declaration
		// (D+pgnative). Anywhere else they are an undeclared runtime —
		// one arm for all classes (dual pairs report as dual instead).
		// River+durable is deliberately not dual: D1 composition.
		if durable && !dual && !(w.Class == "D" && w.Substrate == "pgnative") {
			engineMismatch("durable")
		}
		switch w.Class {
		case "B":
			if !tick {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares class B but no file uses the Class B runner (minirun Tick)", w.ID),
					Fix:     "drive the workflow through minirun Tick, or correct the declared class"})
			}
			if w.Substrate == "river" && !river {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares B+river but no file shows river-delivery markers (riverqueue or studio-river import)", w.ID),
					Fix:     "enqueue through the river adapter, or correct the declared substrate"})
			}
			if dbos && !dual {
				engineMismatch("DBOS")
			}
		case "C":
			if !batch {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares class C but no file uses the Class C runner (minirun RunBatch)", w.ID),
					Fix:     "drive the workflow through minirun RunBatch, or correct the declared class"})
			}
			if w.Substrate == "river" && !river {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares C+river but no file shows river-delivery markers (riverqueue or studio-river import)", w.ID),
					Fix:     "enqueue through the river adapter, or correct the declared substrate"})
			}
			if w.Substrate == "dbos" && !dbos {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares C+dbos but no file shows DBOS markers (dbos-inc import)", w.ID),
					Fix:     "drive the workflow through DBOS Transact, or correct the declared substrate"})
			}
			if dbos && w.Substrate != "dbos" && !dual {
				engineMismatch("DBOS")
			}
			if river && w.Substrate != "river" && !dual {
				engineMismatch("River")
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
			if !dual {
				if dbos {
					engineMismatch("DBOS")
				}
				if river {
					engineMismatch("River")
				}
			}
		case "D":
			if w.Substrate == "pgnative" && !durable {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares D+pgnative but no file shows durable markers (studio-durable import)", w.ID),
					Fix:     "drive the workflow through the durable runtime, or correct the declared substrate"})
			}
			if w.Substrate == "dbos" && !dbos {
				out = append(out, Finding{File: "miniapp.json", Rule: "class/runtime-mismatch",
					Message: fmt.Sprintf("workflow %q declares D+dbos but no file shows DBOS markers (dbos-inc import)", w.ID),
					Fix:     "drive the workflow through DBOS Transact, or correct the declared substrate"})
			}
			if !dual {
				if dbos && w.Substrate != "dbos" {
					engineMismatch("DBOS")
				}
				if river && w.Substrate != "river" {
					engineMismatch("River")
				}
			}
		}
	}
	return out
}
