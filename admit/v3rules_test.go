package admit

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// V2P2-01: one deliberately invalid fixture per important
// §3.3 rule, proving the correct admission rule rejects it.
// Fixtures tripping orthogonal checks (classbind runtime
// markers — fixture realism limits, documented per case)
// assert target-rule presence; fully clean fixtures assert
// exact counts. pass-v3 must stay at zero findings.

func TestV3PassClean(t *testing.T) {
	if fs := checkFixture(t, "pass-v3"); len(fs) != 0 {
		t.Fatalf("pass-v3 findings: %v", fs)
	}
}

func TestV3Fixtures(t *testing.T) {
	cases := []struct {
		name     string
		wantRule string
		wantMsg  string
		exact    int // -1 = presence only (orthogonal findings documented)
	}{
		{"fail-v3-permission", "v3/permission", "missing Permission", 1},
		{"fail-v3-logicalkey-missing", "v3/logicalkey", "missing LogicalKey", 1},
		{"fail-v3-logicalkey-time", "v3/logicalkey", "time.Now", -1}, // +2 classbind markers
		{"fail-v3-unkeyed", "v3/unkeyed", "Unkeyed() on non-Query", 1},
		{"fail-v3-query-bare", "v3/unkeyed", "neither LogicalKey nor Unkeyed", 2}, // +v3/logicalkey
		{"fail-v3-version", "v3/version", "Version absent", -1},                   // +2 classbind markers
		{"fail-v3-capability", "v3/capability-ref", "ghost", -1},                  // +2 classbind markers
		{"fail-v3-site-uses", "v3/site-uses", "outside Uses", -1},                 // +2 classbind markers
		{"fail-v3-classa", "v3/classa-provider", "provider capabilities", 2},      // +handler Effect
		{"fail-v3-batch-source", "v3/batch-source", "no source argument", -1},     // +2 classbind markers
		{"fail-v3-signal", "v3/signal", "missing expiry", -1},                     // +1 classbind marker
		{"fail-v3-signal-decl", "v3/signal", "missing mode", -1},
		{"fail-v3-flow-handler", "v3/flow-handler", "not a func literal", -1}, // +1 classbind marker
		{"fail-v3-class-manifest", "v3/class-manifest", "no workflow binds", 1},
		{"fail-v3-registration", "v3/registration", "want ≥3", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := checkFixture(t, tc.name)
			if tc.exact >= 0 && len(fs) != tc.exact {
				t.Fatalf("findings = %v, want %d", fs, tc.exact)
			}
			found := false
			for _, f := range fs {
				if f.Rule == tc.wantRule && strings.Contains(f.Message, tc.wantMsg) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s: rule %q (%q) missing in %v", tc.name, tc.wantRule, tc.wantMsg, fs)
			}
		})
	}
}

// Direct extraction positives (no manifest involved): every
// registration kind parses clean with its §3 fields.
func TestV3ExtractKinds(t *testing.T) {
	src := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var mailer miniapp.CapabilityRef
var src any
var app = miniapp.New("d")

type In struct{ ID string }

var _ = miniapp.Query(app, "q.get", miniapp.Spec[In]{Permission: "q.read"}, miniapp.Unkeyed(),
	func(ctx miniapp.Reader, q In) (string, error) { return q.ID, nil })
var _ = miniapp.Command(app, "c.run", miniapp.Spec[In]{Permission: "c.run",
	LogicalKey: func(in In) string { return in.ID }},
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil })
var _ = miniapp.Job(app, "j.run", miniapp.Spec[In]{Permission: "j.run",
	LogicalKey: func(in In) string { return in.ID },
	Uses:       []miniapp.CapabilityRef{mailer}, Version: 2},
	func(ctx miniapp.Task, in In) error { return nil })
var _ = miniapp.Batch(app, "b.run", miniapp.Spec[In]{Permission: "b.run",
	LogicalKey: func(in In) string { return in.ID }, Version: 3},
	src,
	func(ctx miniapp.Item, in In) error { return nil })
var _ = miniapp.Flow(app, "f.run", miniapp.Spec[In]{Permission: "f.run",
	LogicalKey: func(in In) string { return in.ID }, Version: 4},
	miniapp.WithSignals("s"),
	func(ctx miniapp.Run, in In) (string, error) { return in.ID, nil })
