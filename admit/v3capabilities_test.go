package admit

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// writeCapFixture creates a real Go module importing the local SDK so
// packages.Load can type-check it exactly as it would a Miniapp.
func writeCapFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	sdkDir, err := filepath.Abs("../sdk")
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/capfixture\n\ngo 1.27.3\n\nrequire github.com/PithomLabs/miniapp-studio/sdk v0.0.0\n\nreplace github.com/PithomLabs/miniapp-studio/sdk => " + sdkDir + "\n"
	files["go.mod"] = gomod
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func loadFixtureDecls(t *testing.T, dir, tags string) ([]DerivedCapability, []Finding) {
	t.Helper()
	files, err := goFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	caps, findings := loadCapabilityDecls(dir, tags, files)
	caps, dup := normalizeCapabilities(caps)
	return caps, append(findings, dup...)
}

const capHelper = `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func bind(d sdk.CapabilityDeclaration) {}

func helper() sdk.CapabilityDeclaration {
	return sdk.CapabilityDeclaration{Name: "cap.helper", Kind: sdk.CapabilityReadOnly}
}
`

func TestCapabilityLoadResolvesShapes(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": capHelper,
		"literal.go": `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func literal() {
	bind(sdk.CapabilityDeclaration{
		Name: "cap.lit", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID, Scope: "tenant",
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionFinite, Window: 3600}},
		Limits: sdk.Limits{Scope: "t", MaxConcurrency: sdk.CountLimit{State: sdk.LimitFinite, Value: 2}},
	})
}
`,
		"dot.go": `package fixture

import . "github.com/PithomLabs/miniapp-studio/sdk"

func dot() {
	bind(CapabilityDeclaration{Name: "cap.dot", Kind: CapabilityMutatingEffect,
		Idempotency: ProviderIdempotency{Mode: NoProviderIdempotency,
			Retention: IdempotencyRetention{Kind: RetentionNotApplicable}}})
}
`,
		"zero.go": `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func zero() {
	var d sdk.CapabilityDeclaration
	d.Name = "cap.zero"
	const k = sdk.CapabilityMutatingEffect
	d.Kind = k
	d.Idempotency = sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
		Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}
	bind(d)
}
`,
		"helperuse.go": `package fixture

func helperUse() {
	bind(helper())
}
`,
	})
	caps, findings := loadFixtureDecls(t, dir, "")
	byName := map[string]DerivedCapability{}
	for _, c := range caps {
		byName[c.Name] = c
	}
	if got := byName["cap.lit"]; got.Kind != "mutating_effect" || got.IdemMode != "effect_id" ||
		got.Retention != "finite" || got.MaxConcState != "finite" || got.MaxConcurrency != 2 {
		t.Fatalf("literal resolved incorrectly: %+v", got)
	}
	if got := byName["cap.dot"]; got.Kind != "mutating_effect" || got.IdemMode != "none" {
		t.Fatalf("dot import resolved incorrectly: %+v", got)
	}
	if got := byName["cap.zero"]; got.Kind != "mutating_effect" {
		t.Fatalf("zero-value+assignment resolved incorrectly: %+v", got)
	}
	if _, ok := byName["cap.helper"]; ok {
		t.Fatal("helper-built declaration was silently extracted")
	}
	foundUnresolved := false
	for _, f := range findings {
		if f.Rule == "v3/capability-unresolved" {
			foundUnresolved = true
		}
	}
	if !foundUnresolved {
		t.Fatalf("helper-built declaration did not fail closed: %v", findings)
	}
}

func TestCapabilityLoadRespectsBuildTags(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": capHelper,
		"tagged.go": `//go:build specialtag

package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func tagged() {
	bind(sdk.CapabilityDeclaration{Name: "cap.tag", Kind: sdk.CapabilityReadOnly})
}
`,
	})
	caps, _ := loadFixtureDecls(t, dir, "")
	for _, c := range caps {
		if c.Name == "cap.tag" {
			t.Fatal("build-tagged declaration loaded without its tag")
		}
	}
	caps, _ = loadFixtureDecls(t, dir, "specialtag")
	found := false
	for _, c := range caps {
		if c.Name == "cap.tag" {
			found = true
		}
	}
	if !found {
		t.Fatal("build-tagged declaration missing when the tag is active")
	}
}

