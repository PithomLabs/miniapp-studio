package execb

// AP1-C Batch conformance: source contract (§12), tenant-bound
// resolution, per-item SG-1 re-entry (§7), cursor ownership
// (§12.3), §20.6 matrix, no-second-engine gate, §20.7(C) hold.
// DB legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

type batchIn struct {
	Month string `json:"month"`
}

type batchQ struct {
	Month string `json:"month"`
}

type batchRec struct {
	Name string `json:"name"`
}

// batchConnRef is the test source connection ref.
type batchConnRef struct{ name string }

func (r batchConnRef) Name() string { return r.name }
func (r batchConnRef) Declaration() sdk.SourceConnectionDeclaration {
	return sdk.SourceConnectionDeclaration{Name: r.name, Scopes: []string{"read"}}
}

// snapSource is the test snapshot source: fixed records per query
// key, paged deterministically (stable-snapshot by construction —
// the same key replays the same ordered identities). Every Read
// resolves the declared connection (tenant-binding path runs).
type snapSource struct {
	decl     sdk.SourceDeclaration
	conn     batchConnRef
	mu       sync.Mutex
	data     map[string][]batchRec
	ids      map[string][]string // explicit IDs per query (dup tests)
	pageSize int
	reads    atomic.Int32
}

func newSnapSource(data map[string][]batchRec, pageSize int) *snapSource {
	conn := batchConnRef{name: "warehouse"}
	return &snapSource{
		decl: sdk.SourceDeclaration{Name: "test.warehouse", Schema: "wh.v1",
			Connections:       []sdk.SourceConnectionRef{conn},
			RecordIdentity:    "wh.stable-id",
			CursorFormat:      "wh.cur.v1",
			SnapshotSemantics: "immutable monthly export keyed by batch month"},
		conn:     conn,
		data:     data,
		pageSize: pageSize,
	}
}

func (s *snapSource) Name() string                       { return s.decl.Name }
func (s *snapSource) Declaration() sdk.SourceDeclaration { return s.decl }

