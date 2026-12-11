package admit

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
)

// Factor III admission (V0-G2-01): app code reads the process
// environment ONLY. Dotenv loading is tooling-side
// (secrets.ParseDotEnv + the launcher projection); any app-side
// load is an admission failure. Secret config defaults are
// rejected statically (and again at load by Spec.Validate).

// checkConfig enforces config/no-dotenv + config/no-secret-default
// over Miniapp source files.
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
