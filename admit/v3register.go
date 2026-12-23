package admit

// v3 registration extraction for static admission (plan2
// V2P2-01, frozen API v3 §3). Walks Go source for Miniapp
// operation registrations — Query/Command/Job/Batch/Flow
// calls with Spec literals — and reports structured
// registrations plus extraction findings. Unparseable or
// malformed registrations are findings (fail closed per
// §3.3: invalid declarations never become warnings).
//
// Import-aware: only calls under the real SDK import path
// (github.com/PithomLabs/miniapp-studio/sdk, any local
// name) count as registrations. Fixtures import the same
// path via in-fixture replaces, so offline `go list`
// resolution keeps working. The literal-first-arg exclusion
// stays as defense-in-depth against colliding shapes.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

// canonicalExpr renders one expression gofmt-normalized (formatting
// drift never flips downstream digests; semantic edits do).
func canonicalExpr(e ast.Expr) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, token.NewFileSet(), e); err != nil {
		return "unprintable"
	}
	return buf.String()
}

// V3OpKind classifies one registration.
type V3OpKind string

const (
	V3Query   V3OpKind = "Query"
	V3Command V3OpKind = "Command"
	V3Job     V3OpKind = "Job"
	V3Batch   V3OpKind = "Batch"
	V3Flow    V3OpKind = "Flow"
)

// V3Class maps registration kinds to execution classes.
func (k V3OpKind) V3Class() string {
	switch k {
	case V3Query, V3Command:
		return "A"
	case V3Job:
		return "B"
	case V3Batch:
		return "C"
	case V3Flow:
		return "D"
	}
	return ""
}

// V3Registration is one extracted operation registration.
type V3Registration struct {
	Kind       V3OpKind
	OpName     string // "" when not a string literal (finding)
	File       string // workspace-relative .go path
	Qualifier  string // import qualifier observed (e.g. miniapp)
	Permission string // "" when absent (finding, except never-valid cases)
	// RequiredStrength is the declared exact authentication strength
	// (Class A only; "" = none). RequiredStrengthRaw records a present
	// but non-literal value the contract cannot attest.
	RequiredStrength    string
	RequiredStrengthRaw bool
	HasLogicalKey       bool
	// LogicalKeyPure is set when the key is a func literal;
	// LogicalKeyBody is its body for determinism scanning (nil
	// when absent or non-literal).
	LogicalKeyPure bool
	LogicalKeyBody *ast.BlockStmt
	KeyedBy        bool
	Uses           []string // identifier names from Uses: [...]
	UsesIDs        []string // capability IDs resolved from same-file CapabilityRef vars
	UsesRaw        bool     // true when Uses is present but unparseable
	Version        int64
	VersionSet     bool
	Unkeyed        bool
	// BatchSource/WithSignals record presence of the Batch
	// source argument and Flow signal options.
	BatchSource bool
	// BatchSourceExpr is the canonical (gofmt-normalized) text of
	// the first source-positional Batch argument — the derived
	// source_fingerprint hashes it, so cursor/source format
	// mutations surface as contract mismatches (v3 §20.6 row;
	// same-file declaration edits behind an unchanged expression
	// still need review — see the derived-field doc).
	BatchSourceExpr string
	WithSignals     bool
	// HandlerBody is the trailing handler func literal body
	// (nil when absent or non-literal).
	HandlerBody *ast.BlockStmt
	// Call is the registration call itself (for site scans).
	Call *ast.CallExpr
	// TypePrints are the canonical registration type-argument
	// texts ([input] or [input, result] as written).
	TypePrints []string
}

// sdkImportPath is the v3 authoring surface Miniapps import.
const sdkImportPath = "github.com/PithomLabs/miniapp-studio/sdk"

// sdkQualifier resolves the file-local name bound to the SDK
// import ("", false when unimported).
func sdkQualifier(f *ast.File) (string, bool) {
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if path != sdkImportPath {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				return "", false
			}
			return imp.Name.Name, true
		}
		return "sdk", true
	}
	return "", false
}

// sdkDotImported reports whether the file dot-imports the SDK.
func sdkDotImported(f *ast.File) bool {
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if path == sdkImportPath && imp.Name != nil && imp.Name.Name == "." {
			return true
		}
	}
	return false
}

