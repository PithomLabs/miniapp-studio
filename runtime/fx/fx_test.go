package fx

// AP1-B1 fx driver conformance: Uses/kind gates, confirm/replay,
// terminal/retryable/unknown lifecycles, denied→held, restore→
// resume-same-EffectID, oversize/panic holds, reconcile paths.
// DB legs need TEST_MINIAPP_DATABASE_URL (pgstore kernel tables +
// fx tables, truncated per test world).

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/ids"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type fxReq struct {
	Msg string `json:"msg"`
}
type fxResp struct {
	Msg string `json:"msg"`
}

// scriptCap is a scripted v3 Capability: per-call function fields
// plus counters. Zero-value Classify maps nil→Applied.
type scriptCap struct {
	id       string
	calls    int
	recon    int
	callFn   func(req fxReq) (fxResp, error)
	reconFn  func(req fxReq) (fxResp, sdk.Outcome, error)
	classify func(err error) sdk.Outcome
}

func (c *scriptCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *scriptCap) Call(_ any, _ sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, error) {
	c.calls++
	if c.callFn != nil {
		return c.callFn(req)
	}
	return fxResp{Msg: "ok:" + req.Msg}, nil
}
func (c *scriptCap) Reconcile(_ any, _ sdk.Connection, req fxReq, _ sdk.EffectID) (fxResp, sdk.Outcome, error) {
	c.recon++
	if c.reconFn != nil {
		return c.reconFn(req)
	}
	return fxResp{}, sdk.OutcomeUnknown, nil
}
func (c *scriptCap) Classify(err error) sdk.Outcome {
	if c.classify != nil {
		return c.classify(err)
	}
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

type drvWorld struct {
	pool   *pgxpool.Pool
	stores *minirun.Stores
	driver *Driver
	conn   *Conn
	grants *GrantStore
	app    *sdk.App
}

func newDrvWorld(t *testing.T) *drvWorld {
	t.Helper()
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kpgstore: %v", err)
	}
	t.Cleanup(func() { ks.Close() })
	if err := ks.Migrate(ctx); err != nil {
		t.Fatalf("kernel migrate: %v", err)
	}
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatalf("fx migrate: %v", err)
	}
	for _, tbl := range []string{"miniapp_effect_attempt_authz", "miniapp_effect_grants",
		"kernel_audit_events", "kernel_idempotency", "kernel_effects", "kernel_attempts", "kernel_receipts",
		"miniapp_fx_rate", "miniapp_fx_conc", "miniapp_fx_slots", "miniapp_fx_dispatch"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	grants, err := NewGrantStore(pool)
	if err != nil {
		t.Fatal(err)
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
		t.Fatal(err)
	}
	driver.Clock = func() time.Time { return time.Now() }
	driver.Sleep = func(ctx context.Context, d time.Duration) error { return nil } // no sleeping in tests
	conn, err := NewConn(&http.Client{Timeout: 5 * time.Second}, "http://127.0.0.1:1", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	app := sdk.New("fx-test")
	return &drvWorld{pool: pool, stores: stores, driver: driver, conn: conn, grants: grants, app: app}
}

func (w *drvWorld) grant(t *testing.T) {
	t.Helper()
	if err := w.grants.Grant(context.Background(), "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
}

var fxDecl = sdk.CapabilityDeclaration{Name: "fx.test", Kind: sdk.CapabilityMutatingEffect}

func (w *drvWorld) call(cap sdk.Capability[fxReq, fxResp], key string) Call[fxReq, fxResp] {
	return Call[fxReq, fxResp]{
		Tenant: "ten1", Op: "fx.job", Key: key, Site: "s1",
		Actor: "u1", Perm: authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"},
		Uses: []sdk.CapabilityRef{{ID: "fx.test"}},
		Cap:  cap, Req: fxReq{Msg: "hello"}, Decl: fxDecl,
	}
}

func testEffectID(t *testing.T, site string) string {
	t.Helper()
	return ids.EffectID("ten1", "fx.job", "job-1", site, nil)
}

func TestFxConfirmAndReplay(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "s1")
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, key))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "ok:hello" || cap.calls != 1 {
		t.Fatalf("out=%+v calls=%d", out, cap.calls)
	}
	// Replay: same response, provider NOT re-fired.
	out2, err := Execute(ctx, w.driver, w.conn, w.call(cap, key))
	if err != nil {
		t.Fatal(err)
	}
	if out2 != out || cap.calls != 1 {
		t.Fatalf("replay: out=%+v calls=%d (want no re-fire)", out2, cap.calls)
	}
	var state string
	if err := w.pool.QueryRow(ctx, `SELECT state FROM kernel_effects WHERE tenant='ten1' AND namespace='fx.job' AND op=$1`, key).Scan(&state); err != nil || state != "CONFIRMED" {
		t.Fatalf("journal state = %q, %v", state, err)
	}
}

