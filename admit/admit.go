// Package admit is Miniapp admission: static rails for Go Miniapps.
// Given a miniapp.json manifest plus a source directory, Check
// enforces, in chain order:
//
//   - Files-glob soundness (recursive `**`, unmatched globs fail)
//   - Build-closure coverage (every compiled main-module .go file
//     matches a workflow glob, else coverage/uncovered)
//   - import boundary (no Studio control-plane packages, no manifest
//     denies; escape only via justified admit:allow comments)
//   - determinism for Class D workflow files (time/math/rand imports
//     banned with selector defense-in-depth incl. method-call and
//     dot-import forms; crypto/rand fails unconditionally until the
//     Phase 4 non-replayed boundary exists)
//   - transport boundary in handler files (no direct network imports,
//     no default-client construction, curated-SDK rules)
//   - crash-test presence for Class D (manifest globs must match)
//   - module allowlist under segment-boundary matching, plus
//     transitive denied-import scanning over `go list -deps`
//   - kernel seal in handler files (pinned kernel allow-list;
//     raw store-bundle constructions denied)
//
// CheckEx adds identity cross-check (manifest id/owner bound to the
// app under review) and M14 crash-test proof (trusted runner report
// with grade gating). Symlinks resolve (loop/depth/escape fail
// loudly). Admission fails closed: every finding blocks, and an
// unverifiable check (missing go tool, unreadable dir) is itself a
// finding.
package admit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
	"golang.org/x/mod/modfile"
)

// Manifest declares one Go Miniapp for admission. Strict JSON:
// unknown fields are rejected so a typo'd key never silently drops
// a gate.
type Manifest struct {
	ID           string            `json:"id"`
	Owner        string            `json:"owner"`
	Workflows    []WorkflowDecl    `json:"workflows"`
	AllowModules []string          `json:"allow_modules"`
	DenyImports  []string          `json:"deny_imports"`
	Contract     *DeclaredContract `json:"contract,omitempty"`
	Credentials  *CredentialsDecl  `json:"credentials,omitempty"`
}

// CredentialsDecl names the secrets a Miniapp needs at
// deploy time (W7). NAMES ONLY — no value field exists, so
// values cannot be smuggled through the manifest (the
// strict decoder rejects any value-shaped key); the owner
// provides values at deploy time outside agent context.
type CredentialsDecl struct {
	Required []string `json:"required"`
}

// WorkflowDecl binds workflow files to a declared class.
type WorkflowDecl struct {
	ID         string   `json:"id"`
	Class      string   `json:"class"`
	Files      []string `json:"files"`
	CrashTests []string `json:"crash_tests"`
	// Substrate declares the execution substrate (go|river|dbos|pgnative).
	// ADRRef points (submission-relative) at the DBOS evaluation record;
	// required when Substrate is dbos. Both added by TB6 (Technology
	// Boundary); empty values fail closed for classified workflows.
	Substrate string `json:"substrate,omitempty"`
	ADRRef    string `json:"adr_ref,omitempty"`
	// Database declares the database substrate; "neon" is the only
	// supported value (TB6).
	Database string `json:"database,omitempty"`
	// Role and Target bind the workflow to the numbered application
	// role and Fly target (G3-03, EX-08/EX-13): Role ∈ 2a|2b|ui-edge,
	// Target ∈ sprite|machine|local. Required for classified
	// workflows (A/B/C/D); combinations are matrix-checked by
	// checkRoleTarget. IsolatedTask marks dispatch-isolated task
	// execution, which binds to Sprite regardless of role (2a/2b).
	Role         string `json:"role,omitempty"`
	Target       string `json:"target,omitempty"`
	IsolatedTask bool   `json:"isolated_task,omitempty"`
	// EgressRestricted declares the workload requires an
	// enforceable egress restriction (G4-07, EX-05). Admission
	// denies it on targets with no enforceable egress point
	// (machine/local); sprite targets bind via the owned
	// NetworkPolicy layer (fly egress validation/default-deny).
	EgressRestricted bool `json:"egress_restricted,omitempty"`
	// OneShot declares one-shot execution mode. DISABLED in
	// v0.2.0 (G4-03 kill-switch DEFER): admission rejects any
	// workflow setting it. See
	// docs/architecture/g4-03-oneshot-decision.md.
	OneShot bool `json:"one_shot,omitempty"`
}

// Finding is one rails violation with its fix.
type Finding struct {
	File    string
	Line    int
	Rule    string
	Message string
	Fix     string
}

func (f Finding) String() string {
	where := f.File
	if f.Line > 0 {
		where = fmt.Sprintf("%s:%d", f.File, f.Line)
	}
	return fmt.Sprintf("%s [%s] %s (fix: %s)", where, f.Rule, f.Message, f.Fix)
}

// studioModule is the canonical Studio module path the handoff
// boundary guards.
const studioModule = "github.com/PithomLabs/miniapp-studio"

// studioContractPkgs is the pinned allow-list for Studio imports in
// Miniapp files: the spec contract language (exact package paths —
// a new pinned-area subpackage fails the completeness test until
// explicitly classified). Everything else under miniapp-studio/ is
// denied (M13 default-deny inversion — the boundary fails closed
// for new packages). allow_modules never overrides this:
// self-service listing cannot grant handoff authority (only a
// justified admit:allow escapes, line by line).
//
// durable/ left this map with WU-RIVER-MOVE (now miniapp-studio/
// t1/durable). Since G7 the T1 subtree sits inside isStudioPath
// but is explicitly carved out of this rule in
// importDeniedByBoundary: minis import the T1 module directly,
// allowed unless manifest-denied, judged by manifest +
// classbind + transitive rules. The original pin rationale
// stands relocated — minis author Class D steps against its
// types (Define/Step/StepCtx/EffectKey); host power inside
// (PGStore, MigrateUp, DueWakeups sweep) still needs a pool
// the handler surface never provides (RU-A8). Symbol-level
// fencing rides RTD4 if live evidence demands it. Kernel paths
// are carved out the same way (judged by kernel rules).
var studioContractPkgs = map[string]bool{
	studioModule + "/spec": true,
	// The v3 authoring SDK is Miniapp-facing by design
	// (plan2 V2P2-06): generated code MUST import it to
	// declare operations. It is stdlib-only and holds no
	// control-plane authority (registration shapes +
	// fail-fast validation; execution panics without the
	// P3 runtime), so it belongs on the contract side of
	// the handoff boundary — unlike every other Studio
	// package, which stays denied.
	studioModule + "/sdk": true,
}

// isStudioPath reports whether an import path belongs to the Studio
// module (root or below).
func isStudioPath(p string) bool {
	return p == studioModule || strings.HasPrefix(p, studioModule+"/")
}

// studioImportAllowed reports whether a Studio import is contract
// language. Non-Studio paths are not this predicate's job (true).
func studioImportAllowed(p string) bool {
	if !isStudioPath(p) {
		return true
	}
	return studioContractPkgs[p]
}

// importDeniedByBoundary reports whether an import path violates the
// handoff boundary: non-contract Studio paths always; manifest
// denies by substring match. Kernel and T1 subtrees live under
// miniapp-studio/ since G7 but are NOT judged here — kernel
// rules (handler allow-list) own kernel paths and manifest +
// classbind + transitive rules own t1 paths. Manifest denies
// below still apply to every path, including those families.
func importDeniedByBoundary(p string, denyImports []string) bool {
	if isStudioPath(p) && !isKernelPath(p) && !isT1Path(p) {
		return !studioContractPkgs[p]
	}
	for _, d := range denyImports {
		if d != "" && strings.Contains(p, d) {
			return true
		}
	}
	return false
}

// matchesDenyImports reports whether p matches an EXPLICIT manifest denial
// (substring semantics, preserving the documented manifest contract).
func matchesDenyImports(p string, denyImports []string) bool {
	for _, d := range denyImports {
		if d != "" && strings.Contains(p, d) {
			return true
		}
	}
	return false
}

// allowPrefix marks a justified escape hatch. The comment must sit
// on the flagged line with non-empty reason text after the prefix.
const allowPrefix = "admit:allow"

// Check validates manifestBytes against srcDir and returns every
// finding. Empty findings = admitted. A non-nil error means the
// check itself could not run (also blocking, reported distinctly).
// Check is the legacy entry: no identity cross-check, no crash
// proof. CLI verbs use CheckEx.
func Check(manifestBytes []byte, srcDir string) ([]Finding, error) {
	return CheckEx(manifestBytes, srcDir, CheckOptions{})
}

