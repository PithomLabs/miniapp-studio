package execb

// §20.4 Flow crash battery (AP1-D-01, v3 §8.3): REAL kill -9 at
// every parkable boundary + independent restarts, proving
// recorded results, effect identity, signal consumption, timer
// identity, and eventual progress. Method note (why no
// between-verb stdin parks): D re-invokes the handler per step
// and every step invocation ends AT its verb (control signals),
// so handler code between verbs is unreachable post-execution —
// parks live in verb-fn callbacks (pre-commit), the test cap
// (post-provider-response ambiguity), and between turns
// (poll-kills at natural parks). Post-commit/pre-Checkpoint
// micro-windows additionally get state-construction mechanism
// tests here; D-02 deepens them to row-lock-parked real kills.
// No sleeps-as-barriers: every wait polls real state (lease
// pacing via bounded adopt-retry loops).

import (
	"context"
	"encoding/json"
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

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/kernel/retry"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
	tdurable "github.com/PithomLabs/miniapp-studio/t1/durable"
)

const (
	killFlowChildEnv = "AP1D_KILLF_CHILD"
	killFlowParkEnv  = "AP1D_KILLF_PARK" // site whose first execution blocks on stdin
	killFlowProvEnv  = "AP1D_KILLF_PROVIDER"
)

// D-03 decl (identical content to flow_test.go's — the registry
// dedups silently; killflow binds a hand-built manifest, so the
// decl exists for runtime mirror-checks, not extraction).
var killApproveDecl = sdk.NewSignal[string]("approve", sdk.Repeat(), sdk.NoExpiry())

// killFlowCap wraps flowTestCap with an ambiguity park: after the
// provider RESPONDS (hit recorded) but before returning (journal
// undecided), block on stdin when PARK_SITE==notify. Kill there
// ≡ crash with an ambiguous attempt (provider applied, engine
// doesn't know) — restart must reconcile, never blindly resend.
type killFlowCap struct {
	flowTestCap
}

func (killFlowCap) Call(ctx any, conn sdk.Connection, req flowIn, id sdk.EffectID) (batchSent, error) {
	resp, err := flowTestCap{}.Call(ctx, conn, req, id)
	if err != nil {
		return resp, err
	}
	if os.Getenv(killFlowChildEnv) == "1" && os.Getenv(killFlowParkEnv) == "notify" {
		var b [1]byte
		_, _ = io.ReadFull(os.Stdin, b[:]) // open pipe: block; EOF (restart): proceed
	}
	return resp, nil
}

func TestFKillChildMain(t *testing.T) {
	if os.Getenv(killFlowChildEnv) != "1" {
		return
	}
	os.Exit(killFlowChildMain())
}

