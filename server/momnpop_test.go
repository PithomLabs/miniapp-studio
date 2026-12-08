package server

// Mom n Pop full loop (amendment step 3, V2P3-01A): the
// estimator through the full Studio loop. The tree grew a
// Class B followup Job after the A-only premise was written
// (AP1 B-slice), so the positive leg runs an A+B plan and a
// dedicated negative leg pins the A-only coherence refusal.
// Class C/D are NOT in this tree; their gates stay closed.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestMomNPopFullLoop(t *testing.T) {
	s := workspaceTestServer(t)
	s.validateBackend = NewDockerSandbox()
	if err := s.validateBackend.Available(context.Background()); err != nil {
		t.Skipf("docker unavailable, mom loop unproven here: %v", err)
	}
	ctx := context.Background()
	tenant, project := "t-mom-a", "p-mom-a"
	v3FundWorld(t, s, tenant, project)
	v3Grant(t, s, tenant, "mom", "mailer.send")
	res, err := runV3FullLoop(t, s, tenant, project, loopSpec{
		Tree:            "mom-n-pop",
		IntentTitle:     "Draft a repair estimate for the Rivera household",
		IntentNarrative: "Draft a repair estimate for the Rivera household: validate the request, record the draft, and let me look it up and search leads. No external sends.",
		Classes:         []string{"A", "B"},
		Capabilities:    []string{"mom.mailer.send"},
		BudgetAsk:       500,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Vacuity guard: the stored contract holds the Mom ops.
	var stored string
	if err := s.pool.QueryRow(ctx, `SELECT derived_contract::text FROM studio.source_snapshots
		WHERE tenant_id = $1 AND digest = $2`, tenant, res.Digest).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"estimate.create", "estimate.get", "lead.search", "estimate.followup"} {
		if !strings.Contains(stored, op) {
			t.Fatalf("stored contract lacks %s: %s", op, stored)
		}
	}
	// Class A ops carry no versions (versions belong to B+).
	var dc struct {
		Operations []struct {
			Name    string `json:"name"`
			Class   string `json:"class"`
			Version int    `json:"version"`
		} `json:"operations"`
	}
	if err := json.Unmarshal([]byte(stored), &dc); err != nil {
		t.Fatal(err)
	}
	for _, op := range dc.Operations {
		if op.Class == "A" && op.Version != 0 {
			t.Fatalf("Class A op %s carries version %d", op.Name, op.Version)
		}
	}
	t.Logf("mom-n-pop loop green: intent %s plan %s snapshot %s run %s",
		res.IntentID, res.PlanID, res.Digest, res.RunID)
}

// TestMomNPopAOnlyRefusesBCode pins the coherence gate: an
// A-only plan over the A+B tree must refuse naming the B op
// (the original A-only premise, correctly inverted now that
// the tree carries a Class B Job).
func TestMomNPopAOnlyRefusesBCode(t *testing.T) {
	s := workspaceTestServer(t)
	s.validateBackend = NewDockerSandbox()
	if err := s.validateBackend.Available(context.Background()); err != nil {
		t.Skipf("docker unavailable, refusal unproven here: %v", err)
	}
	tenant, project := "t-mom-neg", "p-mom-neg"
	v3FundWorld(t, s, tenant, project)
	_, err := runV3FullLoop(t, s, tenant, project, loopSpec{
		Tree:            "mom-n-pop",
		IntentTitle:     "Draft a repair estimate",
		IntentNarrative: "Draft a repair estimate.",
		Classes:         []string{"A"},
		Capabilities:    []string{},
		BudgetAsk:       500,
	})
	if err == nil {
		t.Fatal("A-only plan over A+B tree accepted (coherence gate open)")
	}
	if !strings.Contains(err.Error(), "estimate.followup") {
		t.Fatalf("refusal = %v (must name the B op)", err)
	}
}

// NOTE (W0 convergence): the vendor-drift gate lives in
// admit/vendor_drift_test.go (single canonical home).