// CheckOptions extends Check with identity binding and crash proof.
type CheckOptions struct {
	// AppID/Owner cross-check the manifest's self-declared id/owner
	// (empty values skip that side — review renders them as
	// attribution, so they must never be self-declared).
	AppID string
	Owner string
	// Tags selects the build configuration for closure recompute.
	Tags string
	// Crash is the runner's crash-test evidence (nil = none
	// presented). Required when RequireCrash is set.
	Crash *CrashEvidence
	// RequireCrash enforces M14 crash-test proof for Class D
	// workflows (validate/review/approve set it; bare Check does
	// not).
	RequireCrash bool
	// EnforceGrade restricts crash evidence to security-grade
	// (the H1 approval gate; dev iteration leaves it false).
	EnforceGrade bool
	// SpecRaw carries the MiniappSpec document for the class-binding
	// cross-check (spec ↔ manifest ↔ source ↔ runtime). Empty skips
	// the check (existing callers unaffected); set, the spec must
	// validate or the check itself errors (blocking).
	SpecRaw []byte
	// FrameworkRoot is an EXPLICIT local development checkout. Supplying it
	// opts into UNRELEASED development provenance (canonical module
	// directories under this root); it is never production identity.
	FrameworkRoot string
	// ReleaseLock is the operator-supplied release anchor used when
	// FrameworkRoot is empty: the expected framework module identities. The
	// shipped modules.lock inside the authenticated root module supplies the
	// nested identities and this lock supplies the independent root checksum.
	ReleaseLock ModulesLock
	// RuntimeProfile is the deployment's versioned runtime policy
	// document (mirrors sdk/policy.Profile). Nil skips; present but
	// empty fails closed (v3/tx-policy).
	RuntimeProfile []byte
}

// CheckEx is Check plus identity cross-check and M14 crash proof.
func CheckEx(manifestBytes []byte, srcDir string, o CheckOptions) ([]Finding, error) {
	m, err := DecodeManifest(manifestBytes)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(srcDir)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("admit: source dir %q unreadable", srcDir)
	}
	var out []Finding
	if o.AppID != "" && m.ID != o.AppID {
		out = append(out, Finding{File: "miniapp.json", Rule: "manifest/identity",
			Message: fmt.Sprintf("manifest id %q does not match app %q", m.ID, o.AppID),
			Fix:     "align the manifest id with the app under review"})
	}
	if o.Owner != "" && m.Owner != o.Owner {
		out = append(out, Finding{File: "miniapp.json", Rule: "manifest/identity",
			Message: fmt.Sprintf("manifest owner %q does not match tenant %q", m.Owner, o.Owner),
			Fix:     "align the manifest owner with the calling tenant"})
	}
	// G3-01: the canonical EX policy registry must itself be valid;
	// admission on a broken policy source of truth fails closed.
	out = append(out, checkEXRegistry()...)
	for i := range m.Workflows {
		w := &m.Workflows[i]
		switch w.Class {
		case "A", "B", "C", "D":
		default:
			out = append(out, Finding{File: "miniapp.json", Rule: "manifest/class",
				Message: fmt.Sprintf("workflow %q class %q not in A|B|C|D", w.ID, w.Class),
				Fix:     "declare the execution class the code actually implements"})
		}
	}
	out = append(out, checkCredentials(m)...)
	// R12 runtime policy: enforced when the caller presents the
	// deployment profile document (the document sdk/policy also
	// validates). Nil stays skipped so existing callers keep their
	// behavior; a present-but-empty profile fails closed.
	if o.RuntimeProfile != nil {
		out = append(out, CheckRuntimePolicy(o.RuntimeProfile)...)
	}
	files, err := goFiles(srcDir)
	if err != nil {
		return nil, err
	}
	out = append(out, checkGlobs(m, files)...)
	out = append(out, checkV3Suite(m, srcDir, files, o.Tags)...)
	out = append(out, checkImports(m, srcDir, files)...)
	out = append(out, checkDeterminism(m, srcDir, files)...)
	out = append(out, checkIdentity(srcDir, files)...)
	out = append(out, checkConfig(srcDir, files)...)
	out = append(out, checkTransport(m, srcDir, files)...)
	out = append(out, checkCrashTests(m, files)...)
	mainMod := mainModulePath(srcDir)
	if pkgs, bad := loadDepClosure(srcDir); bad != nil {
		out = append(out, *bad)
	} else {
		out = append(out, checkModules(m, mainMod, pkgs)...)
		prov, pf := provenanceFor(pkgs, srcDir, o)
		out = append(out, pf...)
		out = append(out, checkTransitive(m, mainMod, prov, pkgs)...)
	}
	out = append(out, checkKernel(m, srcDir, files)...)
	if len(o.SpecRaw) != 0 {
		bindings, err := checkClassBinding(o.SpecRaw, m, srcDir, files)
		if err != nil {
			return nil, err
		}
		out = append(out, bindings...)
	}
	// Manifest↔source code consistency runs unconditionally (TB6/R18):
	// it needs no spec document, and production validate never passes one.
	out = append(out, checkRunnerUsage(m, srcDir, files)...)
	// Coverage runs only on an otherwise-clean verdict: precise
	// rule findings preempt the closure enumeration (a workspace
	// that already fails admission needs fixes first), while a
	// clean ruleset with an uncovered compiled file still fails
	// loudly below. Any passing verdict therefore ran coverage.
	if len(out) == 0 {
		out = append(out, checkCoverage(m, srcDir, o.Tags)...)
	}
	// Crash proof runs only on an otherwise-clean verdict: precise
	// rule findings preempt the digest computation (a workspace that
	// already fails admission needs fixes, not a closure), while a
	// digest failure on clean rules still blocks loudly.
	if o.RequireCrash && len(out) == 0 {
		live, err := Digest(srcDir, o.Tags)
		if err != nil {
			return nil, err
		}
		out = append(out, verifyCrashProof(m, srcDir, files, live, o.Crash, o.EnforceGrade)...)
	}
	// Substrate runs last by design (TB6/R16; placement revisited at
	// RTD4 when pending disappeared): transition findings no longer exist
	// — every remaining substrate finding is precise — but admission
	// verdicts are binary (any finding rejects), so placement no longer
	// affects outcomes, only finding order. Kept last deliberately:
	// moving it would churn exact-assertion tests for zero verdict change.
	// G3-03 role/target (EX-08/EX-13) runs just before substrate so
	// its findings precede substrate's deliberately-last block.
	out = append(out, checkRoleTarget(m)...)
	out = append(out, checkEgress(m)...)
	out = append(out, checkOneShotDisabled(m)...)
	out = append(out, checkRoleSourceImports(m, srcDir, files)...)
	out = append(out, checkSubstrate(m, srcDir)...)
	return out, nil
}

// checkCredentials validates the deploy-time credentials
// clause (W7): absent is fine (no secrets needed); present
// requires a non-empty deduped list of well-formed secret
// names (the shared secrets rule). Values can never appear
// here — the struct has no value field and the strict
// decoder rejects value-shaped keys.
func checkCredentials(m Manifest) []Finding {
	if m.Credentials == nil {
		return nil
	}
	var out []Finding
	seen := map[string]bool{}
	for _, name := range m.Credentials.Required {
		switch {
		case name == "":
			out = append(out, Finding{File: "miniapp.json", Rule: "manifest/credentials",
				Message: "credentials.required holds an empty name",
				Fix:     "remove it or name the secret the deploy must inject"})
		case !secrets.ValidName(name):
			out = append(out, Finding{File: "miniapp.json", Rule: "manifest/credentials",
				Message: fmt.Sprintf("credentials.required name %q malformed (want ^[A-Z][A-Z0-9_]*$)", name),
				Fix:     "rename to a well-formed secret variable name"})
		case seen[name]:
			out = append(out, Finding{File: "miniapp.json", Rule: "manifest/credentials",
				Message: fmt.Sprintf("credentials.required names %q twice", name),
				Fix:     "list each secret once"})
		default:
			seen[name] = true
		}
	}
	if len(m.Credentials.Required) == 0 {
		out = append(out, Finding{File: "miniapp.json", Rule: "manifest/credentials",
			Message: "credentials clause present but required is empty",
			Fix:     "drop the clause or list the secrets the deploy must inject"})
	}
	return out
}

// DecodeManifest parses one manifest strictly: unknown fields
// rejected AND trailing data rejected (a second value must hit EOF —
// Decoder.More is unreliable for this).
func DecodeManifest(raw []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("admit: manifest: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return Manifest{}, fmt.Errorf("admit: manifest: trailing data after JSON document")
		}
		return Manifest{}, fmt.Errorf("admit: manifest: %w", err)
	}
	if strings.TrimSpace(m.ID) == "" || strings.TrimSpace(m.Owner) == "" {
		return Manifest{}, fmt.Errorf("admit: manifest id and owner required")
	}
	return m, nil
}

