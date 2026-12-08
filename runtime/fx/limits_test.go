package fx

// AP1-ACC §11.1/§11.3 legs: finite retention windows forbid
// blind resends past expiry (reconcile-or-hold); declared
// rate/concurrency bounds enforce across workers (Held on
// exhaustion — never spin, never bypass). DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func finiteDecl(window time.Duration) sdk.CapabilityDeclaration {
	return sdk.CapabilityDeclaration{Name: "fx.test", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "fx", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionFinite,
				Window: window.Nanoseconds()}}}
}

// TestFxRetentionFiniteHoldsPastWindow: a resend past the finite
// dedup window reconciles-or-holds (never blind-resends); the
// provider sees no second call. Control (unexpired) resends.
func TestFxRetentionFiniteHoldsPastWindow(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) {
			return fxResp{}, errors.New("boom")
		},
		classify: func(err error) sdk.Outcome { return sdk.OutcomeNotApplied },
	}
	mkcall := func(key string) Call[fxReq, fxResp] {
		c := w.call(cap, key)
		c.Decl = finiteDecl(time.Hour)
		return c
	}
	key := testEffectID(t, "ret")
	// Execute #1: terminal FAILED after one send (non-retryable
	// NotApplied — deterministic provider refusal).
	if _, err := Execute(ctx, w.driver, w.conn, mkcall(key)); err == nil {
		t.Fatal("execute#1 succeeded (want terminal failure)")
	} else {
		var failed *FailedError
		if !errors.As(err, &failed) {
			t.Fatalf("execute#1 err = %v (want FailedError)", err)
		}
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d", cap.calls)
	}
	// Operator re-opens (DoRetry with safety evidence), then the
	// window elapses (white-box time travel on attempt #1).
	op := minirun.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	spec := minirun.EffectSpec{Op: op,
		Perm:  authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"},
		Actor: "u1", Lease: time.Minute}
	if _, err := minirun.DoRetry(tenantctx.Install(ctx, "ten1", "u1"), w.stores, spec, w.grants, "test: terminal-not-applied"); err != nil {
		t.Fatalf("doretry: %v", err)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE kernel_attempts SET created_at = now() - make_interval(hours => 2)
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1 AND attempt = 1`, key); err != nil {
		t.Fatal(err)
	}
	// Expire the K6 lease (white-box — otherwise leases pace
	// Execute #2 into an InProgress hold and the gate never
	// runs; the gate, not the lease, is what's proven here).
	if _, err := w.pool.Exec(ctx, `UPDATE kernel_idempotency SET lease_until = now() - make_interval(mins => 1)
WHERE tenant = 'ten1'`); err != nil {
		t.Fatal(err)
	}
	// Execute #2 (redelivery): the window expired since the
	// first send → reconcile-or-hold, ZERO new provider calls.
	_, err := Execute(ctx, w.driver, w.conn, mkcall(key))
	var held *HeldError
	if !errors.As(err, &held) {
		t.Fatalf("execute#2 err = %v (want Held)", err)
	}
	if !strings.Contains(held.Evidence, "dedup window") {
		t.Fatalf("held evidence = %q (want retention cause, not lease noise)", held.Evidence)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d (blind resend past expiry FORBIDDEN)", cap.calls)
	}
	eff, err := w.stores.Journal.Lookup(ctx, journalKey(op))
	if err != nil {
		t.Fatal(err)
	}
	if eff.State != journal.StateUnknown {
		t.Fatalf("journal = %s (want UNKNOWN-pending-reconcile)", eff.State)
	}
}

// TestFxRetentionUnexpiredResends: control leg — inside the
// window, redelivery resends normally (same +1 call).
func TestFxRetentionUnexpiredResends(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) {
			return fxResp{}, errors.New("boom")
		},
		classify: func(err error) sdk.Outcome { return sdk.OutcomeNotApplied },
	}
	mkcall := func(key string) Call[fxReq, fxResp] {
		c := w.call(cap, key)
		c.Decl = finiteDecl(24 * time.Hour)
		return c
	}
	key := testEffectID(t, "retok")
	if _, err := Execute(ctx, w.driver, w.conn, mkcall(key)); err == nil {
		t.Fatal("execute#1 succeeded")
	}
	op := minirun.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	spec := minirun.EffectSpec{Op: op,
		Perm:  authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"},
		Actor: "u1", Lease: time.Minute}
	if _, err := minirun.DoRetry(tenantctx.Install(ctx, "ten1", "u1"), w.stores, spec, w.grants, "test: terminal-not-applied"); err != nil {
		t.Fatalf("doretry: %v", err)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE kernel_idempotency SET lease_until = now() - make_interval(mins => 1)
WHERE tenant = 'ten1'`); err != nil {
		t.Fatal(err)
	}
	// Window NOT expired (24h, fresh attempt) → resends (call #2).
	if _, err := Execute(ctx, w.driver, w.conn, mkcall(key)); err == nil {
		t.Fatal("execute#2 succeeded")
	}
	if cap.calls != 2 {
		t.Fatalf("calls = %d, want 2 (unexpired resend proceeds)", cap.calls)
	}
}

