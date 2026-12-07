package policy

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// PoolSite is one direct pool/connector construction in source.
type PoolSite struct {
	File string
	Line int
	Call string
}

// EndpointConfig tunes the direct-construction lint.
type EndpointConfig struct {
	// Audited maps repo-relative audited files to justifications.
	Audited map[string]string
}

// poolPkgs maps database-connectivity import paths to their constructor
// selectors. Matching resolves the selector package against the file's
// imports (aliases honored), never bare identifier names — so an aliased
// pgxpool cannot evade and an unrelated same-named package cannot trip it.
var poolPkgs = map[string]map[string]bool{
	"github.com/jackc/pgx/v5/pgxpool": {"New": true, "NewWithConfig": true},
	"github.com/jackc/pgx/pgxpool":    {"New": true, "NewWithConfig": true},
	"github.com/jackc/pgx/v5":         {"Connect": true, "ConnectConfig": true},
	"github.com/jackc/pgx":            {"Connect": true, "ConnectConfig": true},
	"database/sql":                    {"Open": true, "OpenDB": true},
}

// FindPoolSites parses one Go source file and reports direct pool/connector
// constructions with line numbers. Import aliases resolve to real paths;
// dot-imported pool packages match bare constructor calls. Unparseable source
// yields no sites (the file fails compilation elsewhere); this lint never
// invents findings.
//
// Default import names assume last path segment minus any /vN suffix (true
// for every pool package above). A package whose clause name differs would
// evade by layout, not by intent — acceptable: it cannot also be the pool
// package without importing one of the paths above, which still matches.
func FindPoolSites(file string, src []byte) []PoolSite {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		return nil
	}
	localToPath := map[string]string{}
	dotPool := map[string]bool{}
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		if imp.Name != nil {
			if imp.Name.Name == "_" {
				continue
			}
			if imp.Name.Name == "." {
				if _, ok := poolPkgs[p]; ok {
					dotPool[p] = true
				}
				continue
			}
			localToPath[imp.Name.Name] = p
			continue
		}
		localToPath[defaultImportName(p)] = p
	}
	var out []PoolSite
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			pkg, ok := fun.X.(*ast.Ident)
			if !ok {
				return true
			}
			path, ok := localToPath[pkg.Name]
			if !ok {
				return true
			}
			if calls, ok := poolPkgs[path]; ok && calls[fun.Sel.Name] {
				out = append(out, PoolSite{
					File: file,
					Line: fset.Position(call.Pos()).Line,
					Call: path + "." + fun.Sel.Name,
				})
			}
		case *ast.Ident:
			for p := range dotPool {
				if poolPkgs[p][fun.Name] {
					out = append(out, PoolSite{
						File: file,
						Line: fset.Position(call.Pos()).Line,
						Call: p + "." + fun.Name,
					})
					break
				}
			}
		}
		return true
	})
	return out
}

// defaultImportName approximates a package's clause name as its last path
// segment minus any major-version suffix (correct for all pool packages).
func defaultImportName(p string) string {
	seg := p
	if i := strings.LastIndex(seg, "/"); i >= 0 {
		seg = seg[i+1:]
	}
	if len(seg) > 1 && seg[0] == 'v' && seg[1] >= '0' && seg[1] <= '9' {
		if i := strings.LastIndex(p[:len(p)-len(seg)-1], "/"); i >= 0 {
			return p[i+1 : len(p)-len(seg)-1]
		}
	}
	return seg
}

// CheckSites flags pool constructions outside audited files. Every finding
// names the invariant and the approved path (route via dbenv policy or an
// audited constructor).
func CheckSites(sites []PoolSite, cfg EndpointConfig) []Finding {
	var out []Finding
	for _, s := range sites {
		if _, ok := cfg.Audited[s.File]; ok {
			continue
		}
		out = append(out, Finding{
			Rule:   "endpoint/unvalidated-pool",
			Module: fmt.Sprintf("%s:%d", s.File, s.Line),
			Message: fmt.Sprintf("Technology Boundary violation: direct pool construction %s outside audited files; "+
				"route DSNs through dbenv endpoint policy or an audited constructor (see %s)", s.Call, policyDoc),
		})
	}
	return out
}

// scanSkipDirs are never scanned: VCS/tooling metadata, evidence/fixtures
// (not shipped code), and nested fixture modules under testdata.
func scanSkipDir(rel string) bool {
	top := rel
	if i := strings.Index(rel, "/"); i >= 0 {
		top = rel[:i]
	}
	switch top {
	case "plans", "testdata":
		return true
	}
	return strings.HasPrefix(top, ".") || strings.HasSuffix(rel, "/testdata") ||
		strings.Contains(rel, "/testdata/")
}