// ReadManifestFile reads a workspace manifest with classified errors:
// NotExist means absent (callers take the no-manifest path); every
// other error fails closed (a workspace whose manifest cannot be
// read is never treated as manifest-less).
func ReadManifestFile(appDir string) (raw []byte, present bool, err error) {
	raw, err = os.ReadFile(filepath.Join(appDir, "miniapp.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("admit: read miniapp.json: %w", err)
	}
	return raw, true, nil
}

// maxSymlinkHops caps symlink resolution depth: deeper chains are
// rejected loudly (fail closed — unbounded resolution is a hang
// vector).
const maxSymlinkHops = 8

// goFiles lists .go files under dir (relative paths), tests included
// (rules decide per-file applicability). Symlinks RESOLVE (default):
// a symlinked file's content scans under its link path, and symlinked
// directories descend. Loops and over-deep chains are loud blocking
// errors; links escaping the workspace are rejected (outside content
// must never scan under an inside name). vendor/ and dot-dirs stay
// skipped. Paths report via the LINK (workspace-relative, glob
// matchable); content reads follow the link.
func goFiles(dir string) ([]string, error) {
	return walkFiltered(dir, func(name string) bool { return strings.HasSuffix(name, ".go") }, false)
}

// walkFiltered shares goFiles' traversal (root evaluation,
// symlink/loop/escape rules, dot-dir skips) with a
// caller-chosen file predicate. vendor/ is skipped UNLESS
// includeVendor: linters must not judge third-party code,
// but the identity digest must cover every shipped byte
// (W6-followup: offline-vendor model — vendored deps are
// snapshot content, excluded from judgment, included in
// identity).
func walkFiltered(dir string, keep func(name string) bool, includeVendor bool) ([]string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	// Evaluate the root: temp dirs may themselves sit under a
	// symlink (/var -> /private/var), and resolved entries must
	// compare against the same base.
	if eval, err := filepath.EvalSymlinks(abs); err == nil {
		abs = eval
	}
	var out []string
	// walk carries two paths: fs (where bytes are read, links
	// resolved) and link (the workspace-relative display path
	// through the links taken — what globs match and findings
	// report). Every reachable name is reported (a DAG-linked file
	// scans under each of its names — deterministic and complete,
	// never order-dependent); cycles terminate via the ancestor
	// chain, which errors loudly.
	var walk func(fs, link string, hops int, chain []string) error
	walk = func(fs, link string, hops int, chain []string) error {
		entries, err := os.ReadDir(fs)
		if err != nil {
			return err
		}
		for _, e := range entries {
			name := e.Name()
			if (!includeVendor && name == "vendor") || strings.HasPrefix(name, ".") {
				continue
			}
			p := filepath.Join(fs, name)
			linkPath := filepath.Join(link, name)
			entryHops := hops
			if e.Type()&os.ModeSymlink != 0 {
				if hops+1 > maxSymlinkHops {
					return fmt.Errorf("admit: symlink depth exceeds %d at %s", maxSymlinkHops, linkPath)
				}
				resolved, err := filepath.EvalSymlinks(p)
				if err != nil {
					return fmt.Errorf("admit: symlink %s: %w", linkPath, err)
				}
				if !isUnder(abs, resolved) {
					return fmt.Errorf("admit: symlink %s escapes the workspace", linkPath)
				}
				for _, anc := range chain {
					if anc == resolved {
						return fmt.Errorf("admit: symlink loop at %s", linkPath)
					}
				}
				p = resolved
				entryHops = hops + 1
			}
			st, err := os.Stat(p)
			if err != nil {
				return err
			}
			if st.IsDir() {
				if err := walk(p, linkPath, entryHops, append(chain, p)); err != nil {
					return err
				}
				continue
			}
			if keep(name) {
				rel, err := filepath.Rel(abs, linkPath)
				if err != nil {
					return err
				}
				out = append(out, rel)
			}
		}
		return nil
	}
	if err := walk(abs, abs, 0, []string{abs}); err != nil {
		return nil, err
	}
	return out, nil
}

// allowLines returns the set of 1-based line numbers carrying a
// non-empty admit:allow justification in one file's comments.
func allowLines(fset *token.FileSet, f *ast.File) map[int]bool {
	out := map[int]bool{}
	for _, group := range f.Comments {
		for _, c := range group.List {
			text := strings.TrimPrefix(c.Text, "//")
			text = strings.TrimSpace(text)
			if !strings.HasPrefix(text, allowPrefix) {
				continue
			}
			if strings.TrimSpace(strings.TrimPrefix(text, allowPrefix)) == "" {
				continue // empty justification does not count
			}
			out[fset.Position(c.Pos()).Line] = true
		}
	}
	return out
}

func parseOne(fset *token.FileSet, path string) (*ast.File, error) {
	return parser.ParseFile(fset, path, nil, parser.ParseComments)
}

// checkImports denies handoff-boundary imports in non-test files,
// minus justified escapes: non-contract Studio packages (pinned
// allow — spec only; genbuild removed in v0.2.0 G0) plus
// manifest-denied substrings.
func checkImports(m Manifest, srcDir string, files []string) []Finding {
	var out []Finding
	fset := token.NewFileSet()
	for _, rel := range files {
		if strings.HasSuffix(rel, "_test.go") {
			continue
		}
		f, err := parseOne(fset, filepath.Join(srcDir, rel))
		if err != nil {
			out = append(out, Finding{File: rel, Rule: "imports/parse",
				Message: fmt.Sprintf("unparsable: %v", err), Fix: "fix the syntax error"})
			continue
		}
		allowed := allowLines(fset, f)
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if !importDeniedByBoundary(p, m.DenyImports) {
				continue
			}
			line := fset.Position(imp.Pos()).Line
			if allowed[line] {
				continue
			}
			out = append(out, Finding{File: rel, Line: line, Rule: "imports/denied",
				Message: fmt.Sprintf("import %q crosses the handoff boundary", p),
				Fix:     "remove it, or justify with // admit:allow <reason> on this line"})
		}
	}
	return out
}

// nondetCalls are wall-clock and math/rand selectors forbidden in
// Class D workflow bodies.
var nondetCalls = map[string]map[string]bool{
	"time": {"Now": true, "Since": true, "Until": true},
	"rand": {"Int": true, "Int31": true, "Int31n": true, "Int63": true,
		"Intn": true, "Float32": true, "Float64": true, "NormFloat64": true,
		"ExpFloat64": true, "Perm": true, "Read": true, "Seed": true,
		"Shuffle": true, "Uint32": true, "Uint64": true, "Uint": true},
}

// localImportNames resolves one file's import paths by local ident
// (explicit name, dot, or trailing path segment).
func localImportNames(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		} else if i := strings.LastIndex(p, "/"); i >= 0 {
			name = p[i+1:]
		} else {
			name = p
		}
		out[name] = p
	}
	return out
}

// checkDeterminism forbids wall-clock/math-rand in Class D workflow
// files at THREE layers: (1) the IMPORTS themselves (no spelling
// evades an import ban — method calls through rand.New values and
// dot-imported bare calls are unreachable without the import);
// (2) selector checks as defense-in-depth, extended to method-call
// form (tracked rand.Rand values) and dot-imported bare calls;
// (3) crypto/rand use fails UNCONDITIONALLY (no admit:allow escape —
// a comment is assertion, not proof — until the Phase 4
// non-replayed boundary exists). Layers 1–2 honor per-line
// justification; layer 3 never does.
func checkDeterminism(m Manifest, srcDir string, files []string) []Finding {
	var dGlobs []string
	for _, w := range m.Workflows {
		if w.Class == "D" {
			dGlobs = append(dGlobs, w.Files...)
		}
	}
	if len(dGlobs) == 0 {
		return nil
	}
	var out []Finding
	fset := token.NewFileSet()
	for _, rel := range files {
		if strings.HasSuffix(rel, "_test.go") || !matchAny(dGlobs, rel) {
			continue
		}
		f, err := parseOne(fset, filepath.Join(srcDir, rel))
		if err != nil {
			continue // imports/parse already reported it
		}
		names := localImportNames(f)
		allowed := allowLines(fset, f)
		out = append(out, checkDeterminismImports(rel, fset, f, allowed)...)
		out = append(out, checkDeterminismCalls(rel, fset, f, names, allowed)...)
	}
	return out
}

// checkDeterminismImports bans math/rand and time imports in Class D
// files (justifiable per line — the escape documents injection).
func checkDeterminismImports(rel string, fset *token.FileSet, f *ast.File, allowed map[int]bool) []Finding {
	var out []Finding
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		if p != "time" && p != "math/rand" {
			continue
		}
		line := fset.Position(imp.Pos()).Line
		if allowed[line] {
			continue
		}
		out = append(out, Finding{File: rel, Line: line, Rule: "determinism/import",
			Message: fmt.Sprintf("import %q is nondeterministic in Class D", p),
			Fix:     "inject time/randomness (caller clock/seeded source) or justify with // admit:allow <reason>"})
	}
	return out
}

// randConstructors are math/rand calls producing *Rand values whose
// methods must be tracked (the method-call evasion close).
var randConstructors = map[string]bool{"New": true, "NewSource": true}

// cryptoRandCalls are crypto/rand's package-level functions (the
// dot-import attribution set — builtins and file-local calls never
// match).
var cryptoRandCalls = map[string]bool{"Int": true, "Prime": true, "Rand": true, "Read": true}

