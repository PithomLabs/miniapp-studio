// Project state assembly for the v2.2 framework surface (skeleton).
// Read-only service method: MCP handlers delegate here and never
// touch SQL (ADR-0002). All reads run tenant-scoped (InTenantTx);
// unknown projects fail closed (not-found, no existence oracle
// beyond the caller's own tenant).
package server

import (
	"context"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
)

// ProjectState returns mcp.ProjectStateData directly (the adapter
// layer owns the wire shape; the server→mcp edge is acyclic — mcp
// never imports server). No SQL crosses into mcp/.

// ProjectState assembles the durable state snapshot for one project.
// Read-only: SELECTs only, inside one tenant-scoped transaction.
func (s *Server) ProjectState(ctx context.Context, tenant, projectID string) (mcp.ProjectStateData, error) {
	var out mcp.ProjectStateData
	if tenant == "" || projectID == "" {
		return out, fmt.Errorf("server: project state requires tenant and project")
	}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var workspace string
		err := tx.QueryRow(ctx, `SELECT workspace FROM studio.projects WHERE id = $1`, projectID).Scan(&workspace)
		if err != nil {
			return fmt.Errorf("server: unknown project: %w", err)
		}
		out.ProjectID, out.Workspace = projectID, workspace
		out.Validations = []any{}
		out.Blockers, out.AllowedNext = []string{}, []string{}
		var intentID, intentState string
		var intentVersion int64
		err = tx.QueryRow(ctx, `SELECT id, state, version FROM studio.intents
			WHERE project_id = $1 ORDER BY created_at DESC LIMIT 1`, projectID).Scan(&intentID, &intentState, &intentVersion)
		if err != nil {
			out.Blockers = []string{"no intent submitted"}
			out.AllowedNext = []string{"intent.submit"}
			return nil
		}
		out.Intent = map[string]any{"id": intentID, "state": intentState, "version": intentVersion}
		var planID, planState, planDigest string
		var planVersion int64
		err = tx.QueryRow(ctx, `SELECT id, state, version, plan_digest FROM studio.plans
			WHERE intent_id = $1 ORDER BY version DESC LIMIT 1`, intentID).Scan(&planID, &planState, &planVersion, &planDigest)
		if err != nil {
			out.Blockers = []string{"no plan submitted"}
			out.AllowedNext = []string{"plan.submit"}
			return nil
		}
		out.Plan = map[string]any{"id": planID, "state": planState, "version": planVersion, "digest": planDigest}
		if planState != "approved" {
			out.Blockers = []string{"plan not approved"}
			out.AllowedNext = []string{}
			return nil
		}
		out.AllowedNext = []string{"code.register"}
		return nil
	})
	if err != nil {
		return mcp.ProjectStateData{}, err
	}
	return out, nil
}
