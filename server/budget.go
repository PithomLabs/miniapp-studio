package server

// Budget status for the v2.2 framework surface (plan2 V2P1-07,
// matrix budget.status). Read-only: tenant budget envelope
// rows (Studio-measured ceilings + consumption) plus the
// agent-spend estimate, which stays an ESTIMATE — computed
// from active plan asks, explicitly labeled measured:false,
// never presented as metered spend. Tenant-scoped in
// Phase 1 (orch_budgets has no project column); the
// estimate sums the caller's project via the intent join.

import (
	"context"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
)

// BudgetStatus assembles the envelope + spend + estimate.
func (s *Server) BudgetStatus(ctx context.Context, tenant, projectID string) (mcp.BudgetStatusData, error) {
	var out mcp.BudgetStatusData
	if tenant == "" || projectID == "" {
		return out, fmt.Errorf("server: budget status requires tenant and project")
	}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var projectExists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM studio.projects WHERE id = $1 AND tenant_id = $2)`,
			projectID, tenant).Scan(&projectExists); err != nil {
			return err
		}
		if !projectExists {
			return fmt.Errorf("server: unknown project")
		}
		rows, err := tx.Query(ctx, `SELECT scope, unit, ceiling, consumed FROM studio.orch_budgets
			WHERE tenant_id = $1 ORDER BY scope, unit`, tenant)
		if err != nil {
			return err
		}
		measured := []any{}
		for rows.Next() {
			var scope, unit string
			var ceiling, consumed int64
			if err := rows.Scan(&scope, &unit, &ceiling, &consumed); err != nil {
				rows.Close()
				return err
			}
			measured = append(measured, map[string]any{
				"scope": scope, "unit": unit, "ceiling": ceiling, "consumed": consumed,
			})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		var estimate int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(p.budget_minor), 0) FROM studio.plans p
			JOIN studio.intents i ON i.tenant_id = p.tenant_id AND i.id = p.intent_id
			WHERE p.tenant_id = $1 AND i.project_id = $2 AND p.state <> 'superseded'`,
			tenant, projectID).Scan(&estimate); err != nil {
			return err
		}
		out = mcp.BudgetStatusData{
			Envelope: len(measured) > 0,
			Measured: measured,
			Estimate: map[string]any{
				"agent_spend_minor": estimate,
				"basis":             "sum of active plan asks",
				"measured":          false,
			},
		}
		return nil
	})
	if err != nil {
		return mcp.BudgetStatusData{}, err
	}
	return out, nil
}
