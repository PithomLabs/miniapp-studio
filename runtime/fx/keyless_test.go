package fx

// P7-REM-F02 battery: keyless effect state machine (v3 §11).
// Root invariant: for NoProviderIdempotency, a repeated mutating
// Call happens ONLY after a definitive NotApplied outcome or
// independent reconcile evidence of safety — across in-loop
// retry, crashed-OPEN adopt, restore, and retention interplay.
// Provider-side truth is asserted (applied counts), never
// internal records alone. DB legs need
// TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/ids"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

// keylessDecl is the v3 §11 keyless mutating declaration:
// the provider dedupes NOTHING (every Call applies) and no
// retention window exists to consult (NotApplicable).
var keylessDecl = sdk.CapabilityDeclaration{Name: "fx.test",
	Kind: sdk.CapabilityMutatingEffect,
	Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
		Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}}

// keylessCap is a provider that NEVER dedupes: every Call
// applies unless the script says otherwise. applied counts
// real-world mutations; calls counts invocations.
type keylessCap struct {
	calls   int
	applied int
	recon   int
	callFn  func(req fxReq) (fxResp, error)
	reconFn func(req fxReq) (fxResp, sdk.Outcome, error)
	classFn func(err error) sdk.Outcome
}

func (c *keylessCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "fx.test"} }
func (c *keylessCap) Call(_ any, _ sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, error) {
	c.calls++
	if c.callFn != nil {
		return c.callFn(req)
	}
	c.applied++
	return fxResp{Msg: "applied:" + req.Msg}, nil
}
func (c *keylessCap) Reconcile(_ any, _ sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	c.recon++
	if c.reconFn != nil {
		return c.reconFn(req)
	}
	return fxResp{}, sdk.OutcomeUnknown, nil
}
func (c *keylessCap) Classify(err error) sdk.Outcome {
	if c.classFn != nil {
		return c.classFn(err)
	}
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

// keylessCall binds the keyless decl onto the standard world call.
func keylessCall(w *drvWorld, cap sdk.Capability[fxReq, fxResp], key string) Call[fxReq, fxResp] {
	c := w.call(cap, key)
	c.Decl = keylessDecl
	return c
}

// crashOpen constructs the exact durable state a crash leaves
// behind a pre-record send: K5 open (ATTEMPTING attempt row,
// undecided), the pre-send authz row committed (seq mirrors
// oneProviderTry's derivation), K6 unclaimed (fresh-claim
// adopt path) unless staleClaim is set. No journal decision.
func crashOpen(t *testing.T, w *drvWorld, ctx context.Context, key string, staleClaim bool, req any) {
	t.Helper()
	jk := journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	if _, err := w.stores.Journal.Open(ctx, jk); err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := w.stores.Journal.BeginAttempt(ctx, jk); err != nil {
		t.Fatalf("begin: %v", err)
	}
	atts, err := w.stores.Journal.Attempts(ctx, jk)
	if err != nil {
		t.Fatalf("attempts: %v", err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"}
	dig, err := ids.RequestDigest(req)
	if err != nil {
		t.Fatalf("request digest: %v", err)
	}
	if _, err := AuthorizeAttempt(ctx, w.pool, w.grants, perm,
		"ten1", "fx.job", key, len(atts)+1, dig); err != nil {
		t.Fatalf("pre-send authorize: %v", err)
	}
	if staleClaim {
		kk := idempotency.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
		if _, _, err := w.stores.Idempotency.Claim(ctx, kk, time.Minute); err != nil {
			t.Fatalf("claim: %v", err)
		}
		if _, err := w.pool.Exec(ctx, `UPDATE kernel_idempotency
SET lease_until = now() - make_interval(mins => 1)
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND key = $1`, key); err != nil {
			t.Fatalf("expire: %v", err)
		}
	}
}

// expireLease lets an adoption proceed past the live K6 lease
// (white-box clock move — production paces via lease expiry).
func expireLease(t *testing.T, w *drvWorld, ctx context.Context) {
	t.Helper()
	if _, err := w.pool.Exec(ctx, `UPDATE kernel_idempotency
SET lease_until = now() - make_interval(mins => 1)
WHERE tenant = 'ten1'`); err != nil {
		t.Fatalf("expire: %v", err)
	}
}

// TestFxKeylessAdoptReentryHolds: a crashed-OPEN keyless try
// (sent, response lost, no decision) must NOT be re-called on
// adopt — reconcile-or-hold instead. Both adopt shapes: fresh
// K6 claim over stale K5, and expired-claim adoption.
func TestFxKeylessAdoptReentryHolds(t *testing.T) {
	for _, stale := range []bool{false, true} {
		name := "fresh-claim"
		if stale {
			name = "stale-claim"
		}
		t.Run(name, func(t *testing.T) {
			w := newDrvWorld(t)
			w.grant(t)
			ctx := context.Background()
			key := testEffectID(t, "kl-"+name)
			crashOpen(t, w, ctx, key, stale, fxReq{Msg: "hello"})
			// The crashed try SENT (provider-side truth).
			stub := &keylessCap{}
			if _, err := stub.Call(nil, nil, fxReq{Msg: "x"}, sdk.EffectID(key)); err != nil {
				t.Fatal(err)
			}
			if stub.applied != 1 {
				t.Fatalf("setup applied = %d", stub.applied)
			}
			// Adopting redelivery: reconcile cannot establish
			// anything (provider state opaque) — must hold
			// WITHOUT calling.
			_, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, key))
			if !IsHeld(err) {
				t.Fatalf("adopt err = %v (want Held)", err)
			}
			if stub.calls != 1 || stub.applied != 1 {
				t.Fatalf("adopt re-called: calls=%d applied=%d (want 1, 1 — exactly-once)",
					stub.calls, stub.applied)
			}
		})
	}
}

// TestFxKeylessNotAppliedVerdictRetries: a definitive
// NotApplied verdict (adapter asserts no apply) DOES permit
// the in-loop retry — the gate must not break legal retry.
func TestFxKeylessNotAppliedVerdictRetries(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	n := 0
	stub := &keylessCap{
		classFn: func(err error) sdk.Outcome {
			var re *RetryableError
			if errors.As(err, &re) {
				return sdk.OutcomeNotApplied
			}
			return sdk.OutcomeApplied
		},
	}
	stub.callFn = func(req fxReq) (fxResp, error) {
		n++
		if n == 1 {
			return fxResp{}, &RetryableError{Err: errors.New("provider 503 pre-apply")}
		}
		stub.applied++
		return fxResp{Msg: "ok"}, nil
	}
	out, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, testEffectID(t, "klv")))
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if out.Msg != "ok" || stub.calls != 2 || stub.applied != 1 {
		t.Fatalf("out=%+v calls=%d applied=%d (want ok, 2, 1)", out, stub.calls, stub.applied)
	}
}

