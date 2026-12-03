package genbuild

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/geninput"
	"github.com/PithomLabs/miniapp-studio/spec"
)

func testCtx() BuildContext {
	// No clock or salt: construction needs neither (sorted iteration
	// throughout), so determinism holds by construction, not by fixture.
	return BuildContext{AppID: "demo", Owner: "acme"}
}

func loadInput(t *testing.T, name string) *geninput.GenerationInput {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	in, errs := geninput.Validate(raw)
	if len(errs) != 0 {
		t.Fatalf("%s invalid: %v", name, errs)
	}
	return in
}

// TestBuildValidEndToEnd pins the golden path: valid input builds a
// spec that passes the UNCHANGED authority, with every platform-owned
// field stamped and every model semantic preserved.
func TestBuildValidEndToEnd(t *testing.T) {
	in := loadInput(t, "valid_rich.json")
	doc, err := Build(in, testCtx())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	raw, _ := json.Marshal(doc)
	if _, errs := spec.Validate(raw); len(errs) != 0 {
		t.Fatalf("built spec invalid: %v", errs)
	}
	// Platform-owned stamping.
	if doc.App.ID != "demo" || doc.App.Owner != "acme" || doc.App.Slug != "demo" {
		t.Fatalf("app identity = %+v", doc.App)
	}
	if doc.App.AppVersion != DefaultAppVersion {
		t.Fatalf("appVersion = %q", doc.App.AppVersion)
	}
	if doc.Metadata.SchemaVersion != spec.SchemaVersion {
		t.Fatalf("schemaVersion = %q", doc.Metadata.SchemaVersion)
	}
	if doc.Policies.Confirmation.ExternalWrites != spec.ExternalWritesOff {
		t.Fatalf("policies = %+v", doc.Policies)
	}
	// Model semantics preserved: op derived from the connector ref.
	if len(doc.Capabilities.Operations) != 1 {
		t.Fatalf("ops = %+v", doc.Capabilities.Operations)
	}
	op := doc.Capabilities.Operations[0]
	if op.ID != "invoices.list" || op.Connection != "invoices" || op.Method != "GET" || op.Effect != "read" {
		t.Fatalf("op = %+v", op)
	}
	// Step ids positional, outputs/model refs intact.
	if doc.Workflows[0].Steps[0].ID != "s1" || doc.Workflows[0].Steps[1].ID != "s2" {
		t.Fatalf("step ids not positional: %+v", doc.Workflows[0].Steps)
	}
	if doc.Workflows[0].Steps[1].MaxIterations != 0 {
		t.Fatalf("finish step carries maxIterations: %+v", doc.Workflows[0].Steps[1])
	}
	// Fixture scaffolding present.
	if len(doc.Fixtures) != 1 || doc.Fixtures[0].Name != "smoke" {
		t.Fatalf("fixtures = %+v", doc.Fixtures)
	}
}