func (s *snapSource) Read(ctx any, sc sdk.SourceContext, q batchQ, cur sdk.Cursor) (sdk.Page[batchRec], error) {
	s.reads.Add(1)
	if _, err := sc.Connection(s.conn); err != nil {
		return sdk.Page[batchRec]{}, err
	}
	if sc.BatchLogicalKey() == "" {
		return sdk.Page[batchRec]{}, fmt.Errorf("snap: empty batch key")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.data[q.Month]
	off := 0
	if len(cur) > 0 {
		off = int(binary.BigEndian.Uint32(cur))
	}
	if off > len(all) {
		return sdk.Page[batchRec]{}, fmt.Errorf("snap: cursor past end")
	}
	end := off + s.pageSize
	if end > len(all) {
		end = len(all)
	}
	var out []sdk.Record[batchRec]
	for i, r := range all[off:end] {
		id := fmt.Sprintf("rec-%d", off+i)
		if explicit := s.ids[q.Month]; explicit != nil && off+i < len(explicit) {
			id = explicit[off+i]
		}
		out = append(out, sdk.Record[batchRec]{ID: id, Value: r})
	}
	var next sdk.Cursor
	if end < len(all) {
		next = make(sdk.Cursor, 4)
		binary.BigEndian.PutUint32(next, uint32(end))
	}
	return sdk.Page[batchRec]{Records: out, Next: next, Done: end >= len(all)}, nil
}

// batchWorld extends the B1 world with a Batch binding + worker.
type batchWorld struct {
	*b1World
	bworker  *BatchWorker
	stores   *minirun.Stores
	source   *snapSource
	bref     sdk.AsyncOperationRef[batchIn]
	runs     *sync.Map // record ID → attempt count
	failOnce sync.Map  // record ID → fail transiently once
	bizFail  sync.Map  // record ID → BusinessError always
	sawTen   sync.Map  // tenants the conn factory resolved
}

func newBatchWorld(t *testing.T, data map[string][]batchRec, pageSize int) *batchWorld {
	t.Helper()
	w := newB1World(t)
	if err := grantFx(t, w); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	dsn := w.pool.Config().ConnString()
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kpgstore: %v", err)
	}
	t.Cleanup(func() { ks.Close() })
	if err := ks.Migrate(ctx); err != nil {
		t.Fatalf("kernel migrate: %v", err)
	}
	grants, err := fx.NewGrantStore(w.pool)
	if err != nil {
		t.Fatal(err)
	}
	stores := &minirun.Stores{Idempotency: ks.Idempotency(), Journal: ks.Journal(),
		Receipts: ks.Receipts(), Audit: ks.Sink(), Cursors: ks.Cursors(),
		Authz: grants, Atomic: ks, Lifecycle: ks}
	bw := &batchWorld{b1World: w, stores: stores, runs: &sync.Map{}}

	app := w.app
	src := newSnapSource(data, pageSize)
	bw.source = src
	ref := sdk.Batch[batchIn](app, "t.reconcile",
		sdk.Spec[batchIn]{Permission: "t.reconcile",
			LogicalKey: func(in batchIn) string { return "rec:" + in.Month }, Version: 1},
		src,
		func(ctx sdk.Item, r sdk.Record[batchRec]) error { return nil })
	bw.bref = ref
	// Factory records every tenant it resolves (isolation proof).
	// Origin is the loopback stub: fx refuses non-TLS remote
	// origins (TLS policy working as designed), and the snapshot
	// source resolves-but-never-calls (tenant data rides the
	// snapshot, not the wire, in this double).
	if err := BindSourceConn(w.host, "warehouse", func(tenant string) (*fx.Conn, error) {
		bw.sawTen.Store(tenant, true)
		hc := &http.Client{Timeout: 5 * time.Second}
		return fx.NewConn(hc, w.srv.URL, 1<<20)
	}); err != nil {
		t.Fatal(err)
	}
	bconn, err := fx.NewConn(&http.Client{Timeout: 5 * time.Second}, w.srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := BindCapability(w.host, batchMailerCap{}, sdk.CapabilityDeclaration{
		Name: "test.batchmailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "mailer", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, bconn); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `TRUNCATE kernel_cursors`); err != nil {
		t.Fatalf("truncate cursors: %v", err)
	}
	if err := BindBatch(w.host, app, BatchBinding[batchIn, batchQ, batchRec]{Ref: ref,
		Spec: sdk.Spec[batchIn]{Permission: "t.reconcile",
			LogicalKey: func(in batchIn) string { return "rec:" + in.Month },
			Uses:       []sdk.CapabilityRef{{ID: "test.batchmailer"}}, Version: 1},
		Source:  src,
		QueryOf: func(in batchIn) batchQ { return batchQ{Month: in.Month} },
		Handler: bw.itemHandler}); err != nil {
		t.Fatal(err)
	}
	worker, err := NewBatchWorker(w.host, w.pool, stores)
	if err != nil {
		t.Fatal(err)
	}
	bw.bworker = worker
	// Executor side (Start-kind routing): the insert client must
	// carry miniapp.batch in its worker bundle (River validates
	// inserts against it — same rule as the Job path).
	bworkers := river.NewWorkers()
	river.AddWorker(bworkers, w.worker)
	river.AddWorker(bworkers, worker)
	bclient, err := river.NewClient(riverpgxv5.New(w.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 2}},
		Workers: bworkers,
	})
	if err != nil {
		t.Fatal(err)
	}
	texec, err := execa.New(execa.Config{Pool: w.pool, Pol: policy.Default(), App: app,
		Auth: grants, River: bclient})
	if err != nil {
		t.Fatal(err)
	}
	w.exec = texec
	if err := execa.BindBatch(w.exec, ref, sdk.Spec[batchIn]{Permission: "t.reconcile",
		LogicalKey: func(in batchIn) string { return "rec:" + in.Month }, Version: 1}); err != nil {
		t.Fatal(err)
	}
	// Effect authorization for the batch principal (matches B1's
	// followup grant shape: subject runs, object names the op).
	if err := grants.Grant(ctx, "ten1", "u1", "op:t.reconcile", "t.reconcile"); err != nil {
		t.Fatal(err)
	}
	return bw
}

func (bw *batchWorld) itemHandler(item sdk.Item, rec sdk.Record[batchRec]) error {
	if sdk.TenantOf(item) != "ten1" || sdk.PrincipalOf(item) == "" {
		return fmt.Errorf("batch item identity lost: %q/%q", sdk.TenantOf(item), sdk.PrincipalOf(item))
	}
	n, _ := bw.runs.LoadOrStore(rec.ID, &atomic.Int32{})
	n.(*atomic.Int32).Add(1)
	if v, ok := bw.bizFail.Load(rec.ID); ok && v.(bool) {
		return &sdk.BusinessError{Err: fmt.Errorf("bad record %s", rec.ID)}
	}
	if v, ok := bw.failOnce.Load(rec.ID); ok && v.(bool) {
		bw.failOnce.Store(rec.ID, false)
		return fmt.Errorf("transient blip on %s", rec.ID)
	}
	if _, err := sdk.LoadAs(item, "profile",
		func(r sdk.LoadReader) (string, error) { return "p-" + rec.ID, nil }); err != nil {
		return err
	}
	_, err := sdk.Effect(item, "notify", sdk.CapabilityRef{ID: "test.batchmailer"}, rec.Value)
	return err
}

func (bw *batchWorld) attempts(id string) int32 {
	if n, ok := bw.runs.Load(id); ok {
		return n.(*atomic.Int32).Load()
	}
	return 0
}

// batchMailerCap is the batch-shaped mailer (Req=batchRec — the
// Job-shaped test.mailer takes followupIn and would type-mismatch).
type batchMailerCap struct{}

