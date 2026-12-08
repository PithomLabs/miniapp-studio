package river

// Hermetic glue tests (RTD2): the resume worker drives a REAL durable
// runtime over MemoryStore (the bridge is exercised, not mocked);
// error mapping and sweep fan-out use stubs.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
	"github.com/PithomLabs/miniapp-studio/t1/durable"
	"github.com/jackc/pgx/v5"
	riverqueue "github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

func fencedCtx(tenant string) context.Context {
	return context.WithValue(context.Background(), tenantCtxKey{}, tenant)
}

func testRuntime(t *testing.T) (*durable.Runtime, *durable.MemoryStore) {
	t.Helper()
	store := durable.NewMemoryStore()
	rt, err := durable.NewRuntime(durable.Config{
		Store: store, Claims: idempotency.NewMemory(),
		Audit: &audit.Memory{}, Receipts: receipts.NewMemory(),
		ClaimTTL:      time.Minute,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return rt, store
}

func TestResumeWorker_RunsTurn(t *testing.T) {
	ctx := fencedCtx("t")
	rt, store := testRuntime(t)
	d, err := durable.Define("k", "v1", 5, durable.Step{Name: "s",
		Run: func(durable.StepCtx) (durable.StepOut, error) {
			return durable.StepOut{Result: []byte("done")}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Register(d); err != nil {
		t.Fatal(err)
	}
	if err := rt.Create(ctx, "t", "k", "w1", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	w := &ResumeWorker{Runtime: rt}
	job := &riverqueue.Job[ResumeArgs]{Args: ResumeArgs{WorkflowID: "w1"}}
	job.Args.SetTenantID("t")
	if err := w.Work(ctx, job); err != nil {
		t.Fatalf("resume work: %v", err)
	}
	got, _ := store.GetWorkflow(ctx, "t", "w1")
	if got.Status != durable.StatusCompleted {
		t.Fatalf("worker must drive the turn: %+v", got)
	}
}

type stubRuntime struct {
	resume func(ctx context.Context, tenant, id string) error
	due    func(ctx context.Context, now time.Time, limit int) ([]durable.Workflow, error)
	stuck  func(ctx context.Context, olderThan time.Time, limit int) ([]durable.Workflow, error)
}

func (s stubRuntime) Resume(ctx context.Context, tenant, id string) error {
	return s.resume(ctx, tenant, id)
}

func (s stubRuntime) DueWakeups(ctx context.Context, now time.Time, limit int) ([]durable.Workflow, error) {
	return s.due(ctx, now, limit)
}

func (s stubRuntime) StuckWorkflows(ctx context.Context, olderThan time.Time, limit int) ([]durable.Workflow, error) {
	return s.stuck(ctx, olderThan, limit)
}

func TestResumeWorker_ErrorMapping(t *testing.T) {
	ctx := fencedCtx("t")
	mkjob := func() *riverqueue.Job[ResumeArgs] {
		job := &riverqueue.Job[ResumeArgs]{Args: ResumeArgs{WorkflowID: "w"}}
		job.Args.SetTenantID("t")
		return job
	}
	// Busy → snooze with the runtime's own backoff.
	w := &ResumeWorker{Runtime: stubRuntime{resume: func(ctx context.Context, tenant, id string) error {
		return &durable.BusyError{RetryAfter: 42 * time.Second}
	}}}
	err := w.Work(ctx, mkjob())
	var snooze *rivertype.JobSnoozeError
	if !errors.As(err, &snooze) || snooze.Duration != 42*time.Second {
		t.Errorf("busy must snooze 42s, got %#v", err)
	}
	// Unknown workflow → cancel (rows never appear later).
	w = &ResumeWorker{Runtime: stubRuntime{resume: func(ctx context.Context, tenant, id string) error {
		return durable.ErrNotFound
	}}}
	err = w.Work(ctx, mkjob())
	var cancel *rivertype.JobCancelError
	if !errors.As(err, &cancel) {
		t.Errorf("unknown workflow must cancel, got %#v", err)
	}
	// Step/infra error → raw (River retries).
	boom := errors.New("boom")
	w = &ResumeWorker{Runtime: stubRuntime{resume: func(ctx context.Context, tenant, id string) error {
		return boom
	}}}
	if err := w.Work(ctx, mkjob()); !errors.Is(err, boom) {
		t.Errorf("step error must pass through raw, got %#v", err)
	}
	if err := w.Work(ctx, mkjob()); errors.As(err, &snooze) || errors.As(err, &cancel) {
		t.Errorf("raw error must be neither snooze nor cancel: %#v", err)
	}
}

func TestResumeWorker_RequiresFencing(t *testing.T) {
	w := &ResumeWorker{Runtime: stubRuntime{resume: func(ctx context.Context, tenant, id string) error {
		return nil
	}}}
	job := &riverqueue.Job[ResumeArgs]{Args: ResumeArgs{WorkflowID: "w"}}
	if err := w.Work(context.Background(), job); err == nil || !strings.Contains(err.Error(), "fenced") {
		t.Errorf("unfenced work must fail closed, got %v", err)
	}
}

func TestWorker_MisconfigurationCancels(t *testing.T) {
	// Permanent preconditions fail JobCancel (retry can never fix a
	// missing dependency or an unfenced context); only transient
	// errors retry. One table covers both workers.
	ctx := fencedCtx("t")
	rjob := &riverqueue.Job[ResumeArgs]{Args: ResumeArgs{WorkflowID: "w"}}
	sjob := &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}
	noopEnqueue := func(ctx context.Context, tenant, id string) error { return nil }
	noopDriver := func(ctx context.Context, tenant, id string) (bool, error) { return true, nil }
	cases := []struct {
		name string
		work func() error
	}{
		{"resume-nil-runtime", func() error {
			return (&ResumeWorker{}).Work(ctx, rjob)
		}},
		{"resume-unfenced", func() error {
			return (&ResumeWorker{Runtime: stubRuntime{}}).Work(context.Background(), rjob)
		}},
		{"sweep-nil-runtime", func() error {
			return (&SweepWorker{EnqueueResume: noopEnqueue, DriverLive: noopDriver}).Work(ctx, sjob)
		}},
		{"sweep-nil-enqueue", func() error {
			return (&SweepWorker{Runtime: stubRuntime{}, DriverLive: noopDriver}).Work(ctx, sjob)
		}},
		{"sweep-nil-driverlive", func() error {
			return (&SweepWorker{Runtime: stubRuntime{}, EnqueueResume: noopEnqueue}).Work(ctx, sjob)
		}},
		{"sweep-unfenced", func() error {
			w := &SweepWorker{Runtime: stubRuntime{}, EnqueueResume: noopEnqueue, DriverLive: noopDriver}
			return w.Work(context.Background(), sjob)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cancel *rivertype.JobCancelError
			if err := tc.work(); !errors.As(err, &cancel) {
				t.Errorf("misconfiguration must cancel, got %#v", err)
			}
		})
	}
}

func TestResumeWorker_BlankIDCancels(t *testing.T) {
	ctx := fencedCtx("t")
	called := false
	w := &ResumeWorker{Runtime: stubRuntime{resume: func(ctx context.Context, tenant, id string) error {
		called = true
		return nil
	}}}
	job := &riverqueue.Job[ResumeArgs]{}
	if err := w.Work(ctx, job); err == nil {
		t.Fatal("blank workflow id must cancel")
	} else {
		var cancel *rivertype.JobCancelError
		if !errors.As(err, &cancel) {
			t.Errorf("blank id must cancel, got %#v", err)
		}
	}
	if called {
		t.Error("blank id must never reach the runtime")
	}
}

func TestSweepWorker_FansOutPerRowTenant(t *testing.T) {
	ctx := fencedCtx("host")
	var got []string
	var gotLimit int
	rt := stubRuntime{due: func(ctx context.Context, now time.Time, limit int) ([]durable.Workflow, error) {
		gotLimit = limit
		return []durable.Workflow{
			{ID: "w1", Tenant: "t1"},
			{ID: "w2", Tenant: "t2"},
		}, nil
	},
		stuck: func(ctx context.Context, olderThan time.Time, limit int) ([]durable.Workflow, error) {
			return nil, nil
		}}
	w := &SweepWorker{Runtime: rt, EnqueueResume: func(ctx context.Context, tenant, id string) error {
		got = append(got, tenant+"/"+id)
		return nil
	}, DriverLive: func(ctx context.Context, tenant, id string) (bool, error) { return true, nil }}
	job := &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 50)}
	if err := w.Work(ctx, job); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if gotLimit != 50 {
		t.Errorf("limit must pass through, got %d", gotLimit)
	}
	if len(got) != 2 || got[0] != "t1/w1" || got[1] != "t2/w2" {
		t.Errorf("resumes must fan out under ROW tenants, got %v", got)
	}
}

func TestSweepWorker_ClampsLimit(t *testing.T) {
	ctx := fencedCtx("host")
	var gotLimit int
	rt := stubRuntime{due: func(ctx context.Context, now time.Time, limit int) ([]durable.Workflow, error) {
		gotLimit = limit
		return nil, nil
	},
		stuck: func(ctx context.Context, olderThan time.Time, limit int) ([]durable.Workflow, error) {
			return nil, nil
		}}
	w := &SweepWorker{Runtime: rt, EnqueueResume: func(ctx context.Context, tenant, id string) error {
		return nil
	}, DriverLive: func(ctx context.Context, tenant, id string) (bool, error) { return true, nil }}
	_ = w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 0)})
	if gotLimit != DefaultSweepLimit {
		t.Errorf("zero limit must default to %d, got %d", DefaultSweepLimit, gotLimit)
	}
	_ = w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 999999)})
	if gotLimit != MaxSweepLimit {
		t.Errorf("huge limit must clamp to %d, got %d", MaxSweepLimit, gotLimit)
	}
}

