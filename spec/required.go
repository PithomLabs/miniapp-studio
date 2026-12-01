package spec

// RequiredJSONFields is the canonical requiredness table: Go struct
// type name → required JSON field names. This table — NOT struct
// omitempty tags — is the source of truth for required properties
// (per the approved clarification: tags do not reliably establish
// requiredness during unmarshalling).
//
// Every entry is enforced by TestRequiredTableMatchesValidator,
// which removes each listed field from valid corpus documents and
// requires a validation error citing that path, and removes every
// UNLISTED present field requiring NO error at its path. The table
// therefore cannot drift from validator behavior in either
// direction: overclaims fail (removal passes) and underclaims fail
// (removal errors unlisted).
//
// Conditionally-required fields (message for finish/notify/confirm,
// input/output for transform, maxIterations for loops) are NOT in
// this table: JSON Schema required[] cannot express per-subtype
// rules, so they stay validator-only (+ prompt matrix text).
// Array-nonempty rules (pages, steps, paths, fixtures) are likewise
// validator-enforced (minItems in generated schema, not required).
func RequiredJSONFields() map[string][]string {
	return map[string][]string{
		"MiniappSpec":         {"app", "ui", "policies", "fixtures", "metadata"},
		"AppSection":          {"id", "slug", "name", "appVersion", "owner"},
		"DataSection":         {},
		"Entity":              {"name", "source"},
		"Field":               {"name", "type"},
		"DataSource":          {"capability", "entity"},
		"Query":               {"name", "entity"},
		"Filter":              {"field", "op", "value"},
		"SortKey":             {"field"},
		"Aggregate":           {"func", "field", "as"},
		"UISection":           {"pages"},
		"Page":                {"id", "title", "path"},
		"Component":           {"type"},
		"Workflow":            {"id", "trigger", "steps"},
		"Trigger":             {"type"},
		"WorkflowInput":       {"name", "kind"},
		"Step":                {"id", "type"},
		"CapabilitiesSection": {},
		"CapabilityOp":        {"id", "connection", "method", "paths", "effect"},
		"BusinessSection":     {},
		"BusinessCapability":  {"id", "title", "uses"},
		"PoliciesSection":     {"confirmation"},
		"ConfirmPolicy":       {"externalWrites"},
		"Role":                {"name"},
		"Limits":              {},
		"Fixture":             {"name"},
		"PresentationSection": {},
		"MetadataSection":     {"schemaVersion"},
		"Provenance":          {},
	}
}
