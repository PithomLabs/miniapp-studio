package server

// Plan submission + summary for the v2.2 framework surface
// (plan2 V2P1-03). submit validates schema/class/capability/
// budget gates, versions the plan (supersede, never mutate),
// freezes + digests the Plan Contract, renders the Studio
// summary from stored facts only, and audits atomically.
// summary serves the cached rendering (recomputed only on a
// new plan version, i.e. stored at submit time).
//
// Capability gate ("capabilities ⊆ envelope"): every claimed
// `object.operation` must be covered by an ACTIVE, unexpired
// grant row in the tenant whose subject is currently valid
// per the K2 oracle — evaluated on database time, inside
// the submit transaction (no TOCTOU). This is a
// tenant-scoped envelope emerging from granted rows: no new
// table, no invented subject, oracle-honest. Per-project
// narrowing (plan2 §11 capability_requests) is future work
// and is NOT claimed here.
// Budget gate (V2P1-07 unified API): a set ask must fit the
// tenant's (plan, minor) ceiling via PrecheckSpend (fail
// closed on missing envelope or over-ceiling ask). Nil asks
// spend nothing and skip the money gate.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/PithomLabs/miniapp-studio/envelope"
	"github.com/PithomLabs/miniapp-studio/grants"
	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp/audit"
	"github.com/jackc/pgx/v5"
)

// planBudgetScope is the orch_budgets scope plan asks draw
// from, in the minor (USD cents) unit. Tenant-scoped in
// Phase 1, like the rest of the envelope.
const planBudgetScope = "plan"

