package execb

// AP1-B Task verb conformance (ADR-0018): Load record/replay,
// Tx atomicity, Start binding, aggregate serialization, BusinessError
// mapping. DB legs need TEST_MINIAPP_DATABASE_URL. Reuses the B1
// world (pool, fx driver, execa executor, river client).

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"

	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func verbsWorld(t *testing.T) *b1World {
	t.Helper()
	w := newB1World(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if _, err := w.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS taskverb_probe
(tenant TEXT NOT NULL, k TEXT NOT NULL, v INT NOT NULL, PRIMARY KEY (tenant, k))`); err != nil {
		t.Fatalf("probe ddl: %v", err)
	}
	if _, err := w.pool.Exec(ctx, `TRUNCATE taskverb_probe`); err != nil {
		t.Fatalf("probe truncate: %v", err)
	}
	return w
}

type verbIn struct {
	ID string `json:"id"`
}

func permFor(op string) authz.Permission {
	return authz.Permission{Subject: "u1", Object: "op:" + op, Operation: "t.verb"}
}

func bindVerbJob(t *testing.T, w *b1World, handler TaskHandler[verbIn], keyed bool) {
	t.Helper()
	app := sdk.New("verbs")
	spec := sdk.Spec[verbIn]{Permission: "t.verb",
		LogicalKey: func(in verbIn) string { return "v:" + in.ID }, Version: 1}
	if keyed {
		spec.KeyedBy = func(in verbIn) sdk.Aggregate { return sdk.Aggregate{Type: "acct", ID: "a1"} }
	}
	ref := sdk.Job[verbIn](app, "t.verb", spec, func(ctx sdk.Task, in verbIn) error { return nil })
	if err := BindJob(w.host, app, JobBinding[verbIn]{Ref: ref, Spec: spec, Handler: handler}); err != nil {
		t.Fatal(err)
	}
}

// TestInvokeRefusesAmbientTenantMismatch: the explicit invocation identity
// (worker: verified intake row) must agree with the ambient channel; a
// confused deputy is refused before any handler runs.
func TestInvokeRefusesAmbientTenantMismatch(t *testing.T) {
	w := verbsWorld(t)
	bindVerbJob(t, w, func(ctx sdk.Task, in verbIn) error { return nil }, false)
	ctx := tenantctx.Install(context.Background(), "tenB", "u1")
	err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "m1"})
	if err == nil || !strings.Contains(err.Error(), "identity refused") {
		t.Fatalf("ambient mismatch = %v, want identity refusal", err)
	}
	// Same tenant, contradictory principal: refused too (assurance from the
	// old principal must never survive a principal replacement).
	ctx2 := tenantctx.InstallAssurance(
		tenantctx.Install(context.Background(), "ten1", "attacker"), "workload", "oidc")
	err = w.host.Invoke(ctx2, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "m2"})
	if err == nil || !strings.Contains(err.Error(), "identity refused") {
		t.Fatalf("ambient principal mismatch = %v, want identity refusal", err)
	}
}

// TestLoadTxRefusesWrite: the Owner-approved read-only Load transaction is a
// real backstop, not an interface claim. A write smuggled through the handler's
// ReadOnlyDB fails and persists nothing.
func TestLoadTxRefusesWrite(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	handler := func(ctx sdk.Task, in verbIn) error {
		_, err := sdk.LoadAs[int](ctx, "load-write", func(r sdk.LoadReader) (int, error) {
			rows, err := r.DB().Query(ctx.Context(),
				`INSERT INTO taskverb_probe (tenant, k, v) VALUES ('ten1', 'smuggled', 1)`)
			if err != nil {
				return 0, err
			}
			for rows.Next() {
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return 0, err
			}
			return 1, nil
		})
		return err
	}
	bindVerbJob(t, w, handler, false)
	err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "ro1"})
	if err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Fatalf("load write = %v, want a read-only refusal", err)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("probe rows = %d, want 0 (read-only tx must persist nothing)", n)
	}
}

func TestLoadRecordReplay(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	reads := 0
	mkHandler := func() TaskHandler[verbIn] {
		return func(ctx sdk.Task, in verbIn) error {
			v, err := sdk.LoadAs[int](ctx, "load-n", func(r sdk.LoadReader) (int, error) {
				reads++
				var one int
				if err := r.DB().QueryRow(ctx.Context(), `SELECT 41 + 1`).Scan(&one); err != nil {
					return 0, err
				}
				if r.Now().IsZero() {
					return 0, errors.New("zero Now")
				}
				_ = r.NewID()
				return one, nil
			})
			if err != nil {
				return err
			}
			if v != 42 {
				return errors.New("bad value")
			}
			return nil
		}
	}
	bindVerbJob(t, w, mkHandler(), false)
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "l1"}); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatalf("reads = %d", reads)
	}
	// Redelivery replays the record (readFn NOT re-run).
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "l1"}); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatalf("reads after redelivery = %d (want no re-read)", reads)
	}
}

func TestLoadNewIDDeterministic(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	var first, second []string
	mk := func(slot *[]string) TaskHandler[verbIn] {
		return func(ctx sdk.Task, in verbIn) error {
			_, err := sdk.LoadAs[string](ctx, "load-id", func(r sdk.LoadReader) (string, error) {
				*slot = append(*slot, r.NewID(), r.NewID())
				return "ok", nil
			})
			return err
		}
	}
	bindVerbJob(t, w, mk(&first), false)
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "a"}); err != nil {
		t.Fatal(err)
	}
	// A DIFFERENT logical key re-executes (no record) with the SAME
	// site: IDs must differ across executions...
	bindVerbJob(t, w, mk(&second), false)
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "b"}); err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || len(second) != 2 {
		t.Fatalf("slots = %v / %v", first, second)
	}
	if first[0] == first[1] {
		t.Fatal("sequence collision within one execution")
	}
	if first[0] == second[0] || first[1] == second[1] {
		t.Fatal("cross-execution ID collision")
	}
	// ...while a crash-retry simulation (fresh reader, same
	// identity) re-derives IDENTICAL IDs (replay identity).
	r1 := &loadReader{idBase: idBase("t", "op", "k", "s")}
	r2 := &loadReader{idBase: idBase("t", "op", "k", "s")}
	if r1.NewID() != r2.NewID() || r1.NewID() != r2.NewID() {
		t.Fatal("re-execution IDs diverged (replay identity broken)")
	}
}

func TestLoadRefusals(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	// Malformed fn shape (not func(LoadReader)(T,error)).
	bindVerbJob(t, w, func(ctx sdk.Task, in verbIn) error {
		_, err := sdk.Load(ctx, "s", 42)
		return err
	}, false)
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "x"}); err == nil ||
		!strings.Contains(err.Error(), "func(sdk.LoadReader)") {
		t.Fatalf("malformed fn err = %v", err)
	}
}

func TestTxAtomicAndReplay(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	var runs int
	mkHandler := func(fail bool) TaskHandler[verbIn] {
		return func(ctx sdk.Task, in verbIn) error {
			_, err := sdk.TxAs[int](ctx, "tx-write", func(wr sdk.Writer) (int, error) {
				runs++
				if sdk.TenantOf(wr) != "ten1" || sdk.PrincipalOf(wr) != "u1" {
					return 0, errors.New("task tx identity lost: " + sdk.TenantOf(wr) + "/" + sdk.PrincipalOf(wr))
				}
				if _, err := wr.DB().Exec(ctx.Context(), `INSERT INTO taskverb_probe(tenant, k, v) VALUES ('ten1','k1',1)`); err != nil {
					return 0, err
				}
				if fail {
					return 0, errors.New("boom")
				}
				return 7, nil
			})
			return err
		}
	}
	bindVerbJob(t, w, mkHandler(true), false)
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "t1"}); err == nil {
		t.Fatal("failing Tx accepted")
	}
	// Neither the business row NOR the marker survived.
	var n int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe`).Scan(&n)
	if n != 0 {
		t.Fatalf("probe rows after rollback = %d", n)
	}
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_step_markers`).Scan(&n)
	if n != 0 {
		t.Fatalf("markers after rollback = %d", n)
	}
	// Success commits both atomically. NOTE: the failed attempt's
	// K6 lease is still live (leases pace redrives BY DESIGN), so
	// the immediate redelivery holds — poll past the lapse with a
	// real-state barrier (bounded), then proceed. Held-here is
	// CORRECT pacing, not a bug (see ap1-bmark-v1.log).
	bindVerbJob(t, w, mkHandler(false), false)
	waitExecutable(t, w, verbIn{ID: "t1"})
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "t1"}); err != nil {
		t.Fatal(err)
	}
	if runs != 2 { // 1 failed + 1 success (failed run left no marker)
		t.Fatalf("runs = %d", runs)
	}
	// Redelivery replays (no re-execution, no duplicate row).
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "t1"}); err != nil {
		t.Fatal(err)
	}
	if runs != 2 {
		t.Fatalf("runs after redelivery = %d (want no re-execution)", runs)
	}
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM taskverb_probe`).Scan(&n)
	if n != 1 {
		t.Fatalf("probe rows = %d, want 1", n)
	}
}