func TestCapabilityLoadRejectsDuplicateConflict(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": capHelper,
		"dup.go": `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func dup() {
	bind(sdk.CapabilityDeclaration{Name: "cap.dup", Kind: sdk.CapabilityReadOnly})
	bind(sdk.CapabilityDeclaration{Name: "cap.dup", Kind: sdk.CapabilityMutatingEffect})
}
`,
	})
	caps, findings := loadFixtureDecls(t, dir, "")
	n := 0
	for _, c := range caps {
		if c.Name == "cap.dup" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("duplicate declarations not normalized: %d", n)
	}
	conflict := false
	for _, f := range findings {
		if f.Rule == "v3/capability-decl" && strings.Contains(f.Message, "twice") {
			conflict = true
		}
	}
	if !conflict {
		t.Fatalf("conflicting duplicate not reported: %v", findings)
	}
}

func TestCapabilityLoadAppliesRuntimeValidator(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": capHelper,
		"bad.go": `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func bypass() {
	bind(sdk.CapabilityDeclaration{Name: "cap.emptylimits", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
		Limits: sdk.Limits{}})
	const k = sdk.CapabilityMutatingEffect
	bind(sdk.CapabilityDeclaration{Name: "cap.constkind", Kind: k,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
	bind(sdk.CapabilityDeclaration{Name: "cap.nokind"})
	bind(sdk.CapabilityDeclaration{Name: "cap.readidem", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID, Scope: "x",
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}}})
}
`,
	})
	caps, _ := loadFixtureDecls(t, dir, "")
	byName := map[string]DerivedCapability{}
	for _, c := range caps {
		byName[c.Name] = c
	}
	if byName["cap.constkind"].Kind != "mutating_effect" {
		t.Fatalf("constant kind not resolved: %+v", byName["cap.constkind"])
	}
	rules := func(name string) map[string]bool {
		got := map[string]bool{}
		for _, f := range validateResolved(byName[name]) {
			got[f.Rule] = true
		}
		return got
	}
	for name, want := range map[string]string{
		"cap.emptylimits": "v3/declared-budget",
		"cap.constkind":   "v3/declared-budget",
		"cap.nokind":      "v3/capability-decl",
		"cap.readidem":    "v3/capability-decl",
	} {
		if !rules(name)[want] {
			t.Errorf("%s: want rule %s, got %v", name, want, rules(name))
		}
	}
}

// TestResolvedToSDKCoversEverySDKField is the N04 completeness gate: a new
// SDK declaration field fails this test until it is either projected by
// resolvedToSDK or explicitly classified as not comparable.
func TestResolvedToSDKCoversEverySDKField(t *testing.T) {
	covered := map[string]map[string]bool{
		"CapabilityDeclaration": {"Name": true, "Kind": true, "RequestType": true, "ResponseType": true, "Limits": true, "Idempotency": true},
		"Limits":                {"Scope": true, "MaxConcurrency": true, "Rate": true},
		"CountLimit":            {"State": true, "Value": true},
		"RateLimit":             {"State": true, "Requests": true, "PerNanos": true},
		"ProviderIdempotency":   {"Mode": true, "Scope": true, "Retention": true},
		"IdempotencyRetention":  {"Kind": true, "Window": true},
	}
	types := map[string]reflect.Type{
		"CapabilityDeclaration": reflect.TypeOf(sdk.CapabilityDeclaration{}),
		"Limits":                reflect.TypeOf(sdk.Limits{}),
		"CountLimit":            reflect.TypeOf(sdk.CountLimit{}),
		"RateLimit":             reflect.TypeOf(sdk.RateLimit{}),
		"ProviderIdempotency":   reflect.TypeOf(sdk.ProviderIdempotency{}),
		"IdempotencyRetention":  reflect.TypeOf(sdk.IdempotencyRetention{}),
	}
	for name, typ := range types {
		fields := covered[name]
		if fields == nil {
			t.Fatalf("%s has no coverage classification", name)
		}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i).Name
			if !fields[f] {
				t.Errorf("%s.%s is not projected by resolvedToSDK: project it or document why it is not comparable", name, f)
			}
			delete(fields, f)
		}
		for f := range fields {
			t.Errorf("%s.%s is classified but no longer exists", name, f)
		}
	}
}