// ScanDir walks root for non-test Go files and reports pool sites with
// repo-relative slash paths. Dot-dirs, testdata trees, plans/, and *_test.go
// are excluded (R9-consistent: not shipped production code).
func ScanDir(root string) ([]PoolSite, error) {
	var out []PoolSite
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		if d.IsDir() {
			if rel != "." && scanSkipDir(filepath.ToSlash(rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		out = append(out, FindPoolSites(filepath.ToSlash(rel), src)...)
		return nil
	})
	return out, err
}

// DefaultEndpointConfig carries the v1 audited-file registry. Each entry was
// verified in TB7; see plans/evidence/tech-boundary/tb7-v1.log coverage table.
func DefaultEndpointConfig() EndpointConfig {
	return EndpointConfig{Audited: map[string]string{
		"dbenv/neon.go":             "blessed contract-path constructor (policy-enforced, TLS-pinned)",
		"store/pool.go":             "audited base constructor (tenant hook) + NewPoolChecked policy path",
		"server/server.go":          "audited: DSNs validated at CLI boundary before server.New (TB7)",
		"kernel/pgstore/pgstore.go": "by design caller-validates: kernel cannot import dbenv (stdlib+pgx-only); Studio callers validate; Miniapp boot must validate (template rule)",
		"migratedb/driver.go":       "takes validated ConnConfig; callers store/migrate.go + dbenv/provision.go route via PoolConfig",
		// prompt8 audited 2026-12-05: reconcile-only one-shot pools
		// built from a copy of the Open-time dbenv-vetted ConnConfig
		// (same endpoint/TLS; no new DSN material enters); adopted
		// on definitive outcomes or closed on UNKNOWN, never logged
		// (events carry classifications only). Covered by the
		// migratedb ambiguity battery + existing secret-hygiene.
		"migratedb/ambiguity.go": "reconcile pools from stored vetted ConnConfig (prompt8)",
		// v0.1.0 Copy-B: Golden Path example app (NOT Studio
		// framework). Audited 2026-12-04: single pgxpool.New in
		// Open(ctx, dsn); DSN from ESTIMATOR_DATABASE_URL env only,
		// required, never printed (prints are domain JSON; errors
		// wrap without DSN). E4 moved store.go to persist/store.go
		// (same constructor, re-audited: TestSecretHygiene green);
		// Miniapp independence forbids dbenv routing (zero Studio
		// imports), so the audited-file entry is the correct scope.
		"miniapps/mom_n_pop/estimator/persist/store.go": "Copy-B audited: Miniapp-owned env DSN, never logged (E4 persist move)",
		// AP1-A-03 audited 2026-12-06: v3 demo host (NOT Studio
		// framework). Single pgxpool.New from MOM_DATABASE_URL env
		// only, required, exit-2 when absent; DSN-path failures
		// print static text (no err interpolation — pool errors
		// can echo DSN material). Miniapp independence forbids
		// dbenv routing (zero Studio imports), so the audited-file
		// entry is the correct scope (Copy-B precedent).
		"miniapps/mom-n-pop/host/main.go": "AP1-A-03 audited: demo-host env DSN, static DSN-path errors (ap1-moma-v1.log)",
		// AP1-OP audited 2026-12-07: T-150 operator CLI for
		// Miniapp-owned databases (NOT Studio framework paths).
		// dbenv routing is inapplicable (dbenv governs Studio
		// Neon branches; Miniapp data planes are Miniapp-owned
		// (R4 precedent) — local Docker dev + Miniapp Neon).
		// DSN via flag/env (operator-supplied per invocation),
		// required; DSN-path failures print static text (pool
		// errors can echo DSN material); outputs are shapes-only
		// (D-OP1 — secrets structurally unemittable); A16 OP
		// legs pin redaction (ap1-op-v1.log).
		"runtime/cmd/studio-op/main.go": "AP1-OP audited: Miniapp-plane operator CLI, explicit DSN, static DSN-path errors, shapes-only output (ap1-op-v1.log)",
		// P7-REM-F05 audited: T-150 release migrator CLI for
		// Miniapp-owned databases (NOT Studio framework paths).
		// dbenv routing is inapplicable (dbenv governs Studio
		// Neon branches; Miniapp data planes are Miniapp-owned
		// (R4 precedent) — local Docker dev + Miniapp Neon).
		// DSN via flag/env (operator-supplied per invocation),
		// required; DSN-path failures print static text (pool
		// errors can echo DSN material); migration errors name
		// modules/versions only, never DSNs.
		"runtime/cmd/studio-migrate/main.go": "P7-REM-F05 audited: Miniapp-plane release migrator CLI, explicit DSN, static DSN-path errors (ap1-remediation-f05.log)",
	}}
}
