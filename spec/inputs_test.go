package spec

import (
	"strings"
	"testing"
)

// inputEnvelope wraps a workflows fragment in a minimal valid spec whose
// inventory capability allowlists warehouse and ledger reads. The domains
// are deliberately unrelated to any provider: inputs are generic.
func inputEnvelope(workflows string) []byte {
	return []byte(`{"app":{"id":"inv","slug":"inv","name":"I","appVersion":"1.0.0","owner":"acme"},` +
		`"data":{"entities":[]},` +
		`"ui":{"pages":[{"id":"h","title":"H","path":"/","components":[]}]},` +
		`"workflows":[` + workflows + `],` +
		`"capabilities":{"operations":[{"id":"inv.read","connection":"c","method":"GET",` +
		`"paths":["/warehouses/*","/ledger/*"],"effect":"read"}]},` +
		`"policies":{"confirmation":{"externalWrites":"disabled"}},` +
		`"fixtures":[{"name":"f1"}],` +
		`"metadata":{"schemaVersion":"miniappspec/v1"}}`)
}

func TestParseInputRefs(t *testing.T) {
	refs, err := ParseInputRefs("/warehouses/${input.warehouse}/batches/${input.batch}")
	if err != nil {
		t.Fatalf("ParseInputRefs: %v", err)
	}
	if len(refs) != 2 || refs[0].Name != "warehouse" || refs[1].Name != "batch" {
		t.Fatalf("refs = %+v, want [warehouse batch]", refs)
	}
	if refs[0].Token != "${input.warehouse}" {
		t.Errorf("token = %q", refs[0].Token)
	}
	if refs, err := ParseInputRefs("/warehouses/acme/east/static"); err != nil || len(refs) != 0 {
		t.Errorf("static path: refs=%v err=%v", refs, err)
	}
	for _, bad := range []string{
		"/warehouses/${input.warehouse/batches", // unclosed
		"/warehouses/${input.}/x",               // empty name
		"/warehouses/${input.a-b}/x",            // non-identifier
		"/warehouses/${output}/x",               // non-input placeholder
		"/warehouses/${input.a}${x}/y",          // mixed
	} {
		if _, err := ParseInputRefs(bad); err == nil {
			t.Errorf("ParseInputRefs(%q) accepted, want rejection", bad)
		}
	}
}

func TestInputValidation(t *testing.T) {
	read := func(path string) string {
		return `{"id":"s1","type":"connector-read","operation":"inv.read","path":` + path + `,"output":"o1"}`
	}
	wf := func(inputs, steps string) string {
		return `{"id":"w1","trigger":{"type":"manual"},"inputs":[` + inputs + `],"steps":[` + steps + `]}`
	}
	decls := `{"name":"warehouse","kind":"scoped-name"},{"name":"batch","kind":"integer-id"}`
	tmpl := `"/warehouses/${input.warehouse}/batches/${input.batch}"`

	cases := []struct {
		name string
		doc  []byte
		want Code // "" means accept
	}{
		{"template_accepted", inputEnvelope(wf(decls, read(tmpl))), ""},
		{"static_still_accepted", inputEnvelope(wf("", read(`"/warehouses/acme/east"`))), ""},
		{"undeclared_ref",
			inputEnvelope(wf(`{"name":"warehouse","kind":"scoped-name"}`, read(tmpl))), ECapability},
		{"unknown_kind",
			inputEnvelope(wf(`{"name":"warehouse","kind":"free-text"}`, read(`"/warehouses/acme/east"`))), EWorkflow},
		{"legacy_domain_kind_rejected",
			inputEnvelope(wf(`{"name":"warehouse","kind":"github-repo"}`, read(`"/warehouses/acme/east"`))), EWorkflow},
		{"duplicate_name",
			inputEnvelope(wf(`{"name":"warehouse","kind":"segment"},{"name":"warehouse","kind":"integer-id"}`,
				read(`"/warehouses/acme/east"`))), EWorkflow},
		{"bad_name",
			inputEnvelope(wf(`{"name":"a-b","kind":"segment"}`, read(`"/warehouses/acme/east"`))), EWorkflow},
		{"malformed_placeholder",
			inputEnvelope(wf(decls, read(`"/warehouses/${input.warehouse/batches"`))), ECapability},
		{"non_input_placeholder",
			inputEnvelope(wf(decls, read(`"/warehouses/${output}/batches"`))), ECapability},
		{"template_escapes_allowlist",
			inputEnvelope(wf(decls, read(`"/other/${input.warehouse}"`))), ECapability},
		{"second_domain_accepted",
			inputEnvelope(wf(`{"name":"region","kind":"segment"},{"name":"entry","kind":"integer-id"}`,
				read(`"/ledger/${input.region}/entries/${input.entry}"`))), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := Validate(tc.doc)
			if tc.want == "" {
				if len(errs) != 0 {
					t.Fatalf("rejected: %v", errs)
				}
				return
			}
			for _, e := range errs {
				if e.Code == tc.want {
					return
				}
			}
			t.Fatalf("want code %s, got %v", tc.want, errs)
		})
	}
}

func TestSentinelSubstitutionCoversShapes(t *testing.T) {
	// Each sentinel carries the same segment structure as every valid
	// runtime value of its kind, so a template that validates must
	// resolve inside the allowlist for every well-formed input.
	if SentinelForInput(InputScopedName) != "o/r" ||
		SentinelForInput(InputIntegerID) != "1" ||
		SentinelForInput(InputSegment) != "s" {
		t.Fatal("sentinel shape drift")
	}
	out := SubstituteInputs("/warehouses/${input.warehouse}/batches/${input.batch}",
		[]InputRef{{Name: "warehouse", Token: "${input.warehouse}"}, {Name: "batch", Token: "${input.batch}"}},
		map[string]string{"warehouse": "o/r", "batch": "1"})
	if out != "/warehouses/o/r/batches/1" {
		t.Fatalf("substitution = %q", out)
	}
	if !strings.Contains(InputPlaceholderPrefix, "${input.") {
		t.Fatal("prefix drift")
	}
}
