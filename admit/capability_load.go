package admit

// Type-aware capability-declaration loading (Gate 1 F01).
//
// The syntactic walk in v3capabilities.go could only see
// `sdk.CapabilityDeclaration{...}` literals spelled with a resolvable
// import qualifier. Dot imports, zero-value-then-assignment values and
// helper-built declarations silently vanished from the contract while
// the runtime still bound them. This loader resolves values with
// go/types instead:
//
//   - every call argument whose static type IS the SDK declaration type
//     is resolved (BindCapability, BindReadCapability, wrappers alike);
//   - literal, dot-import, zero-value+assignment and in-function
//     initializer shapes resolve;
//   - anything else (helper call, cross-file mutation, unkeyed literal,
//     unknown field) is a NAMED finding, never an omission;
//   - build tags are honored through packages.Config.BuildFlags.
//
// packages.Load is skipped entirely when no file mentions a capability
// construct, so non-v3 workspaces keep their current cost.

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"golang.org/x/tools/go/packages"
)

const sdkModulePath = "github.com/PithomLabs/miniapp-studio/sdk"

// capabilityMarkers reports whether any file could contain a capability
// declaration. Only then is the type loader invoked.
func capabilityMarkers(srcDir string, files []string) bool {
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(srcDir, rel))
		if err != nil {
			continue
		}
		if hasCapabilityMarkers(string(raw)) {
			return true
		}
	}
	return false
}

func capUnresolvedFinding(rel string, line int, msg string) Finding {
	return Finding{File: rel, Line: line, Rule: "v3/capability-unresolved", Message: msg,
		Fix: "use a statically resolvable declaration value (literal, dot import, or zero value + direct field assignments)"}
}

// loadCapabilityDecls resolves every capability-declaration value in the
// workspace. Findings are blocking (admission fails closed).
func loadCapabilityDecls(srcDir, tags string, files []string) ([]DerivedCapability, []Finding) {
	return loadCapabilityDeclsOpts(srcDir, tags, files, false)
}

// loadCapabilityDeclsOpts is loadCapabilityDecls with an explicit test-file
// switch, used ONLY by the AST↔runtime consistency harness (the fixture is a
// _test.go file). Production admission never sets includeTests.
func loadCapabilityDeclsOpts(srcDir, tags string, files []string, includeTests bool) ([]DerivedCapability, []Finding) {
	if !capabilityMarkers(srcDir, files) {
		return nil, nil
	}
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedImports | packages.NeedDeps | packages.NeedModule,
		Dir:   srcDir,
		Tests: includeTests,
	}
	if tags != "" {
		cfg.BuildFlags = []string{"-tags", tags}
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, []Finding{capUnresolvedFinding("", 0, "type loading failed: "+err.Error())}
	}
	for _, p := range pkgs {
		if len(p.Errors) > 0 {
			return nil, []Finding{capUnresolvedFinding("", 0, "type loading failed: "+p.Errors[0].Msg)}
		}
	}
	inScope := map[string]bool{}
	for _, rel := range files {
		inScope[filepath.Clean(rel)] = true
	}
	var caps []DerivedCapability
	var findings []Finding
	for _, p := range pkgs {
		if p.TypesInfo == nil {
			continue
		}
		for _, f := range p.Syntax {
			rel := relPath(p.Fset, f, srcDir)
			if rel == "" || !inScope[rel] {
				continue
			}
			l := &capLoader{info: p.TypesInfo, fset: p.Fset, pkg: p.Types}
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				for _, arg := range call.Args {
					if !l.isCapDecl(arg) {
						continue
					}
					d, ok := l.resolve(arg, f)
					if !ok {
						findings = append(findings, capUnresolvedFinding(rel, l.line(arg),
							"capability declaration is not statically resolvable"))
						continue
					}
					// Projection metadata comes from the bound Go response
					// type (never from a declared string).
					if resp := capabilityRespType(l.info, call); resp != nil {
						d.Projection = projectionFields(resp)
					}
					d.File = rel
					caps = append(caps, d)
					findings = append(findings, l.checkProjection(rel, f, call, d)...)
				}
				return true
			})
		}
	}
	// N01/N06 fail-closed reconciliation: every in-scope file must belong to
	// a loaded package. A file in a nested module (packages.Load does not
	// cross module boundaries) or excluded by the active build context, yet
	// carrying capability declarations, is a blocking finding -- never a
	// silent omission.
	loaded := map[string]bool{}
	for _, p := range pkgs {
		for _, group := range [][]string{p.GoFiles, p.CompiledGoFiles, p.OtherFiles} {
			for _, f := range group {
				if abs, err := filepath.Abs(f); err == nil {
					loaded[abs] = true
				}
			}
		}
	}
	for _, rel := range files {
		// Production admission excludes test files: they are in the goFiles
		// walk but never in the production build, so they cannot be a
		// declaration the runtime binds (the consistency harness loads them
		// with Tests:true instead).
		if !includeTests && strings.HasSuffix(rel, "_test.go") {
			continue
		}
		abs, err := filepath.Abs(filepath.Join(srcDir, rel))
		if err != nil || loaded[abs] {
			continue
		}
		raw, err := os.ReadFile(abs)
		if err != nil || !hasCapabilityMarkers(string(raw)) {
			continue
		}
		findings = append(findings, unloadedCapabilityFinding(srcDir, rel))
	}
	return caps, findings
}