// extractV3 walks one parsed file for registrations.
func extractV3(file string, f *ast.File) ([]V3Registration, []Finding) {
	var regs []V3Registration
	var out []Finding
	qual, ok := sdkQualifier(f)
	if !ok {
		// G3-07: a dot-imported SDK makes registrations
		// unqualifiable — their meaning cannot be proven at
		// admission. Any unqualified registration-shaped call
		// is denied explicitly instead of silently invisible
		// (derived-contract comparison would also catch it, but
		// the author deserves the located reason).
		if sdkDotImported(f) {
			found := false
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || found {
					return true
				}
				name := ""
				switch fn := call.Fun.(type) {
				case *ast.Ident:
					name = fn.Name
				case *ast.IndexExpr:
					if id, ok := fn.X.(*ast.Ident); ok {
						name = id.Name
					}
				case *ast.IndexListExpr:
					if id, ok := fn.X.(*ast.Ident); ok {
						name = id.Name
					}
				}
				switch name {
				case "Query", "Command", "Job", "Batch", "Flow":
					found = true
					out = append(out, Finding{File: file, Rule: "v3/registration",
						Message: "SDK dot-imported: registration " + name + " cannot be proven at admission",
						Fix:     "import the SDK with an explicit qualifier (miniapp.Query, ...)"})
				}
				return true
			})
		}
		return regs, out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// Unwrap generic instantiation: Query[In, O](...)
		// presents Fun as IndexExpr/IndexListExpr.
		var sel *ast.SelectorExpr
		switch fn := call.Fun.(type) {
		case *ast.SelectorExpr:
			sel = fn
		case *ast.IndexExpr:
			sel, _ = fn.X.(*ast.SelectorExpr)
		case *ast.IndexListExpr:
			sel, _ = fn.X.(*ast.SelectorExpr)
		default:
			return true
		}
		if sel == nil {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != qual {
			return true
		}
		var kind V3OpKind
		switch sel.Sel.Name {
		case "Query":
			kind = V3Query
		case "Command":
			kind = V3Command
		case "Job":
			kind = V3Job
		case "Batch":
			kind = V3Batch
		case "Flow":
			kind = V3Flow
		default:
			return true
		}
		// v3 registrations take an app value first — never a
		// literal. This excludes colliding shapes like
		// exec.Command("curl", ...) without a qualifier
		// allowlist (the SDK import path lands in V2P2-06).
		if len(call.Args) > 0 {
			if _, ok := call.Args[0].(*ast.BasicLit); ok {
				return true
			}
		}
		reg, finding := parseV3Registration(f, file, id.Name, kind, call)
		if finding != nil {
			out = append(out, *finding)
			return true
		}
		regs = append(regs, *reg)
		return true
	})
	return regs, out
}

