package fx

// PH4-09 idempotency conformance at the effect boundary: one identity means
// one request. A same-key/different-payload call is denied before the
// provider and leaves the confirmed outcome untouched.

import (
	"context"
	"testing"
)

func TestFxPayloadConflictBeforeProvider(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "s1")
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatalf("first execute: %v", err)
	}
	conflicting := w.call(cap, key)
	conflicting.Req = fxReq{Msg: "different payload"}
	if _, err := Execute(ctx, w.driver, w.conn, conflicting); err == nil {
		t.Fatal("same identity with a different payload was accepted")
	}
	if cap.calls != 1 {
		t.Fatalf("provider calls = %d, want 1 (no send for the conflict)", cap.calls)
	}
	var state string
	if err := w.pool.QueryRow(ctx, `SELECT state FROM kernel_effects
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1`, key).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "CONFIRMED" {
		t.Fatalf("journal state = %q, want the original CONFIRMED", state)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op_key = $1`, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("attempt authorization rows = %d, want 1 (conflict writes none)", n)
	}
}
