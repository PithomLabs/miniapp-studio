package spec

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
)

// SchemaEnums is the closed-vocabulary table: "Type.jsonfield" → the
// exact admitted values, built FROM the consts (compile-time coupled)
// and cross-checked against the validator's own maps by test. Fields
// where "" is validator-accepted include "" explicitly — the schema
// must never contradict the validator in either direction.
func SchemaEnums() map[string][]string {
	return map[string][]string{
		"CapabilityOp.method":          {MethodGet},
		"CapabilityOp.effect":          {EffectRead},
		"CapabilityOp.executionClass":  {"", ClassA, ClassB, ClassC, ClassD},
		"CapabilityOp.effectRisk":      {"", RiskNone, RiskRead},
		"CapabilityOp.trustMode":       {"", TrustDryRun, TrustConfirm, TrustAutonomous},
		"CapabilityOp.placement":       {"", PlaceLocal, PlaceSprite, PlaceMachine, PlaceHybrid},
		"Trigger.type":                 {TriggerManual},
		"Step.type":                    {StepConnectorRead, StepTransform, StepBranch, StepBoundedLoop, StepNotify, StepFinish, StepConfirm},
		"WorkflowInput.kind":           {InputSegment, InputScopedName, InputIntegerID},
		"ConfirmPolicy.externalWrites": {ExternalWritesOff},
		"Component.type": {ComponentDashboard, ComponentMetricCard, ComponentTable,
			ComponentRecordDetail, ComponentForm, ComponentActionButton, ComponentChart,
			ComponentPermissionsCard, ComponentRunResult, ComponentStatusPanel},
		"Field.type":                    {FieldString, FieldInteger, FieldNumber, FieldBoolean, FieldDate, FieldObject, FieldArray},
		"Filter.op":                     {OpEq, OpNeq, OpGt, OpGte, OpLt, OpLte, OpContains, OpIn},
		"SortKey.dir":                   {"", "asc", "desc"},
		"Aggregate.func":                {"count", "sum", "avg"},
		"MetadataSection.schemaVersion": {SchemaVersion},
		"PresentationSection.theme":     {"", "light", "dark"},
	}
}

// SchemaMinItems pins non-empty array rules: "Type.jsonfield" →
// minimum length. Each entry is cross-checked (empty array must fail
// validation) by test.
func SchemaMinItems() map[string]int {
	return map[string]int{
		"UISection.pages":         1,
		"Workflow.steps":          1,
		"CapabilityOp.paths":      1,
		"BusinessCapability.uses": 1,
		"MiniappSpec.fixtures":    1,
	}
}

// GenerateJSONSchema emits a draft 2020-12-subset JSON Schema for
// MiniappSpec, derived from the canonical Go contract: struct shapes
// and json tags by reflection, required[] from RequiredJSONFields,
// enums from SchemaEnums, minItems from SchemaMinItems. Deterministic
// output (struct order; sorted map keys). additionalProperties:false
// on every object (strict decoding parity).
//
// Boundary: SHAPE ONLY. Semantic rules (bindings resolve, identifiers
// unique, secret scan, hash binding, conditional per-type fields)
// stay Go-only; spec.Validate remains the sole authority.
func GenerateJSONSchema() ([]byte, error) {
	return GenerateForContract(reflect.TypeOf(MiniappSpec{}), "MiniappSpec",
		"https://miniapp-studio.dev/miniappspec/v1.schema.json",
		RequiredJSONFields(), SchemaEnums(), SchemaMinItems())
}

// GenerateForContract emits the same draft subset for ANY contract
// root: struct shapes by reflection plus caller-supplied required,
// enum, and minItems tables. Shared by MiniappSpec and
// GenerationInput so both schemas derive from Go by construction.
// Callers own table↔validator consistency tests (see the
// RequiredTableMatchesValidator pattern); nothing is inferred from
// struct tags alone.
func GenerateForContract(root reflect.Type, title, id string, required map[string][]string, enums map[string][]string, minItems map[string]int) ([]byte, error) {
	defs := map[string]any{}
	resolved := schemaFor(root, title, required, enums, minItems, defs)
	doc := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"$id":     id,
		"title":   title,
		"$defs":   defs,
	}
	for k, v := range resolved {
		doc[k] = v
	}
	return json.MarshalIndent(doc, "", "  ")
}

func schemaFor(t reflect.Type, typeName string, required map[string][]string, enums map[string][]string, minItems map[string]int, defs map[string]any) map[string]any {
	if t.Kind() != reflect.Struct {
		return nil
	}
	if _, ok := defs[typeName]; ok {
		return map[string]any{"$ref": "#/$defs/" + typeName}
	}
	// Reserve first (recursive types resolve via $ref).
	defs[typeName] = true
	props := map[string]any{}
	var req []string
	for _, f := range required[typeName] {
		req = append(req, f)
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if name == "" || name == "-" {
			continue
		}
		props[name] = schemaForType(f.Type, typeName+"."+name, required, enums, minItems, defs)
		if m, ok := minItems[typeName+"."+name]; ok {
			if pm, ok := props[name].(map[string]any); ok {
				pm["minItems"] = m
			}
		}
	}
	sort.Strings(req)
	def := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(req) > 0 {
		def["required"] = req
	}
	defs[typeName] = def
	return map[string]any{"$ref": "#/$defs/" + typeName}
}

func schemaForType(t reflect.Type, path string, required map[string][]string, enums map[string][]string, minItems map[string]int, defs map[string]any) map[string]any {
	// Named scalar-ish kinds first.
	switch t.Kind() {
	case reflect.String:
		m := map[string]any{"type": "string"}
		if ev, ok := enums[path]; ok {
			m["enum"] = ev
		}
		return m
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string"}
		}
		return map[string]any{"type": "array", "items": schemaForType(t.Elem(), path+"[]", required, enums, minItems, defs)}
	case reflect.Map:
		// Dynamic-key maps: keys are data, never schema. additionalProperties
		// carries the value shape (or true for `any`); a table enum on
		// the PATH constrains map values (e.g. run-input kinds).
		if t.Elem().Kind() == reflect.Interface && t.Elem().NumMethod() == 0 {
			return map[string]any{"type": "object", "additionalProperties": true}
		}
		valSchema := schemaForType(t.Elem(), path+"{}", required, enums, minItems, defs)
		if ev, ok := enums[path]; ok {
			valSchema["enum"] = ev
		}
		return map[string]any{"type": "object", "additionalProperties": valSchema}
	case reflect.Interface:
		if t.NumMethod() == 0 {
			return map[string]any{}
		}
		return map[string]any{}
	case reflect.Struct:
		name := t.Name()
		if name == "" {
			return map[string]any{"type": "object"}
		}
		return schemaFor(t, name, required, enums, minItems, defs)
	default:
		return map[string]any{}
	}
}

// SchemaDocument returns the parsed generated schema (for tests and
// prompt embedding callers that need the decoded form).
func SchemaDocument() (map[string]any, error) {
	raw, err := GenerateJSONSchema()
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return doc, nil
}
