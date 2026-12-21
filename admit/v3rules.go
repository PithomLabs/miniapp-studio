package admit

// v3 §3.3 static rule pass (plan2 V2P2-01). Enforces the
// statically decidable subset of the twelve registration
// rules over extracted registrations. Static/runtime
// division (per frozen §18 — no check advertised stronger
// than it is):
//
//   - R1 permission: static checks presence + shape.
//     Unknown/bound-to-policy needs Studio state → V2P2-02
//     derived-contract + engine ingress (§18.1).
//   - R2 LogicalKey: static (presence, literal form,
//     determinism call-scan per §18.3 SHOULD).
//   - R3 Unkeyed placement: fully static.
//   - R4 async Version: fully static.
//   - R5 capability refs: static checks identifier form +
//     declared-in-package resolution. Declaration CONTENT
//     (kind/idempotency/retention/limits) belongs to
//     adapter admission (deferred surface) + runtime.
//   - R6 site→Uses: static for identifier caprefs (§18.3
//     "where statically discoverable"); dynamic refs are
//     runtime-rejected per §11.4, never a static finding.
//   - R7 Class A provider access: static (Uses empty + no
//     Effect/Load in handler).
//   - R8 derived identity: V2P2-02 entirely.
//   - R9 Batch source: static checks source-arg presence;
//     declaration content → adapter/conformance (§20.6).
//   - R10 signals: static lint-level checks (Approval arity
//     + BindTo/Authorize/Expires-likes + Authorize I/O
//     lint per §10.2 SHOULD); delivery/auth/expiry
//     semantics → runtime + conformance (§20.2).
//   - R11 Flow handler literal: static; immutable routing/
//     pinning → runtime (§18.1, §14.4).
//   - R12 tx policy: runtime startup property, not
//     per-Miniapp admission. The bound lives in the
//     runtime policy profile consumed by Verify (V2P2-03)
//     + executor startup; concrete values need runtime
//     evidence per §17.1 and are NOT fabricated here.
//
// Rule IDs: v3/permission, v3/logicalkey, v3/unkeyed,
// v3/version, v3/capability-ref, v3/capability-decl,
// v3/declared-budget, v3/response-projection, v3/site-uses,
// v3/classa-provider, v3/batch-source, v3/signal,
// v3/flow-handler, v3/class-manifest, v3/registration.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
)

// rxPermission admits dotted capability-style names and
// simple tokens: printable, no whitespace, ≤256 (mirrors
// the grant object bound; binding itself is stateful).
var rxPermission = regexp.MustCompile(`^[!-~]{1,256}$`)

// v3ParsedFile is one source file parsed once and shared by the
// rule pass, the Approval lint, and derivation (single
// extraction: findings never duplicate across passes).
type v3ParsedFile struct {
	rel  string
	file *ast.File
	regs []V3Registration
	caps []DerivedCapability
}

// parseV3Files parses + extracts every file once, also
// collecting top-level value names for capability resolution.
func parseV3Files(srcDir string, files []string, tags string) ([]v3ParsedFile, map[string]bool, []Finding) {
	var parsed []v3ParsedFile
	declared := map[string]bool{}
	var out []Finding
	for _, rel := range files {
		if len(rel) == 0 {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, filepath.Join(srcDir, rel), nil, 0)
		if err != nil {
			out = append(out, Finding{File: rel, Rule: "v3/registration",
				Message: fmt.Sprintf("unparseable Go file: %v", err),
				Fix:     "submit compiling source"})
			continue
		}
		regs, findings := extractV3(rel, f)
		out = append(out, findings...)
		parsed = append(parsed, v3ParsedFile{rel: rel, file: f, regs: regs})
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					declared[name.Name] = true
				}
			}
		}
	}
	// Type-aware declaration extraction runs once over the workspace
	// (build tags honored). Unresolvable shapes are blocking findings.
	caps, capFindings := loadCapabilityDecls(srcDir, tags, files)
	caps, dupFindings := normalizeCapabilities(caps)
	out = append(out, capFindings...)
	out = append(out, dupFindings...)
	byFile := map[string][]DerivedCapability{}
	for _, c := range caps {
		byFile[c.File] = append(byFile[c.File], c)
	}
	for i := range parsed {
		parsed[i].caps = byFile[parsed[i].rel]
	}
	return parsed, declared, out
}

// checkV3Suite runs rules + derived comparison over ONE shared
// parse (separate calls would duplicate extraction findings).
func checkV3Suite(m Manifest, srcDir string, files []string, tags string) []Finding {
	parsed, declared, out := parseV3Files(srcDir, files, tags)
	for _, p := range parsed {
		for i := range p.regs {
			out = append(out, checkV3Registration(m, &p.regs[i], declared)...)
		}
		out = append(out, checkCapabilityDecls(p, usedCaps(parsed))...)
		out = append(out, checkV3Approvals(p.rel, p.file)...)
	}
	out = append(out, compareDerivedParsed(m, parsed)...)
	return out
}

