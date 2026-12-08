package envelope

import (
	"strings"
	"testing"
)

func testPlanContract() PlanContract {
	ask := int64(500)
	return PlanContract{
		SchemaVersion: PlanSchemaVersion,
		TenantID:      "t1", ProjectID: "p1", PlanID: "pl1",
		IntentID: "i1", IntentVersion: 1, Version: 1,
		Markdown:     "# Plan\n",
		Classes:      []string{"A"},
		Capabilities: []string{"blob.read"},
		BudgetAsk:    &ask,
	}
}

func TestFreezePlanDeterministic(t *testing.T) {
	a, err := FreezePlan(testPlanContract())
	if err != nil {
		t.Fatal(err)
	}
	b, err := FreezePlan(testPlanContract())
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) || HashIntent(a) != HashIntent(b) {
		t.Fatal("freeze not deterministic")
	}
}

func TestFreezePlanNilEmptyEquivalent(t *testing.T) {
	a := testPlanContract()
	a.Classes, a.Capabilities = nil, nil
	ra, err := FreezePlan(a)
	if err != nil {
		t.Fatal(err)
	}
	b := testPlanContract()
	b.Classes, b.Capabilities = []string{}, []string{}
	rb, err := FreezePlan(b)
	if err != nil {
		t.Fatal(err)
	}
	if string(ra) != string(rb) {
		t.Fatal("nil vs empty slices hash differently")
	}
}

func TestFreezePlanFlipsOnMaterialChange(t *testing.T) {
	base, _ := FreezePlan(testPlanContract())
	baseHash := HashIntent(base)
	ask := int64(600)
	muts := []func(*PlanContract){
		func(c *PlanContract) { c.Markdown += "x" },
		func(c *PlanContract) { c.Classes = []string{"B"} },
		func(c *PlanContract) { c.Capabilities = []string{"crm.read"} },
		func(c *PlanContract) { c.BudgetAsk = &ask },
		func(c *PlanContract) { c.Version = 2 },
	}
	for i, m := range muts {
		c := testPlanContract()
		m(&c)
		raw, err := FreezePlan(c)
		if err != nil {
			t.Fatalf("mut %d: %v", i, err)
		}
		if HashIntent(raw) == baseHash {
			t.Fatalf("mut %d left the digest unchanged", i)
		}
	}
}

func TestFreezePlanRefusals(t *testing.T) {
	c := testPlanContract()
	c.Classes = []string{"C"}
	if _, err := FreezePlan(c); err == nil {
		t.Fatal("class C accepted")
	}
	c = testPlanContract()
	c.Markdown = strings.Repeat("x", 64*1024+1)
	if _, err := FreezePlan(c); err == nil {
		t.Fatal("long markdown accepted")
	}
	neg := int64(-1)
	c = testPlanContract()
	c.BudgetAsk = &neg
	if _, err := FreezePlan(c); err == nil {
		t.Fatal("negative ask accepted")
	}
	c = testPlanContract()
	c.IntentVersion = 0
	if _, err := FreezePlan(c); err == nil {
		t.Fatal("intent version 0 accepted")
	}
}
