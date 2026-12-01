package geninput

import (
	"reflect"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// SchemaEnums is the closed-vocabulary table for GenerationInput,
// built FROM the const slices (compile-time coupled) and
// cross-checked against Validate by test.
func SchemaEnums() map[string][]string {
	return map[string][]string{
		"InputStep.kind":      StepKinds,
		"InputStep.inputs":    InputKinds,
		"InputField.type":     FieldTypes,
		"InputComponent.kind": ComponentKinds,
	}
}

// SchemaMinItems pins non-empty array rules, cross-checked by test
// (empty array must fail validation at that path).
func SchemaMinItems() map[string]int {
	return map[string]int{
		"GenerationInput.capabilities": 1,
		"GenerationInput.workflows":    1,
		"InputWorkflow.steps":          1,
		"InputCapability.uses":         1,
		"InputEntity.fields":           1,
		"InputPage.components":         1,
	}
}

// GenerateJSONSchema emits the draft-subset JSON Schema for
// GenerationInput via the shared generator: struct shapes by
// reflection, required/enums/minItems from the tables above.
// Deterministic; golden-pinned.
func GenerateJSONSchema() ([]byte, error) {
	return spec.GenerateForContract(reflect.TypeOf(GenerationInput{}), "GenerationInput",
		"https://miniapp-studio.dev/geninput/v1.schema.json",
		RequiredJSONFields(), SchemaEnums(), SchemaMinItems())
}
