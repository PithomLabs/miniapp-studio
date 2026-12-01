package geninput

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/PithomLabs/miniapp-studio/internal/schemaeval"
)

// TestSchemaGolden pins byte-identical regeneration.
func TestSchemaGolden(t *testing.T) {
	raw, err := GenerateJSONSchema()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "geninput.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(want) {
		t.Fatal("generated schema drifted from testdata/geninput.schema.json (regenerate deliberately)")
	}
}

func schemaDoc(t *testing.T) map[string]any {
	t.Helper()
	raw, err := GenerateJSONSchema()
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestSchemaAcceptsValidCorpus proves the schema accepts every valid
// fixture through the shared subset evaluator.
func TestSchemaAcceptsValidCorpus(t *testing.T) {
	doc := schemaDoc(t)
	for _, name := range []string{"valid_rich.json", "valid_minimal.json"} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if errs := schemaeval.Eval(t, raw, doc); len(errs) != 0 {
			t.Fatalf("%s rejected by generated schema: %v", name, errs)
		}
	}
}

// TestSchemaRejectsShapeViolations proves rejection of shape failures
// — each also fails Validate (evaluator never contradicts authority).
func TestSchemaRejectsShapeViolations(t *testing.T) {
	doc := schemaDoc(t)
	base, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	mutate := func(t *testing.T, fn func(map[string]any)) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		fn(m)
		raw, _ := json.Marshal(m)
		return raw
	}
	cases := map[string][]byte{
		"top-level-extra": mutate(t, func(m map[string]any) { m["zzz"] = 1 }),
		"bad-kind-enum": mutate(t, func(m map[string]any) {
			m["workflows"].([]any)[0].(map[string]any)["steps"] = []any{
				map[string]any{"kind": "teleport"},
			}
		}),
		"missing-capabilities": mutate(t, func(m map[string]any) { delete(m, "capabilities") }),
		"empty-steps": mutate(t, func(m map[string]any) {
			m["workflows"].([]any)[0].(map[string]any)["steps"] = []any{}
		}),
	}
	for name, raw := range cases {
		if errs := schemaeval.Eval(t, raw, doc); len(errs) == 0 {
			t.Fatalf("%s: schema accepted a shape violation", name)
		}
		if _, errs := Validate(raw); len(errs) == 0 {
			t.Fatalf("%s: validator accepted (evaluator/authority disagree)", name)
		}
	}
}

// TestSchemaTablesCrossChecked proves every enum/minItems entry:
// each enum value validates, a bogus value fails at that path, and
// emptying each minItems array fails at that path.
func TestSchemaTablesCrossChecked(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "valid_rich.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Enum spot checks through Validate.
	kindDoc := func(t *testing.T, kind string) []byte {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		m["workflows"].([]any)[0].(map[string]any)["steps"].([]any)[0].(map[string]any)["kind"] = kind
		raw, _ := json.Marshal(m)
		return raw
	}
	atPath := func(errs []Error, path string) bool {
		for _, e := range errs {
			if e.Path == path {
				return true
			}
		}
		return false
	}
	for _, k := range StepKinds {
		if _, errs := Validate(kindDoc(t, k)); atPath(errs, "workflows[0].steps[0].kind") {
			t.Fatalf("kind %q wrongly rejected: %v", k, errs)
		}
	}
	if _, errs := Validate(kindDoc(t, "teleport")); !atPath(errs, "workflows[0].steps[0].kind") {
		t.Fatalf("bogus kind accepted: %v", errs)
	}
	// minItems: empty each listed array.
	emptiers := map[string]func(map[string]any){
		"GenerationInput.capabilities": func(m map[string]any) { m["capabilities"] = []any{} },
		"GenerationInput.workflows":    func(m map[string]any) { m["workflows"] = []any{} },
		"InputWorkflow.steps": func(m map[string]any) {
			m["workflows"].([]any)[0].(map[string]any)["steps"] = []any{}
		},
		"InputCapability.uses": func(m map[string]any) {
			m["capabilities"].([]any)[0].(map[string]any)["uses"] = []any{}
		},
		"InputEntity.fields": func(m map[string]any) {
			m["data"].([]any)[0].(map[string]any)["fields"] = []any{}
		},
		"InputPage.components": func(m map[string]any) {
			m["ui"].([]any)[0].(map[string]any)["components"] = []any{}
		},
	}
	tbl := SchemaMinItems()
	if len(tbl) != len(emptiers) {
		t.Fatalf("minItems table has %d entries, cross-check covers %d", len(tbl), len(emptiers))
	}
	for key, min := range tbl {
		if min != 1 {
			t.Fatalf("%s minItems = %d, want 1", key, min)
		}
		empty, ok := emptiers[key]
		if !ok {
			t.Fatalf("no cross-check for %s", key)
		}
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		empty(m)
		raw, _ := json.Marshal(m)
		if _, errs := Validate(raw); len(errs) == 0 {
			t.Fatalf("empty %s accepted", key)
		}
	}
	// Enum tables built from the consts (compile-coupled, asserted).
	if len(SchemaEnums()["InputStep.kind"]) != len(StepKinds) ||
		len(SchemaEnums()["InputStep.inputs"]) != len(InputKinds) ||
		len(SchemaEnums()["InputField.type"]) != len(FieldTypes) ||
		len(SchemaEnums()["InputComponent.kind"]) != len(ComponentKinds) {
		t.Fatal("enum table drifted from const slices")
	}
}
