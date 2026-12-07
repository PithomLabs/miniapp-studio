package envelope

import (
	"strings"
	"testing"
)

func testContract() IntentContract {
	return IntentContract{
		SchemaVersion:   PlanSchemaVersion,
		TenantID:        "t1",
		ProjectID:       "p1",
		IntentID:        "i1",
		Version:         1,
		Title:           "Summarize the proposal",
		Narrative:       "One-page brief, no sends.",
		BusinessContext: map[string]any{"source": "box", "priority": float64(1)},
	}
}

func TestFreezeIntentDeterministic(t *testing.T) {
	a, err := FreezeIntent(testContract())
	if err != nil {
		t.Fatal(err)
	}
	b, err := FreezeIntent(testContract())
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("freeze not deterministic")
	}
	if HashIntent(a) != HashIntent(b) {
		t.Fatal("hash not deterministic")
	}
	if len(HashIntent(a)) != 64 {
		t.Fatalf("digest %q not hex64", HashIntent(a))
	}
}

func TestFreezeIntentFlipsOnMaterialChange(t *testing.T) {
	base, _ := FreezeIntent(testContract())
	baseHash := HashIntent(base)
	muts := []func(*IntentContract){
		func(c *IntentContract) { c.Title += "!" },
		func(c *IntentContract) { c.Narrative += "!" },
		func(c *IntentContract) { c.BusinessContext["priority"] = float64(2) },
		func(c *IntentContract) { c.Version = 2 },
		func(c *IntentContract) { c.BusinessContext = nil },
	}
	for i, m := range muts {
		c := testContract()
		m(&c)
		raw, err := FreezeIntent(c)
		if err != nil {
			t.Fatalf("mut %d: %v", i, err)
		}
		if HashIntent(raw) == baseHash {
			t.Fatalf("mut %d left the digest unchanged", i)
		}
	}
}

func TestFreezeIntentRefusals(t *testing.T) {
	c := testContract()
	c.SchemaVersion = "studio-plan/v9"
	if _, err := FreezeIntent(c); err == nil {
		t.Fatal("wrong schema accepted")
	}
	c = testContract()
	c.Title = ""
	if _, err := FreezeIntent(c); err == nil {
		t.Fatal("empty title accepted")
	}
	c = testContract()
	c.Title = strings.Repeat("x", 201)
	if _, err := FreezeIntent(c); err == nil {
		t.Fatal("long title accepted")
	}
	c = testContract()
	c.Narrative = strings.Repeat("x", 32*1024+1)
	if _, err := FreezeIntent(c); err == nil {
		t.Fatal("long narrative accepted")
	}
	c = testContract()
	c.Version = 0
	if _, err := FreezeIntent(c); err == nil {
		t.Fatal("version 0 accepted")
	}
}