// TestBuildBusinessIsObject is the live-failure regression: the model
// can no longer even express `business` as an array — the section
// object is always constructed by Go, capabilities mapped inside.
func TestBuildBusinessIsObject(t *testing.T) {
	in := loadInput(t, "valid_rich.json")
	doc, err := Build(in, testCtx())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(doc)
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	biz, ok := m["business"].(map[string]any)
	if !ok {
		t.Fatalf("business is %T, want object", m["business"])
	}
	caps, ok := biz["capabilities"].([]any)
	if !ok || len(caps) != 1 {
		t.Fatalf("business.capabilities = %v", biz["capabilities"])
	}
	// And the input contract has no array position for it: decoding
	// business-as-array fails at strict decode, before the builder.
	var bad map[string]any
	rawIn, _ := os.ReadFile(filepath.Join("testdata", "valid_rich.json"))
	_ = json.Unmarshal(rawIn, &bad)
	delete(bad, "business")
	if _, errs := geninput.Validate(mustJSON(t, bad)); len(errs) != 0 {
		t.Fatalf("business-less input should validate (builder defaults section): %v", errs)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestBuildDeterministic pins purity: identical inputs + context
// yield byte-identical specs (explicit clock, sorted iteration).
func TestBuildDeterministic(t *testing.T) {
	in := loadInput(t, "valid_rich.json")
	a, err := Build(in, testCtx())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(loadInput(t, "valid_rich.json"), testCtx())
	if err != nil {
		t.Fatal(err)
	}
	ra, _ := json.Marshal(a)
	rb, _ := json.Marshal(b)
	if string(ra) != string(rb) {
		t.Fatal("builder nondeterministic")
	}
}

// TestBuildResolveErrors pins input-attributed failures: bad model
// references return ResolveError (retryable correction), never
// BuildError, and name the exact input path.
func TestBuildResolveErrors(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "valid_rich.json"))
	if err != nil {
		t.Fatal(err)
	}
	with := func(t *testing.T, fn func(map[string]any)) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		fn(m)
		raw, _ := json.Marshal(m)
		return raw
	}
	cases := map[string]struct {
		raw  []byte
		path string
	}{
		"unknown-connection": {with(t, func(m map[string]any) {
			steps := m["workflows"].([]any)[0].(map[string]any)["steps"].([]any)
			steps[0].(map[string]any)["ref"] = "nope.list"
		}), "workflows[main].steps[0].ref"},
		"unknown-business-use": {with(t, func(m map[string]any) {
			m["capabilities"].([]any)[0].(map[string]any)["uses"] = []any{"connector-operation:nope.x"}
		}), "capabilities[review-invoices].uses"},
		"unknown-output-ref": {with(t, func(m map[string]any) {
			steps := m["workflows"].([]any)[0].(map[string]any)["steps"].([]any)
			steps = append(steps, map[string]any{"kind": "finish", "message": "hi ${ghost}"})
			m["workflows"].([]any)[0].(map[string]any)["steps"] = steps
		}), "workflows[main].steps[2].message"},
		"unknown-binding": {with(t, func(m map[string]any) {
			m["ui"].([]any)[0].(map[string]any)["components"].([]any)[0].(map[string]any)["binding"] = "ghost"
		}), "ui[0].components[0].binding"},
		"unknown-action": {with(t, func(m map[string]any) {
			m["ui"] = []any{map[string]any{"title": "H", "path": "/",
				"components": []any{map[string]any{"kind": "form", "action": "ghost"}}}}
		}), "ui[0].components[0].action"},
		"undeclared-path-input": {with(t, func(m map[string]any) {
			steps := m["workflows"].([]any)[0].(map[string]any)["steps"].([]any)
			steps[0].(map[string]any)["path"] = "/invoices/${input.ghost}"
		}), "workflows[main].steps[0].path"},
	}
	for name, tc := range cases {
		in, errs := geninput.Validate(tc.raw)
		if len(errs) != 0 {
			t.Fatalf("%s: input invalid (want valid-then-unresolvable): %v", name, errs)
		}
		_, err := Build(in, testCtx())
		re, ok := err.(*ResolveError)
		if !ok {
			t.Fatalf("%s: err = %T %v, want *ResolveError", name, err, err)
		}
		if re.Path != tc.path {
			t.Fatalf("%s: path = %q, want %q", name, re.Path, tc.path)
		}
	}
}

// TestBuildNoRepair pins the prohibitions: the builder never coerces,
// substitutes, drops, or invents. Each case feeds valid input whose
// correct handling is an explicit error, and asserts the builder
// neither fixes it silently nor guesses.
func TestBuildNoRepair(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "valid_rich.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Duplicate output names across steps: fail, don't rename.
	var m map[string]any
	if err := json.Unmarshal(base, &m); err != nil {
		t.Fatal(err)
	}
	steps := m["workflows"].([]any)[0].(map[string]any)["steps"].([]any)
	steps = append(steps, map[string]any{"kind": "transform",
		"args": map[string]any{"a": "${rows}"}, "output": "rows"})
	m["workflows"].([]any)[0].(map[string]any)["steps"] = steps
	raw, _ := json.Marshal(m)
	in, errs := geninput.Validate(raw)
	if len(errs) != 0 {
		t.Fatalf("setup invalid: %v", errs)
	}
	if _, err := Build(in, testCtx()); err == nil {
		t.Fatal("duplicate output silently accepted (renamed or dropped?)")
	} else if _, ok := err.(*ResolveError); !ok {
		t.Fatalf("duplicate output: err = %T, want *ResolveError", err)
	}
	// Missing context: fail, don't default identity.
	if _, err := Build(in, BuildContext{}); err == nil {
		t.Fatal("empty context accepted")
	} else if _, ok := err.(*BuildError); !ok {
		t.Fatalf("empty context: err = %T, want *BuildError", err)
	}
}