`
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	regs, findings := extractV3("main.go", f)
	if len(findings) != 0 {
		t.Fatalf("findings: %v", findings)
	}
	if len(regs) != 5 {
		t.Fatalf("regs = %d, want 5", len(regs))
	}
	byKind := map[V3OpKind]V3Registration{}
	for _, r := range regs {
		byKind[r.Kind] = r
	}
	if !byKind[V3Query].Unkeyed || byKind[V3Query].Kind.V3Class() != "A" {
		t.Fatalf("query = %+v", byKind[V3Query])
	}
	if !byKind[V3Command].HasLogicalKey || !byKind[V3Command].LogicalKeyPure {
		t.Fatalf("command = %+v", byKind[V3Command])
	}
	j := byKind[V3Job]
	if j.Version != 2 || len(j.Uses) != 1 || j.Uses[0] != "mailer" || j.Kind.V3Class() != "B" {
		t.Fatalf("job = %+v", j)
	}
	b := byKind[V3Batch]
	if !b.BatchSource || b.Version != 3 || b.Kind.V3Class() != "C" {
		t.Fatalf("batch = %+v", b)
	}
	fw := byKind[V3Flow]
	if !fw.WithSignals || fw.HandlerBody == nil || fw.Kind.V3Class() != "D" {
		t.Fatalf("flow = %+v", fw)
	}
}

// Colliding non-registration shapes (exec.Command with a
// literal first arg) must not parse as v3 registrations.
func TestV3IgnoresNonRegistrations(t *testing.T) {
	src := `package main

import "os/exec"

func run() {
	_ = exec.Command("curl", "https://example.com")
	_ = exec.Command("go", "list", "./...")
}
`
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	regs, findings := extractV3("main.go", f)
	if len(regs) != 0 || len(findings) != 0 {
		t.Fatalf("regs=%v findings=%v", regs, findings)
	}
}

func TestDerivedComparison(t *testing.T) {
	// Mismatch: one field diverged → exactly one mismatch finding.
	fs := checkFixture(t, "fail-derived-mismatch")
	if len(fs) != 1 || fs[0].Rule != "derived/mismatch" {
		t.Fatalf("mismatch findings = %v", fs)
	}
	if !strings.Contains(fs[0].Message, "tampered.permission") && !strings.Contains(fs[0].Message, "permission") {
		t.Fatalf("wrong finding: %v", fs[0])
	}
	// Missing: v3 code without a declared contract fails closed.
	fs = checkFixture(t, "fail-derived-missing")
	if len(fs) != 1 || fs[0].Rule != "derived/missing" {
		t.Fatalf("missing findings = %v", fs)
	}
	// Fingerprint stability: same source derives the same digest.
	again, _, err := DeriveContract("testdata/pass-v3", []string{"main.go"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/pass-v3/miniapp.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Contract DeclaredContract `json:"contract"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if again.Fingerprint() != m.Contract.Fingerprint {
		t.Fatalf("derived %s != declared %s", again.Fingerprint(), m.Contract.Fingerprint)
	}
}

// Named same-file key funcs resolve like literals (testable keys).
func TestV3NamedKeyFunc(t *testing.T) {
	src := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")

type In struct{ ID string }

func KeyOf(in In) string { return "k:" + in.ID }

var _ = miniapp.Command[In, string](app, "c.run", miniapp.Spec[In]{
	Permission: "c.run",
	LogicalKey: KeyOf,
}, func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil })
`
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	regs, findings := extractV3("main.go", f)
	if len(findings) != 0 {
		t.Fatalf("findings: %v", findings)
	}
	if len(regs) != 1 || !regs[0].HasLogicalKey || !regs[0].LogicalKeyPure || regs[0].LogicalKeyBody == nil {
		t.Fatalf("regs = %+v", regs)
	}
}

func TestV3SpecVarSameFile(t *testing.T) {
	src := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }

var app = miniapp.New("demo")

func KeyOf(in In) string { return "k:" + in.ID }

var CreateSpec = miniapp.Spec[In]{
	Permission: "c.run",
	LogicalKey: KeyOf,
}

var _ = miniapp.Command[In, string](app, "c.run", CreateSpec,
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil })
`
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	regs, findings := extractV3("main.go", f)
	if len(findings) != 0 {
		t.Fatalf("findings: %v", findings)
	}
	if len(regs) != 1 || regs[0].OpName != "c.run" || !regs[0].HasLogicalKey {
		t.Fatalf("regs = %+v", regs)
	}
}

func TestV3SpecVarComputedRejected(t *testing.T) {
	src := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }

var app = miniapp.New("demo")

func makeSpec() any { return nil }

var CreateSpec = makeSpec()

var _ = miniapp.Command[In, string](app, "c.run", CreateSpec,
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil })
`
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, findings := extractV3("main.go", f)
	if len(findings) != 1 || findings[0].Rule != "v3/registration" {
		t.Fatalf("findings = %+v", findings)
	}
}

func TestV3SpecVarCrossFileRejected(t *testing.T) {
	// Registration references a Spec var declared in ANOTHER file:
	// same-file resolution must not find it (parse sees one file).
	src := `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Command[In, string](app, "c.run", OtherFileSpec,
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil })
`
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, findings := extractV3("main.go", f)
	if len(findings) != 1 || findings[0].Rule != "v3/registration" {
		t.Fatalf("findings = %+v", findings)
	}
}

func TestV3BatchSourcePrint(t *testing.T) {
	mk := func(srcArg string) string {
		return `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")
