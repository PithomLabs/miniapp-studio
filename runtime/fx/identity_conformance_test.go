package fx

// PH4-04 identity/authorization conformance at the effect boundary:
// ambient identity mismatch refuses before the provider, payload fields can
// never substitute for the host-supplied principal, and out-of-scope or
// revoked grants hold with zero provider calls. DB legs need
// TEST_MINIAPP_DATABASE_URL (Docker PG18).

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"

	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

type spoofReq struct {
	Msg     string `json:"msg"`
	Actor   string `json:"actor"`
	Subject string `json:"subject"`
}

type spoofResp struct {
	Msg string `json:"msg"`
}

type spoofCap struct {
	id    string
	calls int
}

func (c *spoofCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *spoofCap) Call(_ any, _ sdk.Connection, req spoofReq, _ sdk.EffectID) (spoofResp, error) {
	c.calls++
	return spoofResp{Msg: req.Msg}, nil
}
func (c *spoofCap) Reconcile(_ any, _ sdk.Connection, _ spoofReq, _ sdk.EffectID) (spoofResp, sdk.Outcome, error) {
	return spoofResp{}, sdk.OutcomeUnknown, nil
}
func (c *spoofCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

func spoofCall(cap sdk.Capability[spoofReq, spoofResp], key, subject string, req spoofReq) Call[spoofReq, spoofResp] {
	return Call[spoofReq, spoofResp]{
		Tenant: "ten1", Op: "fx.job", Key: key, Site: "s1",
		Actor: subject,
		Perm:  authz.Permission{Subject: subject, Object: "op:fx.job", Operation: "fx.execute"},
		Uses:  []sdk.CapabilityRef{{ID: "fx.spoof"}},
		Cap:   cap, Req: req,
		Decl: sdk.CapabilityDeclaration{Name: "fx.spoof", Kind: sdk.CapabilityMutatingEffect},
	}
}

// TestExecuteRefusesAmbientTenantMismatch: the ambient channel and the
// explicit call tenant disagree → held before any provider call.
func TestExecuteRefusesAmbientTenantMismatch(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := tenantctx.Install(context.Background(), "tenB", "u1")
	cap := &spoofCap{id: "fx.spoof"}
	_, err := Execute(ctx, w.driver, w.conn, spoofCall(cap, testEffectID(t, "s1"), "u1", spoofReq{Msg: "x"}))
	if !IsHeld(err) {
		t.Fatalf("ambient mismatch = %v, want Held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("provider called %d times after identity refusal", cap.calls)
	}
}

// TestPayloadCannotSubstituteForPrincipal: authorization follows the
// host-supplied Perm.Subject, never request-payload fields.
func TestPayloadCannotSubstituteForPrincipal(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t) // only u1 may fx.execute
	ctx := context.Background()
	cap := &spoofCap{id: "fx.spoof"}
	payload := spoofReq{Msg: "x", Actor: "u2", Subject: "u2"}
	if _, err := Execute(ctx, w.driver, w.conn, spoofCall(cap, testEffectID(t, "s1"), "u1", payload)); err != nil {
		t.Fatalf("authorized call refused: %v", err)
	}
	var principal string
	var seq int
	if err := w.pool.QueryRow(ctx, `SELECT principal, attempt FROM miniapp_effect_attempt_authz
WHERE tenant = 'ten1' AND namespace = 'fx.job' ORDER BY attempt LIMIT 1`).Scan(&principal, &seq); err != nil {
		var n int
		_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n)
		t.Fatalf("authz row: %v (total rows %d)", err, n)
	}
	if principal != "u1" {
		t.Fatalf("authorized principal = %q, want the host-supplied u1 (payload said u2)", principal)
	}
	// Revoke the real principal; the payload's u2 must not rescue the call.
	if err := w.grants.Revoke(ctx, "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, spoofCall(cap, testEffectID(t, "s2"), "u1", payload)); !IsHeld(err) {
		t.Fatalf("revoked principal = %v, want Held", err)
	}
	if cap.calls != 1 {
		t.Fatalf("provider calls = %d, want 1 (only the authorized call)", cap.calls)
	}
}

// TestOutOfScopeGrantHeldZeroCalls: a grant for another object/operation
// does not authorize this call and never reaches the provider.
func TestOutOfScopeGrantHeldZeroCalls(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &spoofCap{id: "fx.spoof"}
	call := spoofCall(cap, testEffectID(t, "s1"), "u1", spoofReq{Msg: "x"})
	call.Perm = authz.Permission{Subject: "u1", Object: "op:other", Operation: "other.exec"}
	if _, err := Execute(ctx, w.driver, w.conn, call); !IsHeld(err) {
		t.Fatalf("out-of-scope grant = %v, want Held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", cap.calls)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_effects`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("journal rows = %d, want 0", n)
	}
}

// TestRevokedGrantExecuteHeldZeroCalls: revocation is re-read at every
// transition; a revoked grant holds before the provider.
func TestRevokedGrantExecuteHeldZeroCalls(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	if err := w.grants.Revoke(ctx, "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	cap := &spoofCap{id: "fx.spoof"}
	if _, err := Execute(ctx, w.driver, w.conn, spoofCall(cap, testEffectID(t, "s1"), "u1", spoofReq{Msg: "x"})); !IsHeld(err) {
		t.Fatalf("revoked grant = %v, want Held", err)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", cap.calls)
	}
}