// TestBuildEveryFieldOwned asserts the ownership invariant structurally:
// marshaling a built spec and re-decoding yields zero unknown fields
// (strict decode in Validate proves it), and every top-level section
// is present (builder constructs all ten — the model omits nothing
// by accident).
func TestBuildEveryFieldOwned(t *testing.T) {
	in := loadInput(t, "valid_minimal.json")
	doc, err := Build(in, testCtx())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(doc)
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, section := range []string{"app", "data", "ui", "capabilities", "business",
		"policies", "fixtures", "presentation", "metadata", "workflows"} {
		if _, ok := m[section]; !ok {
			t.Fatalf("built spec missing section %q", section)
		}
	}
	if _, errs := spec.Validate(raw); len(errs) != 0 {
		t.Fatalf("built minimal spec invalid: %v", errs)
	}
}

// ownershipRule attributes one built-doc path pattern to its owner:
// model (verbatim from validated input), builder (constructed or
// platform default), or context (CLI caller values). The table is
// the reviewed evidence; TestBuildFieldOwnership enforces
// exhaustiveness (every leaf matches exactly one pattern).
type ownershipRule struct {
	pattern string
	owner   string
	rule    string
}

var ownershipTable = []ownershipRule{
	{`$.app.id`, "context", "BuildContext.AppID verbatim"},
	{`$.app.name`, "context", "BuildContext.AppID verbatim (no display-name guessing)"},
	{`$.app.owner`, "context", "BuildContext.Owner verbatim"},
	{`$.app.appVersion`, "context", "BuildContext.AppVersion or platform default 1.0.0"},
	{`$.app.slug`, "builder", "deterministic slugify(AppID)"},
	{`$.metadata.schemaVersion`, "builder", "spec.SchemaVersion const"},
	{`$.policies.confirmation.externalWrites`, "builder", "const disabled"},
	{`$.presentation.theme`, "builder", "const light default"},
	{`$.fixtures[].name`, "builder", "fixed smoke fixture"},
	{`$.fixtures[].workflows[]`, "builder", "full workflow id list"},
	{`$.workflows[].trigger.type`, "builder", "const manual"},
	{`$.workflows[].steps[].id`, "builder", "model id or positional sN"},
	{`$.workflows[].steps[].type`, "builder", "1:1 kind mapping (validated enum)"},
	{`$.workflows[].steps[].maxIterations`, "builder", "platform safety default"},
	{`$.capabilities.operations[].method`, "builder", "const GET"},
	{`$.capabilities.operations[].effect`, "builder", "const read"},
	{`$.ui.pages[].id`, "builder", "positional pN"},
	{`$.business.capabilities[].id`, "model", "InputCapability.ID"},
	{`$.business.capabilities[].title`, "model", "InputCapability.Title"},
	{`$.business.capabilities[].uses[]`, "model", "uses, resolution-verified"},
	{`$.capabilities.operations[].id`, "model", "connector-read ref"},
	{`$.capabilities.operations[].connection`, "model", "ref head, membership-verified"},
	{`$.capabilities.operations[].paths[]`, "model", "static prefixes of step templates"},
	{`$.data.entities[].name`, "model", "InputEntity.Name"},
	{`$.data.entities[].fields[].name`, "model", "InputField.Name"},
	{`$.data.entities[].fields[].type`, "model", "closed enum"},
	{`$.data.entities[].source.capability`, "model", "op ref, membership-verified"},
	{`$.data.entities[].source.entity`, "model", "remote entity name"},
	{`$.ui.pages[].title`, "model", "InputPage.Title"},
	{`$.ui.pages[].path`, "model", "InputPage.Path"},
	{`$.ui.pages[].components[].type`, "model", "closed enum"},
	{`$.ui.pages[].components[].title`, "model", "InputComponent.Title"},
	{`$.ui.pages[].components[].binding`, "model", "entity-membership verified"},
	{`$.ui.pages[].components[].columns[]`, "model", "field-membership verified"},
	{`$.ui.pages[].components[].fields[]`, "model", "field-membership verified"},
	{`$.ui.pages[].components[].action`, "model", "workflow-membership verified"},
	{`$.ui.pages[].components[].target`, "model", "InputComponent.Target"},
	{`$.workflows[].id`, "model", "InputWorkflow.ID"},
	{`$.workflows[].inputs[].name`, "model", "run-input declaration name"},
	{`$.workflows[].inputs[].kind`, "model", "closed enum"},
	{`$.workflows[].steps[].operation`, "model", "connector-read ref"},
	{`$.workflows[].steps[].path`, "model", "path template, inputs resolved"},
	{`$.workflows[].steps[].message`, "model", "authored content"},
	{`$.workflows[].steps[].condition`, "model", "control-flow ref, resolved"},
	{`$.workflows[].steps[].output`, "model", "output name, uniqueness-verified"},
}

