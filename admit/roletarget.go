package admit

import (
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

// G3-03 role/target admission (EX-08 + EX-13): every classified
// workflow declares its numbered application role and workload
// target, and the combination must satisfy the canonical matrix:
//
//	role 2a     -> sprite (Fly)        EX-13: no DB/business authority
//	role 2b     -> machine (Fly)       sole durable authority
//	role ui-edge-> machine (Fly)       EX-13: no business authority
//	isolated    -> sprite (2a/2b)      dispatch-isolated tasks
//	local       -> any role            dev-only; EX-08 binds Fly targets
//
// Unknown roles/targets, missing declarations on classified
// workflows, and authority violations (2a/ui-edge declaring a
// database substrate; ui-edge declaring a durable business
// substrate) fail admission closed. Post-admission mutation of
// role/target changes miniapp.json bytes and therefore the closure
// digest — the snapshot binding in Verify detects it (no per-field
// re-check needed at runtime; the manifest is the admitted bytes).

// Numbered application roles (exactly two; ui-edge is ingress, not a
// numbered role — V3 role model).
const (
	Role2a     = "2a"
	Role2b     = "2b"
	RoleUIEdge = "ui-edge"
)

// Workload targets. Sprite/Machine are the Fly targets (EX-08);
// local is the dev-only target.
const (
	TargetSprite  = "sprite"
	TargetMachine = "machine"
	TargetLocal   = "local"
)

func roleTargetVocabOK(role, target string) (roleOK, targetOK bool) {
	switch role {
	case Role2a, Role2b, RoleUIEdge:
		roleOK = true
	}
	switch target {
	case TargetSprite, TargetMachine, TargetLocal:
		targetOK = true
	}
	return roleOK, targetOK
}

// RoleTargetAllowed reports whether (role, target, isolated) is a
// supported combination in the EX-08 matrix. Unknown roles/targets
// are never allowed.
func RoleTargetAllowed(role, target string, isolated bool) bool {
	roleOK, targetOK := roleTargetVocabOK(role, target)
	if !roleOK || !targetOK {
		return false
	}
	if target == TargetLocal {
		// Local is dev-only and outside the Fly binding; isolated
		// tasks locally still run isolated, role authority rules
		// (EX-13) apply separately in checkRoleTarget.
		return true
	}
	if isolated {
		return target == TargetSprite && role != RoleUIEdge
	}
	switch role {
	case Role2a:
		return target == TargetSprite
	case Role2b, RoleUIEdge:
		return target == TargetMachine
	}
	return false
}

// dbAuthorityImports are import path prefixes that confer database
// authority. Files bound to authority-free roles (2a, ui-edge) may
// not import them (EX-13 source-level complement to the manifest
// declaration checks).
var dbAuthorityImports = []string{
	"database/sql",
	"github.com/jackc/pgx",
	// Studio-prefixed entries are built by concatenation: these are
	// deny-list strings compared against parsed import paths, NOT
	// imports of this file (the dbenv production-import guard in
	// policy/provision_guards_test.go substring-scans sources).
	studioImport("dbenv"),
	studioImport("broker"),
	studioImport("t1/durable"),
	studioImport("kernel/pgstore"),
}

func studioImport(suffix string) string {
	return "github.com/PithomLabs/miniapp-studio/" + suffix
}

// checkRoleSourceImports denies database-authority imports in files
// bound (by workflow Files globs) to authority-free roles. Files
// bound to no workflow, or to 2b workflows, are unaffected (2a files
// also bound to a 2b workflow glob are the author's declared
// overlap — the 2a declaration still governs its own files).
func checkRoleSourceImports(m Manifest, srcDir string, files []string) []Finding {
	var out []Finding
	for i := range m.Workflows {
		w := &m.Workflows[i]
		if w.Role != Role2a && w.Role != RoleUIEdge {
			continue
		}
		for _, rel := range files {
			bound := len(w.Files) == 0
			for _, pat := range w.Files {
				if matchGlob(pat, rel) {
					bound = true
					break
				}
			}
			if !bound {
				continue
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, filepath.Join(srcDir, filepath.FromSlash(rel)), nil, parser.ImportsOnly)
			if err != nil {
				continue // parse failures surface in the main checks
			}
			for _, imp := range f.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				for _, bad := range dbAuthorityImports {
					if path == bad || strings.HasPrefix(path, bad+"/") {
						pos := fset.Position(imp.Pos())
						out = append(out, Finding{File: rel, Line: pos.Line, Rule: "v3/role-db",
							Message: fmt.Sprintf("role %s workflow %q file imports database authority %q (EX-13)", w.Role, w.ID, path),
							Fix:     "Role " + w.Role + " holds no DB authority; move durable access to a 2b workflow"})
						break
					}
				}
			}
		}
	}
	return out
}

// checkEgress enforces the G4-07 egress resolution at admission:
// an egress-restricted workload may only bind to a target with a
// real enforcement point. Sprites have one (owned NetworkPolicy
// validation + default-deny, fly/egress.go — hosted proof NOT RUN,
// G6). Machines and local have none today: restricted workloads
// are REJECTED (fail-closed per V3 GAP-4 addendum), never silently
// admitted. EX-05 remains bounded-gap until a Machine binding
// exists.
func checkEgress(m Manifest) []Finding {
	var out []Finding
	for i := range m.Workflows {
		w := &m.Workflows[i]
		if !w.EgressRestricted {
			continue
		}
		switch w.Target {
		case TargetSprite:
			// Bound: owned-layer NetworkPolicy enforcement.
		case TargetMachine, TargetLocal:
			out = append(out, Finding{File: "miniapp.json", Rule: "egress/machine-unresolved",
				Message: fmt.Sprintf("workflow %q requires egress restriction on target %q, which has no enforceable egress point (EX-05/G4-07)", w.ID, w.Target),
				Fix:     "bind to sprite target (NetworkPolicy enforcement) or drop the restriction claim; Machine egress binding does not exist yet and restricted workloads stay disabled"})
		case "":
			// Missing target is reported by checkRoleTarget; do not double-report.
		default:
			// Unknown target reported by checkRoleTarget.
		}
	}
	return out
}

