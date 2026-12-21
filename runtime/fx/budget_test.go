package fx

// PH3-07 per-attempt budget handle: charged once before authorization and
// the provider call; an exhausted envelope is a terminal refusal and an
// infrastructure error is a hold, never a send.

import (
	"context"
	"errors"
	"testing"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func TestFxBudgetRefusesBeforeProvider(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	charged := 0
	w.driver.Budget = func(context.Context, string) error { charged++; return ErrBudgetExhausted }
	cap := &scriptCap{id: "fx.test"}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if err == nil {
		t.Fatal("exhausted budget accepted")
	}
	if IsHeld(err) {
		t.Fatalf("exhausted budget held instead of refused: %v", err)
	}
	if charged != 1 {
		t.Fatalf("budget charged %d times, want 1", charged)
	}
	if cap.calls != 0 {
		t.Fatalf("provider called %d times after budget refusal", cap.calls)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("budget refusal wrote %d authorization rows", n)
	}
}

func TestFxBudgetInfraErrorHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	w.driver.Budget = func(context.Context, string) error { return errors.New("budget store down") }
	cap := &scriptCap{id: "fx.test"}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if !IsHeld(err) {
		t.Fatalf("budget infrastructure error = %v, want Held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("provider called %d times after budget infra error", cap.calls)
	}
}

func TestFxBudgetChargesTenant(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	var seen string
	w.driver.Budget = func(_ context.Context, tenant string) error { seen = tenant; return nil }
	cap := &scriptCap{id: "fx.test"}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1"))); err != nil {
		t.Fatal(err)
	}
	if seen != "ten1" {
		t.Fatalf("budget charged tenant %q, want ten1", seen)
	}
}

// TestFxBudgetChargesEachProviderAttemptOnce pins the exactly-once rule:
// one charge per provider attempt (not per logical effect, not per
// dimension), and a replay of the confirmed effect charges nothing.
func TestFxBudgetChargesEachProviderAttemptOnce(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	charged := 0
	w.driver.Budget = func(context.Context, string) error { charged++; return nil }
	tries := 0
	cap := &scriptCap{id: "fx.test",
		callFn: func(fxReq) (fxResp, error) {
			tries++
			if tries == 1 {
				return fxResp{}, &RetryableError{Err: errors.New("provider did not apply")}
			}
			return fxResp{Msg: "ok:hello"}, nil
		},
		classify: func(err error) sdk.Outcome {
			if err != nil {
				return sdk.OutcomeNotApplied
			}
			return sdk.OutcomeApplied
		},
	}
	key := testEffectID(t, "s1")
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatalf("%v (calls=%d tries=%d charged=%d)", err, cap.calls, tries, charged)
	}
	if tries != 2 || cap.calls != 2 {
		t.Fatalf("provider attempts = %d (calls %d), want 2", tries, cap.calls)
	}
	if charged != 2 {
		t.Fatalf("budget charged %d times for 2 provider attempts, want 2", charged)
	}
	// Replay: same confirmed effect, no provider attempt, no charge.
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 2 || charged != 2 {
		t.Fatalf("replay charged: calls=%d charges=%d, want 2/2", cap.calls, charged)
	}
}

// TestFxBudgetExhaustedMidRetryTerminalNoSend: every provider attempt is
// checked; exhaustion on a retry is terminal and never sends again.
func TestFxBudgetExhaustedMidRetryTerminalNoSend(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	charges := 0
	w.driver.Budget = func(context.Context, string) error {
		charges++
		if charges == 2 {
			return ErrBudgetExhausted
		}
		return nil
	}
	cap := &scriptCap{id: "fx.test",
		callFn: func(fxReq) (fxResp, error) {
			return fxResp{}, &RetryableError{Err: errors.New("provider 503")}
		},
		classify: func(err error) sdk.Outcome {
			if err != nil {
				return sdk.OutcomeNotApplied
			}
			return sdk.OutcomeApplied
		},
	}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if err == nil || IsHeld(err) {
		t.Fatalf("mid-retry exhaustion = %v, want terminal failure", err)
	}
	if charges != 2 {
		t.Fatalf("charges = %d, want 2 (one per attempted try)", charges)
	}
	if cap.calls != 1 {
		t.Fatalf("provider calls = %d, want 1 (no send after refusal)", cap.calls)
	}
}

// TestFxBudgetNotChargedOnEntryDenial pins the observed ordering: an
// entry-level authorization denial happens before the attempt loop, so the
// per-attempt budget hook is not charged and the provider is never called.
// (A denial INSIDE an attempt, after the charge, is a different boundary: see
// TestFxAttemptDenyAfterEntryCheck and the mid-retry test above.)
func TestFxBudgetNotChargedOnEntryDenial(t *testing.T) {
	w := newDrvWorld(t) // no grant
	ctx := context.Background()
	charged := 0
	w.driver.Budget = func(context.Context, string) error { charged++; return nil }
	cap := &scriptCap{id: "fx.test"}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if !IsHeld(err) {
		t.Fatalf("denied attempt = %v, want Held", err)
	}
	if charged != 0 {
		t.Fatalf("charges = %d, want 0 (entry denial precedes the attempt loop)", charged)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", cap.calls)
	}
}