func checkV3Registration(m Manifest, r *V3Registration, declared map[string]bool) []Finding {
	var out []Finding
	emit := func(rule, msg, fix string) {
		out = append(out, Finding{File: r.File, Rule: rule, Message: fmt.Sprintf("%s %q: %s", r.Kind, r.OpName, msg), Fix: fix})
	}
	// R1: permission present + shaped (binding is stateful).
	if r.Permission == "" {
		emit("v3/permission", "missing Permission", "declare the invoking permission in Spec")
	} else if strings.ContainsAny(r.Permission, " \t\n\r") || len(r.Permission) > 256 || !rxPermission.MatchString(r.Permission) {
		emit("v3/permission", fmt.Sprintf("malformed Permission %q", r.Permission), "use a printable token ≤256 bytes")
	}
	// R2: LogicalKey presence + literal + determinism.
	needsKey := r.Kind != V3Query || !r.Unkeyed
	if r.Kind == V3Query && r.Unkeyed && r.HasLogicalKey {
		// Keyed + Unkeyed together: permitted (deduplication
		// use), the key must still be sound — fall through.
		needsKey = true
	}
	if needsKey {
		if !r.HasLogicalKey {
			emit("v3/logicalkey", "missing LogicalKey", "declare business sameness for retries/redrives")
		} else {
			if !r.LogicalKeyPure {
				emit("v3/logicalkey", "opaque LogicalKey", "use a func literal or same-file func so admission sees the derivation")
			}
			if r.LogicalKeyBody != nil {
				for _, f := range scanNondeterministic(r.LogicalKeyBody) {
					emit("v3/logicalkey", "nondeterministic key: "+f, "derive keys from input only")
				}
			}
		}
	}
	// R3: Unkeyed placement.
	if r.Unkeyed && r.Kind != V3Query {
		emit("v3/unkeyed", "Unkeyed() on non-Query", "Unkeyed marks read-only Queries only")
	}
	if r.Kind == V3Query && !r.Unkeyed && !r.HasLogicalKey {
		emit("v3/unkeyed", "Query has neither LogicalKey nor Unkeyed()", "mark Unkeyed() or declare a key")
	}
	// R4: async Version.
	if r.Kind == V3Job || r.Kind == V3Batch || r.Kind == V3Flow {
		if !r.VersionSet || r.Version < 1 {
			emit("v3/version", "async Version absent or non-positive", "set Version ≥ 1 for compatibility routing")
		}
	}
	// R5: capability reference form + resolution.
	if r.UsesRaw {
		emit("v3/capability-ref", "Uses contains non-identifier entries", "list capability identifiers")
	}
	for _, u := range r.Uses {
		if !declared[u] {
			emit("v3/capability-ref", fmt.Sprintf("Uses %q not declared in the analyzed files", u), "declare the capability or drop it from Uses")
		}
	}
	// R6: Effect site → Uses membership (identifier refs only).
	// G3-07: statically unprovable site/capability references are
	// now denied at admission (previously deferred to runtime
	// rejection per §11.4 — defense in depth: admission is the
	// earliest authoritative boundary that can prove identity).
	if r.HandlerBody != nil {
		for _, sc := range scanV3Sites(r.HandlerBody, r.Qualifier) {
			if sc.Verb == "Effect" {
				if sc.CapRef == "" {
					emit("v3/site-uses", "Effect site capability reference is not a provable identifier", "pass the declared capability identifier directly (dynamic refs cannot be admitted)")
				} else {
					found := false
					for _, u := range r.Uses {
						if u == sc.CapRef {
							found = true
							break
						}
					}
					if !found {
						emit("v3/site-uses", fmt.Sprintf("Effect site uses %q outside Uses", sc.CapRef), "declare the capability in Uses or remove the call")
					}
				}
			}
			if (sc.Verb == "Effect" || sc.Verb == "Load") && sc.Site == "" {
				emit("v3/site-uses", sc.Verb+" site name is not a provable literal", "name sites with Site(\"...\") literals so admission can pin identity")
			}
		}
	}
	// R7: Class A provider access.
	if r.Kind == V3Query || r.Kind == V3Command {
		if len(r.Uses) > 0 {
			emit("v3/classa-provider", "Class A declares provider capabilities", "model provider work as async Start per §17.2")
		}
		if r.HandlerBody != nil {
			for _, sc := range scanV3Sites(r.HandlerBody, r.Qualifier) {
				if sc.Verb == "Effect" || sc.Verb == "Load" {
					emit("v3/classa-provider", fmt.Sprintf("Class A handler calls %s", sc.Verb), "Class A sees PostgreSQL only (§17.2)")
				}
			}
		}
	}
	// R9: Batch source presence.
	if r.Kind == V3Batch && !r.BatchSource {
		emit("v3/batch-source", "Batch has no source argument", "pass a source declaring identity/record/cursor per §12.1")
	}
	// R11: Flow handler literal.
	if r.Kind == V3Flow && r.HandlerBody == nil {
		emit("v3/flow-handler", "Flow handler is not a func literal", "pin the handler inline so versions route immutably")
	}
	// Manifest coherence: registration class must sit in a
	// file the manifest binds to that class.
	if !v3ClassBound(m, r.File, r.Kind.V3Class()) {
		emit("v3/class-manifest", fmt.Sprintf("class %s code in a file no workflow binds to %s", r.Kind.V3Class(), r.Kind.V3Class()), "align manifest workflow files/classes with the code")
	}
	return out
}

