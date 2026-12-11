package admit

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

// Factor III admission (V0-G2-01): app code reads the process
// environment ONLY. Dotenv loading is tooling-side
// (secrets.ParseDotEnv + the launcher projection); any app-side
// load is an admission failure. Secret config defaults are
// rejected statically (and again at load by Spec.Validate).
// Legacy loaders (R-02): t1/config.Load/LoadEnv are deprecated
// compatibility shims that bypass strict validation; Miniapp
// production code must use LoadSpec/LoadEnvSpec.

// checkConfig enforces config/no-dotenv +
// config/no-secret-default + config/no-legacy-load +
// config/no-managed-postgres (G2-06) +
// config/no-embedded-dsn (G2-07 Factor IV) over Miniapp
// source files.
// _test.go files are always skipped (compatibility tests and
// fixtures may exercise legacy/tooling surfaces).
func checkConfig(srcDir string, files []string) []Finding {
	var out []Finding
	fset := token.NewFileSet()
	for _, rel := range files {
		if strings.HasSuffix(rel, "_test.go") {
			continue
		}
		f, err := parseOne(fset, filepath.Join(srcDir, rel))
		if err != nil {
			continue // imports/parse already reported it
		}
		allowed := allowLines(fset, f)
		out = append(out, checkDotenv(rel, fset, f, allowed)...)
		out = append(out, checkSecretDefaults(rel, fset, f, allowed)...)
		out = append(out, checkLegacyLoad(rel, fset, f, allowed)...)
		out = append(out, checkManagedPostgres(rel, fset, f, allowed)...)
		out = append(out, checkEmbeddedDSN(rel, fset, f, allowed)...)
	}
	return out
}

// checkDotenv flags app-side dotenv loading: dotenv imports,
// tooling-only parse calls (any qualifier — alias-proof), and
// os file reads of .env-named paths. Computed paths evade
// static detection (documented residual, same class as
// computed import paths elsewhere in admission).
func checkDotenv(rel string, fset *token.FileSet, f *ast.File, allowed map[int]bool) []Finding {
	var out []Finding
	flag := func(pos token.Pos, msg, fix string) {
		line := fset.Position(pos).Line
		if allowed[line] {
			return
		}
		out = append(out, Finding{File: rel, Line: line, Rule: "config/no-dotenv",
			Message: msg, Fix: fix})
	}
	for _, imp := range f.Imports {
		if imp.Path == nil {
			continue
		}
		if strings.Contains(imp.Path.Value, "dotenv") {
			flag(imp.Pos(),
				"dotenv import in app code (env files are tooling-side only)",
				"read process env via t1/config; the launcher projects tooling-read files")
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := ""
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			name = fun.Sel.Name
		case *ast.Ident:
			name = fun.Name // dot-imported form
		}
		switch name {
		case "ParseDotEnv", "LoadDotEnvFile", "LoadDotEnv":
			flag(call.Pos(),
				fmt.Sprintf("%s is tooling-only (app code must not load env files)", name),
				"read process env via t1/config; move file loading to the launcher")
			return true
		case "ReadFile", "Open", "OpenFile":
			for _, arg := range call.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if strings.Contains(lit.Value, ".env") {
					flag(call.Pos(),
						fmt.Sprintf("app code reads env file %s (env files are tooling-side only)", lit.Value),
						"read process env via t1/config; the launcher projects tooling-read files")
					break
				}
			}
		}
		return true
	})
	return out
}

// checkSecretDefaults flags config.Field literals that combine
// Secret: true with a Default that is not an empty string
// literal. Any present Default (literal non-empty, const, or
// computed) fails closed — remove it or prove it empty; the
// loader rejects secret defaults again at runtime.
func checkSecretDefaults(rel string, fset *token.FileSet, f *ast.File, allowed map[int]bool) []Finding {
	var out []Finding
	flag := func(pos token.Pos, field string) {
		line := fset.Position(pos).Line
		if allowed[line] {
			return
		}
		out = append(out, Finding{File: rel, Line: line, Rule: "config/no-secret-default",
			Message: fmt.Sprintf("Secret field %q carries a Default (values arrive via broker/grants, never baked in)", field),
			Fix:     "remove Default from the Secret field; keep the value in the broker-resolved environment"})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		isField := false
		switch t := lit.Type.(type) {
		case *ast.SelectorExpr:
			isField = t.Sel.Name == "Field" // any qualifier (alias-proof)
		case *ast.Ident:
			isField = t.Name == "Field" // dot-imported form
		}
		if !isField {
			return true
		}
		var name string
		secret := false
		hasDefault := false
		defaultEmpty := false
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			switch key.Name {
			case "Name":
				if s, ok := kv.Value.(*ast.BasicLit); ok && s.Kind == token.STRING {
					name = strings.Trim(s.Value, `"`)
				}
			case "Secret":
				if id, ok := kv.Value.(*ast.Ident); ok && id.Name == "true" {
					secret = true
				}
			case "Default":
				hasDefault = true
				if s, ok := kv.Value.(*ast.BasicLit); ok && s.Kind == token.STRING {
					defaultEmpty = strings.Trim(s.Value, `"`) == "" || strings.Trim(s.Value, "`") == ""
				}
			}
		}
		if secret && hasDefault && !defaultEmpty {
			if name == "" {
				name = "(unnamed)"
			}
			flag(lit.Pos(), name)
		}
		return true
	})
	return out
}