// TestFxCollisionConverges pins Identity Rules v1 rule 7: two
// intents sharing one EffectID CONVERGE on the first recorded
// decision — the second intent's input is never executed.
func TestFxCollisionConverges(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "s-collide")
	first := w.call(cap, key)
	out, err := Execute(ctx, w.driver, w.conn, first)
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "ok:hello" || cap.calls != 1 {
		t.Fatalf("out=%+v calls=%d", out, cap.calls)
	}
	// Same key, DIFFERENT request bytes: ADR-0023 payload binding makes this
	// an explicit conflict, never a silent replay of another request's
	// response. The provider is not fired again and the first outcome stands.
	second := w.call(cap, key)
	second.Req = fxReq{Msg: "different-intent"}
	if _, err := Execute(ctx, w.driver, w.conn, second); err == nil {
		t.Fatal("same identity with different payload accepted")
	} else if !strings.Contains(err.Error(), "payload conflict") {
		t.Fatalf("conflict err = %v", err)
	}
	if cap.calls != 1 {
		t.Fatalf("collision fired the provider: calls=%d", cap.calls)
	}
	var state string
	if err := w.pool.QueryRow(ctx, `SELECT state FROM kernel_effects
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1`, key).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "CONFIRMED" {
		t.Fatalf("journal state = %q after conflict, want CONFIRMED", state)
	}
}

func TestFxTerminalFailure(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn:   func(req fxReq) (fxResp, error) { return fxResp{}, errors.New("provider 422: bad payload") },
		classify: func(err error) sdk.Outcome { return sdk.OutcomeNotApplied },
	}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	var failed *FailedError
	if !errors.As(err, &failed) {
		t.Fatalf("err = %v (want FailedError)", err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d (terminal must not retry)", cap.calls)
	}
}

func TestFxRetryableThenApplied(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	n := 0
	cap := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) {
			n++
			if n < 3 {
				return fxResp{}, &RetryableError{Err: fmt.Errorf("provider 503 #%d", n)}
			}
			return fxResp{Msg: "recovered"}, nil
		},
		classify: func(err error) sdk.Outcome {
			var re *RetryableError
			if errors.As(err, &re) {
				return sdk.OutcomeNotApplied
			}
			return sdk.OutcomeUnknown
		},
	}
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "recovered" || cap.calls != 3 {
		t.Fatalf("out=%+v calls=%d (want 3)", out, cap.calls)
	}
}

func TestFxRetryableExhausted(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn:   func(req fxReq) (fxResp, error) { return fxResp{}, &RetryableError{Err: errors.New("always 503")} },
		classify: func(err error) sdk.Outcome { return sdk.OutcomeNotApplied },
	}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	var failed *FailedError
	if !errors.As(err, &failed) {
		t.Fatalf("err = %v (want FailedError after exhaustion)", err)
	}
	if cap.calls != 4 {
		t.Fatalf("calls = %d, want K7 MaxAttempts=4", cap.calls)
	}
}

func TestFxUnknownReconcileApplied(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn:   func(req fxReq) (fxResp, error) { return fxResp{}, errors.New("timeout after send") },
		classify: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{Msg: "reconciled"}, sdk.OutcomeApplied, nil
		},
	}
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "reconciled" || cap.calls != 1 || cap.recon != 1 {
		t.Fatalf("out=%+v calls=%d recon=%d", out, cap.calls, cap.recon)
	}
}

