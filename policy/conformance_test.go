package policy

// G3-06 conformance registry tests: shipped registry validates
// against the tree and EX registry; mutations fail closed.

import (
	"strings"
	"testing"
)

func TestConformanceShippedValid(t *testing.T) {
	suites, err := LoadConformanceSuites()
	if err != nil {
		t.Fatal(err)
	}
	if errs := ValidateConformanceSuites(suites, exRepoRoot(t)); len(errs) != 0 {
		t.Fatalf("shipped conformance registry invalid:\n%s", strings.Join(errs, "\n"))
	}
	if errs := ValidateConformanceSuites(suites, ""); len(errs) != 0 {
		t.Fatalf("schema-only validation failed:\n%s", strings.Join(errs, "\n"))
	}
	if len(suites.Families) != 10 {
		t.Fatalf("families = %d, want 10", len(suites.Families))
	}
}

func TestConformanceMutationsFailClosed(t *testing.T) {
	base, err := LoadConformanceSuites()
	if err != nil {
		t.Fatal(err)
	}
	root := exRepoRoot(t)
	find := func(fams []ConformanceFamily, id string) int {
		for i := range fams {
			if fams[i].ID == id {
				return i
			}
		}
		return -1
	}
	mutate := func(fn func(*ConformanceSuites)) []string {
		s := base
		s.Families = append([]ConformanceFamily(nil), base.Families...)
		fn(&s)
		return ValidateConformanceSuites(s, root)
	}
	wantErr := func(name string, errs []string, substr string) {
		t.Helper()
		if len(errs) == 0 {
			t.Fatalf("%s: mutation accepted, want rejection", name)
		}
		if substr != "" && !strings.Contains(strings.Join(errs, "\n"), substr) {
			t.Fatalf("%s: errors %v do not mention %q", name, errs, substr)
		}
	}
	wantErr("family dropped", mutate(func(s *ConformanceSuites) {
		i := find(s.Families, "egress")
		s.Families = append(s.Families[:i], s.Families[i+1:]...)
	}), "egress")
	wantErr("dangling test", mutate(func(s *ConformanceSuites) {
		s.Families[find(s.Families, "fencing")].Tests = []string{"kernel/pgstore/pgstore_test.go#TestNope"}
	}), "not found")
	wantErr("missing cannot_prove", mutate(func(s *ConformanceSuites) {
		s.Families[find(s.Families, "restart-recovery")].CannotProve = ""
	}), "cannot_prove")
	wantErr("unknown EX ref", mutate(func(s *ConformanceSuites) {
		s.Families[find(s.Families, "egress")].PolicyIDs = []string{"EX-99"}
	}), "not a canonical EX")
}
