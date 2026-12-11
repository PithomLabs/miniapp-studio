package execa

// AP1-A-02 Start→B conformance (v3 §4.5/§9.2, §20.1 rows 1–3).
// DB legs need TEST_MINIAPP_DATABASE_URL (mtest pool + River
// schema + execa schema); pure legs always run.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type jobIn struct {
	ID   string
	Note string
}

func startWorld(t *testing.T) (*pgxpool.Pool, *Executor, *sdk.App, sdk.SyncOperationRef[jobIn], sdk.AsyncOperationRef[jobIn]) {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	mtest.MigrateRiver(t, pool)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, tbl := range []string{"miniapp_command_results", "miniapp_job_intake", "miniapp_start_attribution", "river_job"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	app := sdk.New("start-test")
	c := sdk.Command[jobIn, string](app, "t.order",
		sdk.Spec[jobIn]{Permission: "t.order",
			LogicalKey: func(in jobIn) string { return "ord:" + in.ID }},
		func(ctx sdk.Writer, in jobIn) (string, error) { return "", nil })
	j := sdk.Job[jobIn](app, "t.followup",
		sdk.Spec[jobIn]{Permission: "t.followup",
			LogicalKey: func(in jobIn) string { return "fol:" + in.ID }, Version: 1},
		func(ctx sdk.Task, in jobIn) error { return nil })
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatalf("river client: %v", err)
	}
	e, err := New(Config{Pool: pool, Pol: policy.Default(), App: app,
		Auth: authz.NewStaticPolicy([]authz.Grant{
			{Subject: "u1", Object: "op:t.order", Operation: "t.order"},
			{Subject: "u1", Object: "op:t.followup", Operation: "start"},
		}),
		River: client})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindJob(e, j, sdk.Spec[jobIn]{Permission: "t.followup",
		LogicalKey: func(in jobIn) string { return "fol:" + in.ID }, Version: 1}); err != nil {
		t.Fatal(err)
	}
	return pool, e, app, c, j
}

func jobCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM river_job WHERE kind = 'miniapp.job'`).Scan(&n); err != nil {
		t.Fatalf("count jobs: %v", err)
	}
	return n
}

func TestStartCommitEnqueues(t *testing.T) {
	pool, e, _, c, j := startWorld(t)
	ctx := context.Background()
	op := CommandOp[jobIn, string]{Ref: c,
		Spec: sdk.Spec[jobIn]{Permission: "t.order",
			LogicalKey: func(in jobIn) string { return "ord:" + in.ID }},
		Handler: func(w sdk.Writer, in jobIn) (string, error) {
			ref, err := sdk.Start(w, sdk.Site("start-fol"), j, jobIn{ID: "f1"})
			if err != nil {
				return "", err
			}
			return ref, nil
		}}
	ref, err := InvokeCommand(ctx, e, op, "ten1", "u1", jobIn{ID: "o1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ref) != 3+64 || ref[:3] != "v1:" {
		t.Fatalf("exec ref = %q (want v1:<64hex>)", ref)
	}
	if n := jobCount(t, pool); n != 1 {
		t.Fatalf("jobs = %d, want 1", n)
	}
	// M-06: the dead status column is dropped; intake lifecycle
	// is row existence + River uniqueness. Assert the row.
	var fp string
	if err := pool.QueryRow(ctx, `SELECT fingerprint FROM miniapp_job_intake
WHERE tenant_id='ten1' AND operation='t.followup' AND logical_key='fol:f1'`).Scan(&fp); err != nil {
		t.Fatalf("intake row: %v", err)
	}
	if fp == "" {
		t.Fatal("intake fingerprint empty")
	}
	var attr int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_start_attribution`).Scan(&attr); err != nil || attr != 1 {
		t.Fatalf("attribution rows = %d, %v", attr, err)
	}
}

