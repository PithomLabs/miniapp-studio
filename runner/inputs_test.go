package runner

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// The tests below exercise two unrelated example domains — a warehouse
// inventory service and a ledger service — to prove run inputs are a
// domain-agnostic primitive, not a provider-specific feature.

func TestEncodeInputValue(t *testing.T) {
	for _, tc := range []struct {
		kind, in, want string
	}{
		{spec.InputScopedName, "acme/east", "acme/east"},
		{spec.InputScopedName, "my-org/main.warehouse_v2", "my-org/main.warehouse_v2"},
		{spec.InputSegment, "emea", "emea"},
		{spec.InputSegment, "r_01.x-2", "r_01.x-2"},
		{spec.InputIntegerID, "1", "1"},
		{spec.InputIntegerID, "987654321", "987654321"},
	} {
		got, err := EncodeInputValue(tc.kind, tc.in)
		if err != nil || got != tc.want {
			t.Errorf("Encode(%q,%q) = %q,%v want %q,nil", tc.kind, tc.in, got, err, tc.want)
		}
	}
	bad := []struct{ kind, in string }{
		{spec.InputScopedName, ""},
		{spec.InputScopedName, "noslash"},
		{spec.InputScopedName, "a/b/c"},
		{spec.InputScopedName, "/b"},
		{spec.InputScopedName, "a/"},
		{spec.InputScopedName, "../b"},
		{spec.InputScopedName, "a/.."},
		{spec.InputScopedName, "a/./b"},
		{spec.InputScopedName, "a b/c"},
		{spec.InputScopedName, "a/b?x=1"},
		{spec.InputScopedName, "a/b#c"},
		{spec.InputScopedName, "a/b%2fc"},
		{spec.InputScopedName, "a/b\n"},
		{spec.InputScopedName, strings.Repeat("a", 101) + "/b"},
		{spec.InputScopedName, "a/" + strings.Repeat("b", 300)},
		{spec.InputSegment, ""},
		{spec.InputSegment, "a/b"},
		{spec.InputSegment, "."},
		{spec.InputSegment, ".."},
		{spec.InputSegment, "a b"},
		{spec.InputSegment, "a?b"},
		{spec.InputSegment, strings.Repeat("a", 101)},
		{spec.InputIntegerID, ""},
		{spec.InputIntegerID, "0"},
		{spec.InputIntegerID, "01"},
		{spec.InputIntegerID, "-5"},
		{spec.InputIntegerID, "12a"},
		{spec.InputIntegerID, "1.5"},
		{spec.InputIntegerID, " 42"},
		{spec.InputIntegerID, "42 "},
		{spec.InputIntegerID, strings.Repeat("9", 20)},
		{"free-text", "anything"},
		{"github-repo", "acme/api"},
		{"run-id", "42"},
	}
	for _, tc := range bad {
		if got, err := EncodeInputValue(tc.kind, tc.in); err == nil {
			t.Errorf("Encode(%q,%q) = %q, want rejection", tc.kind, tc.in, got)
		}
	}
}

var declaredWarehouseBatch = []spec.WorkflowInput{
	{Name: "warehouse", Kind: spec.InputScopedName},
	{Name: "batch", Kind: spec.InputIntegerID},
}

func TestResolveRunPath(t *testing.T) {
	vals := map[string]string{"warehouse": "acme/east", "batch": "42"}
	got, err := ResolveRunPath("/warehouses/${input.warehouse}/batches/${input.batch}", declaredWarehouseBatch, vals)
	if err != nil || got != "/warehouses/acme/east/batches/42" {
		t.Fatalf("resolve = %q,%v", got, err)
	}
	// Static paths pass through untouched.
	got, err = ResolveRunPath("/warehouses/acme/east", declaredWarehouseBatch, vals)
	if err != nil || got != "/warehouses/acme/east" {
		t.Fatalf("static = %q,%v", got, err)
	}
	// Second domain, second shape: single segment + integer id.
	ledger := []spec.WorkflowInput{
		{Name: "region", Kind: spec.InputSegment},
		{Name: "entry", Kind: spec.InputIntegerID},
	}
	got, err = ResolveRunPath("/ledger/${input.region}/entries/${input.entry}", ledger,
		map[string]string{"region": "emea", "entry": "7"})
	if err != nil || got != "/ledger/emea/entries/7" {
		t.Fatalf("ledger resolve = %q,%v", got, err)
	}
	// Missing, extra, hostile, and undeclared references all fail.
	for name, v := range map[string]map[string]string{
		"missing":  {"warehouse": "acme/east"},
		"extra":    {"warehouse": "acme/east", "batch": "42", "zzz": "1"},
		"hostile":  {"warehouse": "a/../../etc", "batch": "42"},
		"badshape": {"warehouse": "acme/east", "batch": "4x"},
	} {
		if _, err := ResolveRunPath("/warehouses/${input.warehouse}/batches/${input.batch}", declaredWarehouseBatch, v); err == nil {
			t.Errorf("%s values accepted, want rejection", name)
		}
	}
	if _, err := ResolveRunPath("/warehouses/${input.ghost}", declaredWarehouseBatch, vals); err == nil {
		t.Error("undeclared template reference accepted, want rejection")
	}
	if _, err := ResolveRunPath("/warehouses/${input.warehouse", declaredWarehouseBatch, vals); err == nil {
		t.Error("malformed placeholder accepted, want rejection")
	}
	many := map[string]string{}
	for i := 0; i <= spec.MaxInputsPerRun; i++ {
		many[string(rune('a'+i%26))+string(rune('0'+i/26))] = "x"
	}
	if _, err := ResolveRunInputs(declaredWarehouseBatch, many); err == nil {
		t.Error("oversized input set accepted, want rejection")
	}
}

