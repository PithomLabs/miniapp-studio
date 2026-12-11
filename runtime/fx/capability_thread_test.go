package fx

// P6-E acceptance thread, folded into V3 G1-11 (contract half)
// + G2-08 (expiry half): ONE versioned typed Capability end to
// end on fakes — descriptor validity, availability reporting,
// separately-issued grant, Effect-path execution, allow/deny/
// revocation/scope behavior, and duplicate convergence. UNKNOWN
// reconciliation, dispatch races, and expiry land in their owned
// suites (keyless/UNKNOWN legs, dispatch race leg, G2-08). DB leg:
// needs TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/connector"
)

func TestCapabilityThreadEndToEnd(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()

	// 1. Descriptor: the contract validates (V3 §25.3 fields).
	desc := connector.Descriptor{
		ID:           "thread.probe.echo",
		APIVersion:   1,
		Purpose:      "P6-E thread probe (test fixture, not a supported Capability)",
		Input:        "fxReq",
		Output:       "fxResp",
		Roles:        []connector.CapRole{connector.CapRole2b},
		Grants:       "fx.execute on op:fx.job; revocation honored",
		Effect:       connector.EffectBoundedSync,
		Targets:      []string{"machine"},
		Lifecycle:    "ctx-bounded, cancel-safe",
		Outcomes:     "ok/held/failed; Unknown reconciles via adapter",
		Policy:       []string{"EX-01"},
		Verification: "capability_thread_test.go",
		Owner:        "test",
	}
	if err := desc.Validate(); err != nil {
		t.Fatalf("descriptor rejected: %v", err)
	}

	// 2. Availability: the capability reports implemented.
	entries := connector.JoinAttested(
		[]connector.Entry{{Kind: "tool", Provider: "fx", Operation: "thread.probe.echo", Version: "1", State: connector.StateImplemented}},
		nil)
	if len(entries) != 1 || entries[0].State != connector.StateImplemented {
		t.Fatalf("availability = %+v", entries)
	}

	// 3. Declaration is NOT a grant: ungranted Execute holds.
	cap := &scriptCap{id: "fx.test"}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "thread-ungranted"))); err == nil || !IsHeld(err) {
		t.Fatalf("ungranted err = %v, want held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("ungranted sent: calls = %d", cap.calls)
	}

	// 4. Separately-issued grant authorizes; the Effect path sends.
	w.grant(t)
	key := testEffectID(t, "thread-granted")
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, key))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "ok:hello" || cap.calls != 1 {
		t.Fatalf("out=%+v calls=%d", out, cap.calls)
	}

	// 5. Duplicate redelivery converges (no resend) while granted.
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err != nil {
		t.Fatal(err)
	}
	if cap.calls != 1 {
		t.Fatalf("redelivery re-sent: calls = %d", cap.calls)
	}

	// 6. Revocation denies FRESH identities and even replay:
	// entry authorization precedes the journal, fail-closed.
	if err := w.grants.Revoke(ctx, "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "thread-revoked"))); err == nil || !IsHeld(err) {
		t.Fatalf("revoked err = %v, want held", err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); err == nil || !IsHeld(err) {
		t.Fatalf("post-revocation replay err = %v, want held", err)
	}
	if cap.calls != 1 {
		t.Fatalf("revoked sent: calls = %d", cap.calls)
	}

	// 7. Scope: another tenant's grant does not authorize ten1.
	// (Grants are tenant-keyed; cross-tenant use holds.)
	if err := w.grants.Grant(ctx, "ten2", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "thread-xtenant"))); err == nil || !IsHeld(err) {
		t.Fatalf("cross-tenant err = %v, want held", err)
	}
	if cap.calls != 1 {
		t.Fatalf("cross-tenant sent: calls = %d", cap.calls)
	}
}