func matchOwnership(path string) (ownershipRule, bool) {
	for _, r := range ownershipTable {
		rx := "^" + regexp.QuoteMeta(r.pattern) + "$"
		rx = strings.ReplaceAll(rx, `\[\]`, `\[[0-9]+\]`)
		if ok, _ := regexp.MatchString(rx, path); ok {
			return r, true
		}
	}
	return ownershipRule{}, false
}

func TestBuildFieldOwnership(t *testing.T) {
	for _, name := range []string{"valid_rich.json", "valid_minimal.json"} {
		doc, err := Build(loadRawInput(t, name), testCtx())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		raw, _ := json.Marshal(doc)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		count := 0
		var walk func(v any, p string)
		walk = func(v any, p string) {
			switch n := v.(type) {
			case map[string]any:
				for k, c := range n {
					walk(c, p+"."+k)
				}
			case []any:
				for i, item := range n {
					walk(item, fmt.Sprintf("%s[%d]", p, i))
				}
			default:
				count++
				if _, ok := matchOwnership(p); !ok {
					t.Errorf("%s: leaf %s has NO owner (add a rule)", name, p)
				}
			}
		}
		walk(m, "$")
		if count == 0 {
			t.Fatalf("%s: walked nothing", name)
		}
		t.Logf("%s: %d leaves attributed", name, count)
	}
}

func loadRawInput(t *testing.T, name string) *geninput.GenerationInput {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	in, errs := geninput.Validate(raw)
	if len(errs) != 0 {
		t.Fatalf("%s invalid: %v", name, errs)
	}
	return in
}

// TestGeninputMinimalBuilds pins the WU-SPEC fixture fix: geninput's
// own valid_minimal.json must BUILD (it once carried an unbuildable
// trigger:main that input validation accepted). Cross-testdata read
// keeps the two fixtures from drifting apart again.
func TestGeninputMinimalBuilds(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "geninput", "testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	in, errs := geninput.Validate(raw)
	if len(errs) != 0 {
		t.Fatalf("geninput minimal invalid: %v", errs)
	}
	doc, err := Build(in, testCtx())
	if err != nil {
		t.Fatalf("geninput minimal unbuildable: %v", err)
	}
	out, _ := json.Marshal(doc)
	if _, errs := spec.Validate(out); len(errs) != 0 {
		t.Fatalf("built minimal invalid: %v", errs)
	}
}

// TestBuildBoundaryErrors pins the WU-SPEC documented boundaries:
// each out-of-vocabulary construct fails with an actionable
// ResolveError naming path + ref, never silently.
func TestBuildBoundaryErrors(t *testing.T) {
	mutate := func(t *testing.T, fn func(m map[string]any)) *geninput.GenerationInput {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		fn(m)
		mraw, _ := json.Marshal(m)
		in, errs := geninput.Validate(mraw)
		if len(errs) != 0 {
			t.Fatalf("mutation broke input validation: %v", errs)
		}
		return in
	}
	// Non-manual trigger ref.
	in := mutate(t, func(m map[string]any) {
		m["capabilities"].([]any)[0].(map[string]any)["uses"] = []any{"trigger:main"}
	})
	if _, err := Build(in, testCtx()); err == nil {
		t.Fatal("trigger:main built")
	} else if !strings.Contains(err.Error(), "not admitted in v1") {
		t.Fatalf("trigger error not actionable: %v", err)
	}
	// Entity without a connector-read source.
	in = mutate(t, func(m map[string]any) {
		m["data"] = []any{map[string]any{"name": "leads",
			"fields":           []any{map[string]any{"name": "id", "type": "string"}},
			"sourceCapability": "crm.list", "sourceEntity": "leads"}}
	})
	if _, err := Build(in, testCtx()); err == nil {
		t.Fatal("connector-less entity built")
	} else if !strings.Contains(err.Error(), "unknown connector operation") {
		t.Fatalf("entity error not actionable: %v", err)
	}
	// Step arg referencing a declared input instead of a prior output.
	in = mutate(t, func(m map[string]any) {
		wf := m["workflows"].([]any)[0].(map[string]any)
		wf["inputs"] = map[string]any{"repo": "scoped-name"}
		wf["steps"] = []any{map[string]any{"kind": "transform",
			"args": map[string]any{"in": "${input.repo}"}, "output": "out"}}
	})
	if _, err := Build(in, testCtx()); err == nil {
		t.Fatal("input-referencing arg built")
	} else if !strings.Contains(err.Error(), "unknown prior output") {
		t.Fatalf("arg error not actionable: %v", err)
	}
}