func TestSweepWorker_EnqueueErrorAborts(t *testing.T) {
	ctx := fencedCtx("host")
	rt := stubRuntime{due: func(ctx context.Context, now time.Time, limit int) ([]durable.Workflow, error) {
		return []durable.Workflow{{ID: "w1", Tenant: "t1"}, {ID: "w2", Tenant: "t2"}}, nil
	},
		stuck: func(ctx context.Context, olderThan time.Time, limit int) ([]durable.Workflow, error) {
			return nil, nil
		}}
	calls := 0
	w := &SweepWorker{Runtime: rt, EnqueueResume: func(ctx context.Context, tenant, id string) error {
		calls++
		if id == "w2" {
			return errors.New("queue full")
		}
		return nil
	}, DriverLive: func(ctx context.Context, tenant, id string) (bool, error) { return true, nil }}
	err := w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)})
	if err == nil || !strings.Contains(err.Error(), "t2/w2") {
		t.Errorf("sweep must abort naming the failed row, got %v", err)
	}
	if calls != 2 {
		t.Errorf("sweep must stop at first failure, made %d calls", calls)
	}
}

func TestSweepArgsFor_StampsHostTenant(t *testing.T) {
	args := SweepArgsFor("host", 25)
	if args.TenantID != "host" || args.Limit != 25 {
		t.Errorf("stamp mismatch: %+v", args)
	}
	if args.Kind() != "durable-sweep" {
		t.Errorf("kind: %q", args.Kind())
	}
	if (ResumeArgs{}).Kind() != "durable-resume" {
		t.Errorf("resume kind: %q", (ResumeArgs{}).Kind())
	}
}

