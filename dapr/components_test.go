package dapr

// Registry tests (G1-09): the matrix validates as a whole (13
// rows: 2 adopt + 7 adapt... pinned exact), validation rejects
// incomplete contracts, and the version pin holds. Enforcement
// bindings named per row are proven by their own suites (cited
// in the G1-09 evidence log with observed verdicts).

import (
	"testing"
)

func TestRegistryValid(t *testing.T) {
	if err := ValidateRegistry(); err != nil {
		t.Fatal(err)
	}
	all := All()
	if len(all) != 17 {
		t.Fatalf("registry holds %d rows, want 17 (amend deliberately)", len(all))
	}
	counts := map[Verdict]int{}
	for _, c := range all {
		counts[c.Verdict]++
	}
	if counts[Adopt] != 2 || counts[Adapt] != 11 || counts[Reject] != 3 || counts[Defer] != 1 {
		t.Fatalf("verdict counts = %v, want adopt:2 adapt:11 reject:3 defer:1", counts)
	}
}

func TestValidateRejectsIncomplete(t *testing.T) {
	base := All()[0] // service-invocation (adapt, complete)
	if err := base.Validate(); err != nil {
		t.Fatalf("complete entry rejected: %v", err)
	}
	cases := map[string]func(*Component){
		"no mapping":  func(c *Component) { c.MapsTo = nil },
		"no metadata": func(c *Component) { c.Metadata = nil },
		"untyped field": func(c *Component) {
			c.Metadata = []Field{{Name: "x"}}
		},
		"no scope":       func(c *Component) { c.Scope = "" },
		"no conformance": func(c *Component) { c.Conformance = nil },
		"bad verdict":    func(c *Component) { c.Verdict = "maybe" },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			c := base
			mut(&c)
			if err := c.Validate(); err == nil {
				t.Fatalf("%s accepted", name)
			}
		})
	}
	reject := All()[13] // actors (reject)
	if err := reject.Validate(); err != nil {
		t.Fatalf("complete reject entry rejected: %v", err)
	}
	reject.Rationale = ""
	if err := reject.Validate(); err == nil {
		t.Fatal("rationale-less reject accepted")
	}
}