func TestFxUnknownHeldNoResend(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn:   func(req fxReq) (fxResp, error) { return fxResp{}, errors.New("timeout after send") },
		classify: func(err error) sdk.Outcome { return sdk.OutcomeUnknown },
		reconFn: func(req fxReq) (fxResp, sdk.Outcome, error) {
			return fxResp{}, sdk.OutcomeUnknown, nil
		},
	}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if !IsHeld(err) {
		t.Fatalf("err = %v (want Held)", err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls = %d (blind resend FORBIDDEN)", cap.calls)
	}
	// A second Execute (redelivery) must NOT call again either.
	_, err = Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	if !IsHeld(err) {
		t.Fatalf("redelivery err = %v (want Held)", err)
	}
	if cap.calls != 1 {
		t.Fatalf("calls after redelivery = %d", cap.calls)
	}
}

func TestFxDeniedHeldZeroCalls(t *testing.T) {
	w := newDrvWorld(t) // NOTE: no grant
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "s1")
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, key))
	if !IsHeld(err) {
		t.Fatalf("err = %v (want Held)", err)
	}
	if cap.calls != 0 {
		t.Fatalf("calls = %d (denied must never call)", cap.calls)
	}
	// Entry-deny writes NO journal row (DoEffect refuses before
	// claiming) but MUST audit the denial (K4 effect.denied).
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_effects WHERE tenant='ten1' AND namespace='fx.job' AND op=$1`, key).Scan(&n)
	if n != 0 {
		t.Fatalf("entry-deny journaled %d rows (want 0)", n)
	}
	var denied int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_audit_events WHERE action='effect.denied'`).Scan(&denied); err != nil || denied == 0 {
		t.Fatalf("denied audit events = %d, %v (want >=1)", denied, err)
	}
}