func inputRunnerDoc(tmpl string) string {
	return `{"app":{"id":"inv","slug":"inv","name":"I","appVersion":"1.0.0","owner":"acme"},` +
		`"data":{"entities":[]},` +
		`"ui":{"pages":[{"id":"h","title":"H","path":"/","components":[]}]},` +
		`"workflows":[{"id":"w1","trigger":{"type":"manual"},` +
		`"inputs":[{"name":"warehouse","kind":"scoped-name"},{"name":"batch","kind":"integer-id"}],"steps":[` +
		`{"id":"s1","type":"connector-read","operation":"inv.read","path":"` + tmpl + `","output":"items"}]}],` +
		`"capabilities":{"operations":[{"id":"inv.read","connection":"c","method":"GET",` +
		`"paths":["/warehouses/*"],"effect":"read"}]},` +
		`"policies":{"confirmation":{"externalWrites":"disabled"}},` +
		`"fixtures":[{"name":"f1","input":{"items":[{"id":7}]},` +
		`"inputs":{"warehouse":"acme/east","batch":"42"}}],` +
		`"metadata":{"schemaVersion":"miniappspec/v1"}}`
}

func TestExecuteWithRunInputs(t *testing.T) {
	vspec, err := Admit([]byte(inputRunnerDoc("/warehouses/${input.warehouse}/batches/${input.batch}")), "acme")
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	deps := Deps{
		Connections: connector.NewFakeRegistry(connector.Connection{ID: "c"}),
		Reader:      &fakeReader{t: t, bodies: map[string]string{"c /warehouses/acme/east/batches/42": `[{"id":7}]`}},
		Inputs:      map[string]string{"warehouse": "acme/east", "batch": "42"},
	}
	res, err := Execute(context.Background(), vspec, "w1", deps)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	rows, ok := res.Outputs["items"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("items = %#v", res.Outputs["items"])
	}
	// No read may fire when inputs are missing or hostile.
	reader := deps.Reader.(*fakeReader)
	before := len(reader.calls)
	for name, in := range map[string]map[string]string{
		"missing": {"warehouse": "acme/east"},
		"hostile": {"warehouse": "a/../../etc", "batch": "42"},
	} {
		deps.Inputs = in
		if _, err := Execute(context.Background(), vspec, "w1", deps); err == nil {
			t.Errorf("%s inputs executed, want refusal", name)
		}
	}
	if len(reader.calls) != before {
		t.Errorf("blocked executions issued reads: %v", reader.calls[before:])
	}
}

func TestDryRunWithRunInputs(t *testing.T) {
	vspec, err := Admit([]byte(inputRunnerDoc("/warehouses/${input.warehouse}/batches/${input.batch}")), "acme")
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	res, err := DryRun(vspec, "f1", "w1")
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	if !res.DryRun || len(res.Outputs["items"].([]any)) != 1 {
		t.Fatalf("dry outputs = %#v", res.Outputs)
	}
	// A fixture missing an input the template needs must fail, not
	// silently substitute an empty segment.
	doc := strings.Replace(inputRunnerDoc("/warehouses/${input.warehouse}/batches"),
		`"batch":"42"`, `"batch_missing":"42"`, 1)
	vspec2, err := Admit([]byte(doc), "acme")
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	if _, err := DryRun(vspec2, "f1", "w1"); err == nil {
		t.Error("dry-run with missing input accepted, want refusal")
	}
}
