package spec

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/internal/schemaeval"
)

// TestSchemaEnumsMatchValidator proves the enum tables never
// contradict the validator: map-backed vocabularies equal the
// validator's own maps exactly; switch-based ones are verified by
// targeted Validate() calls (every table value passes, a bogus
// value fails at that path).
func TestSchemaEnumsMatchValidator(t *testing.T) {
	enums := SchemaEnums()
	mapCases := map[string]struct {
		key string
		m   map[string]bool
	}{
		"Step.type":      {"Step.type", stepTypes},
		"Component.type": {"Component.type", componentTypes},
		"Field.type":     {"Field.type", fieldTypes},
		"Filter.op":      {"Filter.op", filterOps},
		"Aggregate.func": {"Aggregate.func", aggregateFuncs},
	}
	for name, tc := range mapCases {
		got, ok := enums[name]
		if !ok {
			t.Fatalf("enum table missing %s", name)
		}
		var want []string
		for k := range tc.m {
			want = append(want, k)
		}
		sort.Strings(got)
		sort.Strings(want)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("enum %s = %v, validator map = %v", name, got, want)
		}
	}
	// Switch-based enums: admitted values pass, bogus fails at path.
	raw, err := os.ReadFile(filepath.Join("testdata", "valid_minimal.json"))
	if err != nil {
		t.Fatal(err)
	}
	set := func(t *testing.T, path, val string) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		segs := strings.Split(path, ".")
		node := doc
		for _, s := range segs[:len(segs)-1] {
			node = node[s].(map[string]any)
		}
		node[segs[len(segs)-1]] = val
		out, err := json.Marshal(node)
		_ = out
		if err != nil {
			t.Fatal(err)
		}
		full, _ := json.Marshal(doc)
		return full
	}
	atPath := func(errs []Error, path string) bool {
		for _, e := range errs {
			if e.Path == path {
				return true
			}
		}
		return false
	}
	switchCases := []struct {
		path string
		good []string
		bad  string
	}{
		{"metadata.schemaVersion", []string{SchemaVersion}, "v9"},
		{"policies.confirmation.externalWrites", []string{ExternalWritesOff}, "enabled"},
		{"presentation.theme", []string{"", "light", "dark"}, "neon"},
	}
	for _, tc := range switchCases {
		for _, g := range tc.good {
			if _, errs := Validate(set(t, tc.path, g)); atPath(errs, tc.path) {
				t.Fatalf("%s=%q wrongly rejected: %v", tc.path, g, errs)
			}
		}
		if _, errs := Validate(set(t, tc.path, tc.bad)); !atPath(errs, tc.path) {
			t.Fatalf("%s=%q wrongly accepted (errs: %v)", tc.path, tc.bad, errs)
		}
	}
	// Capability axes live on operations; the minimal fixture has
	// none, so inject one operation to host them.
	opDoc := func(t *testing.T, op map[string]any) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		doc["capabilities"] = map[string]any{"operations": []any{op}}
		full, _ := json.Marshal(doc)
		return full
	}
	baseOp := map[string]any{"id": "t.o", "connection": "c1", "method": "GET", "paths": []any{"/v"}, "effect": "read"}
	axisCases := []struct {
		field string
		good  []string
		bad   string
	}{
		{"method", []string{"GET"}, "POST"},
		{"effect", []string{"read"}, "write"},
		{"executionClass", []string{"", "A", "B", "C", "D"}, "Z"},
		{"effectRisk", []string{"", "none", "read"}, "draft"},
		{"trustMode", []string{"", "dry-run", "confirm", "autonomous"}, "yolo"},
		{"placement", []string{"", "local", "sprite", "machine", "hybrid"}, "moon"},
	}
	for _, tc := range axisCases {
		for _, g := range tc.good {
			op := map[string]any{}
			for k, v := range baseOp {
				op[k] = v
			}
			op[tc.field] = g
			if _, errs := Validate(opDoc(t, op)); atPath(errs, "capabilities.operations[0]."+tc.field) {
				t.Fatalf("op.%s=%q wrongly rejected: %v", tc.field, g, errs)
			}
		}
		op := map[string]any{}
		for k, v := range baseOp {
			op[k] = v
		}
		op[tc.field] = tc.bad
		if _, errs := Validate(opDoc(t, op)); !atPath(errs, "capabilities.operations[0]."+tc.field) {
			t.Fatalf("op.%s=%q wrongly accepted (errs: %v)", tc.field, tc.bad, errs)
		}
	}
	// Trigger + input kind.
	trigDoc := func(t *testing.T, typ string) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		doc["workflows"] = []any{map[string]any{"id": "w", "trigger": map[string]any{"type": typ},
			"steps": []any{map[string]any{"id": "s", "type": "finish", "message": "m"}}}}
		full, _ := json.Marshal(doc)
		return full
	}
	if _, errs := Validate(trigDoc(t, "manual")); atPath(errs, "workflows[0].trigger.type") {
		t.Fatalf("manual trigger rejected: %v", errs)
	}
	if _, errs := Validate(trigDoc(t, "cron")); !atPath(errs, "workflows[0].trigger.type") {
		t.Fatalf("cron trigger accepted: %v", errs)
	}
}