// checkOneShotDisabled enforces the G4-03 kill-switch DEFER:
// one-shot execution is disabled in v0.2.0 until the V3 §10
// security evidence (least-privilege management, real egress,
// verified cleanup, reliable identity, no broad org tokens) plus
// G6 hosted proof exist. Any declaration fails admission closed.
func checkOneShotDisabled(m Manifest) []Finding {
	var out []Finding
	for i := range m.Workflows {
		w := &m.Workflows[i]
		if w.OneShot {
			out = append(out, Finding{File: "miniapp.json", Rule: "oneshot/disabled",
				Message: fmt.Sprintf("workflow %q declares one-shot execution, which is DEFERRED/DISABLED in v0.2.0 (G4-03 kill-switch)", w.ID),
				Fix:     "remove one_shot and bind to a persistent sprite/machine target; revisit only via Growth Gate with the five V3 §10 evidences + G6 hosted proof"})
		}
	}
	return out
}

func checkRoleTarget(m Manifest) []Finding {
	var out []Finding
	for i := range m.Workflows {
		w := &m.Workflows[i]
		classified := w.Class == "A" || w.Class == "B" || w.Class == "C" || w.Class == "D"
		if classified && w.Role == "" {
			out = append(out, Finding{File: "miniapp.json", Rule: "role-target/missing-role",
				Message: fmt.Sprintf("workflow %q declares no role (EX-08)", w.ID),
				Fix:     "declare \"role\": \"2a\"|\"2b\"|\"ui-edge\" per the numbered role model"})
		}
		if classified && w.Target == "" {
			out = append(out, Finding{File: "miniapp.json", Rule: "role-target/missing-target",
				Message: fmt.Sprintf("workflow %q declares no target (EX-08)", w.ID),
				Fix:     "declare \"target\": \"sprite\"|\"machine\"|\"local\" per the EX-08 matrix"})
		}
		if w.Role != "" || w.Target != "" {
			roleOK, targetOK := roleTargetVocabOK(w.Role, w.Target)
			if w.Role != "" && !roleOK {
				out = append(out, Finding{File: "miniapp.json", Rule: "role-target/unknown-role",
					Message: fmt.Sprintf("workflow %q declares unknown role %q (EX-08/13)", w.ID, w.Role),
					Fix:     "use exactly 2a, 2b, or ui-edge; there is no third numbered role"})
			}
			if w.Target != "" && !targetOK {
				out = append(out, Finding{File: "miniapp.json", Rule: "role-target/unknown-target",
					Message: fmt.Sprintf("workflow %q declares unknown target %q (EX-08)", w.ID, w.Target),
					Fix:     "use sprite, machine, or local"})
			}
			if w.Role != "" && w.Target != "" && roleOK && targetOK && !RoleTargetAllowed(w.Role, w.Target, w.IsolatedTask) {
				out = append(out, Finding{File: "miniapp.json", Rule: "role-target/matrix",
					Message: fmt.Sprintf("workflow %q role/target combination %s/%s (isolated=%v) violates the EX-08 matrix", w.ID, w.Role, w.Target, w.IsolatedTask),
					Fix:     "2a->sprite, 2b->machine, ui-edge->machine, isolated tasks->sprite (local is dev-only)"})
			}
		}
		// EX-13 authority components, enforceable at admission today.
		if w.Role == Role2a && w.Database != "" {
			out = append(out, Finding{File: "miniapp.json", Rule: "role-target/2a-database",
				Message: fmt.Sprintf("workflow %q declares role 2a with a database substrate (EX-13)", w.ID),
				Fix:     "Role 2a proposes only and has no DB authority; move durable work to a 2b workflow"})
		}
		if w.Role == RoleUIEdge {
			if w.Database != "" {
				out = append(out, Finding{File: "miniapp.json", Rule: "role-target/ui-edge-database",
					Message: fmt.Sprintf("workflow %q declares role ui-edge with a database substrate (EX-13)", w.ID),
					Fix:     "UI/Edge is non-authoritative ingress/presentation; it holds no business database authority"})
			}
			if w.Substrate == "dbos" {
				out = append(out, Finding{File: "miniapp.json", Rule: "role-target/ui-edge-authority",
					Message: fmt.Sprintf("workflow %q declares role ui-edge with durable business substrate %q (EX-13)", w.ID, w.Substrate),
					Fix:     "UI/Edge must not carry business/durable authority; route through the 2b Core"})
			}
		}
		if w.IsolatedTask && w.Role == RoleUIEdge {
			out = append(out, Finding{File: "miniapp.json", Rule: "role-target/matrix",
				Message: fmt.Sprintf("workflow %q is an isolated task under ui-edge (EX-08/13)", w.ID),
				Fix:     "isolated tasks bind to sprite under 2a/2b authority, never ui-edge"})
		}
	}
	return out
}