// TestFxKeylessReconcileNotAppliedRetries: recorded-UNKNOWN
// (sent nothing, outcome opaque) + truthful Reconcile/NotApplied
// re-opens the journal; the redelivery re-call is the FIRST
// real send — exactly-once end to end.
func TestFxKeylessReconcileNotAppliedRetries(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "kln")
	// Call #1 sends nothing (timeout pre-send); call #2 (the
	// permitted retry) is the first real send.
	first := true
	stub := &keylessCap{
		classFn: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{}, sdk.OutcomeNotApplied, nil
		},
	}
	stub.callFn = func(req fxReq) (fxResp, error) {
		if first {
			first = false
			return fxResp{}, errors.New("timeout before send")
		}
		stub.applied++
		return fxResp{Msg: "sent"}, nil
	}
	if _, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, key)); !IsHeld(err) {
		t.Fatalf("execute#1 err = %v (want Held)", err)
	}
	expireLease(t, w, ctx)
	out, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, key))
	if err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	if out.Msg != "sent" || stub.calls != 2 || stub.applied != 1 {
		t.Fatalf("out=%+v calls=%d applied=%d (want sent, 2, 1)", out, stub.calls, stub.applied)
	}
}

// TestFxKeylessReconcileAppliedReturnsExisting: reconcile
// evidence of Applied resolves WITHOUT any re-call.
func TestFxKeylessReconcileAppliedReturnsExisting(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	stub := &keylessCap{
		classFn: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{Msg: "existing"}, sdk.OutcomeApplied, nil
		},
	}
	stub.callFn = func(req fxReq) (fxResp, error) {
		stub.applied++
		return fxResp{}, errors.New("timeout after send")
	}
	out, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, testEffectID(t, "kla")))
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if out.Msg != "existing" || stub.calls != 1 || stub.applied != 1 {
		t.Fatalf("out=%+v calls=%d applied=%d (want existing, 1, 1)", out, stub.calls, stub.applied)
	}
}

