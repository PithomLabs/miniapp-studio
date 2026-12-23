package grants

// Canonical refusal recorder for the Class A domain-authorization seam
// (GG-25-4). A denied business transaction cannot persist its own refusal
// receipt, so this recorder runs in its own tenant transaction AFTER the
// business transaction rolled back. It reuses the one receipts ledger.

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/receipts"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/secretspan"
)

// RefusalRecorder persists domain-authorization refusals as canonical
// framework receipts.
type RefusalRecorder struct {
	pool *pgxpool.Pool
	emit *receipts.Emitter
}

var _ sdk.RefusalRecorder = (*RefusalRecorder)(nil)

// NewRefusalRecorder builds the recorder over pool.
func NewRefusalRecorder(pool *pgxpool.Pool) *RefusalRecorder {
	return &RefusalRecorder{pool: pool, emit: receipts.New(pool)}
}

// RecordRefusal implements sdk.RefusalRecorder.
func (r *RefusalRecorder) RecordRefusal(ctx context.Context, ref sdk.DomainRefusal) error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("grants: refusal recorder needs a pool")
	}
	if ref.Tenant == "" {
		return fmt.Errorf("grants: refusal needs a tenant")
	}
	return pgutil.InTenantTx(ctx, r.pool, ref.Tenant, func(tx pgx.Tx) error {
		return r.emit.EmitTx(ctx, tx, receipts.Receipt{
			Tenant: ref.Tenant, Tool: receipts.ToolGrants, Action: "grant.refused",
			Outcome: "deny", Agent: "studio-grants", Object: ref.Operation,
			AuthorityKind: receipts.AuthoritySystem, AuthorityID: "studio-grants",
			Details: map[string]string{
				"operation": ref.Operation,
				"reason":    refusalReason(ref.Reason),
			},
		})
	})
}

// refusalReason bounds and redacts host-supplied error text.
func refusalReason(reason string) string {
	r := secretspan.RedactSpans(reason)
	r = strings.ReplaceAll(r, "\n", " ")
	if len(r) > 200 {
		r = r[:200]
	}
	if r == "" {
		r = "denied"
	}
	return r
}