// hasCapabilityMarkers is deliberately broad: aliased SDK imports, dot
// imports, declaration types, binding calls and the effect/idempotency
// constants all count.
func hasCapabilityMarkers(src string) bool {
	for _, m := range []string{
		"CapabilityDeclaration", "BindCapability", "BindReadCapability",
		"ProviderIdempotency", "CapabilityMutatingEffect", "CapabilityReadOnly",
	} {
		if strings.Contains(src, m) {
			return true
		}
	}
	return false
}

// unloadedCapabilityFinding names why an in-scope file was not loaded.
func unloadedCapabilityFinding(srcDir, rel string) Finding {
	reason := "excluded by the active build context (build tags/platform)"
	if root := nestedModuleRoot(srcDir, filepath.Join(srcDir, rel)); root != "" {
		reason = fmt.Sprintf("belongs to nested Go module %q, which is not loaded", root)
	}
	return Finding{File: rel, Rule: "v3/capability-unresolved",
		Message: "in-scope file with capability declarations is in no loaded package: " + reason,
		Fix:     "admit the nested module separately, remove it from the workspace, or pass the matching build tags"}
}

// nestedModuleRoot returns the module root (relative) strictly below
// srcDir that contains abs, or "" when none.
func nestedModuleRoot(srcDir, abs string) string {
	base := filepath.Clean(srcDir)
	dir := filepath.Dir(abs)
	for {
		if filepath.Clean(dir) != base {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				rel, err := filepath.Rel(base, dir)
				if err == nil {
					return rel
				}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir || !strings.HasPrefix(parent, base) {
			return ""
		}
		dir = parent
	}
}

func relPath(fset *token.FileSet, f *ast.File, srcDir string) string {
	pos := fset.Position(f.Pos())
	rel, err := filepath.Rel(srcDir, pos.Filename)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	return filepath.Clean(rel)
}

type capLoader struct {
	info *types.Info
	fset *token.FileSet
	pkg  *types.Package
}

func (l *capLoader) line(e ast.Expr) int {
	return l.fset.Position(e.Pos()).Line
}

// isCapDecl reports whether the expression's static type is exactly the
// SDK CapabilityDeclaration (by package path + name, so dot imports and
// aliases resolve identically).
func (l *capLoader) isCapDecl(e ast.Expr) bool {
	t := l.info.TypeOf(e)
	if t == nil {
		return false
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj != nil && obj.Name() == "CapabilityDeclaration" &&
		obj.Pkg() != nil && obj.Pkg().Path() == sdkModulePath
}

func (l *capLoader) resolve(e ast.Expr, file *ast.File) (DerivedCapability, bool) {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.CompositeLit:
		return l.resolveLit(x)
	case *ast.Ident:
		return l.resolveIdent(x, file)
	}
	return DerivedCapability{}, false
}

func (l *capLoader) resolveLit(cl *ast.CompositeLit) (DerivedCapability, bool) {
	var d DerivedCapability
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return d, false // unkeyed declarations are not resolved
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return d, false
		}
		if !l.applyField(&d, key.Name, kv.Value) {
			return d, false
		}
	}
	d.finish()
	return d, true
}

