package execb

// Budget-bind pin (G1-04): BindBudgets arms the fx gate with the
// broker-backed checker. Hermetic (no store traffic — construction
// only); behavior legs live in fx (gate) and broker (store).

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdkpolicy "github.com/PithomLabs/miniapp-studio/sdk/policy"
)

func TestBindBudgetsArmsGate(t *testing.T) {
	h, err := NewHost(&fx.Driver{}, &pgxpool.Pool{}, idempotency.NewMemory(), sdkpolicy.Default())
	if err != nil {
		t.Fatal(err)
	}
	if h.fx.Budgets != nil {
		t.Fatal("fresh host arms budgets unexpectedly")
	}
	h.BindBudgets(&pgxpool.Pool{})
	if h.fx.Budgets == nil {
		t.Fatal("BindBudgets left the gate disarmed")
	}
}