// checkDeterminismCalls is the selector layer: package-qualified
// calls, method calls on tracked rand values, dot-imported bare
// calls, and unconditional crypto/rand use.
func checkDeterminismCalls(rel string, fset *token.FileSet, f *ast.File, names map[string]string, allowed map[int]bool) []Finding {
	var out []Finding
	// Track idents constructed from rand.New/rand.NewSource.
	randVals := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, rhs := range assign.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				continue
			}
			if names[id.Name] != "math/rand" || !randConstructors[sel.Sel.Name] {
				continue
			}
			if i < len(assign.Lhs) {
				if lhs, ok := assign.Lhs[i].(*ast.Ident); ok {
					randVals[lhs.Name] = true
				}
			}
			// Multi-valued RHS with fewer LHS (e.g. f() unpacked)
			// cannot attribute positionally — ignored (the import
			// ban above already fails the file closed).
		}
		return true
	})
	// Value-spec form: var r = rand.New(...).
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, v := range spec.Values {
			call, ok := v.(*ast.CallExpr)
			if !ok {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				continue
			}
			if names[id.Name] != "math/rand" || !randConstructors[sel.Sel.Name] {
				continue
			}
			if i < len(spec.Names) {
				randVals[spec.Names[i].Name] = true
			}
		}
		return true
	})
	dotRand := names["."] == "math/rand"
	dotTime := names["."] == "time"
	dotCrypto := names["."] == "crypto/rand"
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			id, ok := n.X.(*ast.Ident)
			if !ok {
				return true
			}
			p := names[id.Name]
			bad := (p == "time" && nondetCalls["time"][n.Sel.Name]) ||
				(p == "math/rand" && nondetCalls["rand"][n.Sel.Name]) ||
				(randVals[id.Name] && nondetCalls["rand"][n.Sel.Name])
			if bad {
				line := fset.Position(n.Pos()).Line
				if !allowed[line] {
					out = append(out, Finding{File: rel, Line: line, Rule: "determinism",
						Message: fmt.Sprintf("%s.%s is nondeterministic in Class D", id.Name, n.Sel.Name),
						Fix:     "inject time/randomness (caller clock/seeded source) or justify with // admit:allow <reason>"})
				}
				return true
			}
			// crypto/rand: ANY use fails unconditionally — calls
			// (Read/Int/Prime/Rand) and Reader references alike.
			// NO admit:allow escape exists for this rule.
			if p == "crypto/rand" {
				line := fset.Position(n.Pos()).Line
				out = append(out, Finding{File: rel, Line: line, Rule: "determinism/cryptorand",
					Message: fmt.Sprintf("%s.%s: crypto/rand use in Class D fails admission until the Phase 4 non-replayed boundary exists", id.Name, n.Sel.Name),
					Fix:     "remove it; no comment escape exists for this rule"})
			}
		case *ast.CallExpr:
			// Dot-imported bare calls: the callee ident IS the
			// package member (a same-file redefinition would not
			// compile, so attribution is sound).
			id, ok := n.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			switch {
			case dotRand && nondetCalls["rand"][id.Name]:
				line := fset.Position(n.Pos()).Line
				if !allowed[line] {
					out = append(out, Finding{File: rel, Line: line, Rule: "determinism",
						Message: fmt.Sprintf("dot-imported %s is nondeterministic in Class D", id.Name),
						Fix:     "inject randomness (seeded source) or justify with // admit:allow <reason>"})
				}
			case dotTime && nondetCalls["time"][id.Name]:
				line := fset.Position(n.Pos()).Line
				if !allowed[line] {
					out = append(out, Finding{File: rel, Line: line, Rule: "determinism",
						Message: fmt.Sprintf("dot-imported %s is nondeterministic in Class D", id.Name),
						Fix:     "inject time (caller clock) or justify with // admit:allow <reason>"})
				}
			case dotCrypto && cryptoRandCalls[id.Name]:
				line := fset.Position(n.Pos()).Line
				out = append(out, Finding{File: rel, Line: line, Rule: "determinism/cryptorand",
					Message: fmt.Sprintf("dot-imported %s: crypto/rand use in Class D fails admission until the Phase 4 non-replayed boundary exists", id.Name),
					Fix:     "remove it; no comment escape exists for this rule"})
			}
		}
		return true
	})
	return out
}

// checkIdentity enforces Identity Rules v1 rule 1 (G1-03) in every
// Miniapp class: sdk.Site names and sdk.SiteFor prefixes MUST be
// string literals. A computed site is never stable across
// refactors/reorders (loops must use SiteFor with an immutable
// occurrence key — the KEY stays dynamic by design; only the
// fixed parts are pinned here). Matches aliased + dot imports;
// per-line `// admit:allow <reason>` escapes with justification
// (e.g. const indirection — the checker cannot resolve consts,
// so the author asserts stability explicitly).
func checkIdentity(srcDir string, files []string) []Finding {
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
		names := localImportNames(f)
		allowed := allowLines(fset, f)
		out = append(out, checkIdentitySites(rel, fset, f, names, allowed)...)
	}
	return out
}

// checkIdentitySites flags non-literal Site names / SiteFor prefixes
// plus bare (aliased) constructor references outside call position.
func checkIdentitySites(rel string, fset *token.FileSet, f *ast.File, names map[string]string, allowed map[int]bool) []Finding {
	var out []Finding
	isSDK := func(sel *ast.SelectorExpr) (string, bool) {
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		if names[id.Name] != sdkImportPath {
			return "", false
		}
		if sel.Sel.Name != "Site" && sel.Sel.Name != "SiteFor" {
			return "", false
		}
		return sel.Sel.Name, true
	}
	dotSDK := names["."] == sdkImportPath
	// verbSiteArg maps sdk verb constructors to their site
	// argument index (F5: verb hooks take plain site strings,
	// so a computed raw-string site would compile, run, and
	// evade the Site()/SiteFor() check — silently splitting one
	// logical effect into two EffectIDs).
	verbSiteArg := map[string]int{
		"Start": 1, "Deliver": 2, "DeliverEvent": 2,
		"Effect": 1, "Load": 1, "LoadAs": 1,
		"Tx": 1, "TxAs": 1, "TxApproval": 1, "TxApprovalAs": 1,
		"Wait": 1, "WaitAs": 1, "Sleep": 1,
	}
	// callFunName unwraps (possibly generic-instantiated) call
	// targets to a bare function name + whether it is
	// sdk-attributed (any import alias, or dot-imported).
	callFunName := func(fun ast.Expr) (string, bool) {
		for {
			switch f := fun.(type) {
			case *ast.IndexExpr:
				fun = f.X // generic instantiation: Start[T](...)
			case *ast.IndexListExpr:
				fun = f.X
			case *ast.SelectorExpr:
				id, ok := f.X.(*ast.Ident)
				if !ok {
					return "", false
				}
				if names[id.Name] != sdkImportPath {
					return "", false
				}
				return f.Sel.Name, true
			case *ast.Ident:
				if !dotSDK {
					return "", false
				}
				return f.Name, true
			default:
				return "", false
			}
		}
	}
	// isSiteCall reports Site()/SiteFor() targets (nested site
	// constructors inside verb args are visited by the same
	// walk, so their fixed parts are checked as usual).
	isSiteCall := func(arg ast.Expr) bool {
		call, ok := arg.(*ast.CallExpr)
		if !ok {
			return false
		}
		name, ok := callFunName(call.Fun)
		return ok && (name == "Site" || name == "SiteFor")
	}
	// callFuns marks selector exprs consumed as call targets, so
	// the aliasing check below does not re-flag checked calls.
	callFuns := map[*ast.SelectorExpr]bool{}
	flag := func(pos token.Pos, msg, fix string) {
		line := fset.Position(pos).Line
		if allowed[line] {
			return
		}
		out = append(out, Finding{File: rel, Line: line, Rule: "identity/site-literal",
			Message: msg, Fix: fix})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// sdk.Site(…)/sdk.SiteFor(…) selector form (any alias).
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if ctor, ok := isSDK(sel); ok {
				callFuns[sel] = true
				if len(call.Args) == 0 {
					return true // arity is the compiler's job
				}
				if lit, ok := call.Args[0].(*ast.BasicLit); !ok || lit.Kind != token.STRING {
					flag(call.Pos(),
						fmt.Sprintf("%s fixed part must be a string literal (computed sites are never stable)", ctor),
						"use Site(\"name\") / SiteFor(\"prefix\", key); justify const indirection with // admit:allow <reason>")
				}
				return true
			}
		}
		// Dot-imported bare calls.
		if id, ok := call.Fun.(*ast.Ident); ok && dotSDK && (id.Name == "Site" || id.Name == "SiteFor") {
			if len(call.Args) == 0 {
				return true
			}
			if lit, ok := call.Args[0].(*ast.BasicLit); !ok || lit.Kind != token.STRING {
				flag(call.Pos(),
					fmt.Sprintf("dot-imported %s fixed part must be a string literal", id.Name),
					"use a literal; justify indirection with // admit:allow <reason>")
			}
		}
		// F5: verb site args (any alias, generic or plain,
		// dot-imported or qualified) must be string literals
		// or Site()/SiteFor() calls — a computed raw string
		// would silently fork the effect's identity.
		if name, ok := callFunName(call.Fun); ok {
			if idx, isVerb := verbSiteArg[name]; isVerb {
				if idx < len(call.Args) {
					arg := call.Args[idx]
					lit, isLit := arg.(*ast.BasicLit)
					if (!isLit || lit.Kind != token.STRING) && !isSiteCall(arg) {
						flag(call.Pos(),
							fmt.Sprintf("%s site argument must be a string literal or Site()/SiteFor() (computed sites fork effect identity)", name),
							"use a literal site or sdk.Site(\"name\"); justify const indirection with // admit:allow <reason>")
					}
				}
			}
		}
		return true
	})
	// Aliasing close: a bare sdk.Site/SiteFor reference outside
	// call position (stored, passed, wrapped) evades the arg check.
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || callFuns[sel] {
			return true
		}
		if ctor, ok := isSDK(sel); ok {
			flag(sel.Pos(),
				fmt.Sprintf("bare %s reference (aliasing evades the literal check)", ctor),
				"call Site()/SiteFor() directly with a literal; justify with // admit:allow <reason>")
		}
		return true
	})
	return out
}