func TestStartRollbackEnqueuesNothing(t *testing.T) {
	pool, e, _, c, j := startWorld(t)
	ctx := context.Background()
	boom := errors.New("boom")
	op := CommandOp[jobIn, string]{Ref: c,
		Spec: sdk.Spec[jobIn]{Permission: "t.order",
			LogicalKey: func(in jobIn) string { return "ord:" + in.ID }},
		Handler: func(w sdk.Writer, in jobIn) (string, error) {
			if _, err := sdk.Start(w, sdk.Site("s"), j, jobIn{ID: "f1"}); err != nil {
				return "", err
			}
			return "", boom // business failure AFTER the Start
		}}
	if _, err := InvokeCommand(ctx, e, op, "ten1", "u1", jobIn{ID: "o1"}); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if n := jobCount(t, pool); n != 0 {
		t.Fatalf("jobs = %d after rollback, want 0", n)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_job_intake`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("intake rows = %d, %v", n, err)
	}
}

func TestStartConvergeAndConflict(t *testing.T) {
	pool, e, _, c, j := startWorld(t)
	ctx := context.Background()
	mkOp := func() CommandOp[jobIn, string] {
		return CommandOp[jobIn, string]{Ref: c,
			Spec: sdk.Spec[jobIn]{Permission: "t.order",
				LogicalKey: func(in jobIn) string { return "ord:" + in.ID }},
			Handler: func(w sdk.Writer, in jobIn) (string, error) {
				// All callers start the SAME callee key; the NOTE
				// varies per test leg (conflict probe).
				return sdk.Start(w, sdk.Site("s"), j, jobIn{ID: in.ID, Note: in.Note})
			}}
	}
	// Distinct caller keys (ord:a, ord:b) converging on one callee.
	r1, err := InvokeCommand(ctx, e, mkOp(), "ten1", "u1", jobIn{ID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	// Same callee key requires same callee ID — use a second caller
	// key with a handler pinned to callee f1... instead converge via
	// the SAME caller input twice (dedup path returns recorded ref).
	r2, err := InvokeCommand(ctx, e, mkOp(), "ten1", "u1", jobIn{ID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if r1 != r2 {
		t.Fatalf("refs diverged: %q vs %q", r1, r2)
	}
	if n := jobCount(t, pool); n != 1 {
		t.Fatalf("jobs = %d, want 1", n)
	}
	// Same callee key, conflicting input → ErrConflict: caller
	// ord:c starts callee (f1, note=X) against stored (f1, note="").
	var gotErr error
	opX := CommandOp[jobIn, string]{Ref: c,
		Spec: sdk.Spec[jobIn]{Permission: "t.order",
			LogicalKey: func(in jobIn) string { return "ord:c" }},
		Handler: func(w sdk.Writer, in jobIn) (string, error) {
			_, gotErr = sdk.Start(w, sdk.Site("s"), j, jobIn{ID: "a", Note: "X"})
			if gotErr != nil {
				return "", gotErr
			}
			return "unreached", nil
		}}
	if _, err := InvokeCommand(ctx, e, opX, "ten1", "u1", jobIn{ID: "c"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("conflict err = %v", err)
	}
	if !errors.Is(gotErr, ErrConflict) {
		t.Fatalf("Start err = %v", gotErr)
	}
	if n := jobCount(t, pool); n != 1 {
		t.Fatalf("jobs after conflict = %d, want 1", n)
	}
}

func TestStartConcurrentConvergers(t *testing.T) {
	pool, e, _, c, j := startWorld(t)
	ctx := context.Background()
	const n = 8
	refs := make([]string, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			op := CommandOp[jobIn, string]{Ref: c,
				Spec: sdk.Spec[jobIn]{Permission: "t.order",
					LogicalKey: func(in jobIn) string { return fmt.Sprintf("ord:race-%d", i) }},
				Handler: func(w sdk.Writer, in jobIn) (string, error) {
					return sdk.Start(w, sdk.Site("s"), j, jobIn{ID: "shared"})
				}}
			refs[i], errs[i] = InvokeCommand(ctx, e, op, "ten1", "u1", jobIn{ID: fmt.Sprintf("r%d", i)})
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("converger %d: %v", i, err)
		}
		if refs[i] != refs[0] {
			t.Fatalf("ref[%d]=%q vs ref[0]=%q", i, refs[i], refs[0])
		}
	}
	if n := jobCount(t, pool); n != 1 {
		t.Fatalf("jobs = %d, want exactly 1", n)
	}
	var attr int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_start_attribution`).Scan(&attr); err != nil || attr != n {
		t.Fatalf("attribution rows = %d, want %d (%v)", attr, n, err)
	}
}

