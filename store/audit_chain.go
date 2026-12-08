package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ChainBreakError reports audit-chain verification failure: the
// FIRST bad row (lowest id) plus how many breaks were found.
// Fix-forward iteratively — later breaks may be fallout from
// the first (e.g. one deleted row dangles its successor).
type ChainBreakError struct {
	Tenant string
	RowID  int64
	Reason string
	Total  int
}

func (e ChainBreakError) Error() string {
	return fmt.Sprintf("store: audit chain %s broken at row %d (%s; %d total)",
		e.Tenant, e.RowID, e.Reason, e.Total)
}

// VerifyAuditChain verifies the tenant's audit hash chain
// (migration 000065 verifier; lock-ordered trigger + head):
// link-ordered graph verification — recompute, single
// root, reference integrity, reachability, tip singularity,
// duplicate refusal, head-vs-tip cross-check, strict tenant
// scope. Pre-chain rows (NULL links) are a verified prologue
// (skipped); an empty chain verifies clean. Verdict is
// independent of id order (ids order presentation only).
// Returns nil when intact, ChainBreakError (value, asserted
// by callers) on the first break.
//
// Honest guarantee (see the migration header): detects
// post-hoc update/interior-delete/relink by any writer that
// does not maintain the chain. NOT detected, by
// construction: tip truncation (deleting the newest rows —
// nothing dangles; needs out-of-band tip anchoring),
// genesis truncation (indistinguishable from a pre-chain
// prologue), and a superuser who rewrites rows AND
// recomputes the chain forward.
func VerifyAuditChain(ctx context.Context, pool *pgxpool.Pool, tenant string) error {
	if tenant == "" {
		return fmt.Errorf("store: verify audit chain requires tenant")
	}
	var breaks []ChainBreakError
	err := InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT bad_id, reason FROM app.verify_audit_chain($1) ORDER BY bad_id`, tenant)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var reason string
			if err := rows.Scan(&id, &reason); err != nil {
				return err
			}
			breaks = append(breaks, ChainBreakError{Tenant: tenant, RowID: id, Reason: reason})
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}
	if len(breaks) == 0 {
		return nil
	}
	first := breaks[0]
	first.Total = len(breaks)
	return first
}