var srcA any
var srcB any

type In struct{ ID string }

var _ = miniapp.Batch(app, "b.run", miniapp.Spec[In]{Permission: "b.run",
	LogicalKey: func(in In) string { return in.ID }, Version: 1},
	` + srcArg + `,
	func(ctx miniapp.Item, in In) error { return nil })
`
	}
	extract := func(src string) V3Registration {
		t.Helper()
		f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		regs, findings := extractV3("main.go", f)
		if len(findings) != 0 {
			t.Fatalf("findings: %v", findings)
		}
		if len(regs) != 1 {
			t.Fatalf("regs = %d", len(regs))
		}
		return regs[0]
	}
	a := extract(mk("srcA"))
	b := extract(mk("srcB"))
	c := extract(mk("srcA"))
	if a.BatchSourceExpr == "" || a.BatchSourceExpr != c.BatchSourceExpr {
		t.Fatalf("expr stability: %q vs %q", a.BatchSourceExpr, c.BatchSourceExpr)
	}
	if a.BatchSourceExpr == b.BatchSourceExpr {
		t.Fatal("distinct sources share an expression")
	}
	pa, pb := sourceFingerprint(a.BatchSourceExpr), sourceFingerprint(b.BatchSourceExpr)
	if pa == "" || pa == pb {
		t.Fatalf("prints: %q vs %q", pa, pb)
	}
	// Comparison flags a mutated source print.
	declared := &DeclaredContract{Operations: []DerivedOp{{Name: "b.run", Class: "C",
		Permission: "b.run", HasLogicalKey: true, Version: 1, SourcePrint: pa}}}
	derived := DerivedContract{Operations: []DerivedOp{{Name: "b.run", Class: "C",
		Permission: "b.run", HasLogicalKey: true, Version: 1, SourcePrint: pb}}}
	fs := CompareContract(declared, derived)
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "source changed") {
		t.Fatalf("findings = %+v", fs)
	}
	// Absent prints (old manifests, non-Batch ops) never mismatch
	// at the FIELD level (top fingerprint pinned to match, as a
	// recorded manifest would be).
	declared.Operations[0].SourcePrint = ""
	declared.Fingerprint = derived.Fingerprint()
	if fs := CompareContract(declared, derived); len(fs) != 0 {
		t.Fatalf("absent-print findings = %+v", fs)
	}
}

// F-04: registration type-argument identity prints (input /
// result wire types as written). Extraction is stable and
// flips on swaps; comparison flags swaps and tolerates
// absence (old manifests); same-name field edits are the
// runtime's catch (reflect shapes), never the AST's.
func TestV3TypePrints(t *testing.T) {
	mk := func(typeArgs string) string {
		return `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")

type In struct{ ID string }
type In2 struct{ ID string }
type Out struct{ N int }

var _ = miniapp.Command` + typeArgs + `(app, "c.run",
	miniapp.Spec[In]{Permission: "c.run",
		LogicalKey: func(in In) string { return in.ID }, Version: 1},
	func(ctx miniapp.Writer, in In) (string, error) { return in.ID, nil })
`
	}
	extract := func(src string) V3Registration {
		t.Helper()
		f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		regs, findings := extractV3("main.go", f)
		if len(findings) != 0 {
			t.Fatalf("findings: %v", findings)
		}
		if len(regs) != 1 {
			t.Fatalf("regs = %d", len(regs))
		}
		return regs[0]
	}
	a := extract(mk("[In, string]"))
	if len(a.TypePrints) != 2 || a.TypePrints[0] != "In" || a.TypePrints[1] != "string" {
		t.Fatalf("prints = %v", a.TypePrints)
	}
	b := extract(mk("[In2, string]"))
	if len(b.TypePrints) != 2 || b.TypePrints[0] != "In2" {
		t.Fatalf("prints = %v", b.TypePrints)
	}
	// DerivedOp carries both prints.
	da := DerivedOp{}
	applyTypePrints(&da, &a)
	if da.InputType != "In" || da.ResultType != "string" {
		t.Fatalf("op = %+v", da)
	}
	db := DerivedOp{}
	applyTypePrints(&db, &b)
	// Comparison flags the swap.
	declared := &DeclaredContract{Operations: []DerivedOp{{
		Name: "c.run", Class: "A", Permission: "c.run",
		HasLogicalKey: true, Version: 1,
		InputType:  da.InputType,
		ResultType: da.ResultType}}}
	derived := DerivedContract{Operations: []DerivedOp{{
		Name: "c.run", Class: "A", Permission: "c.run",
		HasLogicalKey: true, Version: 1,
		InputType:  db.InputType,
		ResultType: db.ResultType}}}
	fs := CompareContract(declared, derived)
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "input type") {
		t.Fatalf("findings = %+v", fs)
	}
	// Absent prints (old manifests) never mismatch at field
	// level (top fingerprint pinned to match).
	declared.Operations[0].InputType = ""
	declared.Operations[0].ResultType = ""
	declared.Fingerprint = derived.Fingerprint()
	if fs := CompareContract(declared, derived); len(fs) != 0 {
		t.Fatalf("absent-print findings = %+v", fs)
	}
	// Serialization mismatch is located (not the catch-all).
	declared.Operations[0].InputType = db.InputType
	declared.Operations[0].ResultType = db.ResultType
	declared.Serialization = "json/v1"
	derived.Serialization = "json/v2"
	declared.Fingerprint = "pinned-mismatch"
	fs = CompareContract(declared, derived)
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "serialization") {
		t.Fatalf("serialization findings = %+v", fs)
	}
}

// D-03: NewSignal collection + Authorize fingerprinting. Prints
// are stable across formatting, flip on semantic edits, resolve
// same-file named funcs, and pin cross-file refs by name.
func TestV3SignalAuthPrint(t *testing.T) {
	mk := func(decl, extra string) string {
		return `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

