package execb

// Kill-restart crash recovery for Batch (AP1-C-02, v3 §7/§12.3):
// a REAL `kill -9` mid-batch (rec-0 terminal, rec-1 parked after
// Effect-confirm but before Tx), then restart: rec-0 NOT
// reprocessed, rec-1 re-enters at its recorded steps (no Effect
// re-fire), rec-2 runs, cursor completes. Determinism mirrors
// the Job kill test: stdin-park (no timing guess), barriers on
// real state (provider hits + journal CONFIRMED + cursor
// offset), parent-side provider double. The restart retries past
// the crashed item's K6 lease (conflict → bounded repoll —
// leases pace redrives; the exit is on real state, never a blind
// sleep past the work).

import (
	"context"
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
	"github.com/riverqueue/river"

	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

const killBatchChildEnv = "AP1C_KILLC_CHILD"

// killBatchParkEnv selects the stdin-park point (one per run):
// "source" (post-source-read), "rec1-entry" (rec-0 terminal,
// rec-1 unstarted), "rec1-load" (rec-1 post-Load),
// "rec1-fire" (rec-1 post-Effect). Unset ⟹ "rec1-fire".
const killBatchParkEnv = "AP1C_KILLC_PARK"

func killBatchParkAt() string {
	if p := os.Getenv(killBatchParkEnv); p != "" {
		return p
	}
	return "rec1-fire"
}

// killBatchPark blocks on stdin iff this run parks here (EOF on
// restart proceeds). Prints PARKED first (pins the exact
// position for the parent barrier — see kill_test.go).
func killBatchPark(point string) {
	if killBatchParkAt() != point {
		return
	}
	fmt.Println("PARKED-" + point)
	var b [1]byte
	_, _ = io.ReadFull(os.Stdin, b[:])
}

type killBatchIn struct {
	Run string `json:"run"`
}

type killBatchEffectReq struct {
	Record string `json:"record"`
}

type killBatchEffectResp struct {
	Done bool `json:"done"`
}

type killBatchCap struct{}

func (killBatchCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "killbatch.mailer"} }
func (killBatchCap) Call(_ any, conn sdk.Connection, req killBatchEffectReq, _ sdk.EffectID) (killBatchEffectResp, error) {
	resp, err := conn.Do(context.Background(), sdk.ProviderRequest{
		Method: "POST", Path: "fire", Body: []byte(`{"record":"` + req.Record + `"}`),
	})
	if err != nil {
		return killBatchEffectResp{}, err
	}
	if resp.StatusCode >= 300 {
		return killBatchEffectResp{}, fmt.Errorf("provider %d", resp.StatusCode)
	}
	return killBatchEffectResp{Done: true}, nil
}
func (killBatchCap) Reconcile(_ any, _ sdk.Connection, _ killBatchEffectReq, _ sdk.EffectID) (killBatchEffectResp, sdk.Outcome, error) {
	return killBatchEffectResp{}, sdk.OutcomeUnknown, nil
}
func (killBatchCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

type killBatchConnRef struct{}

func (killBatchConnRef) Name() string { return "killbatch.warehouse" }
func (killBatchConnRef) Declaration() sdk.SourceConnectionDeclaration {
	return sdk.SourceConnectionDeclaration{Name: "killbatch.warehouse", Scopes: []string{"read"}}
}

// killBatchSource serves the fixed 3-record snapshot (identical in
// both children — digest matches across the restart by construction).
type killBatchSource struct {
	decl sdk.SourceDeclaration
	conn killBatchConnRef
}

func (s *killBatchSource) Name() string                       { return s.decl.Name }
func (s *killBatchSource) Declaration() sdk.SourceDeclaration { return s.decl }
func (s *killBatchSource) Read(_ any, sc sdk.SourceContext, _ killBatchIn, _ sdk.Cursor) (sdk.Page[killBatchEffectReq], error) {
	if _, err := sc.Connection(s.conn); err != nil {
		return sdk.Page[killBatchEffectReq]{}, err
	}
	killBatchPark("source")
	return sdk.Page[killBatchEffectReq]{Records: []sdk.Record[killBatchEffectReq]{
		{ID: "rec-0", Value: killBatchEffectReq{Record: "rec-0"}},
		{ID: "rec-1", Value: killBatchEffectReq{Record: "rec-1"}},
		{ID: "rec-2", Value: killBatchEffectReq{Record: "rec-2"}},
	}, Done: true}, nil
}

func TestCKillChildMain(t *testing.T) {
	if os.Getenv(killBatchChildEnv) != "1" {
		return
	}
	os.Exit(killBatchChildMain())
}

func killBatchChildMain() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fail := func(format string, args ...any) int {
		fmt.Fprintf(os.Stderr, "killbatch-child: "+format+"\n", args...)
		return 1
	}
	dsn := os.Getenv("TEST_MINIAPP_DATABASE_URL")
	provider := os.Getenv("AP1C_KILLC_PROVIDER")
	if dsn == "" || provider == "" {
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
	grants, err := fx.NewGrantStore(pool)
	if err != nil {
		return fail("grants: %v", err)
	}
	stores := &minirun.Stores{Idempotency: ks.Idempotency(), Journal: ks.Journal(),
		Receipts: ks.Receipts(), Audit: ks.Sink(), Authz: grants, Atomic: ks}
	driver, err := fx.NewDriver(stores, pool, grants, policy.Default(), retry.Policy{
		MaxAttempts: 4, InitialBackoff: 10 * time.Millisecond, Multiplier: 1, MaxBackoff: 50 * time.Millisecond,
	})
	if err != nil {
		return fail("driver: %v", err)
	}
	driver.Sleep = func(ctx context.Context, d time.Duration) error { return nil }
	host, err := NewHost(driver, pool, ks.Idempotency(), policy.Default())
	if err != nil {
		return fail("host: %v", err)
	}
	hc := &http.Client{Timeout: 10 * time.Second}
	conn, err := fx.NewConn(hc, provider, 1<<20)
	if err != nil {
		return fail("conn: %v", err)
	}
	if err := BindCapability(host, killBatchCap{}, sdk.CapabilityDeclaration{
		Name: "killbatch.mailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "killbatch", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, conn); err != nil {
		return fail("bindcap: %v", err)
	}
	sconn, err := fx.NewConn(hc, provider, 1<<20)
	if err != nil {
		return fail("sconn: %v", err)
	}
	if err := BindSourceConn(host, "killbatch.warehouse", func(tenant string) (*fx.Conn, error) {
		return sconn, nil
	}); err != nil {
		return fail("bindsrc: %v", err)
	}
	app := sdk.New("killbatch")
	src := &killBatchSource{decl: sdk.SourceDeclaration{Name: "killbatch.wh", Schema: "wh.v1",
		Connections:       []sdk.SourceConnectionRef{killBatchConnRef{}},
		RecordIdentity:    "wh.stable-id",
		CursorFormat:      "wh.cur.v1",
		SnapshotSemantics: "fixed 3-record test snapshot"}}
	spec := sdk.Spec[killBatchIn]{Permission: "t.killbatch",
		LogicalKey: func(in killBatchIn) string { return "killbatch:" + in.Run },
		Uses:       []sdk.CapabilityRef{{ID: "killbatch.mailer"}}, Version: 1}
	ref := sdk.Batch[killBatchIn](app, "t.killbatch", spec, src,
		func(ctx sdk.Item, r sdk.Record[killBatchEffectReq]) error { return nil })
	handler := func(item sdk.Item, rec sdk.Record[killBatchEffectReq]) error {
		// Entry park (rec-1 only — rec-0 terminal behind us).
		// (Restart replays recorded steps, so parks never
		// re-trigger — every stdin read sits past recorded work.)
		if rec.ID == "rec-1" {
			killBatchPark("rec1-entry")
		}
		if _, err := sdk.LoadAs[int](item, "load-n", func(r sdk.LoadReader) (int, error) {
			if _, err := pool.Exec(item.Context(), `INSERT INTO taskverb_calls(site) VALUES ('kb-load:`+rec.ID+`')`); err != nil {
				return 0, err
			}
			return 42, nil
		}); err != nil {
			return err
		}
		if rec.ID == "rec-1" {
			killBatchPark("rec1-load")
		}
		if _, err := sdk.Effect(item, "fire", sdk.CapabilityRef{ID: "killbatch.mailer"}, rec.Value); err != nil {
			return err
		}
		if rec.ID == "rec-1" {
			killBatchPark("rec1-fire")
		}
		_, err := sdk.TxAs[int](item, "tx-write", func(w sdk.Writer) (int, error) {
			if _, err := w.DB().Exec(item.Context(), `INSERT INTO taskverb_probe(tenant, k, v) VALUES ('killbatch','`+rec.ID+`',1)`); err != nil {
				return 0, err
			}
			return 1, nil
		})
		return err
	}
	if err := BindBatch(host, app, BatchBinding[killBatchIn, killBatchIn, killBatchEffectReq]{Ref: ref,
		Spec: spec, Source: src,
		QueryOf: func(in killBatchIn) killBatchIn { return in },
		Handler: handler}); err != nil {
		return fail("bind: %v", err)
	}
	bstores := &minirun.Stores{Idempotency: ks.Idempotency(), Journal: ks.Journal(),
		Receipts: ks.Receipts(), Audit: ks.Sink(), Cursors: ks.Cursors(),
		Authz: grants, Atomic: ks, Lifecycle: ks}
	worker, err := NewBatchWorker(host, pool, bstores)
	if err != nil {
		return fail("worker: %v", err)
	}
	job := &river.Job[execa.BatchArgs]{Args: execa.BatchArgs{
		Tenant: "killbatch", Operation: "t.killbatch", Key: "killbatch:run-1",
		Fingerprint: "fp1", Input: []byte(`{"run":"run-1"}`),
	}}
	// Retry past the crashed attempt's live K6 lease (bounded
	// repoll on real state: conflict until lease lapse, then adopt
	// and run — leases pace redrives, never bypassed).
	deadline := time.Now().Add(60 * time.Second)
	for {
		err := worker.Work(ctx, job)
		if err == nil {
			return 0
		}
		if strings.Contains(err.Error(), "held by another driver") && time.Now().Before(deadline) {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		return fail("work: %v", err)
	}
}

// TestCKillRestart is the C crash proof (§20.3.2 — every pair of
// step sites, by boundary kind): kill -9 parked post-source,
// at rec-1 entry, post rec-1 Load, and post rec-1 Effect
// (subtests, full isolation between), then restart and prove
// cursor resume, exactly-once effects, and single commits.
func TestCKillRestart(t *testing.T) {
	for _, park := range []string{"source", "rec1-entry", "rec1-load", "rec1-fire"} {
		t.Run("park-"+park, func(t *testing.T) {
			ckillRestartAt(t, park)
		})
	}
}

func ckillRestartAt(t *testing.T, park string) {
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("kpgstore: %v", err)
	}
	defer ks.Close()
	if err := ks.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := fx.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := execa.MigrateTestDB(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS taskverb_calls
(id SERIAL PRIMARY KEY, site TEXT NOT NULL, at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS taskverb_probe
(tenant TEXT NOT NULL, k TEXT NOT NULL, v INT NOT NULL, PRIMARY KEY (tenant, k))`); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"taskverb_calls", "taskverb_probe", "miniapp_step_markers",
		"kernel_idempotency", "kernel_effects", "kernel_attempts", "kernel_receipts",
		"miniapp_effect_attempt_authz", "miniapp_effect_grants", "miniapp_job_intake",
		"kernel_cursors"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	grants, err := fx.NewGrantStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "killbatch", "u1", "op:t.killbatch", "t.killbatch"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ('killbatch','t.killbatch','killbatch:run-1','fp1','u1',1)`); err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int64
	var effectIDs sync.Map
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		effectIDs.Store(string(body), true)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	runChild := func(stdin io.Reader, stdout io.Writer) *exec.Cmd {
		cmd := exec.Command(os.Args[0], "-test.run", "TestCKillChildMain", "-test.v")
		cmd.Env = append(os.Environ(),
			killBatchChildEnv+"=1",
			"TEST_MINIAPP_DATABASE_URL="+dsn,
			"AP1C_KILLC_PROVIDER="+srv.URL,
			killBatchParkEnv+"="+park,
		)
		cmd.Stdin = stdin
		cmd.Stdout = stdout
		cmd.Stderr = stdout
		return cmd
	}
	// Child 1: stdin held OPEN (parks at the selected point).
	r1, w1, _ := os.Pipe()
	defer r1.Close()
	out1 := &syncOut{}
	c1 := runChild(r1, out1)
	if err := c1.Start(); err != nil {
		t.Fatal(err)
	}
	// Barrier per park point (PARKED pins the exact position).
	deadline := time.Now().Add(60 * time.Second)
	for {
		var off int
		_ = pool.QueryRow(ctx, `SELECT "offset" FROM kernel_cursors WHERE tenant='killbatch' AND batch='killbatch:run-1'`).Scan(&off)
		var confirmed int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM kernel_effects WHERE tenant='killbatch' AND state='CONFIRMED'`).Scan(&confirmed)
		parked := strings.Contains(out1.String(), "PARKED-"+park)
		var ready bool
		switch park {
		case "source":
			ready = parked && hits.Load() == 0
		case "rec1-entry":
			ready = parked && off == 1 && hits.Load() == 1
		case "rec1-load":
			ready = parked && off == 1 && hits.Load() == 1
		case "rec1-fire":
			ready = parked && hits.Load() == 2 && confirmed == 2 && off == 1
		}
		if ready {
			break
		}
		if time.Now().After(deadline) {
			c1.Process.Kill()
			t.Fatalf("child1 never parked-%s (hits=%d confirmed=%d off=%d out=%s)",
				park, hits.Load(), confirmed, off, out1.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := c1.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c1.Wait()
	w1.Close()
	// Post-kill assertions per point.
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='killbatch'`).Scan(&n)
	wantProbe := 1
	if park == "source" {
		wantProbe = 0
	}
	if n != wantProbe {
		t.Fatalf("business rows post-kill = %d (want %d)", n, wantProbe)
	}
	// Child 2: stdin CLOSED (EOF → rec-1 proceeds through Tx, rec-2 runs).
	r2, w2, _ := os.Pipe()
	w2.Close()
	var out2 strings.Builder
	c2 := runChild(r2, &out2)
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("child2 exit: %v\n%s", err, out2.String())
	}
	r2.Close()
	// Final: 3 provider hits (one per record — no re-fire), 3
	// distinct effect payloads, 3 business rows, rec-0's Load ran once.
	if hits.Load() != 3 {
		t.Fatalf("provider hits total = %d (want exactly 3)", hits.Load())
	}
	ids := 0
	effectIDs.Range(func(_, _ any) bool { ids++; return true })
	if ids != 3 {
		t.Fatalf("distinct effect payloads = %d (want 3)", ids)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='killbatch'`).Scan(&n)
	if n != 3 {
		t.Fatalf("business rows final = %d (want 3)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_calls WHERE site='kb-load:rec-0'`).Scan(&n)
	if n != 1 {
		t.Fatalf("rec-0 load calls = %d (want 1: no reprocessing)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_calls WHERE site='kb-load:rec-1'`).Scan(&n)
	if n != 1 {
		t.Fatalf("rec-1 load calls = %d (want 1: replay skipped)", n)
	}
	var status string
	_ = pool.QueryRow(ctx, `SELECT status FROM kernel_cursors WHERE tenant='killbatch' AND batch='killbatch:run-1'`).Scan(&status)
	if status != "completed" {
		t.Fatalf("cursor status = %q (want completed)", status)
	}
}
