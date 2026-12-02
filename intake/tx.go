package intake

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// stmtTimeout bounds intake write transactions (P2-1: page commits
// previously ran unbounded). Tests override it for lock-contention
// proofs; production code never touches it.
var stmtTimeout = "30s"

// applyStmtTimeout sets a local statement timeout for the remainder
// of tx (SET LOCAL semantics via set_config).
func applyStmtTimeout(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT set_config('statement_timeout', $1, true)`, stmtTimeout)
	return err
}