// TestSchemaMinItemsCrossChecked proves every minItems entry: emptying
// the array fails validation at that path.
func TestSchemaMinItemsCrossChecked(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "valid_invoice_review.json"))
	if err != nil {
		t.Fatal(err)
	}
	emptiers := map[string]func(map[string]any){
		"UISection.pages": func(doc map[string]any) {
			doc["ui"].(map[string]any)["pages"] = []any{}
		},
		"Workflow.steps": func(doc map[string]any) {
			doc["workflows"].([]any)[0].(map[string]any)["steps"] = []any{}
		},
		"CapabilityOp.paths": func(doc map[string]any) {
			doc["capabilities"].(map[string]any)["operations"].([]any)[0].(map[string]any)["paths"] = []any{}
		},
		"BusinessCapability.uses": func(doc map[string]any) {
			doc["business"].(map[string]any)["capabilities"].([]any)[0].(map[string]any)["uses"] = []any{}
		},
		"MiniappSpec.fixtures": func(doc map[string]any) {
			doc["fixtures"] = []any{}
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
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		empty(doc)
		out, _ := json.Marshal(doc)
		if _, errs := Validate(out); len(errs) == 0 {
			t.Fatalf("empty %s accepted", key)
		}
	}
}

// TestSchemaAcceptsValidCorpus proves the generated schema accepts
// every valid corpus document through the subset evaluator.
func TestSchemaAcceptsValidCorpus(t *testing.T) {
	doc, err := SchemaDocument()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"valid_invoice_review.json", "valid_minimal.json"} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if errs := schemaeval.Eval(t, raw, doc); len(errs) != 0 {
			t.Fatalf("%s rejected by generated schema: %v", name, errs)
		}
	}
}

// TestSchemaRejectsShapeViolations proves the generated schema
// rejects the exact shape failures the live loop kept hitting —
// each case also fails spec.Validate (evaluator never contradicts
// the authority in either direction here).
func TestSchemaRejectsShapeViolations(t *testing.T) {
	doc, err := SchemaDocument()
	if err != nil {
		t.Fatal(err)
	}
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
		"top-level-extra": mutate(t, func(m map[string]any) { m["schema"] = "x" }),
		"business-as-array": mutate(t, func(m map[string]any) {
			m["business"] = []any{"x"}
		}),
		"bare-string-input": mutate(t, func(m map[string]any) {
			m["workflows"].([]any)[0].(map[string]any)["steps"] = []any{
				map[string]any{"id": "s", "type": "transform", "input": "oops", "output": "o"},
			}
		}),
		"missing-app-id": mutate(t, func(m map[string]any) {
			delete(m["app"].(map[string]any), "id")
		}),
		"bad-method-enum": mutate(t, func(m map[string]any) {
			m["capabilities"] = map[string]any{"operations": []any{
				map[string]any{"id": "t.o", "connection": "c", "method": "POST", "paths": []any{"/v"}, "effect": "read"},
			}}
		}),
		"empty-pages": mutate(t, func(m map[string]any) {
			m["ui"].(map[string]any)["pages"] = []any{}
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

// TestSchemaGolden pins byte-identical regeneration: the checked-in
// schema is always exactly what the generator emits from current Go.
func TestSchemaGolden(t *testing.T) {
	raw, err := GenerateJSONSchema()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "miniappspec.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(want) {
		t.Fatal("generated schema drifted from testdata/miniappspec.schema.json (regenerate deliberately)")
	}
}