// SubmitPlan persists one plan version and its audit event
// atomically. The referenced intent version must exist and
// be approved; the previous active plan version (if any)
// supersedes in the same transaction; redelivered
// idempotency keys converge on the original row.
func (s *Server) SubmitPlan(ctx context.Context, tenant string, sub mcp.PlanSubmission) (mcp.PlanReceipt, error) {
	var out mcp.PlanReceipt
	if tenant == "" || sub.ProjectID == "" || sub.IntentID == "" {
		return out, fmt.Errorf("server: plan submit requires tenant, project, and intent")
	}
	if sub.IdemKey == "" {
		return out, fmt.Errorf("server: plan submit requires an idempotency key")
	}
	if sub.Agent == "" || sub.AuthorityKind == "" || sub.AuthorityID == "" {
		return out, fmt.Errorf("server: plan submit requires audit attribution")
	}
	if sub.IntentVersion < 1 {
		return out, fmt.Errorf("server: intent version must be >= 1")
	}
	for _, c := range sub.Classes {
		if c != "A" && c != "B" {
			return out, fmt.Errorf("server: unsupported class %q (MVP: A, B)", c)
		}
	}
	if sub.BudgetAsk != nil && *sub.BudgetAsk < 0 {
		return out, fmt.Errorf("server: budget ask must be non-negative")
	}
	markdown := spec.SanitizeText(sub.Markdown)
	objects, operations := splitCapabilities(sub.Capabilities)
	if len(sub.Capabilities) > 0 && len(objects) != len(sub.Capabilities) {
		return out, fmt.Errorf("server: capabilities must be object.operation")
	}
	var rawID [16]byte
	if _, err := rand.Read(rawID[:]); err != nil {
		return out, fmt.Errorf("server: random: %w", err)
	}
	// Version is assigned inside the transaction (max+1 under
	// the intent lock); freeze after it is known.
	svc := audit.New(s.pool, s.logger)
	var ev audit.Event
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		if sub.BudgetAsk != nil {
			if err := orch.PrecheckSpend(ctx, tx, tenant, planBudgetScope, orch.UnitMinor, *sub.BudgetAsk); err != nil {
				return fmt.Errorf("server: budget ask does not fit: %w", err)
			}
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`, "plan-submit", sub.IntentID); err != nil {
			return err
		}
		// Redelivery converges before any state change.
		var dup mcp.PlanReceipt
		err := tx.QueryRow(ctx, `SELECT id, version, plan_digest, state, summary FROM studio.plans
			WHERE tenant_id = $1 AND idempotency_key = $2`, tenant, sub.IdemKey).Scan(
			&dup.ID, &dup.Version, &dup.Digest, &dup.State, &dup.Summary)
		if err == nil {
			dup.Duplicate = true
			out = dup
			ev = planAuditEvent(tenant, sub, out)
			return svc.InsertTx(ctx, tx, ev)
		}
		var intentState string
		var intentVersion int64
		if err := tx.QueryRow(ctx, `SELECT state, version FROM studio.intents
			WHERE tenant_id = $1 AND id = $2`, tenant, sub.IntentID).Scan(&intentState, &intentVersion); err != nil {
			return fmt.Errorf("server: unknown intent")
		}
		if intentState != "approved" || intentVersion != sub.IntentVersion {
			return fmt.Errorf("server: intent version ref not approved-current")
		}
		for i := range objects {
			covered, err := grants.TenantCapabilityCovered(ctx, tx, tenant, objects[i], operations[i])
			if err != nil {
				return err
			}
			if !covered {
				return fmt.Errorf("server: capability %q outside the envelope", sub.Capabilities[i])
			}
		}
		var version int64 = 1
		if err := tx.QueryRow(ctx, `SELECT COALESCE(max(version), 0) + 1 FROM studio.plans
			WHERE tenant_id = $1 AND intent_id = $2`, tenant, sub.IntentID).Scan(&version); err != nil {
			return err
		}
		planID := hex.EncodeToString(rawID[:])
		// Nil slices encode as SQL NULL; the columns are NOT
		// NULL (empty array is the honest value).
		classes, capabilities := sub.Classes, sub.Capabilities
		if classes == nil {
			classes = []string{}
		}
		if capabilities == nil {
			capabilities = []string{}
		}
		canon, err := envelope.FreezePlan(envelope.PlanContract{
			SchemaVersion: envelope.PlanSchemaVersion,
			TenantID:      tenant, ProjectID: sub.ProjectID, PlanID: planID,
			IntentID: sub.IntentID, IntentVersion: sub.IntentVersion,
			Version: version, Markdown: markdown,
			Classes: classes, Capabilities: capabilities, BudgetAsk: sub.BudgetAsk,
		})
		if err != nil {
			return err
		}
		_ = canon
		digest := envelope.HashIntent(canon)
		if _, err := tx.Exec(ctx, `UPDATE studio.plans SET state = 'superseded', updated_at = now()
			WHERE tenant_id = $1 AND intent_id = $2 AND state <> 'superseded'`,
			tenant, sub.IntentID); err != nil {
			return err
		}
		summary := RenderPlanSummary(planID, version, sub.IntentID, sub.IntentVersion, classes, capabilities, sub.BudgetAsk, digest, "proposed")
		_, err = tx.Exec(ctx, `INSERT INTO studio.plans
			(tenant_id, id, intent_id, version, markdown, plan_digest, classes, capabilities, budget_minor, summary, state, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'proposed', $11)`,
			tenant, planID, sub.IntentID, version, markdown, digest, classes, capabilities, sub.BudgetAsk, summary, sub.IdemKey)
		if err != nil {
			return err
		}
		out = mcp.PlanReceipt{ID: planID, Version: version, Digest: digest, State: "proposed", Summary: summary}
		ev = planAuditEvent(tenant, sub, out)
		return svc.InsertTx(ctx, tx, ev)
	})
	if err != nil {
		return mcp.PlanReceipt{}, err
	}
	svc.Log(ev)
	return out, nil
}

// splitCapabilities splits `object.operation` claims (first
// dot: coarse object, dotted-operation tail). Malformed
// claims (no dot, empty sides) are dropped by returning
// fewer pairs than inputs — the caller refuses on length
// mismatch.
func splitCapabilities(caps []string) (objects, operations []string) {
	for _, c := range caps {
		i := strings.IndexByte(c, '.')
		if i <= 0 || i == len(c)-1 {
			continue
		}
		objects = append(objects, c[:i])
		operations = append(operations, c[i+1:])
	}
	return objects, operations
}

// RenderPlanSummary renders the Studio summary from stored
// facts only — deterministic, no agent prose, no provider
// calls. Recomputed only on a new plan version (stored at
// submit; served cached by PlanSummary).
func RenderPlanSummary(planID string, version int64, intentID string, intentVersion int64, classes, capabilities []string, budgetAsk *int64, digest, state string) string {
	budget := "none"
	if budgetAsk != nil {
		budget = fmt.Sprintf("%d minor units", *budgetAsk)
	}
	return fmt.Sprintf("Plan %s v%d for intent %s v%d: classes [%s]; capabilities [%s]; budget ask %s; digest %s. Status: %s.",
		planID, version, intentID, intentVersion,
		strings.Join(classes, ", "), strings.Join(capabilities, ", "),
		budget, digest, state)
}

func planAuditEvent(tenant string, sub mcp.PlanSubmission, out mcp.PlanReceipt) audit.Event {
	return audit.Event{
		TenantID: tenant, AgentID: sub.Agent,
		AuthorityKind: sub.AuthorityKind, AuthorityID: sub.AuthorityID,
		MiniappID: "studio", Version: "v2.2",
		Tool: "plan.submit", InvocationID: sub.IdemKey,
		Action: "invoke", Outcome: "submitted",
		Details: []byte(`{"plan_id":"` + out.ID + `","digest":"` + out.Digest + `"}`),
	}
}

// PlanSummary serves the cached Studio-rendered summary for
// one plan (latest version when version <= 0). Read-only.
func (s *Server) PlanSummary(ctx context.Context, tenant, planID string, version int64) (string, error) {
	if tenant == "" || planID == "" {
		return "", fmt.Errorf("server: plan summary requires tenant and plan")
	}
	var summary string
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		q := `SELECT summary FROM studio.plans WHERE tenant_id = $1 AND id = $2`
		args := []any{tenant, planID}
		if version > 0 {
			// Plan rows are version-immutable: id pins the
			// version, so a version ask must match the row.
			q += ` AND version = $3`
			args = append(args, version)
		}
		return tx.QueryRow(ctx, q, args...).Scan(&summary)
	})
	if err != nil {
		return "", fmt.Errorf("server: unknown plan")
	}
	return summary, nil
}