var app = miniapp.New("d")

` + extra + `
var _ = miniapp.NewSignal[string]("wake", miniapp.Repeat(), miniapp.NoExpiry(),
	` + decl + `,
)
`
	}
	extract := func(src string) V3Signal {
		t.Helper()
		f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		vs := collectV3Signals(f, "miniapp")
		if len(vs) != 1 {
			t.Fatalf("signals = %d", len(vs))
		}
		if vs[0].Name != "wake" || vs[0].TypeArgs != 1 || vs[0].Mode != "repeat" || !vs[0].HasExp {
			t.Fatalf("signal = %+v", vs[0])
		}
		return vs[0]
	}
	printOf := func(src string) string {
		t.Helper()
		f, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		vs := collectV3Signals(f, "miniapp")
		if len(vs) != 1 {
			t.Fatalf("signals = %d", len(vs))
		}
		return authorizePrint(f, vs[0])
	}
	closure := `miniapp.Authorize(func(r any, p string, v string) error { return nil })`
	a := printOf(mk(closure, ""))
	b := printOf(mk("miniapp.Authorize(func(r any,p string,v string) error{return nil})", ""))
	if a == "" || a != b {
		t.Fatalf("formatting stability: %q vs %q", a, b)
	}
	c := printOf(mk(`miniapp.Authorize(func(r any, p string, v string) error { return errDeny })`, ""))
	if c == a {
		t.Fatal("semantic edit did not flip the print")
	}
	// Same-file named func resolves to its body.
	named := printOf(mk("miniapp.Authorize(allowAll)", "func allowAll(r any, p string, v string) error { return nil }\n"))
	inline := printOf(mk("miniapp.Authorize(func(r any, p string, v string) error { return nil })", ""))
	if named == "" || named != inline {
		t.Fatalf("named-func print %q vs inline %q", named, inline)
	}
	// Cross-file ref pins by name.
	ext := printOf(mk("miniapp.Authorize(elsewhere)", ""))
	if ext != "external:elsewhere" {
		t.Fatalf("external print = %q", ext)
	}
	// No authorizer, no print.
	f, err := parser.ParseFile(token.NewFileSet(), "main.go",
		mk("miniapp.RequirePermission(\"w.do\")", ""), 0)
	if err != nil {
		t.Fatal(err)
	}
	vs := collectV3Signals(f, "miniapp")
	if len(vs) != 1 || !vs[0].HasAuth {
		t.Fatalf("permission-marked = %+v", vs)
	}
	if p := authorizePrint(f, vs[0]); p != "" {
		t.Fatalf("permission-only print = %q", p)
	}
	_ = extract(mk(closure, ""))
	// Comparison flags a mutated policy print.
	declared := &DeclaredContract{Signals: []DerivedSignal{{Name: "wake", TypeArgs: 1,
		Mode: "repeat", Auth: true, Expiry: true, AuthPrint: a}}}
	derived := DerivedContract{Signals: []DerivedSignal{{Name: "wake", TypeArgs: 1,
		Mode: "repeat", Auth: true, Expiry: true, AuthPrint: c}}}
	fs := CompareContract(declared, derived)
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "policy changed") {
		t.Fatalf("findings = %+v", fs)
	}
	// Absent prints never mismatch at field level.
	declared.Signals[0].AuthPrint = ""
	declared.Fingerprint = derived.Fingerprint()
	if fs := CompareContract(declared, derived); len(fs) != 0 {
		t.Fatalf("absent-print findings = %+v", fs)
	}
}