func (l *capLoader) applyField(d *DerivedCapability, field string, e ast.Expr) bool {
	switch field {
	case "Name":
		s, ok := l.constString(e)
		if !ok {
			return false
		}
		d.Name = s
	case "Kind":
		v, ok := l.constInt(e)
		if !ok {
			return false
		}
		d.Kind = capKindName(v)
	case "Idempotency":
		return l.applyIdempotency(d, e)
	case "Limits":
		return l.applyLimits(d, e)
	case "RequestType":
		if s, ok := l.constString(e); ok {
			d.RequestType = s
		}
	case "ResponseType":
		if s, ok := l.constString(e); ok {
			d.ResponseType = s
		}
	default:
		// A field this extractor does not know means it is stale
		// against the SDK: fail closed rather than omit.
		return false
	}
	return true
}

func (l *capLoader) applyIdempotency(d *DerivedCapability, e ast.Expr) bool {
	e = ast.Unparen(e)
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return l.isZeroOf(e, "ProviderIdempotency")
	}
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		switch key.Name {
		case "Mode":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			d.IdemMode = idemModeName(v)
		case "Scope":
			if s, ok := l.constString(kv.Value); ok {
				d.IdemScope = s
			}
		case "Retention":
			if !l.applyRetention(d, kv.Value) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (l *capLoader) applyRetention(d *DerivedCapability, e ast.Expr) bool {
	e = ast.Unparen(e)
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return l.isZeroOf(e, "IdempotencyRetention")
	}
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		switch key.Name {
		case "Kind":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			d.Retention = retentionName(v)
		case "Window":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			d.RetainWindow = v
		default:
			return false
		}
	}
	return true
}

func (l *capLoader) applyLimits(d *DerivedCapability, e ast.Expr) bool {
	e = ast.Unparen(e)
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return l.isZeroOf(e, "Limits")
	}
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		switch key.Name {
		case "Scope":
			if s, ok := l.constString(kv.Value); ok {
				d.LimitsScope = s
			}
		case "MaxConcurrency":
			if !l.applyCountLimit(&d.MaxConcState, &d.MaxConcurrency, kv.Value) {
				return false
			}
		case "Rate":
			if !l.applyRateLimit(d, kv.Value) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (l *capLoader) applyCountLimit(state *string, value *uint64, e ast.Expr) bool {
	e = ast.Unparen(e)
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return l.isZeroOf(e, "CountLimit")
	}
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		switch key.Name {
		case "State":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			*state = limitStateName(v)
		case "Value":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			*value = uint64(v)
		default:
			return false
		}
	}
	return true
}

func (l *capLoader) applyRateLimit(d *DerivedCapability, e ast.Expr) bool {
	e = ast.Unparen(e)
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return l.isZeroOf(e, "RateLimit")
	}
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		switch key.Name {
		case "State":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			d.RateState = limitStateName(v)
		case "Requests":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			d.RateRequests = uint64(v)
		case "PerNanos":
			v, ok := l.constInt(kv.Value)
			if !ok {
				return false
			}
			d.RatePerNanos = v
		default:
			return false
		}
	}
	return true
}

// isZeroOf accepts a zero composite literal or the zero value identifier of
// the named SDK type; anything else is unresolved.
func (l *capLoader) isZeroOf(e ast.Expr, typeName string) bool {
	e = ast.Unparen(e)
	cl, ok := e.(*ast.CompositeLit)
	return ok && len(cl.Elts) == 0 && l.typeNameIs(cl.Type, typeName)
}