// checkLegacyLoad flags t1/config.Load / LoadEnv calls in app
// code (R-02 disposition: deprecated compatibility shims). The
// legacy path skips Spec.Validate (naming, secret-default,
// duplicate/reserved keys, type shape), unknown-key rejection,
// the downgrade check, and cross-field checks — anything loaded
// through it silently exits the Factor III contract.
//
// Scope safeguards (owner-approved): the qualifier must resolve
// to an actual t1/config import in the same file (alias-aware;
// a same-named package from another path, or a method call on
// some other receiver, does not fire); dot-imported bare calls
// fire only when the file dot-imports t1/config; _test.go files
// never reach this check (checkConfig skips them), and framework
// internals are not Miniapp sources (the framework self-scan in
// TestFrameworkDotenvClean exercises this rule over sdk/runtime/
// t1/kernel production files — t1/config's own unqualified
// internal Load call is same-package and does not fire).
// Function-value aliases (f := cfg.Load) evade static detection
// — the documented O-03 residual class.
func checkLegacyLoad(rel string, fset *token.FileSet, f *ast.File, allowed map[int]bool) []Finding {
	var out []Finding
	flag := func(pos token.Pos, name string) {
		line := fset.Position(pos).Line
		if allowed[line] {
			return
		}
		out = append(out, Finding{File: rel, Line: line, Rule: "config/no-legacy-load",
			Message: fmt.Sprintf("t1/config.%s is a deprecated legacy loader that bypasses Factor III strict validation", name),
			Fix:     "use LoadSpec/LoadEnvSpec with a validated Spec (strict path); legacy Load/LoadEnv are compatibility-only"})
	}
	// Resolve this file's t1/config qualifier(s).
	qualifiers := map[string]bool{}
	dotImported := false
	for _, imp := range f.Imports {
		if imp.Path == nil {
			continue
		}
		p := strings.Trim(imp.Path.Value, "\"`")
		if !strings.HasSuffix(p, "/t1/config") {
			continue
		}
		switch {
		case imp.Name == nil:
			qualifiers["config"] = true // package clause name
		case imp.Name.Name == ".":
			dotImported = true
		case imp.Name.Name == "_":
			// blank import: no qualifier reachable
		default:
			qualifiers[imp.Name.Name] = true
		}
	}
	if len(qualifiers) == 0 && !dotImported {
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			if fun.Sel.Name != "Load" && fun.Sel.Name != "LoadEnv" {
				return true
			}
			if id, ok := fun.X.(*ast.Ident); ok && qualifiers[id.Name] {
				flag(call.Pos(), fun.Sel.Name)
			}
		case *ast.Ident:
			if dotImported && (fun.Name == "Load" || fun.Name == "LoadEnv") {
				flag(call.Pos(), fun.Name)
			}
		}
		return true
	})
	return out
}