func TestSweepPeriodic_Validates(t *testing.T) {
	if _, err := SweepPeriodic(0, "host", 10, nil); err == nil {
		t.Error("zero interval must fail")
	}
	if _, err := SweepPeriodic(time.Minute, "  ", 10, nil); err == nil {
		t.Error("blank host tenant must fail")
	}
	pj, err := SweepPeriodic(time.Minute, "host", 10, nil)
	if err != nil || pj == nil {
		t.Errorf("valid sweep must build: %v", err)
	}
}

func TestNeedsDriver_Matrix(t *testing.T) {
	// F2: every River job state maps to redrive-or-skip. Missing rows
	// and dead states redrive; live-or-coming states skip.
	for _, tc := range []struct {
		name  string
		found bool
		state rivertype.JobState
		want  bool
	}{
		{"missing", false, "", true},
		{"available", true, rivertype.JobStateAvailable, false},
		{"pending", true, rivertype.JobStatePending, false},
		{"running", true, rivertype.JobStateRunning, false},
		{"retryable", true, rivertype.JobStateRetryable, false},
		{"scheduled", true, rivertype.JobStateScheduled, false},
		{"discarded", true, rivertype.JobStateDiscarded, true},
		{"cancelled", true, rivertype.JobStateCancelled, true},
		{"completed", true, rivertype.JobStateCompleted, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsDriver(tc.found, tc.state); got != tc.want {
				t.Errorf("needsDriver(%v, %q) = %v, want %v", tc.found, tc.state, got, tc.want)
			}
		})
	}
}