// TestFxKeylessReconcileUnknownHolds: unresolvable outcome holds
// across redeliveries with zero re-calls — the operator, not a
// blind resend, owns the next move.
func TestFxKeylessReconcileUnknownHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "klu")
	stub := &keylessCap{
		classFn: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
	}
	stub.callFn = func(req fxReq) (fxResp, error) {
		stub.applied++
		return fxResp{}, errors.New("timeout after send")
	}
	if _, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, key)); !IsHeld(err) {
		t.Fatalf("execute#1 err = %v (want Held)", err)
	}
	expireLease(t, w, ctx)
	if _, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, key)); !IsHeld(err) {
		t.Fatalf("redelivery err = %v (want Held)", err)
	}
	if stub.calls != 1 || stub.applied != 1 {
		t.Fatalf("calls=%d applied=%d (want 1, 1 — no blind resend)", stub.calls, stub.applied)
	}
}

// amnesiaCap honors EffectIDs only within a window (the honest
// finite-retention provider model): replays inside the window
// dedupe; past the window the key is forgotten and the call
// applies AGAIN. forget moves the provider clock (white-box).
type amnesiaCap struct {
	calls   int
	applied int
	window  time.Duration
	seen    map[string]time.Time
	resp    map[string]fxResp
}

func (c *amnesiaCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "fx.test"} }
func (c *amnesiaCap) Call(_ any, _ sdk.Connection, req fxReq, id sdk.EffectID) (fxResp, error) {
	c.calls++
	if first, ok := c.seen[string(id)]; ok && time.Since(first) < c.window {
		return c.resp[string(id)], nil // remembered: dedupe
	}
	c.applied++
	out := fxResp{Msg: "applied:" + req.Msg}
	c.seen[string(id)] = time.Now()
	c.resp[string(id)] = out
	return out, nil
}
func (c *amnesiaCap) Reconcile(_ any, _ sdk.Connection, _ fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	return fxResp{}, sdk.OutcomeUnknown, nil
}
func (c *amnesiaCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}
func (c *amnesiaCap) forget(id sdk.EffectID, age time.Duration) {
	c.seen[string(id)] = time.Now().Add(-age)
}

// TestFxFiniteWindowExpiredAdoptHolds: crashed-OPEN + redelivery
// past the provider window must hold (the provider forgot the
// key — a same-ID resend would double-apply). Retention rules
// stay effective across adoption.
func TestFxFiniteWindowExpiredAdoptHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "klw")
	crashOpen(t, w, ctx, key, false, fxReq{Msg: "hello"})
	stub := &amnesiaCap{window: time.Hour, seen: map[string]time.Time{}, resp: map[string]fxResp{}}
	// The crashed try sent (provider applied, now forgotten).
	if _, err := stub.Call(nil, nil, fxReq{Msg: "x"}, sdk.EffectID(key)); err != nil {
		t.Fatal(err)
	}
	stub.forget(sdk.EffectID(key), 2*time.Hour)
	// The attempt row ages with it (late redelivery).
	if _, err := w.pool.Exec(ctx, `UPDATE kernel_attempts SET created_at = now() - make_interval(hours => 2)
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1`, key); err != nil {
		t.Fatal(err)
	}
	decl := finiteDecl(time.Hour)
	c := w.call(stub, key)
	c.Decl = decl
	if _, err := Execute(ctx, w.driver, w.conn, c); !IsHeld(err) {
		t.Fatalf("adopt err = %v (want Held)", err)
	}
	if stub.calls != 1 || stub.applied != 1 {
		t.Fatalf("adopt re-called past window: calls=%d applied=%d (want 1, 1)",
			stub.calls, stub.applied)
	}
}

