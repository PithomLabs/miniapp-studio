package execa

// AP1-A-01 Class A executor conformance (v3 §20.11/§20.1(A)/§20.10).
// DB legs need TEST_MINIAPP_DATABASE_URL (disposable Docker PG;
// `task runtime:test` provisions it) and SKIP honestly without it.
// Pure legs (construction, mapping, taxonomy, cross-module const
// assertions) always run.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/ids"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_MINIAPP_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_MINIAPP_DATABASE_URL unset (Docker PG leg NOT RUN here)")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE miniapp_command_results`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return pool
}

type testIn struct {
	ID    string
	Value int
}
type testOut struct {
	Key   string
	Value int
}

func testApp(t *testing.T) (*sdk.App, sdk.SyncOperationRef[testIn], sdk.SyncOperationRef[testIn]) {
	t.Helper()
	app := sdk.New("a-test")
	q := sdk.Query[testIn, testOut](app, "t.get",
		sdk.Spec[testIn]{Permission: "t.read"}, sdk.Unkeyed(),
		func(ctx sdk.Reader, in testIn) (testOut, error) { return testOut{}, nil })
	c := sdk.Command[testIn, testOut](app, "t.put",
		sdk.Spec[testIn]{Permission: "t.write",
			LogicalKey: func(in testIn) string { return "k:" + in.ID }},
		func(ctx sdk.Writer, in testIn) (testOut, error) { return testOut{}, nil })
	return app, q, c
}

func allowAll(t *testing.T, ops ...string) *authz.StaticPolicy {
	t.Helper()
	var grants []authz.Grant
	for _, op := range ops {
		grants = append(grants, authz.Grant{Subject: "u1", Object: "op:" + op, Operation: "t.write"})
		grants = append(grants, authz.Grant{Subject: "u1", Object: "op:" + op, Operation: "t.read"})
	}
	return authz.NewStaticPolicy(grants)
}

// --- pure legs (always run) ---

func TestNewRefusals(t *testing.T) {
	app := sdk.New("x")
	cfg := Config{Pol: policy.Default(), Auth: authz.DenyAll{}, App: app}
	if _, err := New(cfg); err == nil {
		t.Fatal("nil pool accepted")
	}
	cfg.Pool = &pgxpool.Pool{}
	bad := policy.Default()
	bad.ClassATxDefault = 0
	cfg.Pol = bad
	if _, err := New(cfg); err == nil {
		t.Fatal("unbounded policy accepted")
	}
	cfg.Pol = policy.Default()
	cfg.Auth = nil
	if _, err := New(cfg); err == nil {
		t.Fatal("nil auth accepted")
	}
	cfg.Auth = authz.DenyAll{}
	cfg.App = nil
	if _, err := New(cfg); err == nil {
		t.Fatal("nil app accepted")
	}
}

func TestK6BoundCrossCheck(t *testing.T) {
	// REAL cross-module assertion: the ids mirror must equal the
	// kernel's bound, or length-framed keys could exceed it.
	if ids.K6MaxKeyLen != idempotency.MaxKeyLen {
		t.Fatalf("ids.K6MaxKeyLen=%d != kernel %d", ids.K6MaxKeyLen, idempotency.MaxKeyLen)
	}
}

func TestPermissionMappingShape(t *testing.T) {
	p := permission("u1", "t.put", "t.write")
	if p.Subject != "u1" || p.Object != "op:t.put" || p.Operation != "t.write" {
		t.Fatalf("mapping = %+v", p)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("mapped permission invalid: %v", err)
	}
}