type fakeJobRow struct {
	state string
	err   error
}

func (r fakeJobRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*(dest[0].(*string)) = r.state
	return nil
}

type fakeJobQuerier struct {
	row  pgx.Row
	sql  string
	args []any
}

func (q *fakeJobQuerier) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	q.sql, q.args = sql, args
	return q.row
}

func TestRiverJobStateFor_MapsRows(t *testing.T) {
	ctx := context.Background()
	// Found row maps to its state; query is scoped to kind + tenant + id.
	fq := &fakeJobQuerier{row: fakeJobRow{state: string(rivertype.JobStateDiscarded)}}
	state, found, err := riverJobStateFor(ctx, fq, "t1", "w9")
	if err != nil || !found || state != rivertype.JobStateDiscarded {
		t.Fatalf("found row must map: %v %v %v", state, found, err)
	}
	for _, want := range []string{"river_job", "durable-resume", "tenant_id", "workflow_id"} {
		if !strings.Contains(fq.sql, want) {
			t.Errorf("query must scope %q: %s", want, fq.sql)
		}
	}
	if len(fq.args) != 2 || fq.args[0] != "t1" || fq.args[1] != "w9" {
		t.Errorf("tenant+id must bind as args, got %v", fq.args)
	}
	// No rows → not found, no error.
	fq2 := &fakeJobQuerier{row: fakeJobRow{err: pgx.ErrNoRows}}
	_, found, err = riverJobStateFor(ctx, fq2, "t1", "w9")
	if err != nil || found {
		t.Errorf("missing row must report not-found: %v %v", found, err)
	}
	// Transport errors surface (sweep fails the pass, retries later).
	fq3 := &fakeJobQuerier{row: fakeJobRow{err: errors.New("conn reset")}}
	if _, _, err := riverJobStateFor(ctx, fq3, "t1", "w9"); err == nil {
		t.Error("query errors must surface")
	}
}

func sweepStubRT(due, stuck []durable.Workflow) stubRuntime {
	return stubRuntime{
		due: func(ctx context.Context, now time.Time, limit int) ([]durable.Workflow, error) {
			return due, nil
		},
		stuck: func(ctx context.Context, olderThan time.Time, limit int) ([]durable.Workflow, error) {
			return stuck, nil
		},
	}
}

func TestSweepWorker_RedrivesDriverlessStuck(t *testing.T) {
	ctx := fencedCtx("host")
	var got []string
	rt := sweepStubRT(nil, []durable.Workflow{{ID: "w8", Tenant: "t8"}})
	w := &SweepWorker{Runtime: rt,
		EnqueueResume: func(ctx context.Context, tenant, id string) error {
			got = append(got, tenant+"/"+id)
			return nil
		},
		DriverLive: func(ctx context.Context, tenant, id string) (bool, error) { return false, nil },
	}
	if err := w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if len(got) != 1 || got[0] != "t8/w8" {
		t.Fatalf("driverless stuck workflow must redrive under row tenant, got %v", got)
	}
}

func TestSweepWorker_SkipsDrivenStuck(t *testing.T) {
	ctx := fencedCtx("host")
	calls := 0
	rt := sweepStubRT(nil, []durable.Workflow{{ID: "w8", Tenant: "t8"}})
	w := &SweepWorker{Runtime: rt,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { calls++; return nil },
		DriverLive:    func(ctx context.Context, tenant, id string) (bool, error) { return true, nil },
	}
	if err := w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if calls != 0 {
		t.Errorf("driven workflow must not redrive (calls=%d)", calls)
	}
}

func TestSweepWorker_DriverCheckErrorAborts(t *testing.T) {
	ctx := fencedCtx("host")
	rt := sweepStubRT(nil, []durable.Workflow{{ID: "w8", Tenant: "t8"}})
	w := &SweepWorker{Runtime: rt,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
		DriverLive:    func(ctx context.Context, tenant, id string) (bool, error) { return false, errors.New("river down") },
	}
	err := w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)})
	if err == nil || !strings.Contains(err.Error(), "t8/w8") {
		t.Errorf("driver-check failure must abort naming the row, got %v", err)
	}
}

func TestSweepWorker_RequiresDriverLive(t *testing.T) {
	ctx := fencedCtx("host")
	rt := sweepStubRT(nil, nil)
	w := &SweepWorker{Runtime: rt,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	}
	if err := w.Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}); err == nil {
		t.Fatal("missing DriverLive must fail closed (stuck pass cannot run blind)")
	}
}

