package pr

import (
	"context"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StoreReader re-reads authoritative validation evidence
// from Studio tables (tenant-scoped via InTenantTx — RLS
// enforced, cross-tenant reads refuse). Currency rule: the
// LATEST full run for the snapshot must exist and have
// passed; anything else (missing, queued, running, failed)
// refuses as stale — merge checks never bless an
// unfinished or failed validation.
type StoreReader struct {
	Pool *pgxpool.Pool
}

// CurrentEvidence implements EvidenceReader.
func (r *StoreReader) CurrentEvidence(ctx context.Context, tenant, snapshot, planID string) (CurrentEvidence, error) {
	var zero CurrentEvidence
	if tenant == "" || snapshot == "" || planID == "" {
		return zero, &Refusal{Code: "evidence-stale", Reason: "tenant, snapshot, and plan id required"}
	}
	var out CurrentEvidence
	err := store.InTenantTx(ctx, r.Pool, tenant, func(tx pgx.Tx) error {
		var runID, state string
		err := tx.QueryRow(ctx, `SELECT id, state FROM studio.validation_runs
			WHERE tenant_id = $1 AND snapshot_digest = $2 AND validator_set = 'full'
			ORDER BY created_at DESC LIMIT 1`, tenant, snapshot).Scan(&runID, &state)
		if err != nil {
			return &Refusal{Code: "evidence-stale", Reason: fmt.Sprintf("no full validation run for snapshot %s", shortSHA(snapshot))}
		}
		if state != "passed" {
			return &Refusal{Code: "evidence-stale", Reason: fmt.Sprintf("latest full run %s is %s (not passed)", runID, state)}
		}
		rows, err := tx.Query(ctx, `SELECT name, version, verdict FROM studio.validation_checks
			WHERE tenant_id = $1 AND run_id = $2 ORDER BY name`, tenant, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		var checks []CheckVerdict
		for rows.Next() {
			var c CheckVerdict
			if err := rows.Scan(&c.Name, &c.Version, &c.Verdict); err != nil {
				return err
			}
			checks = append(checks, c)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		var planDigest string
		err = tx.QueryRow(ctx, `SELECT plan_digest FROM studio.plans
			WHERE tenant_id = $1 AND id = $2 ORDER BY version DESC LIMIT 1`, tenant, planID).Scan(&planDigest)
		if err != nil {
			return &Refusal{Code: "evidence-stale", Reason: fmt.Sprintf("plan %q unknown (cannot verify currency)", planID)}
		}
		out = CurrentEvidence{
			Snapshot: snapshot, RunID: runID,
			PlanID: planID, PlanDigest: planDigest, Checks: checks,
		}
		return nil
	})
	if err != nil {
		return zero, err
	}
	return out, nil
}
