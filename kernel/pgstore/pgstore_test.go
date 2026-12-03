package pgstore

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-kernel/audit"
	"github.com/PithomLabs/miniapp-kernel/authz"
	"github.com/PithomLabs/miniapp-kernel/idempotency"
	"github.com/PithomLabs/miniapp-kernel/journal"
	"github.com/PithomLabs/miniapp-kernel/kerneltest"
	"github.com/PithomLabs/miniapp-kernel/minirun"
	"github.com/PithomLabs/miniapp-kernel/receipts"
)

// testDSN requires an explicit scratch database. Without
// KERNEL_TEST_DATABASE_URL the adapter suite SKIPs honestly.
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("KERNEL_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("KERNEL_TEST_DATABASE_URL unset: adapter proof pending")
	}
	return dsn
}

func testStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	ctx := context.Background()
	st, err := Open(ctx, testDSN(t))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st, ctx
}

// TestK4AuditPostgres runs the K4 conformance suite against the
// canonical adapter. The reader queries via Pool directly: tests
// are not Miniapps, and the sink itself stays append-only.
func TestK4AuditPostgres(t *testing.T) {
	st, ctx := testStore(t)
	// The conformance suite uses a fixed tenant; start clean (scratch
	// database, test-only truncate — Miniapp code never truncates).
	if _, err := st.pool.Exec(ctx, `TRUNCATE kernel_audit_events`); err != nil {
		t.Fatal(err)
	}
	sink := st.Sink()
	read := func() []audit.Event {
		rows, err := st.pool.Query(ctx,
			`SELECT tenant, actor, action, outcome, details, at, object, correlation_id, provenance, digest
			 FROM kernel_audit_events ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []audit.Event
		for rows.Next() {
			var e audit.Event
			var details []byte
			if err := rows.Scan(&e.Tenant, &e.Actor, &e.Action, &e.Outcome, &details, &e.At,
				&e.Object, &e.CorrelationID, &e.Provenance, &e.Digest); err != nil {
				t.Fatal(err)
			}
			e.Details = map[string]string{}
			if err := json.Unmarshal(details, &e.Details); err != nil {
				t.Fatal(err)
			}
			out = append(out, e)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	kerneltest.CheckAuditSink(t, "pg", sink, read)
}

// TestK6IdempotencyPostgres runs the K6 suite against the adapter.
func TestK6IdempotencyPostgres(t *testing.T) {
	st, ctx := testStore(t)
	// Fixed suite keys ("op-1", "race") collide across runs on a
	// persistent scratch DB; start clean (test-only truncate).
	if _, err := st.pool.Exec(ctx, `TRUNCATE kernel_idempotency`); err != nil {
		t.Fatal(err)
	}
	kerneltest.CheckIdempotencyStore(t, "pg", func() idempotency.Store {
		return st.Idempotency()
	})
}

// TestMigrateIdempotent proves boot-time migration is re-runnable.
func TestMigrateIdempotent(t *testing.T) {
	st, ctx := testStore(t)
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
}

// TestK6FencesPostgres runs the fenced-lease suite against the adapter.
func TestK6FencesPostgres(t *testing.T) {
	st, ctx := testStore(t)
	if _, err := st.pool.Exec(ctx, `TRUNCATE kernel_idempotency`); err != nil {
		t.Fatal(err)
	}
	kerneltest.CheckFencedLeases(t, "pg", func() idempotency.Store {
		return st.Idempotency()
	})
}

// TestAdoptSQLUsesDBTime pins the single-now() construction: the
// Adopt/Renew/Claim statements reference now() and take no Go
// timestamp parameter (worker-local skew cannot enter the decision).
// A source pin, deliberately: PG clock immunity is structural, and
// this test fails the moment a timestamp parameter creeps in.
func TestAdoptSQLUsesDBTime(t *testing.T) {
	raw, err := os.ReadFile("pgstore.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	for _, fn := range []string{
		"func (st *IdempotencyStore) Claim",
		"func (st *IdempotencyStore) Adopt",
		"func (st *IdempotencyStore) Renew",
	} {
		start := strings.Index(src, fn)
		if start < 0 {
			t.Fatalf("%s not found", fn)
		}
		rest := src[start:]
		end := strings.Index(rest[len(fn):], "\nfunc ")
		block := rest
		if end >= 0 {
			block = rest[:len(fn)+end]
		}
		if !strings.Contains(block, "now()") {
			t.Fatalf("%s: no now() reference", fn)
		}
		if strings.Contains(block, "time.Time") {
			t.Fatalf("%s: takes a timestamp parameter", fn)
		}
	}
}

// TestMigrateConcurrentFirstBoot pins the V1 boot contract: N
// parallel first-boots against a bare database all succeed and the
// schema converges (single-flight via the advisory lock).
func TestMigrateConcurrentFirstBoot(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, testDSN(t))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(st.Close)
	// Bare database: drop every Kernel table (test-only; scratch DB).
	for _, table := range []string{"kernel_cursors", "kernel_receipts", "kernel_attempts", "kernel_effects", "kernel_idempotency", "kernel_audit_events", "kernel_schema_migrations"} {
		if _, err := st.pool.Exec(ctx, `DROP TABLE IF EXISTS `+table); err != nil {
			t.Fatal(err)
		}
	}
	const n = 8
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = st.Migrate(ctx)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("migrator %d: %v", i, err)
		}
	}
	var count int
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("version rows: %v", err)
	}
	if count == 0 {
		t.Fatal("no migrations recorded after concurrent boot")
	}
}

// TestK5JournalPostgres runs the K5 suite against the canonical adapter.
func TestK5JournalPostgres(t *testing.T) {
	st, ctx := testStore(t)
	// Fixed suite keys collide across runs; start clean.
	if _, err := st.pool.Exec(ctx, `TRUNCATE kernel_attempts, kernel_effects`); err != nil {
		t.Fatal(err)
	}
	kerneltest.CheckJournal(t, "pg", func() journal.Store {
		return st.Journal()
	})
}

// TestK8ReceiptsPostgres runs the K8 suite against the adapter.
func TestK8ReceiptsPostgres(t *testing.T) {
	st, ctx := testStore(t)
	if _, err := st.pool.Exec(ctx, `TRUNCATE kernel_receipts`); err != nil {
		t.Fatal(err)
	}
	kerneltest.CheckReceipts(t, "pg", func() receipts.Store {
		return st.Receipts()
	})
}

// pgRunnerStores assembles the runner bundle over the canonical
// adapter (same pool, same migrations — the one-store invariant),
// with the suite's authz grant allowed.
func pgRunnerStores(st *Store) *minirun.Stores {
	return &minirun.Stores{
		Idempotency: st.Idempotency(),
		Journal:     st.Journal(),
		Receipts:    st.Receipts(),
		Audit:       st.Sink(),
		Cursors:     st.Cursors(),
		Authz: authz.NewStaticPolicy([]authz.Grant{
			{Subject: "owner", Object: "campaign:7", Operation: "send"},
		}),
		Atomic: st,
	}
}

func truncateRunner(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	for _, table := range []string{"kernel_cursors", "kernel_receipts", "kernel_attempts", "kernel_effects", "kernel_idempotency", "kernel_audit_events"} {
		if _, err := st.pool.Exec(ctx, `TRUNCATE `+table); err != nil {
			t.Fatal(err)
		}
	}
}

// TestTickPostgres runs the Class B suite against the adapter.
func TestTickPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckTick(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestBatchPostgres runs the Class C suite against the adapter.
func TestBatchPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatch(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestDoEffectPostgres runs the effect-composition suite.
func TestDoEffectPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckDoEffect(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestTickRedrivePostgres runs the tick crash-recovery suite.
func TestTickRedrivePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckTickRedrive(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestDoEffectFencesPostgres runs the fenced-effect suite.
func TestDoEffectFencesPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckDoEffectFences(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestCursorPostgres runs the versioned-cursor suite.
func TestCursorPostgres(t *testing.T) {
	st, ctx := testStore(t)
	if _, err := st.pool.Exec(ctx, `TRUNCATE kernel_cursors`); err != nil {
		t.Fatal(err)
	}
	kerneltest.CheckCursor(t, "pg", func() minirun.CursorStore {
		return st.Cursors()
	})
}

// TestBatchRedrivePostgres runs the redrive suite.
func TestBatchRedrivePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatchRedrive(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestEvidenceFailurePostgres runs the evidence-failure suite.
func TestEvidenceFailurePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckEvidenceFailure(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestBatchKeyIsolationPostgres runs the key-isolation suite.
func TestBatchKeyIsolationPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatchKeyIsolation(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	})
}

// TestTickClosedPool pins DB-unavailability behavior: a dead store
// fails the tick before anything runs (fail closed — the handler
// never executes, so recovery needs no operator SQL once the
// database is back: the unclaimed key is simply claimable).
func TestTickClosedPool(t *testing.T) {
	st, ctx := testStore(t)
	st.Close()
	s := pgRunnerStores(st)
	ran := false
	_, _, err := minirun.Tick(ctx, s, "t", "ns", "dead-1", "op",
		minirun.TickPolicy{Await: time.Second, Lease: time.Minute},
		func(minirun.HandlerCtx) ([]byte, error) {
			ran = true
			return []byte("v"), nil
		})
	if err == nil || ran {
		t.Fatalf("closed-pool tick ran=%v err=%v", ran, err)
	}
}

// readRunnerAudit reads the audit table via Pool directly (tests are
// not Miniapps; the sink itself stays append-only). Callers filter
// by subtest key — one Test shares its truncated tables.
func readRunnerAudit(t *testing.T, st *Store) func(*minirun.Stores) []audit.Event {
	t.Helper()
	ctx := context.Background()
	return func(*minirun.Stores) []audit.Event {
		rows, err := st.pool.Query(ctx,
			`SELECT tenant, actor, action, outcome, details, at, object, correlation_id, provenance, digest
			 FROM kernel_audit_events ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []audit.Event
		for rows.Next() {
			var e audit.Event
			var details []byte
			if err := rows.Scan(&e.Tenant, &e.Actor, &e.Action, &e.Outcome, &details, &e.At,
				&e.Object, &e.CorrelationID, &e.Provenance, &e.Digest); err != nil {
				t.Fatal(err)
			}
			e.Details = map[string]string{}
			if err := json.Unmarshal(details, &e.Details); err != nil {
				t.Fatal(err)
			}
			out = append(out, e)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
}

// TestAuthorizedLifecyclePostgres runs the RU-R4 lifecycle suite.
func TestAuthorizedLifecyclePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckAuthorizedLifecycle(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}

// TestAtomicRacePostgres runs the closure-1 race suite.
func TestAtomicRacePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckAtomicRace(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}

// TestAtomicCrashPostgres runs the bundle crash-recovery suite.
func TestAtomicCrashPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckAtomicCrash(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}

// TestSuccessReadbacksPostgres runs the §9 read-back suite.
func TestSuccessReadbacksPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckSuccessReadbacks(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}