// waitExecutable polls K6 Lookup until the step is not lease-held
// (bounded 30s on real K6 state — the deterministic redelivery
// barrier). READ-ONLY polling: claiming here would adopt the lease
// itself and wedge the very Invoke under test.
func waitExecutable(t *testing.T, w *b1World, in verbIn) {
	t.Helper()
	key, _ := StepKey("ten1", "t.verb", "v:"+in.ID, "tx-write", nil)
	deadline := time.Now().Add(30 * time.Second)
	for {
		out, err := w.k6.Lookup(context.Background(), key)
		if err != nil || out.Completed || out.Failed || time.Now().After(out.LeaseUntil) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("step never executable")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestTxStartBound(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	// Commander bound (from newB1World's execa): Start inside Tx works.
	w.host.BindCommander(w.exec)
	var gotRef string
	bindVerbJob(t, w, func(ctx sdk.Task, in verbIn) error {
		_, err := sdk.TxAs[string](ctx, "tx-start", func(wr sdk.Writer) (string, error) {
			ref, err := sdk.Start(wr, "s", w.jobRef, followupIn{OrderID: in.ID})
			if err != nil {
				return "", err
			}
			gotRef = ref
			return ref, nil
		})
		return err
	}, false)
	if err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "st1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotRef, "v1:") {
		t.Fatalf("ref = %q", gotRef)
	}
	var jobs int
	_ = w.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind='miniapp.job'`).Scan(&jobs)
	if jobs != 1 {
		t.Fatalf("jobs = %d, want 1", jobs)
	}
}

func TestTxStartUnboundPanics(t *testing.T) {
	w := verbsWorld(t) // NOTE: no BindCommander
	ctx := context.Background()
	bindVerbJob(t, w, func(ctx sdk.Task, in verbIn) error {
		_, err := sdk.TxAs[string](ctx, "tx-start", func(wr sdk.Writer) (string, error) {
			_, err := sdk.Start(wr, "s", w.jobRef, followupIn{OrderID: in.ID})
			return "", err
		})
		return err
	}, false)
	err := w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "st2"})
	if err == nil || !strings.Contains(err.Error(), "executor-bound Writer") {
		t.Fatalf("unbound Start err = %v", err)
	}
}

func TestInvokeAggregateSerializes(t *testing.T) {
	w := verbsWorld(t)
	ctx := context.Background()
	// Bound ONCE (production never rebinds; the earlier shape
	// rebound mid-flight, racing Invoke's registry read). The
	// handler records per-input intervals under a mutex.
	var mu sync.Mutex
	starts := map[string]time.Time{}
	ends := map[string]time.Time{}
	bindVerbJob(t, w, func(ctx sdk.Task, in verbIn) error {
		mu.Lock()
		starts[in.ID] = time.Now()
		mu.Unlock()
		time.Sleep(500 * time.Millisecond)
		mu.Lock()
		ends[in.ID] = time.Now()
		mu.Unlock()
		return nil
	}, true)
	done := make(chan error, 2)
	go func() { done <- w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "g1"}) }()
	go func() { done <- w.host.Invoke(ctx, "t.verb", "ten1", "u1", permFor("t.verb"), verbIn{ID: "g2"}) }()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	latestStart := starts["g1"]
	if starts["g2"].After(latestStart) {
		latestStart = starts["g2"]
	}
	earliestEnd := ends["g1"]
	if ends["g2"].Before(earliestEnd) {
		earliestEnd = ends["g2"]
	}
	if latestStart.Before(earliestEnd.Add(-100 * time.Millisecond)) {
		t.Fatalf("aggregate overlap: %v %v %v %v", starts["g1"], ends["g1"], starts["g2"], ends["g2"])
	}
}
