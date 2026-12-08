package river

// Live River proofs (RT5). Every test gates on testdb.RunDSN (skips without
// TEST_DATABASE_URL + NEON_* policy) and uses unique queue names (the run DB
// is shared per process). NEVER label these PASS without executing them
// against Neon (mandate §4).

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/t1/durable"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
	riverqueue "github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
)

type liveArgs struct {
	TenantArgs
	Marker string `json:"marker"`
}

func (liveArgs) Kind() string { return "rt-liveprobe" }

type liveWorker struct {
	riverqueue.WorkerDefaults[liveArgs]
	worked chan<- string
}

func (w *liveWorker) Work(ctx context.Context, job *riverqueue.Job[liveArgs]) error {
	select {
	case w.worked <- TenantFromContext(ctx) + ":" + job.Args.Marker:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func livePool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func liveRunnerWith(t *testing.T, pool *pgxpool.Pool, queue string, worked chan<- string, auth TenantAuth) Runner {
	t.Helper()
	workers := riverqueue.NewWorkers()
	riverqueue.AddWorker(workers, &liveWorker{worked: worked})
	r, err := NewRunner(pool, Config{
		Queues:   map[string]riverqueue.QueueConfig{queue: {MaxWorkers: 2}},
		Workers:  workers,
		Auth:     auth,
		Claims:   idempotency.NewMemory(),
		LeaseTTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestLiveMigrateUpIdempotent(t *testing.T) {
	dsn := testdb.ScratchDSN(t)
	pool := livePool(t, dsn)
	res, err := MigrateUp(context.Background(), pool)
	if err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	if len(res.Versions) == 0 {
		t.Fatal("expected applied versions on fresh database")
	}
	res, err = MigrateUp(context.Background(), pool)
	if err != nil {
		t.Fatalf("migrate re-run: %v", err)
	}
	if len(res.Versions) != 0 {
		t.Errorf("re-run must apply zero versions, got %+v", res.Versions)
	}
}

func TestLiveEnqueueVisibility(t *testing.T) {
	dsn := testdb.RunDSN(t)
	pool := livePool(t, dsn)
	if _, err := MigrateUp(context.Background(), pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	r := liveRunnerWith(t, pool, "rt-live-enqueue", nil, fakeAuth{})
	res, err := Enqueue(context.Background(), r.Client(), fakeAuth{}, "live-tenant",
		&liveArgs{Marker: "m1"}, &riverqueue.InsertOpts{Queue: "rt-live-enqueue"})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if res == nil || res.Job == nil || res.Job.ID == 0 {
		t.Fatalf("empty insert result: %+v", res)
	}
	found := rivertest.RequireInserted(context.Background(), t,
		riverpgxv5.New(pool), liveArgs{Marker: "m1"}, nil)
	if found == nil || found.ID != res.Job.ID {
		t.Errorf("inserted row mismatch: %+v vs %+v", found, res.Job)
	}
}

func TestLiveStartStopDrain(t *testing.T) {
	dsn := testdb.RunDSN(t)
	pool := livePool(t, dsn)
	if _, err := MigrateUp(context.Background(), pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	worked := make(chan string, 8)
	r := liveRunnerWith(t, pool, "rt-live-drain", worked, fakeAuth{})
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	runErr := make(chan error, 1)
	go func() { runErr <- r.Start(ctx) }()
	for _, m := range []string{"a", "b"} {
		if _, err := Enqueue(context.Background(), r.Client(), fakeAuth{}, "live-tenant",
			&liveArgs{Marker: m}, &riverqueue.InsertOpts{Queue: "rt-live-drain"}); err != nil {
			stop()
			t.Fatalf("enqueue %s: %v", m, err)
		}
	}
	seen := map[string]bool{}
	deadline := time.After(90 * time.Second)
	for len(seen) < 2 {
		select {
		case got := <-worked:
			seen[got] = true
		case <-deadline:
			stop()
			t.Fatalf("timed out waiting for drained jobs, got %v", seen)
		}
	}
	if !seen["live-tenant:a"] || !seen["live-tenant:b"] {
		t.Errorf("missing work records: %v", seen)
	}
	stop()
	select {
	case err := <-runErr:
		if err != nil {
			t.Errorf("start returned: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Error("runner did not stop after ctx cancel")
	}
	sctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := r.Stop(sctx); err != nil {
		t.Errorf("graceful stop: %v", err)
	}
}

func TestLiveMiddlewareEndToEnd(t *testing.T) {
	dsn := testdb.RunDSN(t)
	pool := livePool(t, dsn)
	if err := store.MigrateOnce(context.Background(), dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("studio migrate: %v", err)
	}
	if _, err := MigrateUp(context.Background(), pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO studio.operators (tenant_id, binding_id, active)
		 VALUES ('live-o9', 'rt5', true) ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("operator fixture: %v", err)
	}
	worked := make(chan string, 8)
	auth := StudioTenantAuth{Pool: pool}
	r := liveRunnerWith(t, pool, "rt-live-e2e", worked, auth)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() { _ = r.Start(ctx) }()
	valid, err := Enqueue(context.Background(), r.Client(), auth, "live-o9",
		&liveArgs{Marker: "ok"}, &riverqueue.InsertOpts{Queue: "rt-live-e2e"})
	if err != nil {
		t.Fatalf("valid enqueue: %v", err)
	}
	if valid == nil || valid.Job == nil || valid.Job.ID == 0 {
		t.Fatalf("empty insert result: %+v", valid)
	}
	if _, err := Enqueue(context.Background(), r.Client(), auth, "ghost-o9",
		&liveArgs{Marker: "bad"}, &riverqueue.InsertOpts{Queue: "rt-live-e2e"}); err == nil {
		t.Error("forged tenant enqueue must fail closed")
	}
	// Bypass Enqueue to prove middleware cancels forged work that arrives
	// through raw insertion paths.
	raw, err := r.Client().Insert(context.Background(),
		&liveArgs{TenantArgs: TenantArgs{TenantID: "ghost-direct"}, Marker: "x"},
		&riverqueue.InsertOpts{Queue: "rt-live-e2e"})
	if err != nil {
		t.Fatalf("raw insert: %v", err)
	}
	select {
	case got := <-worked:
		if got != "live-o9:ok" {
			t.Errorf("unexpected work record %q", got)
		}
	case <-time.After(90 * time.Second):
		t.Fatal("valid job never worked")
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		row, err := r.Client().JobGet(context.Background(), raw.Job.ID)
		if err != nil {
			t.Fatalf("jobget: %v", err)
		}
		if row.State == rivertype.JobStateCancelled {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("forged job never cancelled, state=%s", row.State)
		}
		time.Sleep(time.Second)
	}
}

func TestLiveDurableResumeEndToEnd(t *testing.T) {
	// RTD5 D1 composition over live Neon: River delivery → durable turn
	// (pg). The sweep leg runs direct (periodic delivery is River
	// machinery, RT5-proven); the RESUME leg goes through a real River
	// client + worker. Fencing/auth stay hermetic + RT5 (fakeAuth and
	// memory delivery claims, exactly like the RT5 legs).
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	pool := livePool(t, dsn)
	if _, err := MigrateUp(ctx, pool); err != nil {
		t.Fatalf("river migrate: %v", err)
	}
	if _, err := durable.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("durable migrate: %v", err)
	}
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kernel open: %v", err)
	}
	t.Cleanup(ks.Close)
	if err := ks.Migrate(ctx); err != nil {
		t.Fatalf("kernel migrate: %v", err)
	}
	pgs, err := durable.NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := durable.NewRuntime(durable.Config{
		Store: pgs, Claims: ks.Idempotency(), Audit: ks.Sink(),
		Receipts: ks.Receipts(), ClaimTTL: 30 * time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	def, err := durable.Define("k", "v1", 5, durable.Step{Name: "s",
		Run: func(durable.StepCtx) (durable.StepOut, error) {
			return durable.StepOut{Result: []byte("r")}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Register(def); err != nil {
		t.Fatal(err)
	}
	workers := riverqueue.NewWorkers()
	riverqueue.AddWorker(workers, &ResumeWorker{Runtime: rt})
	r, err := NewRunner(pool, Config{
		Queues:   map[string]riverqueue.QueueConfig{"live-durable": {MaxWorkers: 2}},
		Workers:  workers,
		Auth:     fakeAuth{},
		Claims:   idempotency.NewMemory(),
		LeaseTTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	runCtx, stop := context.WithCancel(context.Background())
	defer stop()
	runErr := make(chan error, 1)
	go func() { runErr <- r.Start(runCtx) }()
	waitDone := func(id string) durable.Workflow {
		t.Helper()
		deadline := time.Now().Add(60 * time.Second)
		for {
			w, err := pgs.GetWorkflow(ctx, "live-tenant", id)
			if err != nil {
				stop()
				t.Fatalf("get %s: %v", id, err)
			}
			if w.Status == durable.StatusCompleted {
				return w
			}
			if time.Now().After(deadline) {
				stop()
				t.Fatalf("%s never completed: %+v", id, w)
			}
			time.Sleep(time.Second)
		}
	}
	// Leg 1: direct resume via real River delivery.
	if err := rt.Create(ctx, "live-tenant", "k", "live-e2e", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := Enqueue(ctx, r.Client(), fakeAuth{}, "live-tenant",
		&ResumeArgs{WorkflowID: "live-e2e"}, &riverqueue.InsertOpts{Queue: "live-durable"}); err != nil {
		t.Fatalf("enqueue resume: %v", err)
	}
	waitDone("live-e2e")
	// Leg 2: timer park → direct sweep (real enqueue) → worker completes.
	tdef, err := durable.Define("kt", "v1", 5, durable.Step{Name: "wait",
		Run: func(durable.StepCtx) (durable.StepOut, error) {
			return durable.StepOut{Park: &durable.Park{TimerAt: time.Now().Add(2 * time.Second)}}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Register(tdef); err != nil {
		t.Fatal(err)
	}
	if err := rt.Create(ctx, "live-tenant", "kt", "live-e2e-sweep", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := rt.Resume(ctx, "live-tenant", "live-e2e-sweep"); err != nil {
		t.Fatalf("park turn: %v", err)
	}
	// Outlast the park turn's 30s durable claim (plus clock-skew margin)
	// so the wake turn adopts on its first attempt. Without this the
	// wake attempt Busy-snoozes and the middleware lease then snoozes
	// AGAIN — the stacked backoffs (~65s observed) outrun the 60s poll.
	// Production sizing must cover stacked snoozes (see rtd5 log).
	time.Sleep(35 * time.Second)
	sweep := &SweepWorker{Runtime: rt, EnqueueResume: func(ctx context.Context, tenant, id string) error {
		_, err := Enqueue(ctx, r.Client(), fakeAuth{}, tenant,
			&ResumeArgs{WorkflowID: id}, &riverqueue.InsertOpts{Queue: "live-durable"})
		return err
	}, DriverLive: LiveDriverFor(pool)}
	fenced := context.WithValue(ctx, tenantCtxKey{}, "live-tenant")
	if err := sweep.Work(fenced, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("live-tenant", 10)}); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	waitDone("live-e2e-sweep")
	// Leg 3 (F2): stuck RUNNING workflow with no driver job → the sweep
	// detects it via the REAL driver check and redrives to completion.
	failS2Once := true
	sdef, err := durable.Define("ks", "v1", 5,
		durable.Step{Name: "s1", Run: func(durable.StepCtx) (durable.StepOut, error) {
			return durable.StepOut{Result: []byte("r1")}, nil
		}},
		durable.Step{Name: "s2", Run: func(durable.StepCtx) (durable.StepOut, error) {
			if failS2Once {
				failS2Once = false
				return durable.StepOut{}, errors.New("boom")
			}
			return durable.StepOut{Result: []byte("r2")}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Register(sdef); err != nil {
		t.Fatal(err)
	}
	if err := rt.Create(ctx, "live-tenant", "ks", "live-e2e-stuck", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := rt.Resume(ctx, "live-tenant", "live-e2e-stuck"); err == nil {
		t.Fatal("first turn must surface the step error")
	}
	time.Sleep(35 * time.Second) // past the 30s claim lease and 5s stuck cutoff
	rsweep := &SweepWorker{Runtime: rt, EnqueueResume: func(ctx context.Context, tenant, id string) error {
		_, err := Enqueue(ctx, r.Client(), fakeAuth{}, tenant,
			&ResumeArgs{WorkflowID: id}, &riverqueue.InsertOpts{Queue: "live-durable"})
		return err
	}, DriverLive: LiveDriverFor(pool), StuckAfter: 5 * time.Second}
	if err := rsweep.Work(fenced, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("live-tenant", 10)}); err != nil {
		t.Fatalf("recovery sweep: %v", err)
	}
	waitDone("live-e2e-stuck")
	stop()
	select {
	case err := <-runErr:
		if err != nil {
			t.Errorf("start returned: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Error("runner did not stop after ctx cancel")
	}
}