// parseV3Registration parses one registration call. Shape per
// frozen §3: Callee(app, "name", Spec{...}|Spec[...]..., [source,] [options...], handler).
// Positional Spec search: the first composite literal whose
// type mentions Spec.
func parseV3Registration(f *ast.File, file, qualifier string, kind V3OpKind, call *ast.CallExpr) (*V3Registration, *Finding) {
	fail := func(msg, fix string) (*V3Registration, *Finding) {
		return nil, &Finding{File: file, Rule: "v3/registration", Message: msg, Fix: fix}
	}
	if len(call.Args) < 3 {
		return fail(fmt.Sprintf("%s registration has %d args, want ≥3 (app, name, Spec)", kind, len(call.Args)),
			"follow the frozen §3 registration form")
	}
	nameLit, ok := call.Args[1].(*ast.BasicLit)
	if !ok || nameLit.Kind != token.STRING {
		return fail(fmt.Sprintf("%s operation name is not a string literal", kind),
			"name operations with a literal so admission can pin identity")
	}
	opName, err := strconv.Unquote(nameLit.Value)
	if err != nil || opName == "" {
		return fail(fmt.Sprintf("%s operation name is empty", kind), "name the operation")
	}
	reg := &V3Registration{Kind: kind, OpName: opName, File: file, Qualifier: qualifier, Call: call}
	// F-04: type-argument identity prints (input/result wire
	// types as written — a same-version type swap flips the
	// derived fingerprint and ContractDiff calls it breaking;
	// same-name field edits are the runtime's catch (reflect
	// shapes at bind), not the AST's.
	switch fn := call.Fun.(type) {
	case *ast.IndexExpr:
		reg.TypePrints = []string{canonicalExpr(fn.Index)}
	case *ast.IndexListExpr:
		for _, ix := range fn.Indices {
			reg.TypePrints = append(reg.TypePrints, canonicalExpr(ix))
		}
	}
	// Spec: first composite literal with Spec in the type, OR a
	// same-file Spec var (AP1-A-03: host wiring shares one Spec
	// literal between registration and executor binding — the
	// same-file doctrine as LogicalKey funcs, so admission sees
	// the identical derivation the runtime executes; cross-file
	// or computed specs stay rejected).
	specIdx := -1
	for i, arg := range call.Args {
		if cl, ok := arg.(*ast.CompositeLit); ok {
			if typeMentionsSpec(cl.Type) {
				specIdx = i
				parseV3Spec(reg, cl, f)
				break
			}
			continue
		}
		if id, ok := arg.(*ast.Ident); ok {
			if cl, ok := sameFileSpecVar(f, id.Name); ok {
				specIdx = i
				parseV3Spec(reg, cl, f)
				break
			}
		}
	}
	if specIdx < 0 {
		return fail(fmt.Sprintf("%s %q has no Spec literal", kind, opName),
			"declare Spec{Permission, ...} per frozen §3.1")
	}
	// Remaining args: options (Unkeyed/WithSignals), Batch
	// source, trailing handler.
	for i, arg := range call.Args {
		if i == 0 || i == 1 || i == specIdx {
			continue
		}
		if isCallTo(arg, qualifier, "Unkeyed") {
			reg.Unkeyed = true
			continue
		}
		if isCallTo(arg, qualifier, "WithSignals") {
			reg.WithSignals = true
			continue
		}
		if fl, ok := arg.(*ast.FuncLit); ok && fl.Type != nil {
			// Handler candidate: the LAST func literal wins
			// (LogicalKey inside Spec is not a direct arg).
			reg.HandlerBody = fl.Body
			continue
		}
		if kind == V3Batch && !isCallTo(arg, qualifier, "Unkeyed") {
			// Batch takes a source argument (§12.1); any
			// non-option, non-handler arg counts as present.
			// Nil-ness is checked by the rule pass.
			if ident, ok := arg.(*ast.Ident); ok && ident.Name == "nil" {
				continue
			}
			reg.BatchSource = true
			// The FIRST such arg is the source (frozen §3
			// order: source precedes options/handler) — its
			// canonical text feeds source_fingerprint.
			if reg.BatchSourceExpr == "" {
				reg.BatchSourceExpr = canonicalExpr(arg)
			}
		}
	}
	return reg, nil
}

func typeMentionsSpec(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name == "Spec"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Spec"
	case *ast.IndexExpr:
		return typeMentionsSpec(t.X)
	case *ast.IndexListExpr:
		return typeMentionsSpec(t.X)
	}
	return false
}

func isCallTo(e ast.Expr, qualifier, name string) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == qualifier && sel.Sel.Name == name
}

// parseV3Spec fills reg from a Spec composite literal. LogicalKey
// accepts a func literal or a same-file named function (the
// body is resolved so admission sees the derivation either
// way); anything else leaves the key impure for the rule pass.
// sameFileSpecVar resolves `var Name = miniapp.Spec[...]{...}` in
// the SAME file (single ValueSpec, single value, composite
// literal with Spec in the type). Anything else (cross-file,
// computed, shadowed) returns false — the caller then reports
// the registration as Spec-less.
func sameFileSpecVar(f *ast.File, name string) (*ast.CompositeLit, bool) {
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
				continue
			}
			if vs.Names[0].Name != name {
				continue
			}
			cl, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok || !typeMentionsSpec(cl.Type) {
				return nil, false
			}
			return cl, true
		}
	}
	return nil, false
}

// sameFileCapabilityRefID resolves `var X = sdk.CapabilityRef{ID: "..."}` in
// the SAME file (the common declaration shape). Unresolved stays "" -- callers
// must not guess an ID from an identifier name.
func sameFileCapabilityRefID(f *ast.File, name string) string {
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
				continue
			}
			cl, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elt := range cl.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "ID" {
					if lit, ok := kv.Value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if s, err := strconv.Unquote(lit.Value); err == nil {
							return s
						}
					}
				}
			}
		}
	}
	return ""
}