func TestFingerprintDeterminismAndConflict(t *testing.T) {
	a, err := fingerprint("op", testIn{ID: "x", Value: 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := fingerprint("op", testIn{ID: "x", Value: 1})
	if err != nil || a != b {
		t.Fatal("same input diverged")
	}
	c, err := fingerprint("op", testIn{ID: "x", Value: 2})
	if err != nil || a == c {
		t.Fatal("conflicting input converged")
	}
	d, err := fingerprint("other", testIn{ID: "x", Value: 1})
	if err != nil || a == d {
		t.Fatal("cross-operation converged")
	}
}

// --- DB legs (Docker PG) ---

func TestQueryCommitReadOnly(t *testing.T) {
	pool := testPool(t)
	app, q, _ := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.get"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	var nowSeen time.Time
	op := QueryOp[testIn, testOut]{Ref: q,
		Spec: sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) {
			nowSeen = ctx.Now()
			var one int
			if err := ctx.DB().QueryRow(context.Background(), `SELECT 1`).Scan(&one); err != nil {
				return testOut{}, err
			}
			return testOut{Key: in.ID, Value: one}, nil
		}}
	out, err := InvokeQuery(context.Background(), e, op, "ten1", "u1", testIn{ID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Key != "a" || out.Value != 1 || nowSeen.IsZero() {
		t.Fatalf("out=%+v now=%v", out, nowSeen)
	}
	// Write attempt inside Query MUST fail (PG READ ONLY backstop).
	opW := QueryOp[testIn, testOut]{Ref: q,
		Spec: sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) {
			// ReadOnlyDB has no Exec (compiler); reach around via
			// Query to prove the tx itself refuses writes.
			_, err := ctx.DB().Query(context.Background(),
				`CREATE TEMP TABLE ro_probe(x int)`)
			return testOut{}, err
		}}
	if _, err := InvokeQuery(context.Background(), e, opW, "ten1", "u1", testIn{ID: "a"}); err == nil {
		t.Fatal("write in read-only tx succeeded")
	}
}

func TestCommandCommitDedupConflict(t *testing.T) {
	pool := testPool(t)
	app, _, c := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.put"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	var runs atomic.Int32
	mkOp := func() CommandOp[testIn, testOut] {
		return CommandOp[testIn, testOut]{Ref: c,
			Spec: sdk.Spec[testIn]{Permission: "t.write",
				LogicalKey: func(in testIn) string { return "k:" + in.ID }},
			Handler: func(ctx sdk.Writer, in testIn) (testOut, error) {
				runs.Add(1)
				return testOut{Key: in.ID, Value: in.Value * 2}, nil
			}}
	}
	ctx := context.Background()
	out, err := InvokeCommand(ctx, e, mkOp(), "ten1", "u1", testIn{ID: "d1", Value: 21})
	if err != nil {
		t.Fatal(err)
	}
	if out.Value != 42 || runs.Load() != 1 {
		t.Fatalf("out=%+v runs=%d", out, runs.Load())
	}
	// Duplicate same-key/same-input: recorded result, handler NOT re-run.
	out2, err := InvokeCommand(ctx, e, mkOp(), "ten1", "u1", testIn{ID: "d1", Value: 21})
	if err != nil {
		t.Fatal(err)
	}
	if out2.Value != 42 || runs.Load() != 1 {
		t.Fatalf("dup: out=%+v runs=%d (want no re-execution)", out2, runs.Load())
	}
	// Same key, conflicting input: reject, handler NOT run.
	_, err = InvokeCommand(ctx, e, mkOp(), "ten1", "u1", testIn{ID: "d1", Value: 99})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("conflict err = %v", err)
	}
	if runs.Load() != 1 {
		t.Fatalf("conflict ran handler (runs=%d)", runs.Load())
	}
	// Different tenant, same key: independent execution.
	out3, err := InvokeCommand(ctx, e, mkOp(), "ten2", "u1", testIn{ID: "d1", Value: 21})
	if err != nil {
		t.Fatal(err)
	}
	if out3.Value != 42 || runs.Load() != 2 {
		t.Fatalf("tenant2: out=%+v runs=%d", out3, runs.Load())
	}
}

func TestCommandRollbackDenyKeyedBy(t *testing.T) {
	pool := testPool(t)
	app, _, c := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.put"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	boom := errors.New("boom")
	op := CommandOp[testIn, testOut]{Ref: c,
		Spec: sdk.Spec[testIn]{Permission: "t.write",
			LogicalKey: func(in testIn) string { return "k:" + in.ID }},
		Handler: func(ctx sdk.Writer, in testIn) (testOut, error) { return testOut{}, boom }}
	if _, err := InvokeCommand(ctx, e, op, "ten1", "u1", testIn{ID: "r1"}); !errors.Is(err, boom) {
		t.Fatalf("handler error = %v", err)
	}
	// No dedup row survived the rollback: a retry executes fresh.
	var ran bool
	op.Handler = func(ctx sdk.Writer, in testIn) (testOut, error) { ran = true; return testOut{}, nil }
	if _, err := InvokeCommand(ctx, e, op, "ten1", "u1", testIn{ID: "r1"}); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Fatal("retry after rollback did not execute")
	}
	// Denied principal: handler never runs, ErrDenied surfaces.
	eDeny, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: authz.DenyAll{}, App: app})
	if err != nil {
		t.Fatal(err)
	}
	op.Handler = func(ctx sdk.Writer, in testIn) (testOut, error) { t.Fatal("denied handler ran"); return testOut{}, nil }
	if _, err := InvokeCommand(ctx, eDeny, op, "ten1", "u1", testIn{ID: "r2"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("deny err = %v", err)
	}
}