func (l *capLoader) typeNameIs(e ast.Expr, name string) bool {
	t := l.info.TypeOf(e)
	if t == nil {
		return false
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj() != nil && named.Obj().Name() == name &&
		named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == sdkModulePath
}

func (l *capLoader) constString(e ast.Expr) (string, bool) {
	tv, ok := l.info.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

func (l *capLoader) constInt(e ast.Expr) (int64, bool) {
	tv, ok := l.info.Types[e]
	if !ok || tv.Value == nil {
		return 0, false
	}
	v, ok := constant.Int64Val(constant.ToInt(tv.Value))
	return v, ok
}

// resolveIdent resolves a variable to its declaration value plus later
// direct field assignments. Helper-built or cross-scope-mutated values are
// rejected.
func (l *capLoader) resolveIdent(id *ast.Ident, file *ast.File) (DerivedCapability, bool) {
	obj, _ := l.info.Uses[id].(*types.Var)
	if obj == nil {
		obj, _ = l.info.Defs[id].(*types.Var)
	}
	if obj == nil {
		return DerivedCapability{}, false
	}
	fn := enclosingFunc(file, id.Pos())
	var d DerivedCapability
	if init, ok := l.initializer(obj, file, fn); ok {
		var rok bool
		d, rok = l.resolve(init, file)
		if !rok {
			return d, false
		}
	} else {
		d = DerivedCapability{}
	}
	if !l.applyAssignments(&d, obj, file, fn) {
		return d, false
	}
	d.finish()
	return d, true
}

// initializer finds `x := literal` / `var x = literal` for obj.
func (l *capLoader) initializer(obj *types.Var, file *ast.File, fn *ast.FuncDecl) (ast.Expr, bool) {
	var found ast.Expr
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		if found != nil {
			return false
		}
		switch x := n.(type) {
		case *ast.ValueSpec:
			for i, name := range x.Names {
				if l.objOf(name) == obj && i < len(x.Values) {
					found = x.Values[i]
					return false
				}
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				for i, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && l.objOf(id) == obj && i < len(x.Rhs) {
						found = x.Rhs[i]
						return false
					}
				}
			}
		}
		return true
	}
	if fn != nil {
		ast.Inspect(fn, visit)
	} else {
		ast.Inspect(file, visit)
	}
	return found, found != nil
}

// applyAssignments applies direct `x.Field = value` statements to d.
// Whole-value reassignment or unresolvable RHS fails.
func (l *capLoader) applyAssignments(d *DerivedCapability, obj *types.Var, file *ast.File, fn *ast.FuncDecl) bool {
	ok := true
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		if !ok {
			return false
		}
		as, isAssign := n.(*ast.AssignStmt)
		if !isAssign {
			return true
		}
		for i, lhs := range as.Lhs {
			if i >= len(as.Rhs) {
				ok = false
				return false
			}
			sel, isSel := lhs.(*ast.SelectorExpr)
			if !isSel {
				if id, isID := lhs.(*ast.Ident); isID && l.objOf(id) == obj {
					ok = false // whole-value reassignment
					return false
				}
				continue
			}
			base, isID := sel.X.(*ast.Ident)
			if !isID || l.objOf(base) != obj {
				continue
			}
			if !l.applyField(d, sel.Sel.Name, as.Rhs[i]) {
				ok = false
				return false
			}
		}
		return true
	}
	if fn != nil {
		ast.Inspect(fn, visit)
	} else {
		ast.Inspect(file, visit)
	}
	return ok
}

func (l *capLoader) objOf(id *ast.Ident) types.Object {
	if o := l.info.Uses[id]; o != nil {
		return o
	}
	return l.info.Defs[id]
}

func enclosingFunc(file *ast.File, pos token.Pos) *ast.FuncDecl {
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Pos() <= pos && pos <= fn.End() {
			return fn
		}
	}
	return nil
}

// finish computes the semantic fingerprint from the resolved values.
func (d *DerivedCapability) finish() {
	c := *d
	c.Print, c.File = "", ""
	c.Projection = nil // descriptive; attested separately by the contract digest
	raw, _ := json.Marshal(c)
	d.Print = printFingerprint(string(raw))
}

func capKindName(v int64) string {
	switch sdk.CapabilityKind(v) {
	case sdk.CapabilityReadOnly:
		return "read_only"
	case sdk.CapabilityMutatingEffect:
		return "mutating_effect"
	}
	return "unspecified"
}

func idemModeName(v int64) string {
	switch sdk.IdempotencyMode(v) {
	case sdk.NoProviderIdempotency:
		return "none"
	case sdk.ProviderHonorsEffectID:
		return "effect_id"
	case sdk.IdempotencyNotApplicable:
		return "not_applicable"
	}
	return "unspecified"
}

func retentionName(v int64) string {
	switch sdk.RetentionKind(v) {
	case sdk.RetentionFinite:
		return "finite"
	case sdk.RetentionNeverExpires:
		return "never"
	case sdk.RetentionNotApplicable:
		return "not_applicable"
	}
	return "unspecified"
}

func limitStateName(v int64) string {
	switch sdk.LimitState(v) {
	case sdk.LimitFinite:
		return "finite"
	case sdk.LimitNoProviderLimit:
		return "no_provider_limit"
	}
	return "unspecified"
}