func parseV3Spec(reg *V3Registration, cl *ast.CompositeLit, file *ast.File) {
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Permission":
			if lit, ok := kv.Value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					reg.Permission = s
				}
			}
		case "LogicalKey":
			reg.HasLogicalKey = true
			if fl, ok := kv.Value.(*ast.FuncLit); ok {
				reg.LogicalKeyPure = true
				reg.LogicalKeyBody = fl.Body
			} else if id, ok := kv.Value.(*ast.Ident); ok {
				if body := sameFileFuncBody(file, id.Name); body != nil {
					reg.LogicalKeyPure = true
					reg.LogicalKeyBody = body
				}
			}
		case "KeyedBy":
			reg.KeyedBy = true
		case "Uses":
			uses, ok := kv.Value.(*ast.CompositeLit)
			if !ok {
				reg.UsesRaw = true
				continue
			}
			for _, u := range uses.Elts {
				if id, ok := u.(*ast.Ident); ok {
					reg.Uses = append(reg.Uses, id.Name)
					if capID := sameFileCapabilityRefID(file, id.Name); capID != "" {
						reg.UsesIDs = append(reg.UsesIDs, capID)
					}
				} else {
					reg.UsesRaw = true
				}
			}
		case "Version":
			if lit, ok := kv.Value.(*ast.BasicLit); ok && lit.Kind == token.INT {
				if v, err := strconv.ParseInt(lit.Value, 10, 64); err == nil {
					reg.Version, reg.VersionSet = v, true
				}
			}
		case "RequiredStrength":
			if lit, ok := kv.Value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if v, err := strconv.Unquote(lit.Value); err == nil {
					reg.RequiredStrength = v
					continue
				}
			}
			// Present but not a resolvable literal: never silently empty.
			reg.RequiredStrengthRaw = true
		}
	}
}

// v3SiteCall is one discovered verb call inside a handler or
// key body (for Uses-membership and provider checks). CapRef
// is the capability identifier when the call takes one
// positionally (Effect(ctx, site, cap, ...)); Signal is the
// waited signal identifier (Wait(ctx, site, signal)).
type v3SiteCall struct {
	Verb   string // Load, Effect, Tx, Wait, Sleep, Start, Site
	Site   string // site name literal when statically known
	CapRef string
	Signal string
}

// V3Signal is one Approval[...]/NewSignal[...] declaration.
type V3Signal struct {
	Name       string // signal name literal ("" when non-literal)
	TypeArgs   int    // -1 when uninstantiated
	IsApproval bool
	Mode       string // "once" | "repeat" | "" (Approvals are always once)
	HasBind    bool
	HasAuth    bool
	HasExp     bool
	AuthBody   *ast.BlockStmt // Authorize closure body (nil when absent/non-literal)
	AuthName   string         // Authorize ident target ("" for closures/absent)
}

// scanV3Sites lists verb calls under a handler body for
// qualifier. The concrete *ast.BlockStmt parameter (not
// ast.Node) keeps nil bodies nil — a typed-nil interface
// would slip past a nil check and panic ast.Inspect.
func scanV3Sites(body *ast.BlockStmt, qualifier string) []v3SiteCall {
	var out []v3SiteCall
	if body == nil {
		return out
	}
	n := ast.Node(body)
	ast.Inspect(n, func(x ast.Node) bool {
		call, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != qualifier {
			return true
		}
		// Bare Site("name") calls are name constructors, not
		// verbs: skipped here (their names attach to the
		// enclosing verb call), so Effects never double-count.
		switch sel.Sel.Name {
		case "Load", "Effect", "Tx", "Wait", "Sleep", "Start":
			sc := v3SiteCall{Verb: sel.Sel.Name}
			// Site position: arg 1 for Load/Effect/Wait/Sleep
			// (ctx is arg 0). Accepts Site("name") calls and
			// raw string literals; anything else stays "".
			if (sel.Sel.Name == "Load" || sel.Sel.Name == "Effect" ||
				sel.Sel.Name == "Wait" || sel.Sel.Name == "Sleep") && len(call.Args) >= 2 {
				sc.Site = siteNameOf(call.Args[1], qualifier)
			}
			// Effect(ctx, site, cap, input): cap is arg 2.
			if sel.Sel.Name == "Effect" && len(call.Args) >= 3 {
				if cid, ok := call.Args[2].(*ast.Ident); ok {
					sc.CapRef = cid.Name
				}
			}
			// Wait(ctx, site, signal): signal is arg 2.
			if sel.Sel.Name == "Wait" && len(call.Args) >= 3 {
				if sid, ok := call.Args[2].(*ast.Ident); ok {
					sc.Signal = sid.Name
				}
			}
			out = append(out, sc)
		}
		return true
	})
	return out
}