// networkImportDeny is the curated transport denylist (ONE const
// block with per-entry rationale): handler files must not import
// these, exactly or under (segment-boundary prefix — net/* is
// network-capable whether the entry names it or a parent).
//
//   - net/http, net: the standard HTTP client/server + dialers.
//   - crypto/tls: raw TLS sessions (a bypass transport).
//   - syscall: raw sockets (and everything else raw).
//   - os/exec: shelling to curl/wget (a bypass transport).
//   - golang.org/x/net/*: the extended network stack.
//   - resty, fasthttp, req, gentleman, sling, grequests, heimdall,
//     pester: third-party HTTP clients (bypass transports).
var networkImportDeny = []string{
	"net/http",
	"net",
	"crypto/tls",
	"syscall",
	"os/exec",
	"golang.org/x/net",
	"github.com/go-resty/resty",
	"github.com/valyala/fasthttp",
	"github.com/imroc/req",
	"github.com/h2non/gentleman",
	"github.com/dghubble/sling",
	"github.com/levigross/grequests",
	"github.com/gojek/heimdall",
	"github.com/sethgrid/pester",
}

// httpDirectUse bans default-client selectors on net/http uses that
// survive an escaped import (defense in depth — the import ban above
// normally fires first).
var httpDirectUse = map[string]bool{
	"DefaultClient": true, "DefaultTransport": true,
	"Get": true, "Post": true, "Head": true, "PostForm": true,
}

// sdkCuration names one SDK's authorized transport-injection form:
// default constructions are findings, injector-form calls pass. Each
// entry ships its positive + negative fixtures with the curation.
type sdkCuration struct {
	// ImportPath is the SDK's import prefix (exact or under).
	ImportPath string
	// Injector is the constructor taking the framework-provided
	// instrumented transport (informational — anything but a
	// default construction passes).
	Injector string
	// DefaultCtors are banned default constructors on the SDK's
	// local import name.
	DefaultCtors []string
}

// curatedSDKs is the SDK curation list. It STARTS EMPTY: no provider
// integrations exist in this program, so no SDK is authorized for
// handler use yet. Curation is a deliberate per-SDK act (name the
// SDK, its transport-injection API, and both fixture shapes) —
// allow-listing a module (M8) never implies transport authorization.
// Tests inject stub entries to prove the fixture shape.
var curatedSDKs = map[string]sdkCuration{}

// checkTransport enforces the closure-2 effect path in handler files
// (the union of every workflow's files globs): no direct network
// imports, no default-client construction, no uncurated-SDK default
// construction. Provider calls from handlers MUST go through the
// attempt context's instrumented client (RU-A8) — a path this rule
// protects by denying every other construction.
//
// Residuals (documented, not silent): workspace helpers OUTSIDE
// workflow globs are not transport-scanned — but since the H2
// coverage rule they cannot hide either (an unmatched compiled
// file fails admission via coverage/uncovered until a glob covers
// it); provider-SDK-internal transports need per-SDK curation (the
// curated-constructor follow-up).
func checkTransport(m Manifest, srcDir string, files []string) []Finding {
	var globs []string
	for _, w := range m.Workflows {
		globs = append(globs, w.Files...)
	}
	if len(globs) == 0 {
		return nil
	}
	var out []Finding
	fset := token.NewFileSet()
	for _, rel := range files {
		if strings.HasSuffix(rel, "_test.go") || !matchAny(globs, rel) {
			continue
		}
		f, err := parseOne(fset, filepath.Join(srcDir, rel))
		if err != nil {
			continue // imports/parse already reported it
		}
		names := localImportNames(f)
		allowed := allowLines(fset, f)
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			hit := ""
			for _, d := range networkImportDeny {
				if p == d || strings.HasPrefix(p, d+"/") {
					hit = d
					break
				}
			}
			if hit == "" {
				continue
			}
			line := fset.Position(imp.Pos()).Line
			if allowed[line] {
				continue
			}
			out = append(out, Finding{File: rel, Line: line, Rule: "transport/denied-import",
				Message: fmt.Sprintf("import %q is network-capable (denylist: %s); handlers must use the attempt context's instrumented client", p, hit),
				Fix:     "route provider calls through AttemptCtx (minirun) or justify with // admit:allow <reason>"})
		}
		sdkLocals := map[string]sdkCuration{} // local ident -> curation
		for local, p := range names {
			for _, c := range curatedSDKs {
				if p == c.ImportPath || strings.HasPrefix(p, c.ImportPath+"/") {
					sdkLocals[local] = c
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				id, ok := n.X.(*ast.Ident)
				if !ok {
					return true
				}
				p := names[id.Name]
				if p == "net/http" && httpDirectUse[n.Sel.Name] {
					line := fset.Position(n.Pos()).Line
					if !allowed[line] {
						out = append(out, Finding{File: rel, Line: line, Rule: "transport/direct-construct",
							Message: fmt.Sprintf("%s.%s bypasses the instrumented client", id.Name, n.Sel.Name),
							Fix:     "use the attempt context's instrumented client"})
					}
					return true
				}
				if c, ok := sdkLocals[id.Name]; ok {
					for _, ctor := range c.DefaultCtors {
						if n.Sel.Name == ctor {
							line := fset.Position(n.Pos()).Line
							if !allowed[line] {
								out = append(out, Finding{File: rel, Line: line, Rule: "transport/sdk-default",
									Message: fmt.Sprintf("%s.%s constructs an uncurated SDK client; use %s (injected transport)", id.Name, ctor, c.Injector),
									Fix:     "construct the SDK with the framework-provided transport"})
							}
						}
					}
				}
			case *ast.CompositeLit:
				// &http.Client{...} (or http.Client{...}) literals.
				typeName := ""
				switch t := n.Type.(type) {
				case *ast.SelectorExpr:
					if id, ok := t.X.(*ast.Ident); ok && names[id.Name] == "net/http" {
						typeName = id.Name + "." + t.Sel.Name
					}
				}
				if typeName != "" && strings.HasSuffix(typeName, ".Client") {
					line := fset.Position(n.Pos()).Line
					if !allowed[line] {
						out = append(out, Finding{File: rel, Line: line, Rule: "transport/direct-construct",
							Message: fmt.Sprintf("%s literal bypasses the instrumented client", typeName),
							Fix:     "use the attempt context's instrumented client"})
					}
				}
			}
			return true
		})
	}
	return out
}

// checkCrashTests requires every Class D workflow to name crash-test
// files that exist. Presence is checkable statically; quality is
// proven by running them (the suite must be green for admission).
// Matching uses the same recursive engine as Files globs over the
// scanned .go set (nested crash tests are reachable; non-.go matches
// no longer satisfy the gate).
func checkCrashTests(m Manifest, files []string) []Finding {
	var out []Finding
	for _, w := range m.Workflows {
		if w.Class != "D" {
			continue
		}
		if len(w.CrashTests) == 0 {
			out = append(out, Finding{File: "miniapp.json", Rule: "crash-tests/missing",
				Message: fmt.Sprintf("Class D workflow %q names no crash tests", w.ID),
				Fix:     "list kill/restart test files in crash_tests"})
			continue
		}
		matched := false
		for _, g := range w.CrashTests {
			for _, rel := range files {
				if matchGlob(g, rel) {
					matched = true
					break
				}
			}
		}
		if !matched {
			out = append(out, Finding{File: "miniapp.json", Rule: "crash-tests/unmatched",
				Message: fmt.Sprintf("Class D workflow %q crash_tests match no files", w.ID),
				Fix:     "add the kill/restart tests or fix the globs"})
		}
	}
	return out
}

// moduleAllowed reports whether module mod is covered by the
// allow-list under SEGMENT-boundary matching: "mod" covers "mod"
// and "mod/sub" but never "mod-evil".
func moduleAllowed(allowed []string, mod string) bool {
	for _, a := range allowed {
		if a == "" {
			continue
		}
		if mod == a || strings.HasPrefix(mod, a+"/") {
			return true
		}
	}
	return false
}