// resolvedToSDK turns a resolved declaration into the SDK value the shared
// validator consumes. Enum names map back to their constants (round-trip
// checked by tests).
func (d DerivedCapability) resolvedToSDK() sdk.CapabilityDeclaration {
	out := sdk.CapabilityDeclaration{Name: d.Name}
	switch d.Kind {
	case "read_only":
		out.Kind = sdk.CapabilityReadOnly
	case "mutating_effect":
		out.Kind = sdk.CapabilityMutatingEffect
	}
	switch d.IdemMode {
	case "none":
		out.Idempotency.Mode = sdk.NoProviderIdempotency
	case "effect_id":
		out.Idempotency.Mode = sdk.ProviderHonorsEffectID
	case "not_applicable":
		out.Idempotency.Mode = sdk.IdempotencyNotApplicable
	}
	out.Idempotency.Scope = d.IdemScope
	switch d.Retention {
	case "finite":
		out.Idempotency.Retention.Kind = sdk.RetentionFinite
	case "never":
		out.Idempotency.Retention.Kind = sdk.RetentionNeverExpires
	case "not_applicable":
		out.Idempotency.Retention.Kind = sdk.RetentionNotApplicable
	}
	out.Idempotency.Retention.Window = d.RetainWindow
	out.Limits.Scope = d.LimitsScope
	switch d.MaxConcState {
	case "finite":
		out.Limits.MaxConcurrency.State = sdk.LimitFinite
	case "no_provider_limit":
		out.Limits.MaxConcurrency.State = sdk.LimitNoProviderLimit
	}
	out.Limits.MaxConcurrency.Value = d.MaxConcurrency
	switch d.RateState {
	case "finite":
		out.Limits.Rate.State = sdk.LimitFinite
	case "no_provider_limit":
		out.Limits.Rate.State = sdk.LimitNoProviderLimit
	}
	out.Limits.Rate.Requests = d.RateRequests
	out.Limits.Rate.PerNanos = d.RatePerNanos
	out.RequestType = sdk.SchemaID(d.RequestType)
	out.ResponseType = sdk.SchemaID(d.ResponseType)
	return out
}

// validateResolved runs the ONE declaration validator (SDK) over the
// resolved value, so admission enforces exactly what bind enforces, plus
// the admission-level budget rule: a mutating capability must declare at
// least one finite bound (runtime §11.3 permits "no claim"; the agent
// contract must not advertise unbounded work, ARD-11). The budget rule is
// a separate named policy, not a second copy of the §11.1–11.3 validator.
func validateResolved(d DerivedCapability) []Finding {
	var out []Finding
	if err := sdk.ValidateCapabilityDeclaration(d.resolvedToSDK()); err != nil {
		out = append(out, Finding{File: d.File, Rule: "v3/capability-decl", Message: err.Error(),
			Fix: "align the declaration with v3 §11.1–11.3 (kind, idempotency, retention, limits)"})
	}
	if d.Kind == "mutating_effect" {
		finite := (d.MaxConcState == "finite" && d.MaxConcurrency > 0) ||
			(d.RateState == "finite" && d.RateRequests > 0 && d.RatePerNanos > 0)
		if !finite {
			out = append(out, Finding{File: d.File, Rule: "v3/declared-budget",
				Message: fmt.Sprintf("mutating capability %q declares no finite limits", d.Name),
				Fix:     "declare Limits with a finite MaxConcurrency or Rate (bounded agent execution)"})
		}
	}
	return out
}

// capabilitySummary renders a stable one-line description for evidence.
func capabilitySummary(d DerivedCapability) string {
	parts := []string{d.Name, d.Kind, d.IdemMode, d.Retention}
	return strings.Join(parts, "/")
}

// checkProjection validates a declared ResponseType against real type
// information (G3R-F01). Resolvability is always checked; correspondence to
// the bound Resp type is checked only when the call exposes it -- never
// invented.
func (l *capLoader) checkProjection(rel string, file *ast.File, call *ast.CallExpr, d DerivedCapability) []Finding {
	if d.ResponseType == "" {
		return nil
	}
	fail := func(msg string) []Finding {
		return []Finding{{File: rel, Rule: "v3/response-projection",
			Message: fmt.Sprintf("capability %q: %s", d.Name, msg),
			Fix:     "declare the actual Go response type (or remove the projection claim)"}}
	}
	declared, err := l.resolveTypeName(file, d.ResponseType)
	if err != nil {
		return fail(fmt.Sprintf("ResponseType %q: %v", d.ResponseType, err))
	}
	if resp := capabilityRespType(l.info, call); resp != nil && !types.Identical(declared, resp) {
		return fail(fmt.Sprintf("ResponseType %q resolves to %s, but the bound response type is %s",
			d.ResponseType, declared, resp))
	}
	return nil
}