// TestFxAttemptDenyAfterEntryCheck proves the in-attempt wrapper
// denies on a CURRENT revocation state (the entry check passed
// earlier — modeled here by calling the wrapper directly post-
// revoke, since no test seam exists between DoEffect's entry
// check and the wrapper; the composition follows by construction:
// the wrapper runs strictly after, in its own fresh tx).
func TestFxAttemptDenyAfterEntryCheck(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	op := minirun.Key{Tenant: "ten1", Namespace: "fx.job", Key: testEffectID(t, "s1")}
	// Revoke AFTER the (simulated) entry check passed.
	if err := w.grants.Revoke(ctx, "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	cap := &scriptCap{id: "fx.test"}
	call := w.call(cap, testEffectID(t, "s1"))
	_, outcome, evidence, err := w.driver.runAttemptLoop(ctx, nil,
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
		w.conn, call, op)
	if err != nil {
		t.Fatalf("loop err = %v", err)
	}
	if outcome != journal.StateFailed || !strings.HasPrefix(evidence, "denied: ") {
		t.Fatalf("outcome=%s evidence=%q", outcome, evidence)
	}
	if cap.calls != 0 {
		t.Fatalf("calls = %d (revoked mid-flight must never call)", cap.calls)
	}
}

func TestFxRestoreResumesSameEffectID(t *testing.T) {
	w := newDrvWorld(t) // NOTE: no grant yet → first Execute holds
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test"}
	key := testEffectID(t, "s1")
	if _, err := Execute(ctx, w.driver, w.conn, w.call(cap, key)); !IsHeld(err) {
		t.Fatalf("first err = %v (want Held)", err)
	}
	if cap.calls != 0 {
		t.Fatalf("calls before restore = %d", cap.calls)
	}
	// Authority restored → re-invocation resumes the SAME EffectID.
	w.grant(t)
	out, err := Execute(ctx, w.driver, w.conn, w.call(cap, key))
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "ok:hello" || cap.calls != 1 {
		t.Fatalf("out=%+v calls=%d", out, cap.calls)
	}
}

// TestFxRestoreAfterDeniedJournal proves the restore path end to
// end: a denied-FAILED journal (seeded through a REAL DoEffect
// with the exact outcome the wrapper produces — the wrapper's
// deny return is unit-proven separately) resumes after restore:
// restoreResume re-opens, the live K6 lease holds briefly (leases
// pace redrives — asserted, not slept through blindly), then past
// lease lapse the SAME EffectID proceeds to confirm. Poll barrier
// reads real state (bounded 30s); every poll is side-effect-free
// (InProgress path writes nothing).
func TestFxRestoreAfterDeniedJournal(t *testing.T) {
	w := newDrvWorld(t)
	ctx := context.Background()
	if err := w.grants.Grant(ctx, "ten1", "u1", "op:fx.job", "fx.execute"); err != nil {
		t.Fatal(err)
	}
	key := testEffectID(t, "s-restore")
	op := minirun.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	spec := minirun.EffectSpec{Op: op,
		Perm:  authz.Permission{Subject: "u1", Object: "op:fx.job", Operation: "fx.execute"},
		Actor: "u1", Lease: 5 * time.Second}
	// F-01: the test drives the kernel directly (bypassing
	// Execute), so it installs the engine identity itself.
	derr := minirun.DoEffect(tenantctx.Install(ctx, "ten1", "u1"), w.stores, spec, func(minirun.AttemptCtx) (string, string, error) {
		return journal.StateFailed, "denied: restored-test; " + noSendMarker, nil
	})
	var failed *minirun.EffectFailedError
	if !errors.As(derr, &failed) {
		t.Fatalf("seed err = %v", derr)
	}
	cap := &scriptCap{id: "fx.test"}
	call := w.call(cap, key)
	// Poll Execute until past the lease lapse (bounded, real-state).
	deadline := time.Now().Add(30 * time.Second)
	var out fxResp
	var err error
	for {
		out, err = Execute(ctx, w.driver, w.conn, call)
		if err == nil {
			break
		}
		var held *HeldError
		if !errors.As(err, &held) || !strings.Contains(held.Reason, "fence held") {
			t.Fatalf("restore err = %v (want lease-hold then success)", err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("still lease-held after 30s: %v", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if out.Msg != "ok:hello" || cap.calls != 1 {
		t.Fatalf("out=%+v calls=%d (want exactly one real call)", out, cap.calls)
	}
	atts, err := w.stores.Journal.Attempts(ctx, journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: key})
	if err != nil || len(atts) != 2 {
		t.Fatalf("attempts = %d, %v (want denied#1 + real#2)", len(atts), err)
	}
}

func TestFxUsesAndKindRefused(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "ghost.cap"}
	c := w.call(cap, testEffectID(t, "s1"))
	if _, err := Execute(ctx, w.driver, w.conn, c); err == nil || !strings.Contains(err.Error(), "not in Uses") {
		t.Fatalf("undeclared err = %v", err)
	}
	if cap.calls != 0 {
		t.Fatal("undeclared capability reached the provider")
	}
	readCap := &scriptCap{id: "fx.test"}
	c2 := w.call(readCap, testEffectID(t, "s1"))
	c2.Decl = sdk.CapabilityDeclaration{Name: "fx.test", Kind: sdk.CapabilityReadOnly}
	if _, err := Execute(ctx, w.driver, w.conn, c2); err == nil || !strings.Contains(err.Error(), "not mutating") {
		t.Fatalf("wrong-kind err = %v", err)
	}
	if readCap.calls != 0 {
		t.Fatal("read-only declaration reached the provider")
	}
	// No journal rows for refused calls.
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_effects`).Scan(&n)
	if n != 0 {
		t.Fatalf("refused calls journaled %d rows", n)
	}
}

func TestFxOversizeAndPanicHeld(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	big := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) { return fxResp{Msg: strings.Repeat("x", 2<<20)}, nil },
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(big, testEffectID(t, "s-big"))); !IsHeld(err) {
		t.Fatalf("oversize err = %v (want Held, never FAILED-mislabel)", err)
	}
	pan := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) { panic("adapter bug") },
	}
	if _, err := Execute(ctx, w.driver, w.conn, w.call(pan, testEffectID(t, "s-pan"))); !IsHeld(err) {
		t.Fatalf("panic err = %v (want Held)", err)
	}
}

func TestFxClassifyTrustedDocumented(t *testing.T) {
	// Pins the CURRENT contract: the adapter's Classify verdict is
	// authoritative (providerkit.Ambiguous does NOT override it).
	// Adapter correctness is owned by adapter contract tests (the
	// documented kernel residual) — this test fails loudly if the
	// trust rule ever changes silently.
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	cap := &scriptCap{id: "fx.test",
		callFn: func(req fxReq) (fxResp, error) {
			return fxResp{}, errors.New("timeout: provider validated pre-mutation, nothing applied")
		},
		classify: func(err error) sdk.Outcome { return sdk.OutcomeNotApplied },
	}
	_, err := Execute(ctx, w.driver, w.conn, w.call(cap, testEffectID(t, "s1")))
	var failed *FailedError
	if !errors.As(err, &failed) {
		t.Fatalf("err = %v (want terminal Failed per adapter verdict)", err)
	}
}

// TestNoAuthzReadsOnDecidePaths enforces the ADR-0021 hard
// invariant structurally, REPO-WIDE (M-01): the attempt_authz
// table is written by AuthorizeAttempt and read ONLY there
// (convergence re-read + the F-02 possibly-sent replay gate —
// both enumerated in the ADR amendment; neither claims,
// adopts, fences, nor records results) plus tests and DDL.
// Any new reference in non-test code anywhere in the repo
// fails this test and forces an architecture review (it would
// risk execution gating, i.e. a parallel claim authority).
func TestNoAuthzReadsOnDecidePaths(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	var violations []string
	scanned := 0
	err := filepath.WalkDir(root, func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			base := filepath.Base(path)
			if base == ".git" || base == "vendor" || base == "third_party" ||
				base == "node_modules" || base == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(e.Name(), "_test.go") {
			return nil
		}
		isGo := strings.HasSuffix(e.Name(), ".go")
		isSQL := strings.HasSuffix(e.Name(), ".sql")
		if !isGo && !isSQL {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		scanned++
		if !strings.Contains(string(raw), "miniapp_effect_attempt_authz") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		// Allowlist: the writer/convergence reader + DDL.
		if rel == filepath.Join("runtime", "fx", "authorize.go") {
			return nil
		}
		// Operator reconciliation is an EVIDENCE read, not a decide path: it
		// is gated by operator authorization + audit and only correlates a
		// retained hold with an already-recorded attempt (no write, no
		// authorization decision).
		if rel == filepath.Join("runtime", "operator", "budget.go") {
			return nil
		}
		if isSQL && strings.HasPrefix(rel, filepath.Join("runtime", "fx", "migrations")+string(filepath.Separator)) {
			return nil
		}
		violations = append(violations, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned == 0 {
		t.Fatal("authz gate scanned zero files (vacuous)")
	}
	if len(violations) != 0 {
		t.Fatalf("authz table referenced outside fx/authorize.go (+DDL): %v (architecture review required)", violations)
	}
}

func TestNoSendMarkerPinned(t *testing.T) {
	// M-04: the no-send marker literal must exist exactly once
	// (the const definition) — every producer and the retention
	// query share the reference, so a const change cannot drift.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(thisFile)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	hits := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		hits += strings.Count(string(raw), `"provider_calls=0"`)
	}
	if hits != 1 {
		t.Fatalf("no-send literal occurs %d times in non-test sources (want exactly 1 — the const)", hits)
	}
}

// failAttemptsJournal injects journal-listing failures (M-03:
// the driver must propagate, never invent sequence 1).
type failAttemptsJournal struct {
	journal.Store
}

func (f failAttemptsJournal) Attempts(ctx context.Context, k journal.Key) ([]journal.Attempt, error) {
	return nil, fmt.Errorf("m03: injected journal read failure")
}

// TestFxAttemptSeqFailureHolds (M-03): journal-read failure
// with an existing attempt holds ambiguous with zero provider
// calls and zero fabricated authz rows (never seq 1).
func TestFxAttemptSeqFailureHolds(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()
	key := testEffectID(t, "m03")
	// Pre-existing attempt (the row a fabricated seq 1 would
	// collide with).
	jk := journal.Key{Tenant: "ten1", Namespace: "fx.job", Key: key}
	if _, err := w.stores.Journal.Open(ctx, jk); err != nil {
		t.Fatal(err)
	}
	if _, err := w.stores.Journal.BeginAttempt(ctx, jk); err != nil {
		t.Fatal(err)
	}
	stores := &minirun.Stores{
		Idempotency: w.stores.Idempotency, Journal: failAttemptsJournal{w.stores.Journal},
		Receipts: w.stores.Receipts, Audit: w.stores.Audit,
		Authz: w.stores.Authz, Atomic: w.stores.Atomic,
	}
	driver, err := NewDriver(stores, w.pool, w.grants, policy.Default(), retry.Policy{
		MaxAttempts: 1, InitialBackoff: time.Millisecond, Multiplier: 1, MaxBackoff: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	driver.Sleep = func(ctx context.Context, d time.Duration) error { return nil }
	cap := &scriptCap{id: "fx.test", callFn: func(req fxReq) (fxResp, error) {
		return fxResp{}, errors.New("must not call")
	}}
	_, err = Execute(ctx, driver, w.conn, w.call(cap, key))
	if !IsHeld(err) {
		t.Fatalf("err = %v (want Held)", err)
	}
	// The journal evidence (not the generic Held reason) names
	// the unreadable identity — audit fidelity without
	// fabrication.
	var evidence string
	if err := w.pool.QueryRow(ctx, `SELECT close_evidence FROM kernel_attempts
WHERE tenant = 'ten1' AND namespace = 'fx.job' AND op = $1
ORDER BY attempt DESC LIMIT 1`, key).Scan(&evidence); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(evidence, "identity unreadable") {
		t.Fatalf("evidence = %q (must name the unreadable identity)", evidence)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz
WHERE tenant = 'ten1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("authz rows = %d (fabricated identity wrote rows)", n)
	}
	if cap.calls != 0 {
		t.Fatalf("provider calls = %d", cap.calls)
	}
}

// TestCapIDMismatchRefusedAtEntry pins P12-M2: a CapID that
// disagrees with the canonical call.Cap.Ref().ID fails closed
// at the Execute entry boundary — before any journal or
// dispatch mutation and with zero provider contact. Matching
// CapID executes normally; empty CapID (legacy/bare-driver
// envelope path) is unchanged (covered by every drvWorld.call
// user, which leaves CapID empty).
func TestCapIDMismatchRefusedAtEntry(t *testing.T) {
	w := newDrvWorld(t)
	w.grant(t)
	ctx := context.Background()

	bad := &scriptCap{id: "fx.test"}
	call := w.call(bad, testEffectID(t, "capid-mismatch"))
	call.CapID = "bogus.cap"
	if _, err := Execute(ctx, w.driver, w.conn, call); err == nil ||
		!strings.Contains(err.Error(), "does not match") {
		t.Fatalf("mismatched CapID accepted: err = %v", err)
	}
	if bad.calls != 0 {
		t.Fatalf("provider calls = %d (must be 0)", bad.calls)
	}
	jk := journal.Key{Tenant: call.Tenant, Namespace: call.Op, Key: call.Key}
	if _, lerr := w.stores.Journal.Lookup(ctx, jk); !errors.Is(lerr, journal.ErrNoEffect) {
		t.Fatalf("journal lookup err = %v (entry refusal must not mutate journal)", lerr)
	}
	rec, derr := LoadDispatch(ctx, w.pool, call.Tenant, call.Op, call.Key)
	if derr != nil {
		t.Fatal(derr)
	}
	if rec.State != DispatchNotDispatched {
		t.Fatalf("dispatch state = %s (entry refusal must not claim)", rec.State)
	}

	good := &scriptCap{id: "fx.test"}
	call = w.call(good, testEffectID(t, "capid-match"))
	call.CapID = "fx.test"
	if _, err := Execute(ctx, w.driver, w.conn, call); err != nil {
		t.Fatalf("matching CapID refused: %v", err)
	}
	if good.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", good.calls)
	}
}