func (batchMailerCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "test.batchmailer"} }
func (batchMailerCap) Call(ctx any, conn sdk.Connection, req batchRec, id sdk.EffectID) (batchSent, error) {
	body, _ := json.Marshal(map[string]string{"name": req.Name, "effect": string(id)})
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "POST", Path: "send", Body: body})
	if err != nil {
		return batchSent{}, err
	}
	if resp.StatusCode >= 300 {
		return batchSent{}, &fx.RetryableError{Err: fmt.Errorf("provider busy")}
	}
	return batchSent{Sent: true}, nil
}
func (batchMailerCap) Reconcile(ctx any, conn sdk.Connection, req batchRec, id sdk.EffectID) (batchSent, sdk.Outcome, error) {
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "status", Query: map[string]string{"effect": string(id)}})
	if err != nil {
		return batchSent{}, sdk.OutcomeUnknown, err
	}
	if strings.Contains(string(resp.Body), `"sent":true`) {
		return batchSent{Sent: true}, sdk.OutcomeApplied, nil
	}
	return batchSent{}, sdk.OutcomeUnknown, nil
}
func (batchMailerCap) Classify(err error) sdk.Outcome {
	var re *fx.RetryableError
	if errors.As(err, &re) {
		return sdk.OutcomeNotApplied
	}
	return sdk.OutcomeUnknown
}

type batchSent struct {
	Sent bool `json:"sent"`
}

func mkBatchJob(tenant, op, key, fp, input string) *river.Job[execa.BatchArgs] {
	return &river.Job[execa.BatchArgs]{Args: execa.BatchArgs{
		Tenant: tenant, Operation: op, Key: key, Fingerprint: fp, Input: []byte(input),
	}}
}

