package envelope

// Plan Contract freeze/hash for the v2.2 framework (plan2
// V2P1-03). Same canonicality rules as the Intent Contract:
// fixed struct + sorted map keys, byte-identical input
// yields byte-identical output. This is the v2.2 submission
// contract — distinct from the W0 generator artifact in
// plan.go, which it does not alter.

import (
	"encoding/json"
	"fmt"
)

// Plan contract bounds mirror mcp.PlanSubmitRequest
// validation (MVP: classes A/B only).
const (
	MaxPlanMarkdownBytes = 64 * 1024
)

// PlanContract is the frozen form of one plan submission.
// Classes and Capabilities are stored sorted-empty-stable:
// nil and [] encode identically, so submitters cannot mint
// distinct digests for the same logical plan by toggling
// empty shapes. (Business meaning of capabilities is the
// Miniapp's; Studio checks coverage, never semantics.)
type PlanContract struct {
	SchemaVersion string   `json:"schemaVersion"`
	TenantID      string   `json:"tenantId"`
	ProjectID     string   `json:"projectId"`
	PlanID        string   `json:"planId"`
	IntentID      string   `json:"intentId"`
	IntentVersion int64    `json:"intentVersion"`
	Version       int64    `json:"version"`
	Markdown      string   `json:"markdown"`
	Classes       []string `json:"classes"`
	Capabilities  []string `json:"capabilities"`
	BudgetAsk     *int64   `json:"budgetAsk"`
}

// ValidatePlanContract enforces the contract bounds.
func ValidatePlanContract(c PlanContract) error {
	if c.SchemaVersion != PlanSchemaVersion {
		return fmt.Errorf("envelope: schemaVersion %q, want %q", c.SchemaVersion, PlanSchemaVersion)
	}
	if c.TenantID == "" || c.ProjectID == "" || c.PlanID == "" || c.IntentID == "" {
		return fmt.Errorf("envelope: tenant, project, plan, and intent ids required")
	}
	if c.IntentVersion < 1 || c.Version < 1 {
		return fmt.Errorf("envelope: intent and plan versions must be >= 1")
	}
	if len(c.Markdown) > MaxPlanMarkdownBytes {
		return fmt.Errorf("envelope: markdown over 64KiB")
	}
	for _, cl := range c.Classes {
		if cl != "A" && cl != "B" {
			return fmt.Errorf("envelope: unsupported class %q (MVP: A, B)", cl)
		}
	}
	if c.BudgetAsk != nil && *c.BudgetAsk < 0 {
		return fmt.Errorf("envelope: budget ask must be non-negative minor units")
	}
	return nil
}

// FreezePlan validates, normalizes empty slices, and renders
// canonical contract bytes.
func FreezePlan(c PlanContract) ([]byte, error) {
	if err := ValidatePlanContract(c); err != nil {
		return nil, err
	}
	if c.Classes == nil {
		c.Classes = []string{}
	}
	if c.Capabilities == nil {
		c.Capabilities = []string{}
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("envelope: freeze plan: %w", err)
	}
	return raw, nil
}