// resolveTypeName resolves a type name using the file's ACTUAL import
// bindings (aliases and dot imports included), never guessed package names.
func (l *capLoader) resolveTypeName(file *ast.File, name string) (types.Type, error) {
	if l.pkg == nil {
		return nil, fmt.Errorf("no package scope")
	}
	importFor := func(local string) *types.Package {
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			want := path[strings.LastIndex(path, "/")+1:]
			if imp.Name != nil {
				want = imp.Name.Name
			}
			if want != local {
				continue
			}
			for _, ip := range l.pkg.Imports() {
				if ip.Path() == path {
					return ip
				}
			}
		}
		return nil
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		qual, typ := name[:i], name[i+1:]
		ip := importFor(qual)
		if ip == nil {
			return nil, fmt.Errorf("no import binding %q", qual)
		}
		obj := ip.Scope().Lookup(typ)
		if obj == nil {
			return nil, fmt.Errorf("type %q not found in %s", typ, ip.Path())
		}
		tn, ok := obj.(*types.TypeName)
		if !ok {
			return nil, fmt.Errorf("%q is not a type", name)
		}
		return tn.Type(), nil
	}
	if obj := l.pkg.Scope().Lookup(name); obj != nil {
		tn, ok := obj.(*types.TypeName)
		if !ok {
			return nil, fmt.Errorf("%q is not a type", name)
		}
		return tn.Type(), nil
	}
	var matches []types.Type
	for _, imp := range file.Imports {
		if imp.Name == nil || imp.Name.Name != "." {
			continue
		}
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		for _, ip := range l.pkg.Imports() {
			if ip.Path() != path {
				continue
			}
			if tn, ok := ip.Scope().Lookup(name).(*types.TypeName); ok {
				matches = append(matches, tn.Type())
			}
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("type does not resolve in the workspace")
	case 1:
		return matches[0], nil
	default:
		return nil, fmt.Errorf("type is ambiguous across %d dot imports", len(matches))
	}
}

// capabilityRespType extracts Resp from an SDK Capability[Req, Resp] or
// ReadCapability[Req, Resp] PARAMETER of the call's instantiated signature
// (package + declaration identity, not just a name).
func capabilityRespType(info *types.Info, call *ast.CallExpr) types.Type {
	tv, ok := info.Types[call.Fun]
	if !ok || tv.Type == nil {
		return nil
	}
	sig, ok := tv.Type.(*types.Signature)
	if !ok || sig.Params() == nil {
		return nil
	}
	for i := 0; i < sig.Params().Len(); i++ {
		named, ok := types.Unalias(sig.Params().At(i).Type()).(*types.Named)
		if !ok || named.Obj() == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != sdkModulePath {
			continue
		}
		switch named.Obj().Name() {
		case "Capability", "ReadCapability":
			if args := named.TypeArgs(); args != nil && args.Len() == 2 {
				return args.At(1)
			}
		}
	}
	return nil
}

// projectionFields lists top-level JSON wire names of the bound response
// type using the same encoding/json contract wireschema derives from: exported
// fields, json tag name, `-` skipped, embedded structs promoted. Sorted and
// deterministic. Non-struct types yield nothing (no reliable object projection).
func projectionFields(t types.Type) []string {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	names := map[string]bool{}
	collectProjectionFields(st, names)
	out := make([]string, 0, len(names))
	for n := range names {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func collectProjectionFields(st *types.Struct, out map[string]bool) {
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		tag := reflect.StructTag(st.Tag(i)).Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if f.Embedded() && name == "" {
			if sub, ok := types.Unalias(f.Type()).Underlying().(*types.Struct); ok {
				collectProjectionFields(sub, out)
				continue
			}
		}
		if !f.Exported() {
			continue
		}
		if name == "" {
			name = f.Name()
		}
		out[name] = true
	}
}