// loadDepClosure runs `go list -deps -e -json ./...` once for the
// module checks (checkModules + checkTransitive share it). A hard
// failure (no packages load at all, undecodable output) is a
// modules/unverified finding (fail closed — unverified
// dependencies do not admit); partial closures with error entries
// return the packages and let checkTransitive flag each
// unresolvable import precisely.
func loadDepClosure(srcDir string) ([]depPackage, *Finding) {
	rule := Finding{File: "go.mod", Rule: "modules/unverified",
		Message: "cannot verify transitive imports", Fix: "ensure go is installed with a complete go.mod"}
	cmd := exec.Command("go", "list", "-deps", "-e", "-json", "./...")
	cmd.Dir = srcDir
	cmd.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	_ = cmd.Run() // advisory under -e: package entries decide
	dec := json.NewDecoder(&stdout)
	var pkgs []depPackage
	for dec.More() {
		var p depPackage
		if err := dec.Decode(&p); err != nil {
			rule.Message = fmt.Sprintf("go list -deps decode: %v %s", err, strings.TrimSpace(stderr.String()))
			return nil, &rule
		}
		pkgs = append(pkgs, p)
	}
	if len(pkgs) == 0 {
		rule.Message = fmt.Sprintf("go list -deps returned no packages %s", strings.TrimSpace(stderr.String()))
		return nil, &rule
	}
	return pkgs, nil
}

// checkModules requires every non-std module PROVIDING A PACKAGE IN
// THE BUILD CLOSURE to match an allow_modules entry under
// segment-boundary matching (the main module always passes).
// Scope is the `go list -deps` closure, deliberately NOT `go list
// -m all`: the module graph includes test-only members (a kernel
// test dependency must never force its way into a Miniapp's
// allow_modules). Error entries defer to checkTransitive (an
// unresolvable import has no owning module to allow-check).
func checkModules(m Manifest, mainMod string, pkgs []depPackage) []Finding {
	seen := map[string]bool{}
	var out []Finding
	for _, p := range pkgs {
		if p.Error != nil || p.Goroot || p.Module == nil {
			continue
		}
		mod := p.Module.Path
		// Workspace modules all report Main=true; skip only the Miniapp's
		// own module so other workspace members stay subject to the
		// allowlist (fail closed when the module path is unreadable).
		if mainMod != "" && mod == mainMod {
			continue // main module always passes
		}
		if seen[mod] {
			continue
		}
		seen[mod] = true
		if !moduleAllowed(m.AllowModules, mod) {
			out = append(out, Finding{File: "go.mod", Rule: "modules/denied",
				Message: fmt.Sprintf("module %s not in allow_modules", mod),
				Fix:     "add it to allow_modules with owner review, or drop the dependency"})
		}
	}
	return out
}

// depPackage is the `go list -deps -json` subset the transitive
// check consumes.
type depPackage struct {
	ImportPath string
	Module     *listModule
	Goroot     bool
	Imports    []string
	Error      *listError
}

// checkTransitive closes the allow-listed-module hole: a dependency
// may be allow-listed for its contract surface while one of its
// packages reaches a DENIED import (the same deny set checkImports
// enforces on workspace files). Every non-std, non-main-module
// package in the shared `go list -deps` closure is inspected; a
// denied edge is a finding naming importer → import. Unresolvable
// imports are modules/unverified (fail closed).
func checkTransitive(m Manifest, mainMod string, prov provenance, pkgs []depPackage) []Finding {
	var out []Finding
	for _, p := range pkgs {
		if p.Error != nil {
			// Unresolvable import paths surface as error entries
			// with no owning module. Denied paths (handoff
			// boundary or kernel seal) defer to the denial rules
			// (checkImports/checkKernel flag main-module uses
			// textually with line numbers; the edge scan below
			// flags dependency uses) — an unverified finding
			// would only duplicate the denial. Main-module load
			// errors likewise defer to the textual rules. Only
			// unloadable NON-DENIED dependencies are
			// unverifiable.
			if importDeniedByBoundary(p.ImportPath, m.DenyImports) || kernelImportDenied(p.ImportPath) {
				continue
			}
			if p.Module != nil && mainMod != "" && p.Module.Path == mainMod {
				continue
			}
			out = append(out, Finding{File: "go.mod", Rule: "modules/unverified",
				Message: fmt.Sprintf("cannot verify transitive imports of %s: %s", p.ImportPath, p.Error.Err),
				Fix:     "ensure go is installed with a complete go.mod"})
			continue
		}
		if p.Goroot {
			continue
		}
		if p.Module == nil {
			out = append(out, Finding{File: "go.mod", Rule: "modules/unverified",
				Message: fmt.Sprintf("package %s has no owning module", p.ImportPath),
				Fix:     "ensure go is installed with a complete go.mod"})
			continue
		}
		// In workspace mode every module listed by `use` reports
		// Main=true, so Main alone would exempt attacker-added
		// workspace modules. Only the Miniapp's own module is
		// skipped; other workspace modules are inspected like any
		// dependency. An unreadable module path skips nothing
		// (fail closed).
		if mainMod != "" && p.Module.Path == mainMod {
			continue // main-module files are checkImports' job
		}
		for _, imp := range p.Imports {
			boundaryDenied := importDeniedByBoundary(imp, m.DenyImports)
			if !boundaryDenied && !kernelImportDenied(imp) {
				continue
			}
			// An EXPLICIT application prohibition always wins over a
			// framework composition exemption (F-4): the manifest is
			// the operator's stated policy. Studio's own boundary
			// classification is not a manifest deny.
			if matchesDenyImports(imp, m.DenyImports) {
				out = append(out, Finding{File: "go.mod", Rule: "modules/transitive",
					Message: fmt.Sprintf("dependency package %s imports denied %q", p.ImportPath, imp),
					Fix:     "drop the dependency or remove its denied import"})
				continue
			}
			// Framework composition is authorized wiring only when the
			// importer's owning module is verifiably framework-owned
			// (module provenance under the pinned root) and the exact
			// edge belongs to the pinned composition policy.
			if frameworkComposition(p, imp, prov) {
				continue
			}
			out = append(out, Finding{File: "go.mod", Rule: "modules/transitive",
				Message: fmt.Sprintf("dependency package %s imports denied %q", p.ImportPath, imp),
				Fix:     "drop the dependency or remove its denied import"})
		}
	}
	return out
}

// kernelModule is the Miniapp Kernel module path.
const kernelModule = "github.com/PithomLabs/miniapp-studio/kernel"

// t1Module is the Miniapp T1 module path. Single source for
// exact-match rules (classbind markers); the boundary carve-out
// in importDeniedByBoundary consults isT1Path, not literals.
const t1Module = "github.com/PithomLabs/miniapp-studio/t1"

// kernelHandlerAllow is the pinned kernel allow-list for HANDLER
// files (union of workflow files globs): the value/type packages
// handlers need. journal/receipts/pgstore/kerneltest (and any future
// kernel area) are denied there — handlers reach effects ONLY
// through the minirun Bundle + sealed contexts (RU-A8). Exact paths:
// a new kernel subpackage fails closed until classified.
//
// Non-handler workspace files (the composition root) are OUTSIDE
// this rule: wiring the canonical adapter NEEDS pgstore/journal
// (OpenStores assembly). That trust is explicit and reviewable —
// and handlers calling raw-store-wielding helpers is a documented
// residual (same class as the transport-helper residual).
var kernelHandlerAllow = map[string]bool{
	kernelModule + "/identity":    true,
	kernelModule + "/tenant":      true,
	kernelModule + "/authz":       true,
	kernelModule + "/audit":       true,
	kernelModule + "/idempotency": true,
	kernelModule + "/retry":       true,
	kernelModule + "/minirun":     true,
	kernelModule + "/dryrun":      true,
}

// kernelImportDenied reports whether a kernel import path falls
// outside the handler allow-list (non-kernel paths are not denied
// here — other rules judge them).
func kernelImportDenied(p string) bool {
	if !isKernelPath(p) {
		return false
	}
	return !kernelHandlerAllow[p]
}

// isKernelPath reports whether an import path belongs to the Kernel
// module (root or below).
func isKernelPath(p string) bool {
	return p == kernelModule || strings.HasPrefix(p, kernelModule+"/")
}

// isT1Path reports whether an import path belongs to the T1 module
// (root or below). Segment-exact like isKernelPath: lookalikes such
// as miniapp-studio/t1evil do not match.
func isT1Path(p string) bool {
	return p == t1Module || strings.HasPrefix(p, t1Module+"/")
}

// t1KernelComposition is the pinned matrix of legitimate T1→Kernel edges,
// derived from the framework's non-test source: t1/durable needs audit,
// idempotency and receipts; t1/river needs idempotency. Anything else (for
// example t1→kernel/pgstore) is denied even for a genuine T1 module.
var t1KernelComposition = map[string]map[string]bool{
	t1Module + "/durable": {
		kernelModule + "/audit":       true,
		kernelModule + "/idempotency": true,
		kernelModule + "/receipts":    true,
	},
	t1Module + "/river": {kernelModule + "/idempotency": true},
}

// frameworkModule is the Miniapp Studio root module path.
const frameworkModule = "github.com/PithomLabs/miniapp-studio"

// frameworkModuleDirs maps each framework module path to its canonical
// directory relative to the framework root ("" = the root itself).
var frameworkModuleDirs = map[string]string{
	frameworkModule:              "",
	frameworkModule + "/sdk":     "sdk",
	frameworkModule + "/kernel":  "kernel",
	frameworkModule + "/t1":      "t1",
	frameworkModule + "/runtime": "runtime",
}

