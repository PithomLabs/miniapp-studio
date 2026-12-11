package policy

// G3-08 catalog tests: shipped catalog must validate against the
// tree (implementations, tests, EX cross-checks resolve; all eight
// areas present), and honesty mutations must fail closed.

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func catalogRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Dir(filepath.Dir(file))
}

func TestCatalogShippedValid(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if got := CatalogDigest(); len(got) != 64 {
		t.Fatalf("digest len = %d, want 64", len(got))
	}
	if errs := ValidateCatalog(cat, catalogRepoRoot(t)); len(errs) != 0 {
		t.Fatalf("shipped catalog invalid:\n%s", strings.Join(errs, "\n"))
	}
	if errs := ValidateCatalog(cat, ""); len(errs) != 0 {
		t.Fatalf("schema-only validation failed:\n%s", strings.Join(errs, "\n"))
	}
	// Eight-area completeness is part of validation; spot-check the
	// honest deferred Layer-2 row exists and is not supported.
	e, ok := cat.CatalogEntryByID("execution.provider-operations")
	if !ok || e.Status != "deferred" {
		t.Fatalf("provider-operations entry = %+v ok=%v, want deferred", e, ok)
	}
}

func TestCatalogMutationsFailClosed(t *testing.T) {
	base, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	root := catalogRepoRoot(t)
	find := func(recs []CatalogEntry, id string) int {
		for i := range recs {
			if recs[i].ID == id {
				return i
			}
		}
		return -1
	}
	mutate := func(fn func(*CapabilityCatalog)) []string {
		cat := base
		cat.Entries = append([]CatalogEntry(nil), base.Entries...)
		fn(&cat)
		return ValidateCatalog(cat, root)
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
	// Supported without negative proof.
	wantErr("supported without proof", mutate(func(c *CapabilityCatalog) {
		c.Entries[find(c.Entries, "foundation.lifecycle-manager")].NegativeTests = nil
	}), "negative test")
	// Deferred dressed as supported (no implementation).
	wantErr("provider-ops dressed supported", mutate(func(c *CapabilityCatalog) {
		c.Entries[find(c.Entries, "execution.provider-operations")].Status = "supported"
	}), "implementation")
	// Unknown EX policy reference.
	wantErr("unknown EX ref", mutate(func(c *CapabilityCatalog) {
		c.Entries[find(c.Entries, "security.credential-broker")].PolicyIDs = []string{"EX-99"}
	}), "not a canonical EX")
	// Dangling implementation.
	wantErr("dangling impl", mutate(func(c *CapabilityCatalog) {
		c.Entries[find(c.Entries, "database.checked-pool")].Implementation = "pgutil/nope.go#NewPoolChecked"
	}), "does not resolve")
	// Whole area removed.
	wantErr("area removed", mutate(func(c *CapabilityCatalog) {
		out := c.Entries[:0]
		for _, e := range c.Entries {
			if e.Area != "Observability" {
				out = append(out, e)
			}
		}
		c.Entries = out
	}), "Observability")
	// Deferred without follow-up.
	wantErr("deferred without follow_up", mutate(func(c *CapabilityCatalog) {
		c.Entries[find(c.Entries, "background.pubsub")].FollowUp = ""
	}), "follow_up")
}