// checkManagedPostgres flags Fly Managed Postgres /
// platform-internal database addressing in app code (G2-06
// Managed exclusion, V3 §11 + ADR-004): postgres DSN literals
// whose host has a managed shape (dbenv.IsManagedPostgresHost),
// and env reads of FLY_POSTGRES*/MANAGED_POSTGRES* variables.
// Neon is the only deployed PostgreSQL. Static limits are
// the documented residual class: computed/concatenated DSNs
// and values arriving via injected config evade literal
// detection — runtime enforcement is dbenv.CheckEndpoint
// (exact binding + managed suffix refusal at pool build).
// _test.go files never reach this check (checkConfig skips
// them); admit:allow escapes honored like sibling rules.
func checkManagedPostgres(rel string, fset *token.FileSet, f *ast.File, allowed map[int]bool) []Finding {
	var out []Finding
	flag := func(pos token.Pos, msg string) {
		line := fset.Position(pos).Line
		if allowed[line] {
			return
		}
		out = append(out, Finding{File: rel, Line: line, Rule: "config/no-managed-postgres",
			Message: msg,
			Fix:     "use Neon PostgreSQL via dbenv endpoint policy (verify-full, exact branch binding); Fly Managed Postgres is prohibited (ADR-004)"})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.BasicLit:
			if node.Kind != token.STRING {
				return true
			}
			v, err := strconv.Unquote(node.Value)
			if err != nil {
				v = strings.Trim(node.Value, "\"`")
			}
			if host, ok := postgresLiteralHost(v); ok && isManagedPostgresHost(host) {
				flag(node.Pos(), fmt.Sprintf("managed-Postgres DSN literal for host %q (Fly Managed Postgres is prohibited by name; Neon only)", host))
			}
		case *ast.CallExpr:
			sel, isSel := node.Fun.(*ast.SelectorExpr)
			if !isSel || (sel.Sel.Name != "Getenv" && sel.Sel.Name != "LookupEnv") {
				return true
			}
			for _, arg := range node.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				name := strings.Trim(lit.Value, "\"`")
				if strings.Contains(name, "FLY_POSTGRES") || strings.Contains(name, "MANAGED_POSTGRES") {
					flag(node.Pos(), fmt.Sprintf("env read %s targets managed PostgreSQL (prohibited; Neon only)", name))
				}
			}
		}
		return true
	})
	return out
}

// isManagedPostgresHost mirrors dbenv.IsManagedPostgresHost
// (canonical definition; admit must not import dbenv —
// policy TestNoProdDbenvImport confinement). Parity is pinned
// by TestConfigNoManagedPostgresParity in config_test.go
// (test-only dbenv import) so the two lists cannot drift.
func isManagedPostgresHost(host string) bool {
	if host == "fly.dev" || host == "fly.io" {
		return true
	}
	for _, suf := range []string{".fly.dev", ".fly.io", ".internal", ".local", ".svc.cluster.local"} {
		if strings.HasSuffix(host, suf) {
			return true
		}
	}
	return false
}

// postgresLiteralHost extracts the lowercase host from a
// postgres:// or postgresql:// DSN literal, if the value
// starts with one of those schemes.
func postgresLiteralHost(v string) (string, bool) {
	rest := ""
	for _, p := range []string{"postgres://", "postgresql://"} {
		if strings.HasPrefix(v, p) {
			rest = v[len(p):]
			break
		}
	}
	if rest == "" {
		return "", false
	}
	if i := strings.LastIndex(rest, "@"); i >= 0 {
		rest = rest[i+1:]
	}
	if i := strings.IndexAny(rest, ":/?#"); i >= 0 {
		rest = rest[:i]
	}
	host := strings.ToLower(strings.TrimSpace(rest))
	return host, host != ""
}

// checkEmbeddedDSN flags postgres DSN literals in app code
// (G2-07 Factor IV backing services): endpoints/credentials
// arrive via environment + t1/config (NEON_* metadata,
// launcher-projected), never embedded source literals. Any
// postgres:// or postgresql:// literal fires regardless of
// host (managed hosts additionally fire
// config/no-managed-postgres). Computed/concatenated DSNs
// evade literal detection — documented residual class;
// runtime backstop is dbenv.CheckEndpoint at pool build.
// _test.go files never reach this check; admit:allow honored.
func checkEmbeddedDSN(rel string, fset *token.FileSet, f *ast.File, allowed map[int]bool) []Finding {
	var out []Finding
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		v, err := strconv.Unquote(lit.Value)
		if err != nil {
			v = strings.Trim(lit.Value, "\"`")
		}
		if strings.Contains(v, "postgres://") || strings.Contains(v, "postgresql://") {
			line := fset.Position(lit.Pos()).Line
			if !allowed[line] {
				out = append(out, Finding{File: rel, Line: line, Rule: "config/no-embedded-dsn",
					Message: "embedded postgres DSN literal in app code (endpoints/credentials arrive via environment + t1/config, never source literals)",
					Fix:     "read the DSN via t1/config from the environment (NEON_* metadata + dbenv endpoint policy); never embed endpoints or credentials"})
			}
		}
		return true
	})
	return out
}