// TestFxFiniteWindowUnexpiredAdoptProceeds (control): same crash
// inside the window re-calls and dedupes — adoption still makes
// progress when resend is safe.
func TestFxFiniteWindowUnexpiredAdoptProceeds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "klc")
	crashOpen(t, w, ctx, key, false, fxReq{Msg: "hello"})
	stub := &amnesiaCap{window: time.Hour, seen: map[string]time.Time{}, resp: map[string]fxResp{}}
	if _, err := stub.Call(nil, nil, fxReq{Msg: "x"}, sdk.EffectID(key)); err != nil {
		t.Fatal(err)
	}
	decl := finiteDecl(time.Hour)
	c := w.call(stub, key)
	c.Decl = decl
	out, err := Execute(ctx, w.driver, w.conn, c)
	if err != nil {
		t.Fatalf("adopt: %v", err)
	}
	if out.Msg != "applied:x" || stub.calls != 2 || stub.applied != 1 {
		t.Fatalf("out=%+v calls=%d applied=%d (want deduped success, 2, 1)",
			out, stub.calls, stub.applied)
	}
}

const (
	keylessChildEnv    = "AP1F_KEYLESS_CHILD"
	keylessProviderEnv = "AP1F_KEYLESS_PROVIDER"
	keylessKeyEnv      = "AP1F_KEYLESS_KEY"
)

// keylessKillCap applies through a REAL HTTP provider (parent
// httptest server — provider state survives the child kill)
// and blocks awaiting the response (loss by kill -9).
type keylessKillCap struct{ url string }

func (c *keylessKillCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "fx.test"} }
func (c *keylessKillCap) Call(_ any, _ sdk.Connection, _ fxReq, _ sdk.EffectID) (fxResp, error) {
	resp, err := http.Post(c.url+"/apply", "application/octet-stream", nil)
	if err != nil {
		return fxResp{}, err
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)
	return fxResp{Msg: "ok"}, nil
}
func (c *keylessKillCap) Reconcile(_ any, _ sdk.Connection, _ fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	return fxResp{}, sdk.OutcomeUnknown, nil
}
func (c *keylessKillCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

func TestFxKeylessChildMain(t *testing.T) {
	if os.Getenv(keylessChildEnv) != "1" {
		return
	}
	os.Exit(keylessChildMain())
}

func keylessChildMain() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fail := func(format string, args ...any) int {
		fmt.Fprintf(os.Stderr, "keyless-child: "+format+"\n", args...)
		return 1
	}
	dsn, provider, key := os.Getenv("TEST_MINIAPP_DATABASE_URL"),
		os.Getenv(keylessProviderEnv), os.Getenv(keylessKeyEnv)
	if dsn == "" || provider == "" || key == "" {
		return fail("env incomplete")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fail("pool: %v", err)
	}
	defer pool.Close()
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		return fail("kpgstore: %v", err)
	}
	defer ks.Close()
	grants, err := NewGrantStore(pool)
	if err != nil {
		return fail("grants: %v", err)
	}
	stores := &minirun.Stores{
		Idempotency: ks.Idempotency(), Journal: ks.Journal(),
		Receipts: ks.Receipts(), Audit: ks.Sink(),
		Authz: grants, Atomic: ks,
	}
	driver, err := NewDriver(stores, pool, grants, policy.Default(), retry.Policy{
		MaxAttempts: 4, InitialBackoff: time.Millisecond, Multiplier: 1, MaxBackoff: 10 * time.Millisecond,
	})
	if err != nil {
		return fail("driver: %v", err)
	}
	driver.Sleep = func(ctx context.Context, d time.Duration) error { return nil }
	conn, err := NewConn(&http.Client{Timeout: 5 * time.Minute}, provider, 1<<20)
	if err != nil {
		return fail("conn: %v", err)
	}
	call := Call[fxReq, fxResp]{
		Tenant: "ten1", Op: "fx.job", Key: key, Site: "s1",
		Actor: "u1", Perm: authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"},
		Uses: []sdk.CapabilityRef{{ID: "fx.test"}},
		Cap:  &keylessKillCap{url: provider}, Req: fxReq{Msg: "pay"}, Decl: keylessDecl,
	}
	// Blocked in Call (provider applied, response withheld) —
	// the parent kills here. Any return is a harness bug.
	if _, err := Execute(ctx, driver, conn, call); err != nil {
		return fail("unexpected return: %v", err)
	}
	return fail("unexpected clean return")
}

