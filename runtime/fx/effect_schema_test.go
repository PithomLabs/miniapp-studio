package fx

// P7-REM-F04 effect legs: capability response-shape identity.
// A same-Version response-shape change must HOLD on replay
// (never reinterpret recorded bytes into new types);
// additive responses flow. Deploy skew is simulated by
// re-invoking with a NEW Resp type over the same EffectID
// (same process, new code). DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

// Effect response shapes: v1, breaking v2 (added required),
// additive v2 (added optional).
type scERespV1 struct {
	M string `json:"m"`
}

type scERespV2Break struct {
	M string `json:"m"`
	N string `json:"n"`
}

type scERespV2Add struct {
	M string  `json:"m"`
	P *string `json:"p"`
}

// scECap is a generic scriptable capability (applied counts
// real provider sends; calls counts invocations).
type scECap[Req, Resp any] struct {
	id     string
	calls  int
	recon  int
	callFn func(req Req) (Resp, error)
}

func (c *scECap[Req, Resp]) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *scECap[Req, Resp]) Call(_ any, _ sdk.Connection, req Req, _ sdk.EffectID) (Resp, error) {
	c.calls++
	return c.callFn(req)
}
func (c *scECap[Req, Resp]) Reconcile(_ any, _ sdk.Connection, _ Req, _ sdk.EffectID) (Resp, sdk.Outcome, error) {
	c.recon++
	return *new(Resp), sdk.OutcomeUnknown, nil
}
func (c *scECap[Req, Resp]) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

var scEDecl = sdk.CapabilityDeclaration{Name: "fx.test", Kind: sdk.CapabilityMutatingEffect,
	Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
		Scope: "fx", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}}}

func scECall[Req, Resp any](key string, cap sdk.Capability[Req, Resp], req Req) Call[Req, Resp] {
	return Call[Req, Resp]{
		Tenant: "ten1", Op: "fx.job", Key: key, Site: "s1",
		Actor: "u1",
		Perm:  authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"},
		Uses:  []sdk.CapabilityRef{{ID: "fx.test"}},
		Cap:   cap, Req: req, Decl: scEDecl, CapID: "fx.test",
	}
}

// TestFxEffectRespHold: confirmed v1 response + redelivery
// under a breaking v2 Resp ⇒ replay HOLDS (recorded bytes
// never reinterpreted into the new type; zero re-calls).
func TestFxEffectRespHold(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "es1")
	capV1 := &scECap[fxReq, scERespV1]{id: "fx.test"}
	capV1.callFn = func(req fxReq) (scERespV1, error) { return scERespV1{M: "m1"}, nil }
	if _, err := Execute(ctx, w.driver, w.conn, scECall(key, capV1, fxReq{Msg: "x"})); err != nil {
		t.Fatalf("execute#1: %v", err)
	}
	if capV1.calls != 1 {
		t.Fatalf("calls#1 = %d", capV1.calls)
	}
	capV2 := &scECap[fxReq, scERespV2Break]{id: "fx.test"}
	capV2.callFn = func(req fxReq) (scERespV2Break, error) { return scERespV2Break{}, nil }
	_, err := Execute(ctx, w.driver, w.conn, scECall(key, capV2, fxReq{Msg: "x"}))
	if !IsHeld(err) {
		t.Fatalf("redelivery err = %v (want schema-skew Held)", err)
	}
	if capV2.calls != 0 {
		t.Fatalf("redelivery re-called (%d) under skew", capV2.calls)
	}
}

// TestFxEffectRespAdditiveFlows (precision): additive Resp
// replays the recorded response (no re-call, correct values).
func TestFxEffectRespAdditiveFlows(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "es2")
	capV1 := &scECap[fxReq, scERespV1]{id: "fx.test"}
	capV1.callFn = func(req fxReq) (scERespV1, error) { return scERespV1{M: "m1"}, nil }
	if _, err := Execute(ctx, w.driver, w.conn, scECall(key, capV1, fxReq{Msg: "x"})); err != nil {
		t.Fatalf("execute#1: %v", err)
	}
	capV2 := &scECap[fxReq, scERespV2Add]{id: "fx.test"}
	capV2.callFn = func(req fxReq) (scERespV2Add, error) { return scERespV2Add{}, errors.New("must not call") }
	out, err := Execute(ctx, w.driver, w.conn, scECall(key, capV2, fxReq{Msg: "x"}))
	if err != nil {
		t.Fatalf("redelivery err = %v (additive must flow)", err)
	}
	if out.M != "m1" || out.P != nil {
		t.Fatalf("out = %+v (want replayed m1/nil)", out)
	}
	if capV2.calls != 0 {
		t.Fatalf("redelivery re-called (%d)", capV2.calls)
	}
}