// frameworkModuleOf returns the longest framework module owning p ("" when p
// is not a framework package).
func frameworkModuleOf(p string) string {
	best := ""
	for mod := range frameworkModuleDirs {
		if p == mod || strings.HasPrefix(p, mod+"/") {
			if len(mod) > len(best) {
				best = mod
			}
		}
	}
	return best
}

// frameworkComposition reports whether p→imp is verified framework-internal
// wiring. The importer's owning module must BE its canonical framework module
// directory under the operator-pinned root, the imported package must belong to
// a framework module, and T1→Kernel edges must still match the pinned matrix. A
// matching import path or a mere descendant of the root never counts.
func frameworkComposition(p depPackage, imp string, prov provenance) bool {
	if p.Module == nil || frameworkModuleOf(imp) == "" {
		return false
	}
	importer := p.Module.Path
	if !frameworkOwned(p, prov) {
		return false
	}
	// T1 may reach the Kernel only along the pinned composition matrix.
	if isT1Path(importer) && isKernelPath(imp) {
		for prefix, allowed := range t1KernelComposition {
			if p.ImportPath == prefix || strings.HasPrefix(p.ImportPath, prefix+"/") {
				return allowed[imp]
			}
		}
		return false
	}
	return true
}

// canonicalFrameworkDir returns the one canonical on-disk directory for a
// framework module path under the resolved framework root.
func canonicalFrameworkDir(modulePath, realRoot string) (string, bool) {
	rel, ok := frameworkModuleDirs[modulePath]
	if !ok {
		return "", false
	}
	if rel == "" {
		return realRoot, true
	}
	return filepath.Join(realRoot, rel), true
}

// frameworkOwned proves the package's owning module is THE canonical framework
// module: its module path is exactly a framework module and its resolved
// directory (following any replace and symlinks) equals
// <resolved FrameworkRoot>/{kernel,t1}. Nested modules inside the root, path
// claims through local replaces, symlink escapes, empty roots and unresolvable
// paths all fail closed.
// provenance is the authenticated framework identity for one admission run.
// Exactly one mode is active: an explicit local development checkout
// (root != "") or a pinned release lock (release non-empty). Ambiguity is
// rejected before either is used.
type provenance struct {
	root    string
	release releaseIdentity
}

// listModuleGraph is the release-provenance module-graph source. It is a
// variable so tests can supply a graph without a live go command (the same
// pattern as readBuildInfo).
var listModuleGraph = loadModuleGraph

// loadModuleGraph lists the module graph of srcDir. Unlike the package
// closure it includes required-but-unimported modules: a compliant Miniapp
// imports only sdk/kernel (the handoff boundary), while the Studio root
// release anchor still has to be authenticated from the graph.
func loadModuleGraph(srcDir string) ([]listModule, error) {
	cmd := exec.Command("go", "list", "-m", "-json", "all")
	cmd.Dir = srcDir
	cmd.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list -m: %v %s", err, strings.TrimSpace(stderr.String()))
	}
	dec := json.NewDecoder(&stdout)
	var mods []listModule
	for dec.More() {
		var m listModule
		if err := dec.Decode(&m); err != nil {
			return nil, fmt.Errorf("go list -m decode: %w", err)
		}
		mods = append(mods, m)
	}
	return mods, nil
}

// provenanceFor selects and authenticates the framework identity mode.
func provenanceFor(pkgs []depPackage, srcDir string, o CheckOptions) (provenance, []Finding) {
	fail := func(rule, msg, fix string) (provenance, []Finding) {
		return provenance{}, []Finding{{File: "go.mod", Rule: rule, Message: msg, Fix: fix}}
	}
	if o.FrameworkRoot != "" && len(o.ReleaseLock.Modules) > 0 {
		return fail("framework/identity", "both a development checkout and a release lock were supplied",
			"use an explicit -dev-studio-root OR the release lock, never both")
	}
	if o.FrameworkRoot != "" {
		return provenance{root: o.FrameworkRoot}, nil
	}
	// No framework module is reachable: no composition exemption exists and
	// there is no framework identity to authenticate.
	hasFramework := false
	for _, p := range pkgs {
		if p.Module != nil && frameworkModuleOf(p.Module.Path) != "" {
			hasFramework = true
			break
		}
	}
	if !hasFramework {
		return provenance{}, nil
	}
	if len(o.ReleaseLock.Modules) == 0 {
		return fail("framework/identity", "release mode requires an operator release lock",
			"supply the operator lock for the official Studio release, or opt into -dev-studio-root <dir>")
	}
	op, err := indexOperatorLock(o.ReleaseLock)
	if err != nil {
		return fail("framework/identity", err.Error(), "correct the operator release lock")
	}
	rootWant, ok := op[frameworkModule]
	if !ok || rootWant.Sum == "" {
		return fail("framework/identity", "the operator lock must pin the Studio root module checksum (independent anchor)",
			"add the root module version and checksum to the operator lock")
	}
	// Resolve the graph's root module and authenticate it BEFORE reading any
	// shipped lock: the operator anchor decides, never the application graph.
	var rootMod *listModule
	for _, p := range pkgs {
		if p.Module == nil || p.Module.Path != frameworkModule {
			continue
		}
		if rootMod == nil {
			rootMod = p.Module
			continue
		}
		if rootMod.Dir != p.Module.Dir || rootMod.Version != p.Module.Version || rootMod.Sum != p.Module.Sum {
			return fail("framework/identity", "ambiguous Studio root module identity in the dependency graph",
				"resolve the graph to exactly one root module")
		}
	}
	// A root package is normally present in the closure, but a compliant
	// Miniapp imports only sdk/kernel under the handoff boundary
	// (AGENTS_FRAMEWORK §11.5). In that case the root release anchor must be
	// authenticated from the module graph: required, downloaded, checksummed,
	// unreplaced. Every validation below still applies to it.
	if rootMod == nil {
		mods, gerr := listModuleGraph(srcDir)
		if gerr != nil {
			return fail("framework/identity", "module graph unreadable: "+gerr.Error(),
				"verify the module graph (go list -m all)")
		}
		for _, m := range mods {
			if m.Path != frameworkModule {
				continue
			}
			// The go command guarantees one entry per module path; a
			// duplicate is an abnormal graph and never silently merged.
			if rootMod != nil {
				return fail("framework/identity", "duplicate Studio root module identity in the module graph",
					"resolve the graph to exactly one root module")
			}
			mm := m
			rootMod = &mm
		}
	}
	switch {
	case rootMod == nil:
		return fail("framework/identity", "the Studio root module is absent from the module graph",
			"require the root module of the pinned release")
	case rootMod.Replace != nil:
		return fail("framework/identity", "the Studio root module is locally replaced",
			"remove the replace and consume the official release")
	case rootMod.Sum == "":
		return fail("framework/identity", "the Studio root module has no verified checksum",
			"download the pinned release and record its go.sum checksum")
	case rootMod.Version != rootWant.Version || rootMod.Sum != rootWant.Sum:
		return fail("framework/identity", fmt.Sprintf("Studio root module is %s %s, operator lock pins %s %s",
			rootMod.Version, rootMod.Sum, rootWant.Version, rootWant.Sum), "consume the exact pinned release")
	case rootMod.Dir == "":
		return fail("framework/identity", "the Studio root module directory is unresolved", "verify the module download")
	}
	// The root directory is authenticated: only now may the shipped lock be
	// read. Its embedded identities are bound by the root module checksum.
	rel, err := loadReleaseIdentity(rootMod.Dir, o.ReleaseLock)
	if err != nil {
		return fail("framework/identity", err.Error(), "pin the framework release lock or opt into -dev-studio-root <dir>")
	}
	// The complete resolved framework graph must match the merged identity.
	for _, p := range pkgs {
		if p.Module == nil || frameworkModuleOf(p.Module.Path) == "" {
			continue
		}
		if !frameworkOwnedRelease(p, rel) {
			return fail("framework/identity", fmt.Sprintf("resolved framework module %s is not the pinned release identity", p.Module.Path),
				"consume the exact pinned release or remove the dependency")
		}
	}
	// Additional check: the binary that enforces the lock must itself be built
	// from it. Never the trust basis (a root-only binary carries no nested deps).
	if err := verifySelfBinding(readBuildInfo(), rel); err != nil {
		return fail("framework/self-binding", err.Error(), "rebuild admission from the pinned framework release")
	}
	return provenance{release: rel}, nil
}

// frameworkOwned dispatches on the authenticated mode.
func frameworkOwned(p depPackage, prov provenance) bool {
	if prov.root != "" {
		return frameworkOwnedDev(p, prov.root)
	}
	return frameworkOwnedRelease(p, prov.release)
}