func TestKeyedBySerializes(t *testing.T) {
	pool := testPool(t)
	app := sdk.New("agg")
	c := sdk.Command[testIn, testOut](app, "t.agg",
		sdk.Spec[testIn]{Permission: "t.write",
			LogicalKey: func(in testIn) string { return "k:" + in.ID },
			KeyedBy:    func(in testIn) sdk.Aggregate { return sdk.Aggregate{Type: "acct", ID: "a1"} }},
		func(ctx sdk.Writer, in testIn) (testOut, error) { return testOut{}, nil })
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.agg"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	// Two DIFFERENT keys, SAME aggregate: second handler must start
	// strictly after the first ends (500ms sleep vs 100ms bar —
	// scheduling jitter cannot close that gap).
	starts := make([]time.Time, 2)
	ends := make([]time.Time, 2)
	mkOp := func(i int) CommandOp[testIn, testOut] {
		return CommandOp[testIn, testOut]{Ref: c,
			Spec: sdk.Spec[testIn]{Permission: "t.write",
				LogicalKey: func(in testIn) string { return "k:" + in.ID },
				KeyedBy:    func(in testIn) sdk.Aggregate { return sdk.Aggregate{Type: "acct", ID: "a1"} }},
			Handler: func(ctx sdk.Writer, in testIn) (testOut, error) {
				starts[i] = time.Now()
				time.Sleep(500 * time.Millisecond)
				ends[i] = time.Now()
				return testOut{}, nil
			}}
	}
	ctx := context.Background()
	done := make(chan error, 2)
	go func() { _, err := InvokeCommand(ctx, e, mkOp(0), "ten1", "u1", testIn{ID: "s1"}); done <- err }()
	time.Sleep(100 * time.Millisecond) // let the first acquire the lock
	go func() { _, err := InvokeCommand(ctx, e, mkOp(1), "ten1", "u1", testIn{ID: "s2"}); done <- err }()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	// Order-agnostic: whichever ran second must have started
	// after the first ended (500ms sleep vs 100ms tolerance).
	latestStart := starts[0]
	if starts[1].After(latestStart) {
		latestStart = starts[1]
	}
	earliestEnd := ends[0]
	if ends[1].Before(earliestEnd) {
		earliestEnd = ends[1]
	}
	if latestStart.Before(earliestEnd.Add(-100 * time.Millisecond)) {
		t.Fatalf("overlap: s1=%v e1=%v s2=%v e2=%v",
			starts[0], ends[0], starts[1], ends[1])
	}
}