// parseV3File parses one workspace file for registrations.
// Files that fail to parse produce an extraction finding
// (fail closed — unparseable code is not admittable).
func parseV3File(srcDir, rel string) ([]V3Registration, []Finding) {
	full := rel
	if !filepath.IsAbs(full) {
		full = filepath.Join(srcDir, rel)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, full, nil, 0)
	if err != nil {
		return nil, []Finding{{File: rel, Rule: "v3/registration",
			Message: fmt.Sprintf("unparseable Go file: %v", err),
			Fix:     "submit compiling source"}}
	}
	return extractV3(rel, f)
}

// authorizePrint fingerprints the Authorize policy (canonical
// gofmt-normalized body — formatting drift never flips, semantic
// edits do). Closures print inline; same-file named funcs resolve
// to their bodies; anything else pins by name ("external:<name>"
// — a rename flips, a cross-file body edit does not (documented
// residual — handler bodies share the same shape-vs-body split;
// the runtime mirror-check + wait-marker pin enforce the NAME
// regardless of where the body lives)).
func authorizePrint(f *ast.File, vs V3Signal) string {
	body := vs.AuthBody
	if body == nil && vs.AuthName != "" {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil &&
				fn.Name.Name == vs.AuthName && fn.Body != nil {
				body = fn.Body
				break
			}
		}
	}
	if body != nil {
		var buf bytes.Buffer
		if err := format.Node(&buf, token.NewFileSet(), body); err != nil {
			return "unprintable"
		}
		sum := sha256.Sum256(buf.Bytes())
		return "sha256:" + hex.EncodeToString(sum[:])
	}
	if vs.AuthName != "" {
		return "external:" + vs.AuthName
	}
	return ""
}

// collectV3Signals extracts Approval[...]/NewSignal[...]
// declarations from f under the SDK qualifier.
func collectV3Signals(f *ast.File, qual string) []V3Signal {
	var out []V3Signal
	if qual == "" {
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		var sel *ast.SelectorExpr
		typeArgs := -1
		switch fn := call.Fun.(type) {
		case *ast.SelectorExpr:
			sel = fn
		case *ast.IndexExpr:
			sel, _ = fn.X.(*ast.SelectorExpr)
			typeArgs = 1
		case *ast.IndexListExpr:
			sel, _ = fn.X.(*ast.SelectorExpr)
			typeArgs = len(fn.Indices)
		default:
			return true
		}
		if sel == nil || (sel.Sel.Name != "Approval" && sel.Sel.Name != "NewSignal") {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != qual {
			return true
		}
		vs := V3Signal{TypeArgs: typeArgs, IsApproval: sel.Sel.Name == "Approval"}
		if vs.IsApproval {
			vs.Mode = "once" // v3 §10.4: approvals are always one-shot
		}
		if len(call.Args) > 0 {
			if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					vs.Name = s
				}
			}
		}
		for _, arg := range call.Args {
			c, ok := arg.(*ast.CallExpr)
			if !ok {
				continue
			}
			s2, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			switch {
			case strings.Contains(s2.Sel.Name, "BindTo"):
				vs.HasBind = true
			case strings.Contains(s2.Sel.Name, "Authorize") || strings.Contains(s2.Sel.Name, "RequirePermission"):
				vs.HasAuth = true
				for _, a := range c.Args {
					switch t := a.(type) {
					case *ast.FuncLit:
						vs.AuthBody = t.Body
					case *ast.Ident:
						vs.AuthName = t.Name
					}
				}
			case strings.Contains(s2.Sel.Name, "Expires") || strings.Contains(s2.Sel.Name, "NoExpiry"):
				vs.HasExp = true
			case s2.Sel.Name == "Once":
				vs.Mode = "once"
			case s2.Sel.Name == "Repeat":
				vs.Mode = "repeat"
			}
		}
		out = append(out, vs)
		return true
	})
	return out
}

// siteNameOf extracts a static site name from a site-position
// argument: Site("name") calls or raw string literals.
func siteNameOf(e ast.Expr, qualifier string) string {
	if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		if s, err := strconv.Unquote(lit.Value); err == nil {
			return s
		}
		return ""
	}
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Site" {
		return ""
	}
	if id, ok := sel.X.(*ast.Ident); !ok || id.Name != qualifier {
		return ""
	}
	if len(call.Args) != 1 {
		return ""
	}
	if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
		if s, err := strconv.Unquote(lit.Value); err == nil {
			return s
		}
	}
	return ""
}

// sameFileFuncBody resolves a package-level func name to its
// body (nil when absent or a method — admission stays
// same-file by design).
func sameFileFuncBody(f *ast.File, name string) *ast.BlockStmt {
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != name || fn.Body == nil {
			continue
		}
		return fn.Body
	}
	return nil
}
