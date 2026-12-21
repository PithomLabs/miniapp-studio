package server

// Project state assembly for the v2.2 framework surface.
// Read-only service method: MCP handlers delegate here and never
// touch SQL (ADR-0002). All reads run tenant-scoped (InTenantTx);
// unknown projects fail closed (not-found, no existence oracle
// beyond the caller's own tenant).
//
// §8.3 shape (V2P1-05): workspace, intent/plan digests, budget
// envelope summary, open approvals (so resumed sessions find
// their ceremony), validations (empty until V2P2-05),
// PR/deployment (absent until V2P3), blockers, and the
// allowed-next tool chain. Stateless reads over durable rows:
// a new session observes identical facts (resume proof in
// projectstate_test.go). Binding boundary in Phase 1 is the
// tenant (no project-membership model exists yet).

import (
	"context"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/grants"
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
		var workspace, profile string
		err := tx.QueryRow(ctx, `SELECT workspace, profile FROM studio.projects WHERE id = $1 AND tenant_id = $2`, projectID, tenant).Scan(&workspace, &profile)
		if err != nil {
			return fmt.Errorf("server: unknown project: %w", err)
		}
		out.ProjectID, out.Workspace, out.Profile = projectID, workspace, profile
		out.Framework = map[string]any{
			"contract": mcp.FrameworkContractVersion,
			"api":      "v3",
			"classes":  mcp.SupportedClasses(),
		}
		out.GrantedCaps = []any{}
		caps, err := grants.ListTenantCapabilities(ctx, tx, tenant)
		if err != nil {
			return err
		}
		for _, c := range caps {
			out.GrantedCaps = append(out.GrantedCaps, map[string]any{"object": c.Object, "operations": c.Operations})
		}
		out.Validations = []any{}
		out.Approvals = []any{}
		out.Blockers, out.AllowedNext = []string{}, []string{}
		// Budget envelope summary (detail belongs to the future
		// budget.status tool; state carries presence + totals).
		rows, err := tx.Query(ctx, `SELECT scope, unit, ceiling, consumed FROM studio.orch_budgets WHERE tenant_id = $1`, tenant)
		if err != nil {
			return err
		}
		scopes := []any{}
		for rows.Next() {
			var scope, unit string
			var ceiling, consumed int64
			if err := rows.Scan(&scope, &unit, &ceiling, &consumed); err != nil {
				rows.Close()
				return err
			}
			scopes = append(scopes, map[string]any{
				"scope": scope, "unit": unit, "ceiling": ceiling, "consumed": consumed,
			})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		out.Budget = map[string]any{"envelope": len(scopes) > 0, "scopes": scopes}
		// Open approvals for this project (pending only; decided
		// rows are history, readable via approval.status).
		// Expiry renders UTC text so resumed sessions compare
		// identical bytes regardless of session timezone.
		arows, err := tx.Query(ctx, `SELECT id, subject_type, subject_id, subject_digest,
			to_char(expires_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
			FROM studio.approval_requests WHERE project_id = $1 AND tenant_id = $2 AND state = 'pending'
			ORDER BY created_at`, projectID, tenant)
		if err != nil {
			return err
		}
		for arows.Next() {
			var id, stype, sid, digest, expStr string
			if err := arows.Scan(&id, &stype, &sid, &digest, &expStr); err != nil {
				arows.Close()
				return err
			}
			out.Approvals = append(out.Approvals, map[string]any{
				"id": id, "subject_type": stype, "subject_id": sid,
				"digest": digest, "expires_at": expStr,
			})
		}
		arows.Close()
		if err := arows.Err(); err != nil {
			return err
		}
		var intentID, intentState, intentDigest string
		var intentVersion int64
		err = tx.QueryRow(ctx, `SELECT id, state, version, digest FROM studio.intents
			WHERE project_id = $1 AND tenant_id = $2 ORDER BY created_at DESC LIMIT 1`, projectID, tenant).Scan(&intentID, &intentState, &intentVersion, &intentDigest)
		if err != nil {
			out.Blockers = []string{"no intent submitted"}
			out.AllowedNext = []string{"intent.submit"}
			return nil
		}
		out.Intent = map[string]any{"id": intentID, "state": intentState, "version": intentVersion, "digest": intentDigest}
		if intentState != "approved" {
			out.Blockers = []string{"intent not approved"}
			out.AllowedNext = []string{"approval.request"}
			return nil
		}
		var planID, planState, planDigest string
		var planVersion int64
		err = tx.QueryRow(ctx, `SELECT id, state, version, plan_digest FROM studio.plans
			WHERE intent_id = $1 AND tenant_id = $2 ORDER BY version DESC LIMIT 1`, intentID, tenant).Scan(&planID, &planState, &planVersion, &planDigest)
		if err != nil {
			out.Blockers = []string{"no plan submitted"}
			out.AllowedNext = []string{"plan.submit"}
			return nil
		}
		out.Plan = map[string]any{"id": planID, "state": planState, "version": planVersion, "digest": planDigest}
		if planState != "approved" {
			if len(out.Approvals) > 0 {
				out.Blockers = []string{"plan approval pending"}
				out.AllowedNext = []string{"approval.status"}
			} else {
				out.Blockers = []string{"plan not approved"}
				out.AllowedNext = []string{"approval.request"}
			}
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