func frameworkOwnedDev(p depPackage, frameworkRoot string) bool {
	if p.Module == nil || frameworkRoot == "" {
		return false
	}
	dir := p.Module.Dir
	if p.Module.Replace != nil && p.Module.Replace.Dir != "" {
		dir = p.Module.Replace.Dir
	}
	if dir == "" {
		return false
	}
	// Normalize both sides to absolute paths before resolving links: go list
	// may return absolute dirs while the pinned root is configured relative.
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	absRoot, err := filepath.Abs(frameworkRoot)
	if err != nil {
		return false
	}
	realDir, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return false
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return false
	}
	want, ok := canonicalFrameworkDir(p.Module.Path, realRoot)
	if !ok {
		return false
	}
	return realDir == want
}

// checkKernel enforces the B3 seal in handler files: kernel imports
// outside the pinned allow-list fail (raw Retry/Resolve, receipt
// mutation, pool/tx access all need those imports), and so do direct
// constructions of the raw store bundle (minirun.MemoryStores /
// minirun.Stores uses — handlers receive Bundle-backed contexts,
// never Stores). Lands last in the admit.go chain.
func checkKernel(m Manifest, srcDir string, files []string) []Finding {
	var globs []string
	for _, w := range m.Workflows {
		globs = append(globs, w.Files...)
	}
	if len(globs) == 0 {
		return nil
	}
	var out []Finding
	fset := token.NewFileSet()
	for _, rel := range files {
		if strings.HasSuffix(rel, "_test.go") || !matchAny(globs, rel) {
			continue
		}
		f, err := parseOne(fset, filepath.Join(srcDir, rel))
		if err != nil {
			continue // imports/parse already reported it
		}
		names := localImportNames(f)
		allowed := allowLines(fset, f)
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if !kernelImportDenied(p) {
				continue
			}
			line := fset.Position(imp.Pos()).Line
			if allowed[line] {
				continue
			}
			out = append(out, Finding{File: rel, Line: line, Rule: "imports/denied",
				Message: fmt.Sprintf("import %q crosses the handoff boundary (handlers reach effects only through the minirun Bundle)", p),
				Fix:     "use the Bundle + sealed contexts, or justify with // admit:allow <reason> on this line"})
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if names[id.Name] != kernelModule+"/minirun" {
				return true
			}
			if sel.Sel.Name != "MemoryStores" && sel.Sel.Name != "Stores" {
				return true
			}
			line := fset.Position(sel.Pos()).Line
			if allowed[line] {
				return true
			}
			out = append(out, Finding{File: rel, Line: line, Rule: "seal/raw-stores",
				Message: fmt.Sprintf("minirun.%s in handler files bypasses the sealed Bundle", sel.Sel.Name),
				Fix:     "receive the Bundle-backed context; construct stores only in wiring (non-handler files)"})
			return true
		})
	}
	return out
}

// mainModulePath reads the workspace module path ("" when unreadable
// — callers then treat every module as external, fail closed).
func mainModulePath(srcDir string) string {
	raw, err := os.ReadFile(filepath.Join(srcDir, "go.mod"))
	if err != nil {
		return ""
	}
	f, err := modfile.Parse("go.mod", raw, nil)
	if err != nil || f.Module == nil {
		return ""
	}
	return f.Module.Mod.Path
}

// checkGlobs requires every workflow Files glob to match at least
// one scanned .go file (parity with crash-tests/unmatched): a glob
// that matches nothing is a manifest bug, not an empty workflow.
func checkGlobs(m Manifest, files []string) []Finding {
	var out []Finding
	for _, w := range m.Workflows {
		for _, g := range w.Files {
			matched := false
			for _, rel := range files {
				if matchGlob(g, rel) {
					matched = true
					break
				}
			}
			if !matched {
				out = append(out, Finding{File: "miniapp.json", Rule: "globs/unmatched",
					Message: fmt.Sprintf("workflow %q files glob %q matches no .go files", w.ID, g),
					Fix:     "fix the glob or add the workflow files"})
			}
		}
	}
	return out
}

func matchAny(globs []string, rel string) bool {
	for _, g := range globs {
		if matchGlob(g, rel) {
			return true
		}
	}
	return false
}

// listPackagesForCoverage enumerates the build closure for coverage.
// Production uses listClosure (the same `go list -deps -test -e
// -json ./...` query Digest binds, so the coverage set and the
// bound set agree file-for-file); same-package tests swap it to
// simulate enumeration failure without a toolchain.
var listPackagesForCoverage = listClosure

// coverageBuildFiles returns the slash-relative paths of compiled
// main-module .go files: the coverage set. Dependency, nested-module,
// and vendored packages (module-tagged, never main), Goroot, synthetic
// testmain variants, test-only, ignored, and non-Go inputs are out of
// scope — other gates own them; only Miniapp-authored compiled .go can
// hide a determinism/transport/kernel violation from glob-scoped checks.
func coverageBuildFiles(abs, tags string) ([]string, error) {
	main := mainModulePath(abs)
	if main == "" {
		return nil, fmt.Errorf("admit: coverage: unreadable module path")
	}
	// Effective GOFLAGS via the canonical probe (N2): Digest binds
	// the probed-effective config (env + go-env file), so coverage
	// must enumerate under that same config — never raw env alone.
	// Probe errors fail closed through the existing unverifiable
	// branch; no second configuration interpretation exists.
	cfg, err := probeConfig(abs, tags)
	if err != nil {
		return nil, err
	}
	pkgs, err := listPackagesForCoverage(abs, tags, cfg.GOFLAGS)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range pkgs {
		if p.Goroot {
			continue
		}
		if strings.Contains(p.ImportPath, "[") || strings.HasSuffix(p.ImportPath, ".test") {
			continue // synthetic test variants (same predicate as Digest)
		}
		if p.Module == nil || p.Module.Path != main {
			continue // dependencies, nested modules, vendor
		}
		for _, f := range append(append([]string{}, p.GoFiles...), p.CgoFiles...) {
			if !strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") {
				continue
			}
			disk := pkgFileDisk(p, f)
			if !isUnder(abs, disk) {
				continue
			}
			rel, err := filepath.Rel(abs, disk)
			if err != nil {
				continue // unreachable after isUnder; never fail loud here
			}
			out = append(out, filepath.ToSlash(rel))
		}
	}
	sort.Strings(out)
	return out, nil
}

// coverageFindings is the pure set-difference: every compiled file
// must match at least one workflow's Files glob (union across
// workflows, any class — a file matched anywhere belongs to a
// declared workflow, and per-check class scoping then applies
// within; a file matched nowhere belongs nowhere).
func coverageFindings(files, globs []string) []Finding {
	var out []Finding
	for _, f := range files {
		if !matchAny(globs, f) {
			out = append(out, Finding{File: f, Rule: "coverage/uncovered",
				Message: fmt.Sprintf("compiled file %q matches no workflow files glob (unscanned by determinism/transport/kernel checks)", f),
				Fix:     "widen a files glob (e.g. **) or remove the file from the build"})
		}
	}
	return out
}

// checkCoverage pins H2's coverage direction: checkGlobs fails
// unmatched GLOBS; this fails unmatched FILES — the nested-helper
// silence (the three glob-scoped checks scan matched files only, so
// an unmatched compiled file evades all three). Enumeration failure
// is a coverage/unverifiable finding (modules/unverified precedent),
// never silent.
func checkCoverage(m Manifest, srcDir, tags string) []Finding {
	var globs []string
	for _, w := range m.Workflows {
		globs = append(globs, w.Files...)
	}
	// No empty-union early return (N1): zero workflows or empty
	// Files lists must not pass vacuously — matchAny against no
	// globs is false for every file, so each applicable compiled
	// file below correctly flags as uncovered.
	abs, err := filepath.Abs(srcDir)
	if err != nil {
		return []Finding{{File: "go.mod", Rule: "coverage/unverifiable",
			Message: fmt.Sprintf("cannot resolve workspace: %v", err),
			Fix:     "ensure go is installed with a complete go.mod"}}
	}
	files, err := coverageBuildFiles(abs, tags)
	if err != nil {
		return []Finding{{File: "go.mod", Rule: "coverage/unverifiable",
			Message: fmt.Sprintf("cannot enumerate the build closure: %v", err),
			Fix:     "ensure go is installed with a complete go.mod"}}
	}
	return coverageFindings(files, globs)
}

// matchGlob matches one manifest glob against one slash-relative
// path. `**` = recursive (zero or more whole segments, crossing
// directories); `*` = one segment level only (never crosses `/`);
// `?` and `[...]` follow filepath.Match within one segment. All
// matching is relative to the manifest dir. An invalid pattern
// never matches (fail closed — the unmatched-glob rule reports it).
func matchGlob(pattern, rel string) bool {
	p := strings.Split(filepath.ToSlash(pattern), "/")
	s := strings.Split(filepath.ToSlash(rel), "/")
	return matchSegs(p, s)
}

func matchSegs(p, s []string) bool {
	if len(p) == 0 {
		return len(s) == 0
	}
	if p[0] == "**" {
		for i := 0; i <= len(s); i++ {
			if matchSegs(p[1:], s[i:]) {
				return true
			}
		}
		return false
	}
	if len(s) == 0 {
		return false
	}
	ok, err := filepath.Match(p[0], s[0])
	if err != nil || !ok {
		return false
	}
	return matchSegs(p[1:], s[1:])
}