// checkCapabilityDecls enforces declaration metadata an agent
// relies on: a mutating capability must declare its Limits so
// the runtime can bound provider calls (v3 §11.3).
func checkCapabilityDecls(p v3ParsedFile, used map[string]bool) []Finding {
	var out []Finding
	for _, c := range p.caps {
		out = append(out, validateResolved(c)...)
		// PH3-03 (ARD-5): a capability actually invoked by an operation must
		// name its response projection. Without a schema ID there is no
		// declared data-visibility contract to enforce.
		if used[c.Name] && c.ResponseType == "" {
			out = append(out, Finding{File: p.rel, Rule: "v3/response-projection",
				Message: fmt.Sprintf("capability %q is used by an operation but declares no ResponseType", c.Name),
				Fix:     "set ResponseType (the typed projection returned to callers)"})
		}
	}
	return out
}

// usedCaps is the set of capability identities referenced by any operation's
// Uses: Go identifier names (for R5 declaration resolution) AND the resolved
// capability IDs (for name-keyed metadata rules like response projection).
func usedCaps(parsed []v3ParsedFile) map[string]bool {
	used := map[string]bool{}
	for _, p := range parsed {
		for _, r := range p.regs {
			for _, u := range r.Uses {
				used[u] = true
			}
			for _, u := range r.UsesIDs {
				used[u] = true
			}
		}
	}
	return used
}

// scanNondeterministic reports §18.3-style impurity markers in
// a key-derivation body: time/rand/os/net/exec selectors, go
// statements, and cgo-adjacent imports are out of scope for a
// pure function scan, so receivers/idents alone decide.
func scanNondeterministic(body *ast.BlockStmt) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			add("go statement")
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok {
				switch id.Name {
				case "time", "rand", "os", "net", "exec", "http", "url":
					add(id.Name + "." + x.Sel.Name)
				}
			}
		}
		return true
	})
	return out
}

// checkV3Approvals lints Approval[...]/NewSignal[...] declarations
// (R10 static subset, lint-level per §10.2 SHOULD).
func checkV3Approvals(rel string, f *ast.File) []Finding {
	var out []Finding
	qual, ok := sdkQualifier(f)
	if !ok {
		return out
	}
	emit := func(msg, fix string) {
		out = append(out, Finding{File: rel, Rule: "v3/signal", Message: "Approval: " + msg, Fix: fix})
	}
	for _, vs := range collectV3Signals(f, qual) {
		if vs.IsApproval {
			if vs.TypeArgs != 3 {
				emit(fmt.Sprintf("want 3 type args [I, Decision, View], got %d", vs.TypeArgs), "instantiate Approval with input, decision, and view types")
			}
			if !vs.HasBind {
				emit("missing subject binding (BindTo)", "bind the decision to its subject + view")
			}
			if !vs.HasAuth {
				emit("missing authorization policy (Authorize)", "declare the pure policy function")
			}
			if !vs.HasExp {
				emit("missing expiry (Expires/NoExpiry)", "business expiry is never implicit (§10.1)")
			}
		} else {
			if vs.TypeArgs != 1 {
				emit(fmt.Sprintf("signal %q: want 1 type arg [T], got %d", vs.Name, vs.TypeArgs), "instantiate NewSignal with the value type")
			}
			if vs.Mode == "" {
				emit(fmt.Sprintf("signal %q: missing mode (Once/Repeat)", vs.Name), "delivery mode is never implicit (§10.1)")
			}
			if !vs.HasExp {
				emit(fmt.Sprintf("signal %q: missing expiry (Expires/NoExpiry)", vs.Name), "business expiry is never implicit (§10.1)")
			}
		}
		if vs.AuthBody != nil {
			for _, f := range scanNondeterministic(vs.AuthBody) {
				emit("Authorize closure performs "+f, "Authorize is pure: reads via the policy reader only")
			}
		}
	}
	return out
}

// v3ClassBound reports whether rel sits in a manifest workflow
// file bound to class (glob-aware via matchGlob).
func v3ClassBound(m Manifest, rel, class string) bool {
	matchedAny := false
	for i := range m.Workflows {
		w := &m.Workflows[i]
		for _, g := range w.Files {
			if matchGlob(g, rel) {
				matchedAny = true
				if w.Class == class {
					return true
				}
			}
		}
	}
	// Files no workflow binds are the coverage check's
	// complaint, not v3's (no double jeopardy).
	return !matchedAny
}
