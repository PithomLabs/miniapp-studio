package spec

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFixtureWorkflowScope(t *testing.T) {
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	if len(s.Fixtures) != 2 || len(s.Fixtures[0].Workflows) != 1 {
		t.Fatalf("fixtures = %+v", s.Fixtures)
	}
	mut := func(fn func(fx []any)) []Error {
		var doc map[string]any
		raw := loadFixture(t, "valid_invoice_review.json")
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		fn(doc["fixtures"].([]any))
		out, _ := json.Marshal(doc)
		_, errs := Validate(out)
		return errs
	}
	if errs := mut(func(fx []any) {
		fx[0].(map[string]any)["workflows"] = []any{"nope"}
	}); !hasCode(errs, EFixture) {
		t.Fatalf("unknown workflow accepted: %v", errs)
	}
	if errs := mut(func(fx []any) {
		fx[0].(map[string]any)["workflows"] = []any{"prepare_review", "prepare_review"}
	}); !hasCode(errs, EFixture) {
		t.Fatalf("duplicate workflow accepted: %v", errs)
	}
}

func TestExpectMismatchDetail(t *testing.T) {
	// Sanity: the golden expects are non-trivial (multi-key).
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	if len(s.Fixtures[0].Expect) < 2 || len(s.Fixtures[1].Expect) < 1 {
		t.Fatalf("golden expects too weak: %+v", s.Fixtures)
	}
	if !strings.Contains(s.Fixtures[0].Name, "pending") {
		t.Fatalf("unexpected fixture %q", s.Fixtures[0].Name)
	}
}