func TestBoundEnforcementAndGUC(t *testing.T) {
	pool := testPool(t)
	app, _, c := testApp(t)
	mkSpec := func() sdk.Spec[testIn] {
		return sdk.Spec[testIn]{Permission: "t.write",
			LogicalKey: func(in testIn) string { return "k:" + in.ID }}
	}
	ctx := context.Background()
	// Leg 1: overall tx deadline binds the invocation (600ms
	// handler sleep vs 300ms default; the post-handler INSERT
	// then fails on the expired context).
	pol := policy.Default()
	pol.ClassATxDefault = 300 * time.Millisecond
	pol.ClassAStatementMax = 250 * time.Millisecond
	pol.ClassALockMax = 100 * time.Millisecond
	e, err := New(Config{Pool: pool, Pol: pol, Auth: allowAll(t, "t.put"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	op := CommandOp[testIn, testOut]{Ref: c, Spec: mkSpec(),
		Handler: func(ctx sdk.Writer, in testIn) (testOut, error) {
			// Prove the tenant GUC is set before asserting timeout.
			var tenant string
			row := ctx.DB().QueryRow(context.Background(), `SELECT current_setting('app.tenant_id')`)
			if err := row.Scan(&tenant); err != nil {
				return testOut{}, err
			}
			if tenant != "ten9" {
				return testOut{}, fmt.Errorf("tenant GUC = %q", tenant)
			}
			time.Sleep(600 * time.Millisecond)
			return testOut{Key: in.ID}, nil
		}}
	_, err = InvokeCommand(ctx, e, op, "ten9", "u1", testIn{ID: "b1"})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("slow command err = %v (want ErrTimeout)", err)
	}
	// Leg 2: statement_timeout binds a single runaway query
	// (200ms statement vs pg_sleep(2) → SQLSTATE 57014).
	pol2 := policy.Default()
	pol2.ClassAStatementMax = 200 * time.Millisecond
	e2, err := New(Config{Pool: pool, Pol: pol2, Auth: allowAll(t, "t.put"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	op2 := CommandOp[testIn, testOut]{Ref: c, Spec: mkSpec(),
		Handler: func(ctx sdk.Writer, in testIn) (testOut, error) {
			rows, err := ctx.DB().Query(context.Background(), `SELECT pg_sleep(2)`)
			if err != nil {
				return testOut{}, err
			}
			defer rows.Close()
			for rows.Next() {
			}
			return testOut{}, rows.Err()
		}}
	_, err = InvokeCommand(ctx, e2, op2, "ten9", "u1", testIn{ID: "b2"})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("runaway statement err = %v (want ErrTimeout)", err)
	}
}

func TestReconcilePaths(t *testing.T) {
	pool := testPool(t)
	app, _, _ := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t), App: app})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// Absent row → original error preserved (mapped).
	if _, err := e.reconcile(ctx, "t", "op", "k", "fp", errors.New("x")); err == nil {
		t.Fatal("absent row lost the error")
	}
	// Present row, same fp → recorded bytes (commit won).
	fp, _ := fingerprint("op", testIn{ID: "r"})
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_command_results
(tenant_id, operation, logical_key, input_fingerprint, result) VALUES ('t','op','k',$1,'{"Key":"k"}')`, fp); err != nil {
		t.Fatal(err)
	}
	got, err := e.reconcile(ctx, "t", "op", "k", fp, errors.New("lost"))
	if err != nil {
		t.Fatalf("commit-won: %v", err)
	}
	// NOTE: jsonb normalizes spacing on output (`{"Key": "k"}`) —
	// byte-equality with the inserted form must never be assumed;
	// the executor always unmarshals (value equality), never
	// byte-compares, recorded results.
	if string(got) != `{"Key": "k"}` {
		t.Fatalf("recorded = %s", got)
	}
	// Present row, different fp → conflict.
	if _, err := e.reconcile(ctx, "t", "op", "k", "other", errors.New("lost")); !errors.Is(err, ErrConflict) {
		t.Fatalf("fp-mismatch err = %v", err)
	}
}

func TestTenantPrincipalContract(t *testing.T) {
	pool := testPool(t)
	app, q, _ := testApp(t)
	e, err := New(Config{Pool: pool, Pol: policy.Default(), Auth: allowAll(t, "t.get"), App: app})
	if err != nil {
		t.Fatal(err)
	}
	op := QueryOp[testIn, testOut]{Ref: q,
		Spec:    sdk.Spec[testIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in testIn) (testOut, error) { return testOut{}, nil }}
	ctx := context.Background()
	if _, err := InvokeQuery(ctx, e, op, "", "u1", testIn{}); !errors.Is(err, ErrInternal) {
		t.Fatalf("empty tenant err = %v", err)
	}
	if _, err := InvokeQuery(ctx, e, op, "ten1", "", testIn{}); !errors.Is(err, ErrInternal) {
		t.Fatalf("empty principal err = %v", err)
	}
}