func putBatchIntake(t *testing.T, pool *pgxpool.Pool, tenant, op, key, fp, by string, version int) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ($1,$2,$3,$4,$5,$6)`, tenant, op, key, fp, by, version); err != nil {
		t.Fatal(err)
	}
}

func TestBatchEndToEnd(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{
		"2026-12": {{Name: "a"}, {Name: "b"}, {Name: "c"}},
	}, 2) // 3 records, 2 pages
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-12", "fp1", "u1", 1)
	if err := bw.bworker.Work(ctx, mkBatchJob("ten1", "t.reconcile", "rec:2026-12", "fp1", `{"month":"2026-12"}`)); err != nil {
		t.Fatalf("work: %v", err)
	}
	for _, id := range []string{"rec-0", "rec-1", "rec-2"} {
		if got := bw.attempts(id); got != 1 {
			t.Fatalf("%s attempts = %d, want 1", id, got)
		}
	}
	if got := bw.hits.Load(); got != 3 {
		t.Fatalf("provider hits = %d, want 3", got)
	}
	// Cursor completed under kernel authority (engine-owned progress).
	cur, err := bw.stores.Cursors.Load(ctx, minirun.CursorKey{Tenant: "ten1", Namespace: "op:t.reconcile", Batch: "rec:2026-12"})
	if err != nil {
		t.Fatalf("cursor load: %v", err)
	}
	if cur.Status != minirun.CursorCompleted || cur.Offset != 3 {
		t.Fatalf("cursor = %+v, want completed@3", cur)
	}
	// Redelivery replays (no re-execution, no new provider hits).
	if err := bw.bworker.Work(ctx, mkBatchJob("ten1", "t.reconcile", "rec:2026-12", "fp1", `{"month":"2026-12"}`)); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if got := bw.hits.Load(); got != 3 {
		t.Fatalf("hits after replay = %d", got)
	}
	// Tenant binding ran exactly once, for the executing tenant.
	if _, ok := bw.sawTen.Load("ten1"); !ok {
		t.Fatal("factory never resolved ten1")
	}
	n := 0
	bw.sawTen.Range(func(_, _ any) bool { n++; return true })
	if n != 1 {
		t.Fatalf("factory resolved %d tenants, want 1", n)
	}
}

func TestBatchStepIDsScoped(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{
		"2026-11": {{Name: "a"}, {Name: "b"}},
	}, 10)
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-11", "fp1", "u1", 1)
	job := mkBatchJob("ten1", "t.reconcile", "rec:2026-11", "fp1", `{"month":"2026-11"}`)
	if err := bw.bworker.Work(ctx, job); err != nil {
		t.Fatalf("work: %v", err)
	}
	var markers int
	_ = bw.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&markers)
	if markers != 2 {
		t.Fatalf("markers = %d, want 2 (one Load site per record)", markers)
	}
	// Stable across redelivery: replay adds no markers.
	if err := bw.bworker.Work(ctx, job); err != nil {
		t.Fatalf("replay: %v", err)
	}
	_ = bw.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&markers)
	if markers != 2 {
		t.Fatalf("markers after replay = %d", markers)
	}
}

func TestBatchResumeParksCursor(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{
		"2026-10": {{Name: "a"}, {Name: "b"}, {Name: "c"}},
	}, 10)
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-10", "fp1", "u1", 1)
	job := mkBatchJob("ten1", "t.reconcile", "rec:2026-10", "fp1", `{"month":"2026-10"}`)
	// Fail rec-1 transiently once: abort parks the cursor past
	// exactly the terminal prefix (rec-0), never past rec-1.
	bw.failOnce.Store("rec-1", true)
	err := bw.bworker.Work(ctx, job)
	if err == nil || !strings.Contains(err.Error(), "aborted") {
		t.Fatalf("first run err = %v, want abort", err)
	}
	cur, err := bw.stores.Cursors.Load(ctx, minirun.CursorKey{Tenant: "ten1", Namespace: "op:t.reconcile", Batch: "rec:2026-10"})
	if err != nil {
		t.Fatalf("cursor load: %v", err)
	}
	if cur.Offset != 1 || cur.Status != minirun.CursorAborted {
		t.Fatalf("cursor = %+v, want aborted@1", cur)
	}
	// Immediate resume conflicts (the aborted item's K6 claim is
	// still live — leases pace redrives by kernel design, never
	// bypassed). Past lease expiry the redrive adopts and resume
	// completes WITHOUT reprocessing rec-0.
	if err := bw.bworker.Work(ctx, job); err == nil ||
		!strings.Contains(err.Error(), "held by another driver") {
		t.Fatalf("immediate resume err = %v, want driver conflict", err)
	}
	time.Sleep(fx.DefaultLeaseTTL + time.Second)
	if err := bw.bworker.Work(ctx, job); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if got := bw.attempts("rec-0"); got != 1 {
		t.Fatalf("rec-0 attempts = %d, want 1 (no reprocessing)", got)
	}
	if got := bw.attempts("rec-1"); got != 2 {
		t.Fatalf("rec-1 attempts = %d, want 2 (blip + retry)", got)
	}
	cur, err = bw.stores.Cursors.Load(ctx, minirun.CursorKey{Tenant: "ten1", Namespace: "op:t.reconcile", Batch: "rec:2026-10"})
	if err != nil || cur.Status != minirun.CursorCompleted || cur.Offset != 3 {
		t.Fatalf("cursor = %+v (%v), want completed@3", cur, err)
	}
}

func TestBatchDigestChangedRefuses(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{
		"2026-09": {{Name: "a"}, {Name: "b"}},
	}, 10)
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-09", "fp1", "u1", 1)
	job := mkBatchJob("ten1", "t.reconcile", "rec:2026-09", "fp1", `{"month":"2026-09"}`)
	if err := bw.bworker.Work(ctx, job); err != nil {
		t.Fatalf("work: %v", err)
	}
	// Source shifts under the pinned run (record added) → resume
	// refuses: TRIPWIRED terminal (a kernel rewording remaps to
	// transient and fails this assertion loudly).
	bw.source.mu.Lock()
	bw.source.data["2026-09"] = []batchRec{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	bw.source.mu.Unlock()
	err := bw.bworker.Work(ctx, job)
	var ce *rivertype.JobCancelError
	if !errors.As(err, &ce) {
		t.Fatalf("shifted err = %T (%v), want JobCancel", err, err)
	}
}

func TestBatchDuplicateIDs(t *testing.T) {
	ctx := context.Background()
	// Identical duplicate (same ID, same content): harmless —
	// kept once, single outcome.
	bw := newBatchWorld(t, map[string][]batchRec{
		"2026-08": {{Name: "a"}, {Name: "a"}},
	}, 10)
	bw.source.mu.Lock()
	bw.source.ids = map[string][]string{"2026-08": {"x", "x"}}
	bw.source.mu.Unlock()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-08", "fp1", "u1", 1)
	if err := bw.bworker.Work(ctx, mkBatchJob("ten1", "t.reconcile", "rec:2026-08", "fp1", `{"month":"2026-08"}`)); err != nil {
		t.Fatalf("identical dup: %v", err)
	}
	if got := bw.attempts("x"); got != 1 {
		t.Fatalf("x attempts = %d, want 1", got)
	}
	// Conflicting duplicate (same ID, different content): source
	// contract conflict → terminal (never silently picked).
	bw2 := newBatchWorld(t, map[string][]batchRec{
		"2026-08": {{Name: "a"}, {Name: "OTHER"}},
	}, 10)
	bw2.source.mu.Lock()
	bw2.source.ids = map[string][]string{"2026-08": {"x", "x"}}
	bw2.source.mu.Unlock()
	putBatchIntake(t, bw2.pool, "ten1", "t.reconcile", "rec:2026-08b", "fp2", "u1", 1)
	err := bw2.bworker.Work(ctx, mkBatchJob("ten1", "t.reconcile", "rec:2026-08b", "fp2", `{"month":"2026-08"}`))
	var ce *rivertype.JobCancelError
	if !errors.As(err, &ce) || !strings.Contains(err.Error(), "conflicting") {
		t.Fatalf("conflicting dup err = %v, want terminal conflict", err)
	}
}

func TestBatchVersionSkewHolds(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-07": {{Name: "a"}}}, 10)
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-07", "fp1", "u1", 1)
	// Rebind at v2 BEFORE any run (deploy skew, no race). The v2
	// binary registers v2 (F10 forbids divergent-literal binds,
	// so the skew leg binds against its own v2 registry — skew
	// is intake-vs-worker, never within one binary).
	app2 := sdk.New("batchv2")
	bref2 := sdk.Batch[batchIn](app2, "t.reconcile",
		sdk.Spec[batchIn]{Permission: "t.reconcile",
			LogicalKey: func(in batchIn) string { return "rec:" + in.Month }, Version: 2},
		bw.source,
		func(ctx sdk.Item, r sdk.Record[batchRec]) error { return nil })
	if err := BindBatch(bw.host, app2, BatchBinding[batchIn, batchQ, batchRec]{Ref: bref2,
		Spec: sdk.Spec[batchIn]{Permission: "t.reconcile",
			LogicalKey: func(in batchIn) string { return "rec:" + in.Month },
			Uses:       []sdk.CapabilityRef{{ID: "test.batchmailer"}}, Version: 2},
		Source:  bw.source,
		QueryOf: func(in batchIn) batchQ { return batchQ{Month: in.Month} },
		Handler: bw.itemHandler}); err != nil {
		t.Fatal(err)
	}
	err := bw.bworker.Work(ctx, mkBatchJob("ten1", "t.reconcile", "rec:2026-07", "fp1", `{"month":"2026-07"}`))
	var se *river.JobSnoozeError
	if !errors.As(err, &se) || se.Duration != VersionHoldSnooze {
		t.Fatalf("skew err = %v, want %v snooze", err, VersionHoldSnooze)
	}
	if got := bw.source.reads.Load(); got != 0 {
		t.Fatalf("skewed run read the source %d times (version gate must precede materialize)", got)
	}
}

func TestBatchDenyHolds(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-06": {{Name: "a"}}}, 10)
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-06", "fp1", "u1", 1)
	// Pre-revoke the execution triple (the worker's lazy ensure is
	// DO NOTHING — it must NOT resurrect the revoked row).
	grants, err := fx.NewGrantStore(bw.pool)
	if err != nil {
		t.Fatal(err)
	}
	obj := minirun.BatchObject("ten1", "op:t.reconcile", "rec:2026-06")
	if err := grants.Grant(ctx, "ten1", "u1", obj, minirun.OpBatchExecute); err != nil {
		t.Fatal(err)
	}
	if err := grants.Revoke(ctx, "ten1", "u1", obj, minirun.OpBatchExecute); err != nil {
		t.Fatal(err)
	}
	job := mkBatchJob("ten1", "t.reconcile", "rec:2026-06", "fp1", `{"month":"2026-06"}`)
	err = bw.bworker.Work(ctx, job)
	var se *river.JobSnoozeError
	if !errors.As(err, &se) || se.Duration != JobSnooze {
		t.Fatalf("denied err = %v, want %v held snooze", err, JobSnooze)
	}
	if got := bw.attempts("rec-0"); got != 0 {
		t.Fatalf("denied run executed %d items", got)
	}
	// Restore resumes (re-grant reactivates; nothing burned).
	if err := grants.Grant(ctx, "ten1", "u1", obj, minirun.OpBatchExecute); err != nil {
		t.Fatal(err)
	}
	if err := bw.bworker.Work(ctx, job); err != nil {
		t.Fatalf("restored: %v", err)
	}
	if got := bw.attempts("rec-0"); got != 1 {
		t.Fatalf("rec-0 attempts = %d, want 1", got)
	}
}

func TestBatchBusinessErrorCancels(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-05": {{Name: "a"}}}, 10)
	ctx := context.Background()
	putBatchIntake(t, bw.pool, "ten1", "t.reconcile", "rec:2026-05", "fp1", "u1", 1)
	bw.bizFail.Store("rec-0", true)
	err := bw.bworker.Work(ctx, mkBatchJob("ten1", "t.reconcile", "rec:2026-05", "fp1", `{"month":"2026-05"}`))
	var ce *rivertype.JobCancelError
	if !errors.As(err, &ce) {
		t.Fatalf("biz err = %T (%v), want JobCancel", err, err)
	}
	if got := bw.attempts("rec-0"); got != 1 {
		t.Fatalf("rec-0 attempts = %d, want exactly 1 (terminal, no burn)", got)
	}
}

func TestBatchKindRouting(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-04": {{Name: "a"}}}, 10)
	ctx := context.Background()
	grants, err := fx.NewGrantStore(bw.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:csched", "op:t.reconcile", "start"); err != nil {
		t.Fatal(err)
	}
	ref, err := bw.exec.StartDetached(ctx, "ten1", "t.reconcile",
		batchIn{Month: "2026-04"}, execa.TriggerSource{Kind: "schedule", TriggerID: "csched", Occurrence: "o1"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if !strings.HasPrefix(ref, "v1:") {
		t.Fatalf("ref = %q", ref)
	}
	var kind string
	_ = bw.pool.QueryRow(ctx, `SELECT kind FROM river_job ORDER BY id DESC LIMIT 1`).Scan(&kind)
	if kind != "miniapp.batch" {
		t.Fatalf("kind = %q, want miniapp.batch", kind)
	}
}

func TestBatchBindRefusals(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{}, 10)
	app := bw.app
	good := BatchBinding[batchIn, batchQ, batchRec]{Ref: bw.bref,
		Spec: sdk.Spec[batchIn]{Permission: "t.reconcile",
			LogicalKey: func(in batchIn) string { return "rec:" + in.Month }, Version: 1},
		Source:  bw.source,
		QueryOf: func(in batchIn) batchQ { return batchQ{Month: in.Month} },
		Handler: bw.itemHandler}
	if err := BindBatch(nil, app, good); err == nil {
		t.Error("nil host accepted")
	}
	bad := good
	bad.Handler = nil
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("nil handler accepted")
	}
	bad = good
	bad.QueryOf = nil
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("nil query accepted")
	}
	bad = good
	bad.Source = nil
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("nil source accepted")
	}
	bad = good
	bad.Spec.Permission = "wrong"
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("permission mismatch accepted")
	}
	// F10: version mismatch between registry (v1) and bind
	// literal. (The Version>=1 floor mirrors BindFlow as
	// defense-in-depth; unreachable via sdk registration.)
	bad = good
	bad.Spec.Version = 2
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("version mismatch accepted")
	}
	bad = good
	bad.Spec.LogicalKey = nil
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("missing key accepted")
	}
	// Snapshot-less source refused (bound value re-admitted).
	bad = good
	bad.Source = &snapSource{decl: sdk.SourceDeclaration{Name: "x", Schema: "s",
		RecordIdentity: "r", CursorFormat: "c"}}
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("snapshot-less source accepted")
	}
	// Unresolvable connection refused at bind (not mid-run).
	bad = good
	bad.Source = &snapSource{decl: sdk.SourceDeclaration{Name: "x", Schema: "s",
		RecordIdentity: "r", CursorFormat: "c", SnapshotSemantics: "snap",
		Connections: []sdk.SourceConnectionRef{batchConnRef{name: "ghost-conn"}}}}
	if err := BindBatch(bw.host, app, bad); err == nil {
		t.Error("unbound connection accepted")
	}
	if err := BindSourceConn(nil, "x", func(string) (*fx.Conn, error) { return nil, nil }); err == nil {
		t.Error("nil host conn accepted")
	}
	if _, err := NewBatchWorker(nil, bw.pool, bw.stores); err == nil {
		t.Error("nil host worker accepted")
	}
	nostores := *bw.stores
	nostores.Cursors = nil
	if _, err := NewBatchWorker(bw.host, bw.pool, &nostores); err == nil {
		t.Error("cursorless stores accepted")
	}
}

// TestBatchBoundsPins forces conscious changes to the provisional
// Batch engine bounds (AP1-C-01; deployment policy later).
func TestBatchBoundsPins(t *testing.T) {
	if batchMaxItems != 1000 || batchMaxPages != 1024 {
		t.Fatalf("items=%d pages=%d", batchMaxItems, batchMaxPages)
	}
	if batchMaxPayloadBytes != 4<<20 {
		t.Fatalf("payload=%d", batchMaxPayloadBytes)
	}
	if batchMaxDuration != 10*time.Minute || batchItemTimeout != 60*time.Second {
		t.Fatalf("dur=%v item=%v", batchMaxDuration, batchItemTimeout)
	}
}

func TestBatchScheduleTrigger(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-03": {{Name: "a"}}}, 10)
	ctx := context.Background()
	grants, err := fx.NewGrantStore(bw.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:csched", "op:t.reconcile", "start"); err != nil {
		t.Fatal(err)
	}
	tw, err := NewTriggerWorker(bw.host, bw.exec)
	if err != nil {
		t.Fatal(err)
	}
	fire := func(occ string) error {
		return tw.Work(ctx, &river.Job[TriggerFireArgs]{Args: TriggerFireArgs{
			TriggerID: "csched", Source: "schedule", Tenant: "ten1",
			Target: "t.reconcile", Occurrence: occ,
		}})
	}
	// Bind the trigger (fire-time path needs the binding).
	bw.host.triggers["csched"] = triggerBinding{id: "csched", kind: "schedule", tenant: "ten1", target: "t.reconcile"}
	bw.host.triggerInputs["csched"] = func(occ string) (any, error) {
		return batchIn{Month: "2026-03"}, nil
	}
	if err := fire("s1"); err != nil {
		t.Fatalf("fire: %v", err)
	}
	var kind string
	_ = bw.pool.QueryRow(ctx, `SELECT kind FROM river_job ORDER BY id DESC LIMIT 1`).Scan(&kind)
	if kind != "miniapp.batch" {
		t.Fatalf("kind = %q, want miniapp.batch", kind)
	}
	// Replay converges (same occurrence → same execution, one job).
	if err := fire("s1"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	var jobs int
	_ = bw.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.batch'`).Scan(&jobs)
	if jobs != 1 {
		t.Fatalf("jobs = %d, want 1", jobs)
	}
}