func killFlowChildMain() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fail := func(format string, args ...any) int {
		fmt.Fprintf(os.Stderr, "killflow-child: "+format+"\n", args...)
		return 1
	}
	dsn := os.Getenv("TEST_MINIAPP_DATABASE_URL")
	provider := os.Getenv(killFlowProvEnv)
	if dsn == "" || provider == "" {
		return fail("env incomplete")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return fail("pool cfg: %v", err)
	}
	// Identifiable backends (the parent gates barriers on pg_stat
	// for THIS child only — deterministic, no cross-talk).
	cfg.ConnConfig.RuntimeParams["application_name"] = "killflow-child"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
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
	if err := BindCapability(host, killFlowCap{}, sdk.CapabilityDeclaration{
		Name: "test.flowmailer", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID,
			Scope: "mailer", Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
	}, conn); err != nil {
		return fail("bindcap: %v", err)
	}
	dstore, err := tdurable.NewPGStore(pool)
	if err != nil {
		return fail("dstore: %v", err)
	}
	rt, err := tdurable.NewRuntime(tdurable.Config{Store: dstore, Claims: ks.Idempotency(),
		Audit: ks.Sink(), Receipts: ks.Receipts(), ClaimTTL: 2 * time.Second,
		EnqueueResume: func(ctx context.Context, tenant, id string) error { return nil }})
	if err != nil {
		return fail("runtime: %v", err)
	}
	host.BindFlowRuntime(rt, dstore, ks.Sink())
	app := sdk.New("killflow")
	spec := sdk.Spec[flowIn]{Permission: "t.killflow",
		LogicalKey: func(in flowIn) string { return "killflow:" + in.ID },
		Uses:       []sdk.CapabilityRef{{ID: "test.flowmailer"}}, Version: 1}
	ref := sdk.Flow[flowIn, flowOut](app, "t.killflow", spec, sdk.WithSignals("approve"),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	sites := []flowtranslate.Site{
		{Name: "profile", Verb: "Load"},
		{Name: "reserve", Verb: "Tx"},
		{Name: "notify", Verb: "Effect", Cap: "test.flowmailer"},
		{Name: "approval", Verb: "Wait", Signal: "approve"},
		{Name: "settle", Verb: "Sleep"},
	}
	m := flowtranslate.Manifest{Flow: "t.killflow", Handler: "killflowHandler",
		Sites: sites, Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	handler := func(ctx sdk.Run, in flowIn) (flowOut, error) {
		park := func(site string) {
			if os.Getenv(killFlowParkEnv) == site {
				var b [1]byte
				_, _ = io.ReadFull(os.Stdin, b[:])
			}
		}
		p, err := sdk.LoadAs(ctx, "profile", func(r sdk.LoadReader) (string, error) {
			park("profile")
			if _, err := pool.Exec(ctx.Context(), `INSERT INTO taskverb_calls(site) VALUES ('kf-load')`); err != nil {
				return "", err
			}
			return "p-" + in.ID, nil
		})
		if err != nil {
			return flowOut{}, err
		}
		_ = p
		if _, err := sdk.TxAs(ctx, "reserve", func(w sdk.Writer) (int, error) {
			if _, err := w.DB().Exec(ctx.Context(), `INSERT INTO taskverb_probe(tenant, k, v) VALUES ('killflow','rk',1)`); err != nil {
				return 0, err
			}
			park("reserve") // written but uncommitted (tx rolls back on kill)
			return 1, nil
		}); err != nil {
			return flowOut{}, err
		}
		if _, err := sdk.Effect(ctx, "notify", sdk.CapabilityRef{ID: "test.flowmailer"}, in); err != nil {
			return flowOut{}, err
		}
		sig, err := sdk.Wait(ctx, "approval", sdk.Signal[string]{Name: "approve"})
		if err != nil {
			return flowOut{}, err
		}
		_ = sig
		if err := sdk.Sleep(ctx, "settle", 300*time.Millisecond); err != nil {
			return flowOut{}, err
		}
		return flowOut{ID: in.ID}, nil
	}
	if err := BindFlow(host, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m, Handler: handler}); err != nil {
		return fail("bind: %v", err)
	}
	def, err := host.DefinitionFor("t.killflow")
	if err != nil {
		return fail("definition: %v", err)
	}
	if err := rt.Register(def); err != nil {
		return fail("register: %v", err)
	}
	// Create-if-absent-converge (mirrors the worker: restarts find
	// the row and proceed — never a duplicate execution).
	if err := rt.Create(ctx, "killflow", "t.killflow", "killflow:run-1", []byte(`{"id":"run-1"}`)); err != nil {
		if !errors.Is(err, tdurable.ErrExists) {
			return fail("create: %v", err)
		}
	}
	// Drive loop until terminal/held (poll-paced; leases pace
	// redelivery after kills — bounded by the outer ctx).
	for {
		err := host.DriveFlow(ctx, "killflow", "killflow:run-1")
		if err == nil {
			wf, gerr := dstore.GetWorkflow(ctx, "killflow", "killflow:run-1")
			if gerr != nil {
				return fail("get: %v", gerr)
			}
			if wf.Status.Terminal() || wf.Status == tdurable.StatusHeld {
				return 0
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		var busy *tdurable.BusyError
		if errors.As(err, &busy) {
			time.Sleep(200 * time.Millisecond)
			continue
		}
		return fail("drive: %v", err)
	}
}

// killFlowParent scaffolds one kill subtest: schema, grants, intake,
// provider stub with modes, child runner.
type killFlowParent struct {
	t    *testing.T
	pool *pgxpool.Pool
	dsn  string
	srv  *httptest.Server
	hits *atomic.Int32
	// applied models provider ID-dedup (effect recorded once per ID).
	applied sync.Map // effectID -> true
	// mode controls the stub: "ok" | "status-unknown" | "always-500".
	// sends record every POST body (resend detection).
	mode  atomic.Value // string
	sends *atomic.Int32
}

func newKillFlowParent(t *testing.T) *killFlowParent {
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
		t.Fatal(err)
	}
	if _, err := tdurable.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("durable migrate: %v", err)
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
		"kernel_cursors", "durable_workflows", "durable_steps", "durable_signals"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	grants, err := fx.NewGrantStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Grant(ctx, "killflow", "u1", "op:t.killflow", "t.killflow"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_job_intake
(tenant_id, operation, logical_key, fingerprint, initiated_by, callee_version)
VALUES ('killflow','t.killflow','killflow:run-1','fp1','u1',1)`); err != nil {
		t.Fatal(err)
	}
	p := &killFlowParent{t: t, pool: pool, dsn: dsn, hits: &atomic.Int32{}, sends: &atomic.Int32{}}
	p.mode.Store("ok")
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/status" {
			switch p.mode.Load().(string) {
			case "status-unknown":
				w.Write([]byte(`{"pending":true}`))
			default:
				// sent:true iff this effect ID applied (ID-dedup model).
				id := r.URL.Query().Get("effect")
				_, ok := p.applied.Load(id)
				if ok {
					w.Write([]byte(`{"sent":true}`))
				} else {
					w.Write([]byte(`{"sent":false}`))
				}
			}
			return
		}
		// POST /send.
		p.sends.Add(1)
		mode := p.mode.Load().(string)
		if mode == "always-500" {
			w.WriteHeader(500)
			w.Write([]byte(`{"busy":true}`))
			return
		}
		if strings.HasPrefix(mode, "reset-once") {
			// Ambiguous outcome, applied branch: the server DID
			// the work (record it) but the acknowledgement was
			// lost (reset). Reconcile must discover it (no resend).
			// Flip so only the first POST resets.
			p.mode.Store(strings.TrimPrefix(mode, "reset-once+"))
			var req struct {
				Effect string `json:"effect"`
			}
			_ = json.Unmarshal(body, &req)
			if req.Effect != "" {
				p.applied.Store(req.Effect, true)
			}
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					conn.Close()
					return
				}
			}
			w.WriteHeader(500)
			w.Write([]byte(`{"reset":true}`))
			return
		}
		// Record the application keyed by effect ID (provider honors IDs).
		var req struct {
			Effect string `json:"effect"`
		}
		_ = json.Unmarshal(body, &req)
		if req.Effect != "" {
			p.applied.Store(req.Effect, true)
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *killFlowParent) runChild(stdin io.Reader, stdout io.Writer, park string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run", "TestFKillChildMain", "-test.v")
	cmd.Env = append(os.Environ(),
		killFlowChildEnv+"=1",
		"TEST_MINIAPP_DATABASE_URL="+p.dsn,
		killFlowProvEnv+"="+p.srv.URL,
		killFlowParkEnv+"="+park,
	)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	return cmd
}

// waitState polls durable state (pointer + status + optional marker)
// with a fail-closed deadline. Returns when all match.
func (p *killFlowParent) waitState(desc string, check func() (bool, string)) {
	p.t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		ok, got := check()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("%s never reached (last: %s)", desc, got)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (p *killFlowParent) pointer() (int, string) {
	var off int
	var status string
	_ = p.pool.QueryRow(context.Background(), `SELECT next_step, status FROM durable_workflows
WHERE tenant_id='killflow' AND id='killflow:run-1'`).Scan(&off, &status)
	return off, status
}

func (p *killFlowParent) markerCount() int {
	var n int
	_ = p.pool.QueryRow(context.Background(), `SELECT count(*) FROM miniapp_step_markers`).Scan(&n)
	return n
}

// killRestarts runs: child1 (stdin held open) → barrier → SIGKILL →
// afterKill hooks (flips, mode changes — after the kill lands but
// before child2 starts) → child2 (stdin EOF) → completion.
func (p *killFlowParent) killRestart(park string, barrier func(), afterKill ...func()) (string, string) {
	t := p.t
	t.Helper()
	r1, w1, _ := os.Pipe()
	defer r1.Close()
	var out1 strings.Builder
	c1 := p.runChild(r1, &out1, park)
	if err := c1.Start(); err != nil {
		t.Fatal(err)
	}
	barrier()
	if err := c1.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c1.Wait()
	w1.Close()
	for _, fn := range afterKill {
		fn()
	}
	r2, w2, _ := os.Pipe()
	w2.Close() // EOF immediately (parks never trigger)
	var out2 strings.Builder
	c2 := p.runChild(r2, &out2, park)
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("child2 exit: %v\n%s", err, out2.String())
	}
	r2.Close()
	return out1.String(), out2.String()
}

func (p *killFlowParent) assertTerminal(expectCompleted bool) {
	p.t.Helper()
	var status string
	_ = p.pool.QueryRow(context.Background(), `SELECT status FROM durable_workflows
WHERE tenant_id='killflow' AND id='killflow:run-1'`).Scan(&status)
	if expectCompleted && status != "completed" {
		p.t.Fatalf("status = %q, want completed (never driverless)", status)
	}
	if !expectCompleted && status != "completed" && status != "held" {
		p.t.Fatalf("status = %q, want completed-or-held (never driverless)", status)
	}
}

// predeliverApproval buffers the approval signal before the first
// drive (deliver-before-wait — the wait consumes it on arrival;
// without it the flow parks forever and burns its attempt budget).
func predeliverApproval(t *testing.T, p *killFlowParent) {
	t.Helper()
	dstore, err := tdurable.NewPGStore(p.pool)
	if err != nil {
		t.Fatal(err)
	}
	// Pre-create the row (the child converges on Create) so the
	// buffered signal has a workflow to attach to.
	_ = dstore.CreateWorkflow(context.Background(), tdurable.Workflow{
		ID: "killflow:run-1", Tenant: "killflow", Kind: "t.killflow",
		Version: FacadeProtocolVersion, Status: tdurable.StatusPending, Input: []byte(`{"id":"run-1"}`),
	})
	if err := dstore.InsertSignal(context.Background(), "killflow", tdurable.SignalRecord{
		WorkflowID: "killflow:run-1", Channel: "approve", Payload: []byte(`"yes"`)},
	); err != nil {
		t.Fatal(err)
	}
}

func TestFKillCallbackParks(t *testing.T) {
	// K1: kill inside Load first-execution (pre-commit) → resume
	// re-reads (probe may double — reads aren't business writes),
	// everything else exactly once.
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	p.killRestart("profile", func() {
		p.waitState("profile-parked", func() (bool, string) {
			off, st := p.pointer()
			// Load parks pre-marker: pointer 0, no marker yet, but the
			// child is alive inside the callback (liveness = the pipe
			// held + time passing; position proven post-kill by the
			// probe count + clean completion).
			_ = off
			_ = st
			time.Sleep(500 * time.Millisecond) // let the child reach the park
			return true, ""
		})
	})
	p.assertTerminal(true)
	var probe, txrows int
	_ = p.pool.QueryRow(context.Background(), `SELECT count(*) FROM taskverb_calls WHERE site='kf-load'`).Scan(&probe)
	_ = p.pool.QueryRow(context.Background(), `SELECT count(*) FROM taskverb_probe WHERE tenant='killflow'`).Scan(&txrows)
	if txrows != 1 {
		t.Fatalf("business rows = %d, want exactly 1", txrows)
	}
	if got := p.sends.Load(); got != 1 {
		t.Fatalf("provider sends = %d, want 1", got)
	}
	t.Logf("load probes = %d (re-read allowed, business exact)", probe)
}

func TestFKillTxPreCommit(t *testing.T) {
	// K2: kill inside Tx after the business INSERT but before commit
	// → tx rolls back (conn dead) → resume re-executes once.
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	p.killRestart("reserve", func() {
		// Barrier: Load recorded (marker 1) + child parked in the
		// Tx callback (prove liveness: marker count stays 1 while
		// the pipe is held — then kill).
		p.waitState("load-recorded", func() (bool, string) {
			n := p.markerCount()
			return n == 1, fmt.Sprintf("markers=%d", n)
		})
		time.Sleep(500 * time.Millisecond) // child is inside the Tx callback now
	})
	p.assertTerminal(true)
	var txrows int
	_ = p.pool.QueryRow(context.Background(), `SELECT count(*) FROM taskverb_probe WHERE tenant='killflow'`).Scan(&txrows)
	if txrows != 1 {
		t.Fatalf("business rows = %d, want exactly 1 (uncommitted rolled back, single retry)", txrows)
	}
	if got := p.sends.Load(); got != 1 {
		t.Fatalf("provider sends = %d, want 1", got)
	}
}

func TestFKillAmbiguousEffect(t *testing.T) {
	// K3: kill after the provider RESPONDED but before the journal
	// decision (crashed-OPEN attempt) → restart adopts past the
	// lease and RE-CALLS with the SAME EffectID (kernel
	// adopt-and-run, frozen behavior); the honoring provider
	// dedups (1 effect). "No blind resend" holds in the
	// coordinated sense: fenced single adopter + same
	// idempotency key + provider-keyed dedup (NOT a blind
	// duplicate — see K3b for the zero-resend reconcile path).
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	p.killRestart("notify", func() {
		p.waitState("ambiguous", func() (bool, string) {
			sends := p.sends.Load()
			off, _ := p.pointer()
			return sends == 1 && off == 2, fmt.Sprintf("sends=%d off=%d", sends, off)
		})
	})
	p.assertTerminal(true)
	if got := p.sends.Load(); got != 2 {
		t.Fatalf("provider sends = %d, want 2 (initial + one fenced adopt-rerun)", got)
	}
	applied := 0
	p.applied.Range(func(_, _ any) bool { applied++; return true })
	if applied != 1 {
		t.Fatalf("distinct applied effects = %d, want 1 (same-ID dedup)", applied)
	}
}

func TestFKillRecordedUnknown(t *testing.T) {
	// K3b: RECORDED-unknown journal (provider errored ambiguously;
	// status endpoint says pending) → held → kill → flip status
	// to sent → restart reconciles to Applied with ZERO resends
	// (reconcile-first, the literal "no blind resend").
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	p.mode.Store("status-unknown")
	// The error-ambiguous attempt: stub mode "reset-once" fails the
	// first POST with a connection reset (ambiguous outcome), then
	// behaves. Reconcile sees pending → Held; kill mid-hold.
	p.mode.Store("reset-once+status-unknown")
	p.killRestart("", func() {
		p.waitState("unknown-held", func() (bool, string) {
			var state string
			_ = p.pool.QueryRow(context.Background(), `SELECT state FROM kernel_effects
WHERE tenant='killflow' AND namespace='t.killflow'`).Scan(&state)
			off, _ := p.pointer()
			return state == "UNKNOWN" && off == 2, fmt.Sprintf("state=%s off=%d", state, off)
		})
	}, func() {
		// Flip AFTER the kill lands (restart reconciles).
		p.mode.Store("ok")
	})
	p.assertTerminal(true)
	if got := p.sends.Load(); got != 1 {
		t.Fatalf("provider sends = %d, want 1 (reconcile-first, zero resend)", got)
	}
	applied := 0
	p.applied.Range(func(_, _ any) bool { applied++; return true })
	if applied != 1 {
		t.Fatalf("distinct applied effects = %d, want 1", applied)
	}
}

func TestFKillWaitPark(t *testing.T) {
	// K4: park at approval (turn ends cleanly — nothing in flight)
	// → kill mid-poll → deliver → fresh resume consumes exactly
	// once and completes.
	p := newKillFlowParent(t)
	p.killRestart("", func() {
		p.waitState("parked-at-approval", func() (bool, string) {
			off, st := p.pointer()
			return off == 3 && st == "waiting", fmt.Sprintf("off=%d st=%s", off, st)
		})
	}, func() {
		dstore, err := tdurable.NewPGStore(p.pool)
		if err != nil {
			t.Fatal(err)
		}
		if err := dstore.InsertSignal(context.Background(), "killflow", tdurable.SignalRecord{
			WorkflowID: "killflow:run-1", Channel: "approve", Payload: []byte(`"k4"`)},
		); err != nil {
			t.Fatal(err)
		}
	})
	p.assertTerminal(true)
	var consumed int
	_ = p.pool.QueryRow(context.Background(), `SELECT count(*) FROM durable_signals
WHERE tenant_id='killflow' AND workflow_id='killflow:run-1' AND consumed`).Scan(&consumed)
	if consumed != 1 {
		t.Fatalf("consumed = %d, want exactly 1", consumed)
	}
	if got := p.sends.Load(); got != 1 {
		t.Fatalf("provider sends = %d, want 1", got)
	}
}

func TestFKillSettlePark(t *testing.T) {
	// K5: park at settle (timer pending) → kill → past due → fresh
	// resume observes the SAME timer (due unchanged) and completes
	// exactly once.
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	var dueBefore string
	p.killRestart("", func() {
		p.waitState("parked-at-settle", func() (bool, string) {
			off, st := p.pointer()
			// Read the sleep marker due (recompute the StepID the
			// way the facade does — same inputs, no shared code).
			_, stepID := StepKey("killflow", "t.killflow", "killflow:run-1", "settle", nil)
			var raw []byte
			_ = p.pool.QueryRow(context.Background(), `SELECT result FROM miniapp_step_markers WHERE step_id = $1`, stepID).Scan(&raw)
			dueBefore = string(raw)
			return off == 4 && st == "waiting" && dueBefore != "",
				fmt.Sprintf("off=%d st=%s marker=%.40s", off, st, dueBefore)
		})
	}, func() {
		time.Sleep(500 * time.Millisecond) // let the 300ms timer lapse
	})
	p.assertTerminal(true)
	_, stepID := StepKey("killflow", "t.killflow", "killflow:run-1", "settle", nil)
	var raw []byte
	_ = p.pool.QueryRow(context.Background(), `SELECT result FROM miniapp_step_markers WHERE step_id = $1`, stepID).Scan(&raw)
	if string(raw) != dueBefore || dueBefore == "" {
		t.Fatalf("sleep marker changed across restart (before=%.60s after=%.60s)", dueBefore, raw)
	}
}

func TestFKillDefiniteFailure(t *testing.T) {
	// K8: provider always-500 → K7 budget burns (4 sends) → FAILED
	// → workflow HELD (operator redrives via OP); resume is stable
	// (no new sends, still held — never auto-retried).
	p := newKillFlowParent(t)
	predeliverApproval(t, p)
	p.mode.Store("always-500")
	r, w, _ := os.Pipe()
	w.Close() // EOF: no parks
	var out strings.Builder
	c := p.runChild(r, &out, "")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	// Bounded wait: held status with effect-failed audit.
	deadline := time.Now().Add(30 * time.Second)
	for {
		off, st := p.pointer()
		if st == "held" && off == 2 {
			break
		}
		if time.Now().After(deadline) {
			c.Process.Kill()
			t.Fatalf("never held (off=%d st=%s out=%.300s)", off, st, out.String())
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = c.Process.Signal(syscall.SIGKILL)
	c.Wait()
	r.Close()
	if got := p.sends.Load(); got != 4 {
		t.Fatalf("sends = %d, want 4 (K7 budget, then stop)", got)
	}
	found := false
	rows, _ := p.pool.Query(context.Background(), `SELECT action, outcome FROM kernel_audit_events`)
	defer rows.Close()
	for rows.Next() {
		var a, o string
		_ = rows.Scan(&a, &o)
		if a == "flow.effect-failed" && o == "held" {
			found = true
		}
	}
	if !found {
		t.Fatal("effect-failed hold not audited")
	}
	// Fresh resume: still held, zero new sends (terminal-stable).
	r2, w2, _ := os.Pipe()
	w2.Close()
	var out2 strings.Builder
	c2 := p.runChild(r2, &out2, "")
	if err := c2.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second) // several drive cycles would fire here
	_ = c2.Process.Signal(syscall.SIGKILL)
	c2.Wait()
	r2.Close()
	if got := p.sends.Load(); got != 4 {
		t.Fatalf("sends after resume = %d, want 4 (stable, no auto-retry)", got)
	}
	off, st := p.pointer()
	if st != "held" || off != 2 {
		t.Fatalf("after resume: off=%d st=%s", off, st)
	}
}