func TestStartAuthzAndWiringRefusals(t *testing.T) {
	pool, e, app, c, j := startWorld(t)
	ctx := context.Background()
	mkOp := func() CommandOp[jobIn, string] {
		return CommandOp[jobIn, string]{Ref: c,
			Spec: sdk.Spec[jobIn]{Permission: "t.order",
				LogicalKey: func(in jobIn) string { return "ord:" + in.ID }},
			Handler: func(w sdk.Writer, in jobIn) (string, error) {
				return sdk.Start(w, sdk.Site("s"), j, jobIn{ID: "f1"})
			}}
	}
	// Principal with the command grant but WITHOUT the start
	// grant: command executes, Start denies, nothing enqueued,
	// business write rolled back with the denied continuation.
	appNarrow := sdk.New("narrow")
	sdk.Command[jobIn, string](appNarrow, "t.order",
		sdk.Spec[jobIn]{Permission: "t.order",
			LogicalKey: func(in jobIn) string { return "ord:" + in.ID }},
		func(ctx sdk.Writer, in jobIn) (string, error) { return "", nil })
	sdk.Job[jobIn](appNarrow, "t.followup",
		sdk.Spec[jobIn]{Permission: "t.followup",
			LogicalKey: func(in jobIn) string { return "fol:" + in.ID }, Version: 1},
		func(ctx sdk.Task, in jobIn) error { return nil })
	eNarrow, err := New(Config{Pool: pool, Pol: e.pol, App: appNarrow,
		Auth: authz.NewStaticPolicy([]authz.Grant{
			{Subject: "u1", Object: "op:t.order", Operation: "t.order"},
		}),
		River: e.river})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindJob(eNarrow, j, sdk.Spec[jobIn]{Permission: "t.followup",
		LogicalKey: func(in jobIn) string { return "fol:" + in.ID }, Version: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := InvokeCommand(ctx, eNarrow, mkOp(), "ten1", "u1", jobIn{ID: "o1"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("start-deny err = %v", err)
	}
	if n := jobCount(t, pool); n != 0 {
		t.Fatalf("jobs after denied start = %d", n)
	}
	var cr int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_command_results`).Scan(&cr); err != nil || cr != 0 {
		t.Fatalf("command rows after denied start = %d, %v", cr, err)
	}
	// Executor without River: Start refuses inside the tx.
	eNoRiver, err := New(Config{Pool: pool, Pol: e.pol, Auth: e.auth, App: app})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindJob(eNoRiver, j, sdk.Spec[jobIn]{Permission: "t.followup",
		LogicalKey: func(in jobIn) string { return "fol:" + in.ID }, Version: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := InvokeCommand(ctx, eNoRiver, mkOp(), "ten1", "u1", jobIn{ID: "o2"}); !errors.Is(err, ErrInternal) {
		t.Fatalf("no-river Start err = %v", err)
	}
	// Unbound target: a second Job registered but never BindJob'd.
	j2 := sdk.Job[jobIn](app, "t.other",
		sdk.Spec[jobIn]{Permission: "t.other",
			LogicalKey: func(in jobIn) string { return "o:" + in.ID }, Version: 1},
		func(ctx sdk.Task, in jobIn) error { return nil })
	_ = j2
	op := mkOp()
	op.Handler = func(w sdk.Writer, in jobIn) (string, error) {
		// Forge a ref to the unbound job (same name, right type).
		return sdk.Start(w, sdk.Site("s"), j2, jobIn{ID: "f1"})
	}
	// NOTE: bound set still lacks t.other → ErrInternal expected.
	// (j2 IS registered in app but NOT in e.callees.)
	if _, err := InvokeCommand(ctx, e, op, "ten1", "u1", jobIn{ID: "o3"}); !errors.Is(err, ErrInternal) {
		t.Fatalf("unbound target err = %v", err)
	}
}

func TestStartForeignWriterRefused(t *testing.T) {
	_, e, _, _, j := startWorld(t)
	if err := BindJob(e, j, sdk.Spec[jobIn]{Permission: "t.followup",
		LogicalKey: func(in jobIn) string { return "fol:" + in.ID }, Version: 1}); err != nil {
		t.Fatal(err)
	}
	// Hand-built Writer (unit-test fake): no executor tx inside.
	w := sdk.NewWriter(context.Background(), &fakeQ{}, time.Now())
	sdk.BindExecution(w, &startExec{e: e, tenant: "t", principal: "u1", callerOp: "c", callerKey: "k"})
	if _, err := sdk.Start(w, "s", j, jobIn{ID: "x"}); !errors.Is(err, ErrInternal) {
		t.Fatalf("foreign writer err = %v", err)
	}
}

// fakeQ is a non-tx Queryer (no UnwrapTx).
type fakeQ struct{}

func (fakeQ) Query(ctx context.Context, sql string, args ...any) (sdk.Rows, error) {
	return nil, errors.New("nope")
}
func (fakeQ) QueryRow(ctx context.Context, sql string, args ...any) sdk.Row { return fakeR{} }
func (fakeQ) Exec(ctx context.Context, sql string, args ...any) (int64, error) {
	return 0, errors.New("nope")
}

type fakeR struct{}

func (fakeR) Scan(d ...any) error { return errors.New("nope") }

func TestBindJobRefusals(t *testing.T) {
	_, e, _, _, j := startWorld(t)
	// Unknown op (registered on another App, not this executor's).
	ghost := sdk.Job[jobIn](sdk.New("other"), "ghost.op",
		sdk.Spec[jobIn]{Permission: "g", LogicalKey: func(in jobIn) string { return in.ID }, Version: 1},
		func(ctx sdk.Task, in jobIn) error { return nil })
	if err := BindJob(e, ghost, sdk.Spec[jobIn]{Permission: "g",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("ghost bind err = %v", err)
	}
	// Permission mismatch between registry and presented spec.
	if err := BindJob(e, j, sdk.Spec[jobIn]{Permission: "WRONG",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("perm-mismatch bind err = %v", err)
	}
	// Missing LogicalKey.
	if err := BindJob(e, j, sdk.Spec[jobIn]{Permission: "t.followup", Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("keyless bind err = %v", err)
	}
	// F10: version mismatch between registry and bind literal.
	if err := BindJob(e, j, sdk.Spec[jobIn]{Permission: "t.followup",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 2}); !errors.Is(err, ErrInternal) {
		t.Fatalf("version-mismatch bind err = %v", err)
	}
	// F10 floor: a Version-0 registry entry (unreachable via sdk
	// registration, which panics — planted directly so the
	// mismatch passes and the floor must fire).
	e0 := *e
	e0.ops = map[string]sdk.Registration{}
	for k, v := range e.ops {
		e0.ops[k] = v
	}
	e0.ops[j.Name()] = sdk.Registration{Name: j.Name(), Kind: sdk.OpJob, Permission: "t.followup"}
	if err := BindJob(&e0, j, sdk.Spec[jobIn]{Permission: "t.followup",
		LogicalKey: func(in jobIn) string { return in.ID }}); !errors.Is(err, ErrInternal) ||
		!strings.Contains(err.Error(), "Version >= 1") {
		t.Fatalf("zero-version bind err = %v", err)
	}
}

func TestJobArgsKindStable(t *testing.T) {
	var a JobArgs
	if a.Kind() != "miniapp.job" {
		t.Fatalf("kind = %q", a.Kind())
	}
	if strings.Count(a.Kind(), " ") != 0 {
		t.Fatal("kind has spaces (River forbids)")
	}
}

type batchStubSource struct{}

func (batchStubSource) Name() string { return "stub" }
func (batchStubSource) Declaration() sdk.SourceDeclaration {
	return sdk.SourceDeclaration{Name: "stub", Schema: "s", RecordIdentity: "r",
		CursorFormat: "c", SnapshotSemantics: "test snapshot"}
}

func TestBindBatchRefusals(t *testing.T) {
	pool, _, _, _, _ := startWorld(t)
	app := sdk.New("batch-start-test")
	ref := sdk.Batch[jobIn](app, "t.reconcile",
		sdk.Spec[jobIn]{Permission: "t.reconcile",
			LogicalKey: func(in jobIn) string { return "rec:" + in.ID }, Version: 1},
		batchStubSource{},
		func(ctx sdk.Item, r sdk.Record[jobIn]) error { return nil })
	e, err := New(Config{Pool: pool, Pol: policy.Default(), App: app,
		Auth: authz.NewStaticPolicy(nil), River: nil})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindBatch(e, ref, sdk.Spec[jobIn]{Permission: "t.reconcile",
		LogicalKey: func(in jobIn) string { return "rec:" + in.ID }, Version: 1}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if e.callees["t.reconcile"].class != sdk.OpBatch {
		t.Fatal("callee class not Batch")
	}
	// Job-as-Batch rejected (class routing pinned at bind).
	j := sdk.Job[jobIn](sdk.New("other"), "j.op",
		sdk.Spec[jobIn]{Permission: "j", LogicalKey: func(in jobIn) string { return in.ID }, Version: 1},
		func(ctx sdk.Task, in jobIn) error { return nil })
	if err := BindBatch(e, j, sdk.Spec[jobIn]{Permission: "j",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("job-as-batch err = %v", err)
	}
	// Ghost ( Batch on another app).
	ghost := sdk.Batch[jobIn](sdk.New("ghost"), "g.op",
		sdk.Spec[jobIn]{Permission: "g", LogicalKey: func(in jobIn) string { return in.ID }, Version: 1},
		batchStubSource{},
		func(ctx sdk.Item, r sdk.Record[jobIn]) error { return nil })
	if err := BindBatch(e, ghost, sdk.Spec[jobIn]{Permission: "g",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("ghost err = %v", err)
	}
	// Permission mismatch + missing key.
	if err := BindBatch(e, ref, sdk.Spec[jobIn]{Permission: "WRONG",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("perm err = %v", err)
	}
	if err := BindBatch(e, ref, sdk.Spec[jobIn]{Permission: "t.reconcile", Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("keyless err = %v", err)
	}
	// F10: version mismatch between registry and bind literal.
	if err := BindBatch(e, ref, sdk.Spec[jobIn]{Permission: "t.reconcile",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 2}); !errors.Is(err, ErrInternal) {
		t.Fatalf("version-mismatch err = %v", err)
	}
	// F10 floor via planted Version-0 registry entry.
	e0 := *e
	e0.ops = map[string]sdk.Registration{}
	for k, v := range e.ops {
		e0.ops[k] = v
	}
	e0.ops[ref.Name()] = sdk.Registration{Name: ref.Name(), Kind: sdk.OpBatch, Permission: "t.reconcile"}
	if err := BindBatch(&e0, ref, sdk.Spec[jobIn]{Permission: "t.reconcile",
		LogicalKey: func(in jobIn) string { return in.ID }}); !errors.Is(err, ErrInternal) ||
		!strings.Contains(err.Error(), "Version >= 1") {
		t.Fatalf("zero-version err = %v", err)
	}
}

func TestBatchArgsKindStable(t *testing.T) {
	var a BatchArgs
	if a.Kind() != "miniapp.batch" {
		t.Fatalf("kind = %q", a.Kind())
	}
	if strings.Count(a.Kind(), " ") != 0 {
		t.Fatal("kind has spaces (River forbids)")
	}
}

func TestBindFlowRefusals(t *testing.T) {
	pool, _, _, _, _ := startWorld(t)
	app := sdk.New("flow-start-test")
	ref := sdk.Flow[jobIn, string](app, "t.approve",
		sdk.Spec[jobIn]{Permission: "t.approve",
			LogicalKey: func(in jobIn) string { return "ap:" + in.ID }, Version: 1},
		func(ctx sdk.Run, in jobIn) (string, error) { return "", nil })
	e, err := New(Config{Pool: pool, Pol: policy.Default(), App: app,
		Auth: authz.NewStaticPolicy(nil), River: nil})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindFlow(e, ref, sdk.Spec[jobIn]{Permission: "t.approve",
		LogicalKey: func(in jobIn) string { return "ap:" + in.ID }, Version: 1}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if e.callees["t.approve"].class != sdk.OpFlow {
		t.Fatal("callee class not Flow")
	}
	// Job-as-Flow rejected (class routing pinned at bind).
	j := sdk.Job[jobIn](sdk.New("other"), "j.op",
		sdk.Spec[jobIn]{Permission: "j", LogicalKey: func(in jobIn) string { return in.ID }, Version: 1},
		func(ctx sdk.Task, in jobIn) error { return nil })
	if err := BindFlow(e, j, sdk.Spec[jobIn]{Permission: "j",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("job-as-flow err = %v", err)
	}
	if err := BindFlow(e, ref, sdk.Spec[jobIn]{Permission: "WRONG",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("perm err = %v", err)
	}
	if err := BindFlow(e, ref, sdk.Spec[jobIn]{Permission: "t.approve", Version: 1}); !errors.Is(err, ErrInternal) {
		t.Fatalf("keyless err = %v", err)
	}
	// F10: version mismatch between registry and bind literal.
	if err := BindFlow(e, ref, sdk.Spec[jobIn]{Permission: "t.approve",
		LogicalKey: func(in jobIn) string { return in.ID }, Version: 2}); !errors.Is(err, ErrInternal) {
		t.Fatalf("version-mismatch err = %v", err)
	}
	// F10 floor via planted Version-0 registry entry.
	e0 := *e
	e0.ops = map[string]sdk.Registration{}
	for k, v := range e.ops {
		e0.ops[k] = v
	}
	e0.ops[ref.Name()] = sdk.Registration{Name: ref.Name(), Kind: sdk.OpFlow, Permission: "t.approve"}
	if err := BindFlow(&e0, ref, sdk.Spec[jobIn]{Permission: "t.approve",
		LogicalKey: func(in jobIn) string { return in.ID }}); !errors.Is(err, ErrInternal) ||
		!strings.Contains(err.Error(), "Version >= 1") {
		t.Fatalf("zero-version err = %v", err)
	}
}

func TestFlowArgsKindStable(t *testing.T) {
	var a FlowArgs
	if a.Kind() != "miniapp.flow" {
		t.Fatalf("kind = %q", a.Kind())
	}
	if strings.Count(a.Kind(), " ") != 0 {
		t.Fatal("kind has spaces (River forbids)")
	}
}