func TestCapabilityLoadRejectsNestedModuleDeclarations(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go":     capHelper,
		"nested/go.mod": "module example.com/nested\n\ngo 1.27.3\n\nrequire github.com/PithomLabs/miniapp-studio/sdk v0.0.0\n\nreplace github.com/PithomLabs/miniapp-studio/sdk => ../../sdk\n",
		"nested/decl.go": `package nested

import "github.com/PithomLabs/miniapp-studio/sdk"

var D = sdk.CapabilityDeclaration{Name: "nested.cap", Kind: sdk.CapabilityReadOnly}
`,
	})
	_, findings := loadFixtureDecls(t, dir, "")
	found := false
	for _, f := range findings {
		if f.Rule == "v3/capability-unresolved" && strings.Contains(f.Message, "nested Go module") {
			found = true
		}
	}
	if !found {
		t.Fatalf("nested-module declaration disappeared without a blocking finding: %v", findings)
	}
}

func TestCapabilityLoadRejectsBuildExcludedDeclarations(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": capHelper,
		"tagged.go": `//go:build specialtag

package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func tagged() {
	bind(sdk.CapabilityDeclaration{Name: "cap.tag", Kind: sdk.CapabilityReadOnly})
}
`,
	})
	_, findings := loadFixtureDecls(t, dir, "")
	found := false
	for _, f := range findings {
		if f.Rule == "v3/capability-unresolved" && strings.Contains(f.Message, "build context") {
			found = true
		}
	}
	if !found {
		t.Fatalf("build-excluded declaration disappeared without a blocking finding: %v", findings)
	}
}

func TestCapabilityLoadIgnoresTestFileDeclarations(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": capHelper,
		"decl_test.go": `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func testDecl() {
	bind(sdk.CapabilityDeclaration{Name: "cap.test", Kind: sdk.CapabilityReadOnly})
}
`,
	})
	_, findings := loadFixtureDecls(t, dir, "")
	for _, f := range findings {
		if f.Rule == "v3/capability-unresolved" {
			t.Fatalf("test-file declaration falsely rejected in production admission: %v", f)
		}
	}
	files, err := goFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	caps, _ := loadCapabilityDeclsOpts(dir, "", files, true)
	found := false
	for _, c := range caps {
		if c.Name == "cap.test" {
			found = true
		}
	}
	if !found {
		t.Fatal("test-file declaration missing from the Tests:true view")
	}
}

func TestCapabilityDeclRequiresResponseProjectionWhenUsed(t *testing.T) {
	p := v3ParsedFile{rel: "x.go", caps: []DerivedCapability{
		{Name: "cap.a", Kind: "read_only", IdemMode: "not_applicable", Retention: "not_applicable"},
		{Name: "cap.b", Kind: "read_only", IdemMode: "not_applicable", Retention: "not_applicable", ResponseType: "respB"},
	}}
	fs := checkCapabilityDecls(p, map[string]bool{"cap.a": true, "cap.b": true})
	found := false
	for _, f := range fs {
		if f.Rule == "v3/response-projection" && strings.Contains(f.Message, "cap.a") {
			found = true
		}
		if strings.Contains(f.Message, "cap.b") {
			t.Fatalf("declared projection flagged: %v", f)
		}
	}
	if !found {
		t.Fatalf("missing projection not reported: %v", fs)
	}
}