// TestFxRateLimit: one token per hour per tenant-scope: first
// Execute consumes, second holds (zero provider calls);
// another tenant is independent; window rollover re-admits.
// TestFxRateBurstDeclared (M-05): pins the fixed-window 2×
// boundary burst as DECLARED behavior — max at a window's end
// plus max at the next window's start (2×max within ~0 real
// elapsed). Inherent, bounded, tested — not a bug.
func TestFxRateBurstDeclared(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()
	const scope, max = "ten1\x1fprov-m", 2
	var perNanos int64 = int64(time.Hour)
	allowed := 0
	try := func() bool {
		t.Helper()
		held, err := acquireRate(ctx, w.pool, scope, max, perNanos)
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		if !held {
			allowed++
		}
		return !held
	}
	// Window N: max allowed, max+1 held.
	if !try() || !try() {
		t.Fatal("window N batch refused")
	}
	if try() {
		t.Fatal("window N over-admitted past max")
	}
	// Travel the window row back one window + epsilon (the
	// burst boundary — white-box clock, zero real elapsed).
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_fx_rate
SET window_start = window_start - make_interval(hours => 1, secs => 1)
WHERE scope = $1`, scope); err != nil {
		t.Fatal(err)
	}
	// Window N+1: max allowed again, then held.
	if !try() || !try() {
		t.Fatal("window N+1 batch refused")
	}
	if try() {
		t.Fatal("window N+1 over-admitted past max")
	}
	if allowed != 2*max {
		t.Fatalf("allowed = %d (want bounded burst %d)", allowed, 2*max)
	}
}

func TestFxRateLimit(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	// F-01: the "independent bucket" leg runs as ten2 — it needs
	// its own tenant-local grant (no cross-tenant reuse).
	if err := w.grants.Grant(ctx, "ten2", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	decl := sdk.CapabilityDeclaration{Name: "fx.test", Kind: sdk.CapabilityMutatingEffect,
		Limits: sdk.Limits{Scope: "prov-a",
			Rate: sdk.RateLimit{State: sdk.LimitFinite, Requests: 1, PerNanos: int64(time.Hour)}},
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "fx", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}}}
	cap := &scriptCap{id: "fx.test"}
	mkcall := func(tenant, key string) Call[fxReq, fxResp] {
		c := w.call(cap, key)
		c.Tenant = tenant
		c.Decl = decl
		return c
	}
	if _, err := Execute(ctx, w.driver, w.conn, mkcall("ten1", testEffectID(t, "r1"))); err != nil {
		t.Fatalf("first: %v", err)
	}
	_, err := Execute(ctx, w.driver, w.conn, mkcall("ten1", testEffectID(t, "r2")))
	if !IsHeld(err) || !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("second err = %v (want rate-limit Held)", err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d (held must not call)", cap.calls)
	}
	// Another tenant: independent bucket.
	if _, err := Execute(ctx, w.driver, w.conn, mkcall("ten2", testEffectID(t, "r3"))); err != nil {
		t.Fatalf("other tenant: %v", err)
	}
	// Window rollover (white-box travel) re-admits ten1.
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_fx_rate SET window_start = now() - make_interval(hours => 2)
WHERE scope = 'ten1' || chr(31) || 'prov-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, mkcall("ten1", testEffectID(t, "r4"))); err != nil {
		t.Fatalf("post-rollover: %v", err)
	}
}

// TestFxConcurrencyLimit: max 1 in flight: a manually held slot
// makes Execute hold (no call); release + redelivery proceeds;
// crashed (expired) slots self-heal.
func TestFxConcurrencyLimit(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	decl := sdk.CapabilityDeclaration{Name: "fx.test", Kind: sdk.CapabilityMutatingEffect,
		Limits: sdk.Limits{Scope: "prov-b",
			MaxConcurrency: sdk.CountLimit{State: sdk.LimitFinite, Value: 1}},
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "fx", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}}}
	cap := &scriptCap{id: "fx.test"}
	mkcall := func(key string) Call[fxReq, fxResp] {
		c := w.call(cap, key)
		c.Decl = decl
		return c
	}
	// Occupy the only slot out-of-band (simulates a concurrent worker).
	release, held, err := acquireConc(ctx, w.pool, limitScope("ten1", "prov-b"), 1)
	if err != nil || held {
		t.Fatalf("occupy: held=%v err=%v", held, err)
	}
	_, err = Execute(ctx, w.driver, w.conn, mkcall(testEffectID(t, "c1")))
	if !IsHeld(err) || !strings.Contains(err.Error(), "concurrency") {
		t.Fatalf("contended err = %v (want concurrency Held)", err)
	}
	if cap.calls != 0 {
		t.Fatalf("calls = %d (held must not call)", cap.calls)
	}
	release(ctx)
	if _, err := Execute(ctx, w.driver, w.conn, mkcall(testEffectID(t, "c1"))); err != nil {
		t.Fatalf("post-release: %v", err)
	}
	// Expired slots self-heal (crash leak converges).
	release2, held, err := acquireConc(ctx, w.pool, limitScope("ten1", "prov-b"), 1)
	if err != nil || held {
		t.Fatal(err)
	}
	_ = release2 // deliberately unreleased (crash leak)
	if _, err := w.pool.Exec(ctx, `UPDATE miniapp_fx_slots SET expires_at = now() - make_interval(mins => 1)
WHERE scope = 'ten1' || chr(31) || 'prov-b'`); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, w.driver, w.conn, mkcall(testEffectID(t, "c2"))); err != nil {
		t.Fatalf("post-expiry: %v (leaked slots must self-heal)", err)
	}
}

// TestValidateLimits: declaration rules fail fast at wiring.
func TestValidateLimits(t *testing.T) {
	ok := sdk.Limits{Scope: "s",
		MaxConcurrency: sdk.CountLimit{State: sdk.LimitFinite, Value: 2},
		Rate:           sdk.RateLimit{State: sdk.LimitFinite, Requests: 5, PerNanos: int64(time.Second)}}
	if err := ValidateLimits(ok); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if err := ValidateLimits(sdk.Limits{}); err != nil {
		t.Fatalf("unspecified: %v (no claim allowed)", err)
	}
	bad := ok
	bad.Scope = ""
	if err := ValidateLimits(bad); err == nil {
		t.Fatal("empty scope accepted")
	}
	bad = ok
	bad.MaxConcurrency.Value = 0
	if err := ValidateLimits(bad); err == nil {
		t.Fatal("zero concurrency accepted")
	}
	bad = ok
	bad.Rate.PerNanos = 0
	if err := ValidateLimits(bad); err == nil {
		t.Fatal("zero window accepted")
	}
	bad = ok
	bad.Scope = "a\x1fb"
	if err := ValidateLimits(bad); err == nil {
		t.Fatal("separator scope accepted")
	}
}
