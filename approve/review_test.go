package approve

import (
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

func TestRenderCard(t *testing.T) {
	s := loadValidSpec(t)
	var out strings.Builder
	RenderCard(&out, s, CardStatus{Validation: "passed", Test: "not_run", Deployment: "not_started", Digest: "abc123def456"})
	card := out.String()
	for _, want := range []string{
		"Invoice Review Desk", "v1.0.0",
		"Review invoices against purchase orders", "Match purchase orders",
		"Can read: invoices, purchase_orders",
		"Can create or modify: nothing",
		"Cannot touch:",
		"Must ask before: Match purchase orders", // op2 defaults to confirm
		"Must ask again when:",
		"Tenant: acme-workspace",
		"validation: passed", "test: not_run", "deployment: not_started",
		"spec: abc123def456",
	} {
		if !strings.Contains(card, want) {
			t.Fatalf("card missing %q:\n%s", want, card)
		}
	}
}

// TestRenderCardLeakFree is the S5 D9 proof: the card never names
// primitives, even though the renderer sees the full spec.
func TestRenderCardLeakFree(t *testing.T) {
	s := loadValidSpec(t)
	var out strings.Builder
	RenderCard(&out, s, CardStatus{Validation: "passed"})
	card := out.String()
	for _, leak := range []string{
		"documents.invoice.read", "purchasing.order.match",
		"conn_box_001", "conn_custom_po", "/files", "/orders",
		"fetch_order", "compare", "check", "fanout",
		"connector-operation", "transform", "condition", "trigger",
		"executionClass", "effectRisk", "trustMode", "placement",
		"escalate", "prepare_review",
	} {
		if strings.Contains(card, leak) {
			t.Fatalf("card leaks %q:\n%s", leak, card)
		}
	}
}

// TestRenderCardExecution pins the §8.1 review display: every business
// capability names its bound execution class and run location in
// capability language (no operation ids, no raw field names — the
// leak suite below still guards those).
func TestRenderCardExecution(t *testing.T) {
	s := loadValidSpec(t)
	var out strings.Builder
	RenderCard(&out, s, CardStatus{Validation: "passed"})
	card := out.String()
	for _, want := range []string{
		"Execution:",
		"Review invoices against purchase orders: runs Class A synchronous work on local",
		"Match purchase orders: runs Class A synchronous work on local",
	} {
		if !strings.Contains(card, want) {
			t.Fatalf("card missing %q:\n%s", want, card)
		}
	}
	// A class-B/sprite operation renders its own binding.
	for i := range s.Capabilities.Operations {
		if s.Capabilities.Operations[i].ID == "purchasing.order.match" {
			s.Capabilities.Operations[i].ExecutionClass = spec.ClassB
			s.Capabilities.Operations[i].Placement = spec.PlaceSprite
		}
	}
	out.Reset()
	RenderCard(&out, s, CardStatus{Validation: "passed"})
	card = out.String()
	if !strings.Contains(card, "Match purchase orders: runs Class B scheduled work on sprite") {
		t.Fatalf("card missing class-B rendering:\n%s", card)
	}
}