func TestCapabilityLoadValidatesResponseType(t *testing.T) {
	dir := writeCapFixture(t, map[string]string{
		"helper.go": `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }
type GoodResp struct{ A string }
type BadResp struct{ A string }

type capX struct{}

func (capX) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "cap.x"} }
func (capX) Call(ctx any, conn sdk.Connection, req In, id sdk.EffectID) (GoodResp, error) {
	return GoodResp{}, nil
}
func (capX) Reconcile(ctx any, conn sdk.Connection, req In, id sdk.EffectID) (GoodResp, sdk.Outcome, error) {
	return GoodResp{}, sdk.OutcomeUnknown, nil
}
func (capX) Classify(error) sdk.Outcome { return sdk.OutcomeUnknown }

type readX struct{}

func (readX) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "cap.r"} }
func (readX) Read(ctx any, conn sdk.Connection, req In) (GoodResp, error) {
	return GoodResp{}, nil
}

func bindCap[Req, Resp any](c sdk.Capability[Req, Resp], d sdk.CapabilityDeclaration) {}
func bindRead[Req, Resp any](c sdk.ReadCapability[Req, Resp], d sdk.CapabilityDeclaration) {}

func use() {
	bindCap[In, GoodResp](&capX{}, sdk.CapabilityDeclaration{Name: "cap.good", ResponseType: "GoodResp"})
	bindCap[In, GoodResp](&capX{}, sdk.CapabilityDeclaration{Name: "cap.bad", ResponseType: "BadResp"})
	bindCap[In, GoodResp](&capX{}, sdk.CapabilityDeclaration{Name: "cap.ghost", ResponseType: "TotallyFakeType"})
	bindRead[In, GoodResp](&readX{}, sdk.CapabilityDeclaration{Name: "cap.readgood", ResponseType: "GoodResp"})
	bindRead[In, GoodResp](&readX{}, sdk.CapabilityDeclaration{Name: "cap.readbad", ResponseType: "BadResp"})
}
`,
	})
	caps, findings := loadFixtureDecls(t, dir, "")
	names := map[string]bool{}
	for _, c := range caps {
		names[c.Name] = true
	}
	for _, want := range []string{"cap.good", "cap.bad", "cap.ghost", "cap.readgood", "cap.readbad"} {
		if !names[want] {
			t.Fatalf("declaration %q not extracted: %v", want, names)
		}
	}
	flagged := map[string]bool{}
	for _, f := range findings {
		if f.Rule == "v3/response-projection" {
			for _, n := range []string{"cap.bad", "cap.ghost", "cap.readbad"} {
				if strings.Contains(f.Message, n) {
					flagged[n] = true
				}
			}
		}
	}
	for _, want := range []string{"cap.bad", "cap.ghost", "cap.readbad"} {
		if !flagged[want] {
			t.Fatalf("%q did not produce a response-projection finding: %v", want, findings)
		}
	}
}

// TestAgentProjectionRuleUsesResolvedIDs is the AR3R10-F01 regression: the
// used-capability set must include resolved IDs, not just Go identifier names.
func TestAgentProjectionRuleUsesResolvedIDs(t *testing.T) {
	base := `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }
type Resp struct{ A string }

var app = sdk.New("demo")
var mailer = sdk.CapabilityRef{ID: "cap.a"}

var _ = sdk.Job[In](app, "job.use",
	sdk.Spec[In]{Permission: "job.use", LogicalKey: func(in In) string { return in.ID },
		Uses: []sdk.CapabilityRef{mailer}, Version: 1},
	func(ctx sdk.Task, in In) error { return nil })

func bind(d sdk.CapabilityDeclaration) {}

func decls() {
	bind(sdk.CapabilityDeclaration{Name: "cap.a", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
	bind(sdk.CapabilityDeclaration{Name: "cap.unused", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
}
`
	dir := writeCapFixture(t, map[string]string{"main.go": base})
	files, err := goFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	fs := checkV3Suite(Manifest{}, dir, files, "")
	flagged := map[string]bool{}
	for _, f := range fs {
		if f.Rule == "v3/response-projection" {
			for _, n := range []string{"cap.a", "cap.unused"} {
				if strings.Contains(f.Message, n) {
					flagged[n] = true
				}
			}
		}
	}
	if !flagged["cap.a"] {
		t.Fatalf("used capability without ResponseType not flagged: %v", fs)
	}
	if flagged["cap.unused"] {
		t.Fatalf("unused capability flagged: %v", fs)
	}
	// A declared, resolvable ResponseType clears the finding.
	ok := strings.Replace(base, `Name: "cap.a", Kind: sdk.CapabilityReadOnly,`, `Name: "cap.a", Kind: sdk.CapabilityReadOnly, ResponseType: "Resp",`, 1)
	dir2 := writeCapFixture(t, map[string]string{"main.go": ok})
	files2, err := goFiles(dir2)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range checkV3Suite(Manifest{}, dir2, files2, "") {
		if f.Rule == "v3/response-projection" {
			t.Fatalf("valid declaration still flagged: %v", f)
		}
	}
}