// TestFxKeylessKillAdoptHolds: REAL kill -9 after the provider
// applied but before the journal decision (crashed-OPEN) → an
// independent process adopts past the lease → must hold with
// exactly ONE applied mutation (never blind-resend).
func TestFxKeylessKillAdoptHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	key := testEffectID(t, "klkill")
	var applied atomic.Int64
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/apply" {
			http.NotFound(rw, r)
			return
		}
		applied.Add(1)
		<-release // applied; response never sent (loss)
	}))
	t.Cleanup(func() { close(release); srv.Close() })
	var childOut syncBuffer
	cmd := exec.Command(os.Args[0], "-test.run", "TestFxKeylessChildMain", "-test.v")
	cmd.Env = append(os.Environ(),
		keylessChildEnv+"=1",
		"TEST_MINIAPP_DATABASE_URL="+dsn,
		keylessProviderEnv+"="+srv.URL,
		keylessKeyEnv+"="+key,
	)
	cmd.Stdout = &childOut
	cmd.Stderr = &childOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Barrier (real state only, bounded): provider applied +
	// journal open-undecided + pre-send authz row committed.
	deadline := time.Now().Add(60 * time.Second)
	for {
		var state string
		_ = w.pool.QueryRow(ctx, `SELECT state FROM kernel_effects
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1`, key).Scan(&state)
		var authz int
		_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op_key = $1`, key).Scan(&authz)
		if applied.Load() == 1 && state == "ATTEMPTING" && authz == 1 {
			break
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			t.Fatalf("child never reached crashed-OPEN (applied=%d state=%q authz=%d out=%s)",
				applied.Load(), state, authz, childOut.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	// Pre-record kill proven: still undecided after death.
	var state string
	_ = w.pool.QueryRow(ctx, `SELECT state FROM kernel_effects
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1`, key).Scan(&state)
	if state != "ATTEMPTING" {
		t.Fatalf("post-kill state = %q (want ATTEMPTING — kill landed pre-record)", state)
	}
	// Independent-process adoption (this process ≠ crashed one).
	expireLease(t, w, ctx)
	stub := &keylessCap{
		classFn: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
	}
	stub.callFn = func(req fxReq) (fxResp, error) {
		stub.applied++
		return fxResp{}, errors.New("timeout after send")
	}
	if _, err := Execute(ctx, w.driver, w.conn, keylessCall(w, stub, key)); !IsHeld(err) {
		t.Fatalf("adopt err = %v (want Held)", err)
	}
	if stub.calls != 0 {
		t.Fatalf("adopt re-called keyless provider: calls=%d (want 0)", stub.calls)
	}
	if applied.Load() != 1 {
		t.Fatalf("provider applied = %d (want exactly 1)", applied.Load())
	}
}

// syncBuffer is a goroutine-safe child-output sink.
type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
