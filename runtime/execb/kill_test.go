package execb

// Kill-restart crash recovery (SG-1 confirmation, v3 §20.3): a REAL
// `kill -9` of a worker mid-execution, then restart, with exactly-
// once effects + completion asserted. Determinism design:
//   - The child runs Load → Effect → [stdin-block] → Tx. The parent
//     holds the stdin pipe open, so the child parks EXACTLY between
//     Effect-confirm and Tx-start (no timing guess).
//   - Parent kills only after observing BOTH provider-hit==1 AND
//     journal CONFIRMED (bounded polls on real state).
//   - The provider double lives in the PARENT (httptest survives
//     the kill) and records every hit + effect ID.
//   - Restart (stdin closed → EOF → proceed) must: NOT re-fire the
//     provider (same single effect ID), NOT re-read Load (probe
//     count stays 1), commit Tx exactly once, complete the job.
// No sleeps-as-barriers: every wait polls real state with a fail-
// closed deadline.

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

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
)

const killChildEnv = "AP1B_KILL_CHILD"

// killParkEnv selects the stdin-park site ("load" = post-Load,
// "fire" = post-Effect; unset ⟹ "fire"). One park per run.
const killParkEnv = "AP1B_KILL_PARK"

func killParkAt() string {
	if p := os.Getenv(killParkEnv); p != "" {
		return p
	}
	return "fire"
}

// killPark blocks on stdin iff this run parks at the given site
// (EOF on restart proceeds — same discipline as before). Prints
// PARKED first: the parent barrier keys on it (observing the
// marker alone cannot distinguish parked-pre-next-site from
// next-site-in-flight — the print pins the exact position).
func killPark(site string) {
	if killParkAt() != site {
		return
	}
	fmt.Println("PARKED-" + site)
	var b [1]byte
	_, _ = io.ReadFull(os.Stdin, b[:])
}

// syncOut is a mutex-guarded output buffer (the child writes
// concurrently while the parent polls for PARKED).
type syncOut struct {
	mu sync.Mutex
	sb strings.Builder
}

func (s *syncOut) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sb.Write(p)
}

func (s *syncOut) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sb.String()
}

type killIn struct {
	ID string `json:"id"`
}
type killEffectReq struct {
	Job string `json:"job"`
}
type killEffectResp struct {
	Done bool `json:"done"`
}

type killCap struct {
	id string
}

func (c *killCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: c.id} }
func (c *killCap) Call(_ any, conn sdk.Connection, req killEffectReq, _ sdk.EffectID) (killEffectResp, error) {
	resp, err := conn.Do(context.Background(), sdk.ProviderRequest{
		Method: "POST", Path: "fire", Body: []byte(`{"job":"` + req.Job + `"}`),
	})
	if err != nil {
		return killEffectResp{}, err
	}
	if resp.StatusCode >= 300 {
		return killEffectResp{}, fmt.Errorf("provider %d", resp.StatusCode)
	}
	return killEffectResp{Done: true}, nil
}
func (c *killCap) Reconcile(_ any, _ sdk.Connection, _ killEffectReq, _ sdk.EffectID) (killEffectResp, sdk.Outcome, error) {
	return killEffectResp{}, sdk.OutcomeUnknown, nil
}
func (c *killCap) Classify(err error) sdk.Outcome {
	if err == nil {
		return sdk.OutcomeApplied
	}
	return sdk.OutcomeUnknown
}

// TestBKillChildMain is the CHILD entry: with AP1B_KILL_CHILD=1 it
// runs the crash handler and exits; otherwise it is a no-op pass
// (helper entry, documented — never asserts on its own).
func TestBKillChildMain(t *testing.T) {
	if os.Getenv(killChildEnv) != "1" {
		return
	}
	os.Exit(killChildMain())
}

