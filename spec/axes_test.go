package spec

import (
	"encoding/json"
	"strings"
	"testing"
)

// mutateFixture loads the golden spec, applies fn to the decoded map,
// and returns the re-encoded document for negative testing.
func mutateFixture(t *testing.T, fn func(doc map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(loadFixture(t, "valid_invoice_review.json"), &doc); err != nil {
		t.Fatal(err)
	}
	fn(doc)
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func firstOp(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	ops := doc["capabilities"].(map[string]any)["operations"].([]any)
	return ops[0].(map[string]any)
}

func TestAxesExplicitAccepted(t *testing.T) {
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	ax := s.Capabilities.Operations[0].EffectiveAxes()
	want := Axes{ExecutionClass: ClassA, EffectRisk: RiskRead, TrustMode: TrustAutonomous, Placement: PlaceLocal}
	if ax != want {
		t.Fatalf("effective axes = %+v, want %+v", ax, want)
	}
}

func TestAxesDefaultsRestrictive(t *testing.T) {
	s, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	// Second op declares no axes: absent fields default restrictive.
	ax := s.Capabilities.Operations[1].EffectiveAxes()
	want := Axes{ExecutionClass: ClassA, EffectRisk: RiskRead, TrustMode: TrustConfirm, Placement: PlaceLocal}
	if ax != want {
		t.Fatalf("default axes = %+v, want %+v", ax, want)
	}
}

// TestAutonomousGate is the D5 teeth as a pure predicate: class and
// placement are orthogonal (a Class-D read may be autonomous), risk
// alone decides. Synthetic rows cover risks v1 cannot yet admit.
func TestAutonomousGate(t *testing.T) {
	cases := []struct {
		ax    Axes
		allow bool
	}{
		{Axes{ClassA, RiskRead, TrustAutonomous, PlaceLocal}, true},
		{Axes{ClassD, RiskRead, TrustAutonomous, PlaceSprite}, true},
		{Axes{ClassA, RiskNone, TrustAutonomous, PlaceLocal}, true},
		{Axes{ClassA, RiskDraft, TrustAutonomous, PlaceLocal}, false},
		{Axes{ClassA, RiskReversible, TrustAutonomous, PlaceLocal}, false},
		{Axes{ClassD, RiskIrreversible, TrustAutonomous, PlaceMachine}, false},
		{Axes{ClassA, RiskIrreversible, TrustConfirm, PlaceLocal}, false},
	}
	for _, c := range cases {
		if got := AutonomousAllowed(c.ax); got != c.allow {
			t.Errorf("AutonomousAllowed(%+v) = %v, want %v", c.ax, got, c.allow)
		}
	}
}

func TestAxesRejected(t *testing.T) {
	cases := []struct {
		name string
		mut  func(op map[string]any)
		frag string
	}{
		{"bad class", func(op map[string]any) { op["executionClass"] = "E" }, "unknown execution class"},
		{"reserved draft", func(op map[string]any) { op["effectRisk"] = "draft" }, "not admitted until G-01"},
		{"reserved reversible", func(op map[string]any) { op["effectRisk"] = "reversible" }, "not admitted until G-01"},
		{"reserved irreversible", func(op map[string]any) { op["effectRisk"] = "irreversible" }, "not admitted until G-01"},
		{"unknown risk", func(op map[string]any) { op["effectRisk"] = "bogus" }, "unknown effect risk"},
		{"bad trust", func(op map[string]any) { op["trustMode"] = "yolo" }, "unknown trust mode"},
		{"bad placement", func(op map[string]any) { op["placement"] = "mars" }, "unknown placement"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := mutateFixture(t, func(doc map[string]any) { c.mut(firstOp(t, doc)) })
			_, errs := Validate(raw)
			if len(errs) == 0 {
				t.Fatalf("%s: accepted, want rejection", c.name)
			}
			found := false
			for _, e := range errs {
				if e.Code == ECapability && strings.Contains(e.Message, c.frag) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s: errs %v missing %q", c.name, errs, c.frag)
			}
		})
	}
}

// TestAutonomousReadNeedsNoEffectApproval pins the D5 pair's second
// half through the real pipeline: the golden fixture's autonomous
// read-only op validates clean.
func TestAutonomousReadNeedsNoEffectApproval(t *testing.T) {
	_, errs := Validate(loadFixture(t, "valid_invoice_review.json"))
	if len(errs) != 0 {
		t.Fatalf("autonomous read rejected: %v", errs)
	}
}