func TestBatchWebhookTrigger(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-02": {{Name: "a"}}}, 10)
	ctx := context.Background()
	grants, err := fx.NewGrantStore(bw.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:chook", "op:t.reconcile", "start"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := HandleWebhook(mux, "/hook", bw.host, bw.exec, WebhookConfig{
		HookID: "chook", Tenant: "ten1", Target: "t.reconcile",
		Tokens: map[string]bool{"tok": true}, Header: "X-Delivery-ID",
	}); err != nil {
		t.Fatal(err)
	}
	post := func(delivery, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer tok")
		req.Header.Set("X-Delivery-ID", delivery)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	rec := post("d1", `{"month":"2026-02"}`)
	if rec.Code != 202 {
		t.Fatalf("valid: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var kind string
	_ = bw.pool.QueryRow(ctx, `SELECT kind FROM river_job ORDER BY id DESC LIMIT 1`).Scan(&kind)
	if kind != "miniapp.batch" {
		t.Fatalf("kind = %q, want miniapp.batch", kind)
	}
	// Replay converges; conflict 409s (occurrence domination free
	// via the shared StartDetached path).
	rec2 := post("d1", `{"month":"2026-02"}`)
	if rec2.Code != 202 || rec2.Body.String() != rec.Body.String() {
		t.Fatalf("replay: code=%d body=%s", rec2.Code, rec2.Body.String())
	}
	if rec := post("d1", `{"month":"OTHER"}`); rec.Code != 409 {
		t.Fatalf("conflict: code=%d", rec.Code)
	}
}

func TestBatchRiverEndToEnd(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{"2026-01": {{Name: "a"}, {Name: "b"}}}, 10)
	ctx := context.Background()
	grants, err := fx.NewGrantStore(bw.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "trigger:csched", "op:t.reconcile", "start"); err != nil {
		t.Fatal(err)
	}
	// Trigger-started batches execute AS the trigger (uniform
	// principal model): the trigger needs effect authority for
	// the op it runs, exactly like a user principal would.
	if err := grants.Grant(ctx, "ten1", "trigger:csched", "op:t.reconcile", "t.reconcile"); err != nil {
		t.Fatal(err)
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, bw.bworker)
	client, err := river.NewClient(riverpgxv5.New(bw.pool), &river.Config{
		Queues:  map[string]river.QueueConfig{"default": {MaxWorkers: 2}},
		Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Stop(context.Background()) })
	if _, err := bw.exec.StartDetached(ctx, "ten1", "t.reconcile",
		batchIn{Month: "2026-01"},
		execa.TriggerSource{Kind: "schedule", TriggerID: "csched", Occurrence: "e2e-1"}); err != nil {
		t.Fatalf("start: %v", err)
	}
	// The detached key is occurrence-namespaced (opaque to the
	// test): read the real key from intake, then poll its cursor.
	var key string
	_ = bw.pool.QueryRow(ctx, `SELECT logical_key FROM miniapp_job_intake
WHERE tenant_id='ten1' AND operation='t.reconcile'`).Scan(&key)
	if key == "" {
		t.Fatal("no intake row")
	}
	// Bounded wait on real state: kernel cursor completed.
	deadline := time.Now().Add(30 * time.Second)
	for {
		cur, err := bw.stores.Cursors.Load(ctx, minirun.CursorKey{Tenant: "ten1", Namespace: "op:t.reconcile", Batch: key})
		if err == nil && cur.Status == minirun.CursorCompleted && cur.Offset == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("batch never completed (cursor=%+v err=%v)", cur, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got := bw.hits.Load(); got != 2 {
		t.Fatalf("provider hits = %d, want 2", got)
	}
}

// tenantSource serves per-tenant snapshots over the resolved
// connection: Tenant A's run must hit ONLY A's server (§20.6).
type tenantSource struct {
	decl sdk.SourceDeclaration
	conn batchConnRef
}

func (s *tenantSource) Name() string                       { return s.decl.Name }
func (s *tenantSource) Declaration() sdk.SourceDeclaration { return s.decl }
func (s *tenantSource) Read(ctx any, sc sdk.SourceContext, q batchQ, cur sdk.Cursor) (sdk.Page[batchRec], error) {
	conn, err := sc.Connection(s.conn)
	if err != nil {
		return sdk.Page[batchRec]{}, err
	}
	resp, err := conn.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "records"})
	if err != nil {
		return sdk.Page[batchRec]{}, err
	}
	var names []string
	if err := json.Unmarshal(resp.Body, &names); err != nil {
		return sdk.Page[batchRec]{}, err
	}
	var out []sdk.Record[batchRec]
	for i, n := range names {
		out = append(out, sdk.Record[batchRec]{ID: "t-" + n, Value: batchRec{Name: n}})
		_ = i
	}
	return sdk.Page[batchRec]{Records: out, Done: true}, nil
}

func TestBatchTenantIsolation(t *testing.T) {
	bw := newBatchWorld(t, map[string][]batchRec{}, 10)
	ctx := context.Background()
	var hitsA, hitsB atomic.Int32
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsA.Add(1)
		w.Write([]byte(`["a1","a2"]`))
	}))
	t.Cleanup(srvA.Close)
	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsB.Add(1)
		w.Write([]byte(`["b1"]`))
	}))
	t.Cleanup(srvB.Close)
	// Per-tenant factory: the ONLY tenant signal is the trusted
	// executing tenant (never payload data).
	if err := BindSourceConn(bw.host, "warehouse", func(tenant string) (*fx.Conn, error) {
		bw.sawTen.Store(tenant, true)
		hc := &http.Client{Timeout: 5 * time.Second}
		if tenant == "ten1" {
			return fx.NewConn(hc, srvA.URL, 1<<20)
		}
		return fx.NewConn(hc, srvB.URL, 1<<20)
	}); err != nil {
		t.Fatal(err)
	}
	conn := batchConnRef{name: "warehouse"}
	tsrc := &tenantSource{decl: sdk.SourceDeclaration{Name: "test.tenantwh", Schema: "wh.v1",
		Connections:       []sdk.SourceConnectionRef{conn},
		RecordIdentity:    "wh.stable-id",
		CursorFormat:      "wh.cur.v1",
		SnapshotSemantics: "immutable per-tenant export"},
		conn: conn}
	// Register + bind a second batch op on the same app (tenant run).
	app := bw.app
	ref := sdk.Batch[batchIn](app, "t.tenantrec",
		sdk.Spec[batchIn]{Permission: "t.tenantrec",
			LogicalKey: func(in batchIn) string { return "trec:" + in.Month }, Version: 1},
		tsrc,
		func(ctx sdk.Item, r sdk.Record[batchRec]) error { return nil })
	if err := BindBatch(bw.host, app, BatchBinding[batchIn, batchQ, batchRec]{Ref: ref,
		Spec: sdk.Spec[batchIn]{Permission: "t.tenantrec",
			LogicalKey: func(in batchIn) string { return "trec:" + in.Month },
			Uses:       []sdk.CapabilityRef{{ID: "test.batchmailer"}}, Version: 1},
		Source:  tsrc,
		QueryOf: func(in batchIn) batchQ { return batchQ{Month: in.Month} },
		Handler: bw.itemHandler}); err != nil {
		t.Fatal(err)
	}
	grants, err := fx.NewGrantStore(bw.pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "ten1", "u1", "op:t.tenantrec", "t.tenantrec"); err != nil {
		t.Fatal(err)
	}
	putBatchIntake(t, bw.pool, "ten1", "t.tenantrec", "trec:2026-01", "fp1", "u1", 1)
	job := &river.Job[execa.BatchArgs]{Args: execa.BatchArgs{
		Tenant: "ten1", Operation: "t.tenantrec", Key: "trec:2026-01",
		Fingerprint: "fp1", Input: []byte(`{"month":"2026-01","tenant":"ten2"}`),
	}}
	if err := bw.bworker.Work(ctx, job); err != nil {
		t.Fatalf("work: %v", err)
	}
	// A's run hit ONLY A's server (payload "tenant":"ten2" ignored —
	// the factory saw ten1 alone).
	if got := hitsA.Load(); got == 0 {
		t.Fatal("ten1 server never hit")
	}
	if got := hitsB.Load(); got != 0 {
		t.Fatalf("ten2 server hit %d times (cross-tenant read)", got)
	}
	n := 0
	bw.sawTen.Range(func(k, _ any) bool {
		n++
		if k.(string) != "ten1" {
			t.Fatalf("factory resolved %q", k)
		}
		return true
	})
	if n != 1 {
		t.Fatalf("factory resolved %d tenants", n)
	}
	// A's records ran (a1/a2 outcomes, no b1).
	if got := bw.attempts("t-a1"); got != 1 {
		t.Fatalf("t-a1 attempts = %d", got)
	}
	if got := bw.attempts("t-b1"); got != 0 {
		t.Fatalf("t-b1 attempts = %d (B data under A run)", got)
	}
}

// TestNoSecondEngine pins the driver's thin-bridge discipline
// STRUCTURALLY (v3 §12.3 + plan C-01 gate): batch.go must not
// spawn goroutines, sleep/poll on timers, tick, or enqueue —
// pagination runs inline in the worker; scheduling/delivery stay
// River's; cursor/claims stay minirun's. Any such line fails here
// and forces an architecture conversation, not a silent engine.
func TestNoSecondEngine(t *testing.T) {
	raw, err := os.ReadFile("batch.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "batch.go", raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			t.Errorf("batch.go:%d: go statement (no background scanning)", fset.Position(x.Pos()).Line)
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if id.Name == "time" {
				switch sel.Sel.Name {
				case "Sleep", "After", "Tick", "NewTicker", "NewTimer", "AfterFunc":
					t.Errorf("batch.go:%d: time.%s (no timers in the driver)", fset.Position(x.Pos()).Line, sel.Sel.Name)
				}
			}
			if id.Name == "minirun" && sel.Sel.Name == "Tick" {
				t.Errorf("batch.go:%d: minirun.Tick (RunBatch is the only kernel entry)", fset.Position(x.Pos()).Line)
			}
		}
		return true
	})
}
