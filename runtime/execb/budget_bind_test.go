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

// TestGovernedHostCannotForgetBudgets pins R-1's composition closure:
// the production constructor always arms the reservation gate, so a
// host cannot ship provider effects without a budget authority.
func TestGovernedHostCannotForgetBudgets(t *testing.T) {
	h, err := NewGovernedHost(&fx.Driver{}, &pgxpool.Pool{}, idempotency.NewMemory(), sdkpolicy.Default())
	if err != nil {
		t.Fatal(err)
	}
	if h.fx.Budgets == nil {
		t.Fatal("NewGovernedHost left the budget gate disarmed")
	}
	if _, ok := h.fx.Budgets.(fx.BudgetAuthority); !ok {
		t.Fatal("governed host budget checker lacks the reservation authority")
	}
}

// TestNewHostRefusesTypedNilStore pins that a typed-nil K6 store cannot pass
// the constructor's nil check and panic later.
func TestNewHostRefusesTypedNilStore(t *testing.T) {
	var mem *idempotency.Memory
	if _, err := NewHost(&fx.Driver{}, &pgxpool.Pool{}, mem, sdkpolicy.Default()); err == nil {
		t.Fatal("NewHost accepted a typed-nil idempotency store")
	}
}

// TestBindBudgetsNilPoolPanics pins fail-closed construction: a nil pool
// would arm a gate that cannot check anything.
func TestBindBudgetsNilPoolPanics(t *testing.T) {
	h, err := NewHost(&fx.Driver{}, &pgxpool.Pool{}, idempotency.NewMemory(), sdkpolicy.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("BindBudgets(nil) did not panic")
		}
	}()
	h.BindBudgets(nil)
}