func TestSweepWorker_CrashRetryRedrivesOnce(t *testing.T) {
	// Crash between detecting a stuck workflow and enqueueing its
	// replacement: the next sweep re-detects (still no driver) and the
	// replacement lands exactly once per sweep attempt pair.
	ctx := fencedCtx("host")
	rt := sweepStubRT(nil, []durable.Workflow{{ID: "w8", Tenant: "t8"}})
	calls := 0
	mk := func() *SweepWorker {
		return &SweepWorker{Runtime: rt,
			EnqueueResume: func(ctx context.Context, tenant, id string) error {
				calls++
				if calls == 1 {
					return errors.New("crash: killed mid-enqueue")
				}
				return nil
			},
			DriverLive: func(ctx context.Context, tenant, id string) (bool, error) { return false, nil },
		}
	}
	if err := mk().Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}); err == nil {
		t.Fatal("crashed sweep must surface the error")
	}
	if err := mk().Work(ctx, &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}); err != nil {
		t.Fatalf("retry sweep: %v", err)
	}
	if calls != 2 {
		t.Fatalf("exactly one failed + one successful enqueue, got %d calls", calls)
	}
}

func TestSweepWorker_ConcurrentSweepsSingleExecution(t *testing.T) {
	// Two sweeps racing over one stuck workflow: both may enqueue (the
	// duplicate is tolerated by contract), but driving both resumes
	// executes the step exactly once (fencing) and completes. Real
	// runtime over a shared fake clock — the full redrive loop.
	ctx := fencedCtx("host")
	now := time.Now()
	clock := func() time.Time { return now }
	advance := func(d time.Duration) { now = now.Add(d) }
	store := durable.NewMemoryStoreWithClock(clock)
	rt, err := durable.NewRuntime(durable.Config{
		Store: store, Claims: idempotency.NewMemoryWithClock(clock),
		Audit: &audit.Memory{}, Receipts: receipts.NewMemory(),
		ClaimTTL: time.Minute, Clock: clock,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	var s2runs int
	failS2Once := true
	d, err := durable.Define("k", "v1", 5,
		durable.Step{Name: "s1", Run: func(durable.StepCtx) (durable.StepOut, error) {
			return durable.StepOut{Result: []byte("r1")}, nil
		}},
		durable.Step{Name: "s2", Run: func(durable.StepCtx) (durable.StepOut, error) {
			s2runs++
			if failS2Once {
				failS2Once = false
				return durable.StepOut{}, errors.New("boom")
			}
			return durable.StepOut{Result: []byte("r2")}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	_ = rt.Register(d)
	_ = rt.Create(ctx, "t", "k", "wrace", []byte(`{}`))
	if err := rt.Resume(ctx, "t", "wrace"); err == nil {
		t.Fatal("first turn must surface the step error")
	}
	advance(time.Hour) // past TTL and stuck cutoff
	var mu sync.Mutex
	var got []string
	mkSweep := func() *SweepWorker {
		return &SweepWorker{Runtime: rt,
			EnqueueResume: func(ctx context.Context, tenant, id string) error {
				mu.Lock()
				got = append(got, tenant+"/"+id)
				mu.Unlock()
				return nil
			},
			DriverLive: func(ctx context.Context, tenant, id string) (bool, error) { return false, nil },
			StuckAfter: time.Minute,
			Now:        clock,
		}
	}
	job := &riverqueue.Job[SweepArgs]{Args: SweepArgsFor("host", 10)}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = mkSweep().Work(ctx, job)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("sweep %d: %v", i, err)
		}
	}
	// Wait synchronizes the appends; plain reads below are race-safe.
	if len(got) != 2 || got[0] != "t/wrace" || got[1] != "t/wrace" {
		t.Fatalf("both sweeps must enqueue (dup tolerated), got %v", got)
	}
	for _, id := range []string{"wrace", "wrace"} {
		if err := rt.Resume(ctx, "t", id); err != nil {
			t.Fatalf("redrive resume: %v", err)
		}
	}
	if s2runs != 2 {
		t.Errorf("s2 must run once for the failure + once for the redrive, ran %d", s2runs)
	}
	w, _ := store.GetWorkflow(ctx, "t", "wrace")
	if w.Status != durable.StatusCompleted {
		t.Errorf("must complete: %+v", w)
	}
}
