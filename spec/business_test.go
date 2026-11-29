package spec

import (
	"encoding/json"
	"strings"
	"testing"
)

func firstCap(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	caps := doc["business"].(map[string]any)["capabilities"].([]any)
	return caps[0].(map[string]any)
}

func TestBusinessValid(t *testing.T) {
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	if len(s.Business.Capabilities) != 2 {
		t.Fatalf("capabilities = %d, want 2", len(s.Business.Capabilities))
	}
	if len(s.Business.Capabilities[0].Uses) != 3 {
		t.Fatalf("uses = %v", s.Business.Capabilities[0].Uses)
	}
}

func TestBusinessRejected(t *testing.T) {
	cases := []struct {
		name string
		mut  func(doc map[string]any)
		frag string
	}{
		{"unknown kind", func(doc map[string]any) {
			firstCap(t, doc)["uses"] = []any{"schedule:nightly"}
		}, "unregistered primitive kind"},
		{"malformed ref", func(doc map[string]any) {
			firstCap(t, doc)["uses"] = []any{"nocolon"}
		}, "malformed primitive ref"},
		{"undeclared op", func(doc map[string]any) {
			firstCap(t, doc)["uses"] = []any{"connector-operation:nope.missing"}
		}, "not declared"},
		{"step type mismatch", func(doc map[string]any) {
			// check is a branch, not a transform.
			firstCap(t, doc)["uses"] = []any{"transform:check"}
		}, "not \"transform\""},
		{"missing step", func(doc map[string]any) {
			firstCap(t, doc)["uses"] = []any{"transform:nope"}
		}, "not present in any workflow"},
		{"empty uses", func(doc map[string]any) {
			firstCap(t, doc)["uses"] = []any{}
		}, "at least one registered primitive"},
		{"dup uses", func(doc map[string]any) {
			firstCap(t, doc)["uses"] = []any{"trigger:manual", "trigger:manual"}
		}, "duplicate primitive ref"},
		{"dup capability id", func(doc map[string]any) {
			caps := doc["business"].(map[string]any)["capabilities"].([]any)
			caps[1].(map[string]any)["id"] = caps[0].(map[string]any)["id"]
		}, "duplicate business capability"},
		{"empty title", func(doc map[string]any) {
			firstCap(t, doc)["title"] = "  "
		}, "non-empty plain-English outcome"},
		{"bad id", func(doc map[string]any) {
			firstCap(t, doc)["id"] = "HasCaps"
		}, "must be a DNS label"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := mutateFixture(t, c.mut)
			_, errs := Validate(raw)
			if len(errs) == 0 {
				t.Fatalf("%s: accepted, want rejection", c.name)
			}
			found := false
			for _, e := range errs {
				if e.Code == EBusiness && strings.Contains(e.Message, c.frag) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s: errs %v missing %q", c.name, errs, c.frag)
			}
		})
	}
}

// TestBusinessViewLeak proves OPS rendering cannot name a primitive:
// the view carries titles only, and its JSON contains zero primitive
// identifiers from the golden spec.
func TestBusinessViewLeak(t *testing.T) {
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	view := BusinessViewOf(s)
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	for _, leak := range []string{
		"documents.invoice.read", "purchasing.order.match",
		"conn_box_001", "conn_custom_po", "/files", "/orders",
		"compare", "check", "manual",
		"connector-operation", "transform", "condition", "trigger",
		"uses", "operation",
	} {
		if strings.Contains(got, leak) {
			t.Fatalf("view leaks %q: %s", leak, got)
		}
	}
	for _, want := range []string{
		"Review invoices against purchase orders", "Match purchase orders",
		"Invoice Review Desk",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("view missing %q: %s", want, got)
		}
	}
}

// TestBusinessHashParticipation locks that the business section feeds
// identity: editing it changes the content hash.
func TestBusinessHashParticipation(t *testing.T) {
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	h1, err := ContentHash(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Business.Capabilities[0].Title += "!"
	h2, err := ContentHash(s)
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Fatal("business edit did not change content hash")
	}
}
