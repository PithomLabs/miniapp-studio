package policy

import (
	"testing"
)

// Rule is one named deterministic predicate over input facts.
type testFacts struct{ role, action string }

func TestPolicy_EvaluateDeterministic(t *testing.T) {
	p := New(
		Rule[testFacts]{Name: "allow-admins", Decide: func(f testFacts) Verdict {
			if f.role == "admin" {
				return Allow("admin")
			}
			return Skip()
		}},
		Rule[testFacts]{Name: "deny-delete", Decide: func(f testFacts) Verdict {
			if f.action == "delete" {
				return Deny("no-deletes")
			}
			return Skip()
		}},
	)
	v := p.Evaluate(testFacts{role: "admin", action: "read"})
	if !v.Allowed || v.Rule != "allow-admins" {
		t.Fatalf("v = %+v, want allow via allow-admins", v)
	}
	// Same input twice: identical verdict (determinism).
	v2 := p.Evaluate(testFacts{role: "admin", action: "read"})
	if v2 != v {
		t.Fatalf("nondeterministic: %+v vs %+v", v, v2)
	}
}

func TestPolicy_DenyWinsOverAllow(t *testing.T) {
	p := New(
		Rule[testFacts]{Name: "allow-all", Decide: func(f testFacts) Verdict { return Allow("all") }},
		Rule[testFacts]{Name: "deny-delete", Decide: func(f testFacts) Verdict {
			if f.action == "delete" {
				return Deny("no-deletes")
			}
			return Skip()
		}},
	)
	v := p.Evaluate(testFacts{role: "x", action: "delete"})
	if v.Allowed || v.Rule != "deny-delete" {
		t.Fatalf("v = %+v, want deny via deny-delete", v)
	}
}

func TestPolicy_DefaultDeny(t *testing.T) {
	p := New(
		Rule[testFacts]{Name: "skipper", Decide: func(f testFacts) Verdict { return Skip() }},
	)
	v := p.Evaluate(testFacts{role: "x", action: "read"})
	if v.Allowed {
		t.Fatalf("v = %+v, want default deny", v)
	}
	empty := New[testFacts]()
	if v := empty.Evaluate(testFacts{}); v.Allowed {
		t.Fatalf("empty policy allowed: %+v", v)
	}
}

func TestPolicy_EmptyReasonDenyIsNotSkip(t *testing.T) {
	p := New(
		Rule[testFacts]{Name: "silent-deny", Decide: func(f testFacts) Verdict { return Deny("") }},
	)
	if v := p.Evaluate(testFacts{}); v.Allowed || v.Rule != "silent-deny" {
		t.Fatalf("v = %+v, want deny (empty reason must not become Skip)", v)
	}
}

func TestPolicy_RuleOrderStable(t *testing.T) {
	// First matching allow wins (order = registration order).
	p := New(
		Rule[testFacts]{Name: "first", Decide: func(f testFacts) Verdict { return Allow("1") }},
		Rule[testFacts]{Name: "second", Decide: func(f testFacts) Verdict { return Allow("2") }},
	)
	if v := p.Evaluate(testFacts{}); !v.Allowed || v.Rule != "first" {
		t.Fatalf("v = %+v, want first-match allow", v)
	}
}