func killChildMain() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fail := func(format string, args ...any) int {
		fmt.Fprintf(os.Stderr, "kill-child: "+format+"\n", args...)
		return 1
	}
	dsn := os.Getenv("TEST_MINIAPP_DATABASE_URL")
	provider := os.Getenv("AP1B_KILL_PROVIDER")
	jobID := os.Getenv("AP1B_KILL_JOB")
	if dsn == "" || provider == "" || jobID == "" {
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
	cap := &killCap{id: "kill.mailer"}
	if err := BindCapability(host, cap, sdk.CapabilityDeclaration{
		Name: "kill.mailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "kill", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, conn); err != nil {
		return fail("bindcap: %v", err)
	}
	app := sdk.New("kill")
	spec := sdk.Spec[killIn]{Permission: "t.kill",
		LogicalKey: func(in killIn) string { return "kill:" + in.ID },
		Uses:       []sdk.CapabilityRef{{ID: "kill.mailer"}}, Version: 1}
	ref := sdk.Job[killIn](app, "t.killjob", spec,
		func(ctx sdk.Task, in killIn) error { return nil })
	handler := func(ctx sdk.Task, in killIn) error {
		// Site 1: Load (probe write proves execution vs replay).
		// The probe uses a SEPARATE autocommit connection: LoadReader
		// is read-only by design (writes inside readFn are correctly
		// refused). Skew window (probe-without-marker on mid-Load
		// crash) exists in theory but this test kills strictly
		// post-Effect — documented, not hidden.
		if _, err := sdk.LoadAs[int](ctx, "load-n", func(r sdk.LoadReader) (int, error) {
			if _, err := pool.Exec(ctx.Context(), `INSERT INTO taskverb_calls(site) VALUES ('load')`); err != nil {
				return 0, err
			}
			return 42, nil
		}); err != nil {
			return err
		}
		killPark("load")
		// Site 2: Effect (parent-counted provider hit).
		if _, err := sdk.Effect(ctx, "fire", sdk.CapabilityRef{ID: "kill.mailer"}, killEffectReq{Job: in.ID}); err != nil {
			return err
		}
		killPark("fire")
		// Site 3: Tx business write (must run EXACTLY once).
		_, err := sdk.TxAs[int](ctx, "tx-write", func(w sdk.Writer) (int, error) {
			if _, err := w.DB().Exec(ctx.Context(), `INSERT INTO taskverb_probe(tenant, k, v) VALUES ('kill','k1',1)`); err != nil {
				return 0, err
			}
			if _, err := w.DB().Exec(ctx.Context(), `INSERT INTO taskverb_calls(site) VALUES ('tx')`); err != nil {
				return 0, err
			}
			return 1, nil
		})
		return err
	}
	if err := BindJob(host, app, JobBinding[killIn]{Ref: ref, Spec: spec, Handler: handler}); err != nil {
		return fail("bind: %v", err)
	}
	perm := authz.Permission{Subject: "u1", Object: "op:t.killjob", Operation: "t.kill"}
	if err := host.Invoke(ctx, "t.killjob", "kill", "u1", perm, killIn{ID: jobID}); err != nil {
		return fail("invoke: %v", err)
	}
	return 0
}

// TestBKillRestart is the SG-1 crash proof (§20.3.1 — every pair
// of step sites): kill -9 parked after Load AND after Effect
// (subtests, full isolation between), then restart and prove
// exactly-once effects, skipped recorded steps, and single
// business commit.
func TestBKillRestart(t *testing.T) {
	for _, park := range []string{"load", "fire"} {
		t.Run("park-"+park, func(t *testing.T) {
			bkillRestartAt(t, park)
		})
	}
}

func bkillRestartAt(t *testing.T, park string) {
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
		"miniapp_effect_attempt_authz", "miniapp_effect_grants"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	grants, err := fx.NewGrantStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "kill", "u1", "op:t.killjob", "t.kill"); err != nil {
		t.Fatal(err)
	}
	// Provider double (parent-side: survives the kill).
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
		cmd := exec.Command(os.Args[0], "-test.run", "TestBKillChildMain", "-test.v")
		cmd.Env = append(os.Environ(),
			killChildEnv+"=1",
			"TEST_MINIAPP_DATABASE_URL="+dsn,
			"AP1B_KILL_PROVIDER="+srv.URL,
			"AP1B_KILL_JOB=job-1",
			killParkEnv+"="+park,
		)
		cmd.Stdin = stdin
		cmd.Stdout = stdout
		cmd.Stderr = stdout
		return cmd
	}
	// Child 1: stdin held OPEN (parks at the selected site).
	r1, w1, _ := os.Pipe()
	defer r1.Close()
	out1 := &syncOut{}
	c1 := runChild(r1, out1)
	if err := c1.Start(); err != nil {
		t.Fatal(err)
	}
	// Barrier per park point (bounded, real state): PARKED pins
	// the exact position (marker/row barriers alone cannot
	// distinguish parked-pre-next-site from next-site-in-flight
	// — the print closes that race).
	deadline := time.Now().Add(60 * time.Second)
	for {
		var state string
		var markers int
		_ = pool.QueryRow(ctx, `SELECT state FROM kernel_effects WHERE tenant='kill' AND namespace='t.killjob'`).Scan(&state)
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&markers)
		parked := strings.Contains(out1.String(), "PARKED-"+park)
		ready := false
		if park == "fire" {
			ready = parked && hits.Load() == 1 && state == "CONFIRMED"
		} else {
			ready = parked && markers == 1 && hits.Load() == 0
		}
		if ready {
			break
		}
		if time.Now().After(deadline) {
			c1.Process.Kill()
			t.Fatalf("child1 never reached park-%s (hits=%d state=%q markers=%d out=%s)",
				park, hits.Load(), state, markers, out1.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Kill mid-flight (child is parked (or microseconds past the
	// barrier) — strictly before the NEXT site's writes either way).
	if err := c1.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c1.Wait()
	w1.Close()
	// Post-kill assertions per point.
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='kill'`).Scan(&n)
	if n != 0 {
		t.Fatalf("business rows post-kill = %d (want 0)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&n)
	if n != 1 {
		t.Fatalf("markers post-kill = %d (want 1: Load only)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_calls`).Scan(&n)
	if n != 1 {
		t.Fatalf("site calls post-kill = %d (want 1: load)", n)
	}
	if park == "load" && hits.Load() != 0 {
		t.Fatalf("provider hits post-kill = %d (want 0: killed pre-Effect)", hits.Load())
	}
	// Child 2: stdin CLOSED (EOF → proceed through Tx).
	r2, w2, _ := os.Pipe()
	w2.Close() // EOF immediately
	var out2 strings.Builder
	c2 := runChild(r2, &out2)
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("child2 exit: %v\n%s", err, out2.String())
	}
	r2.Close()
	// Final: exactly-once effect, skipped recorded steps, single commit.
	if hits.Load() != 1 {
		t.Fatalf("provider hits total = %d (want exactly 1)", hits.Load())
	}
	ids := 0
	effectIDs.Range(func(_, _ any) bool { ids++; return true })
	if ids != 1 {
		t.Fatalf("distinct effect payloads = %d (want 1)", ids)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe WHERE tenant='kill'`).Scan(&n)
	if n != 1 {
		t.Fatalf("business rows final = %d (want 1)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&n)
	if n != 2 {
		t.Fatalf("markers final = %d (want 2: load + tx)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_calls WHERE site='load'`).Scan(&n)
	if n != 1 {
		t.Fatalf("load calls final = %d (want 1: replay skipped)", n)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_calls WHERE site='tx'`).Scan(&n)
	if n != 1 {
		t.Fatalf("tx calls final = %d (want 1)", n)
	}
}
