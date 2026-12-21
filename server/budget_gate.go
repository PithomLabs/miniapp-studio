package server

// PH3-07 MCP adapter budget gate.
//
// The adapter charges the agent execution envelope (mcp.BudgetGate); this
// binding maps those dimensions onto the existing tenant-scoped
// studio.orch_budgets authority through orch. There is no second ledger and
// no parallel budget service. All dimensions of one tool call are charged in
// ONE tenant transaction: either every dimension is consumed or none is.

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

// ConsumeAgentBudget implements mcp.BudgetGate. A missing or exhausted
// envelope returns the orch error, and the adapter refuses the tool call
// before dispatch.
func (s *Server) ConsumeAgentBudget(ctx context.Context, tenant string, dims ...mcp.BudgetDimension) error {
	if len(dims) == 0 {
		return nil
	}
	return store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		for _, d := range dims {
			dim, err := envelopeDimension(d)
			if err != nil {
				return err
			}
			if _, err := orch.ConsumeEnvelope(ctx, tx, tenant, dim, 1); err != nil {
				return err
			}
		}
		return nil
	})
}

// envelopeDimension maps the adapter vocabulary to the one envelope
// definition in orch.
func envelopeDimension(d mcp.BudgetDimension) (orch.EnvelopeDimension, error) {
	switch d {
	case mcp.BudgetTurn:
		return orch.DimTurns, nil
	case mcp.BudgetToolCall:
		return orch.DimToolCalls, nil
	case mcp.BudgetPeerCall:
		return orch.DimPeerCalls, nil
	case mcp.BudgetFanout:
		return orch.DimFanout, nil
	default:
		return "", fmt.Errorf("server: unknown budget dimension %q", d)
	}
}
