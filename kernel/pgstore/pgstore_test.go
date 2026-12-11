package pgstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
	"github.com/PithomLabs/miniapp-studio/kernel/kerneltest"
	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/PithomLabs/miniapp-studio/kernel/receipts"
)

// testDSN requires an explicit scratch database. Without
// KERNEL_TEST_DATABASE_URL the adapter suite SKIPs honestly.
// A SET url must pass the destructive-test endpoint guard
// (endpoint_guard_test.go) — a prod/shared/unverifiable
// target fails hard, never truncates.
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("KERNEL_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("KERNEL_TEST_DATABASE_URL unset: adapter proof pending")
	}
	requireScratchEndpoint(t, dsn)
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
	for _, table := range []string{"kernel_cursors", "kernel_receipts", "kernel_attempts", "kernel_effects", "kernel_idempotency", "kernel_audit_events", "kernel_schema_migrations", "kernel_tick_controls"} {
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
		Idempotency:  st.Idempotency(),
		Journal:      st.Journal(),
		Receipts:     st.Receipts(),
		Audit:        st.Sink(),
		Cursors:      st.Cursors(),
		TickControls: st.TickControls(),
		Authz: authz.NewStaticPolicy([]authz.Grant{
			{Subject: "owner", Object: "campaign:7", Operation: "send"},
		}),
		Atomic:    st,
		Lifecycle: st,
	}
}

func truncateRunner(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	for _, table := range []string{"kernel_cursors", "kernel_receipts", "kernel_attempts", "kernel_effects", "kernel_idempotency", "kernel_audit_events", "kernel_tick_controls"} {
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
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

// TestBatchPostgres runs the Class C suite against the adapter.
func TestBatchPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatch(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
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
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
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
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

// TestEvidenceFailurePostgres runs the evidence-failure suite.
func TestEvidenceFailurePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckEvidenceFailure(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

// TestBatchKeyIsolationPostgres runs the key-isolation suite.
func TestBatchKeyIsolationPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatchKeyIsolation(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

// TestTickClosedPool pins DB-unavailability behavior: a dead store
// fails the tick before anything runs (fail closed — the handler
// never executes, so recovery needs no operator SQL once the
// database is back: the unclaimed key is simply claimable).
func TestTickClosedPool(t *testing.T) {
	st, ctx := testStore(t)
	st.Close()
	s := kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	ran := false
	_, _, err := minirun.Tick(ctx, s, "t", "ns", "dead-1", "op",
		minirun.TickPolicy{Await: time.Second, Lease: time.Minute, MaxDuration: time.Minute},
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
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	}, readRunnerAudit(t, st))
}

// TestTickAuthzPostgres runs the Class B entry/adopt authz suite.
func TestTickAuthzPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckTickAuthz(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}

// TestBatchAuthzPostgres runs the Class C entry/item authz suite.
func TestBatchAuthzPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatchAuthz(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}

// TestDecideRecheckPostgres runs the decide-boundary recheck suite.
func TestDecideRecheckPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckDecideRecheck(t, "pg", func() *minirun.Stores {
		return pgRunnerStores(st)
	}, readRunnerAudit(t, st))
}

// TestTickTimeoutPostgres runs the Class B execution-bound suite.
func TestTickTimeoutPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckTickTimeout(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	}, readRunnerAudit(t, st))
}

// TestBatchBoundsPostgres runs the Class C bounds suite.
func TestBatchBoundsPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatchBounds(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	}, readRunnerAudit(t, st))
}

func TestTickEffectCompositionPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckTickEffectComposition(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestTickTenantPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckTickTenant(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestBatchTenantPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckBatchTenant(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

// NOTE (retired PG legs): CheckCrashMidChunk and CheckSelectiveRetry
// inject faults through a delegating s.Cursors wrapper (decided-ahead
// via crash-between-Complete-and-Save). ADR-Kernel-0001 makes that
// interleaving unproducible on PG: K6 decision + cursor advance move
// in one transaction, so a mid-bundle crash rolls BOTH back (never
// decided-ahead). The Memory legs keep pinning decided-ahead
// tolerance for legacy rows; PG crash-atomicity is pinned natively
// by TestLifecycleDeniedRollbackPostgres and
// TestLifecycleCommitFailureRollbackPostgres (seam-injected
// rollback with zero-row assertions + red-then-green). There is no
// TestCrashMidChunkPostgres / TestSelectiveRetryPostgres anymore —
// the wrapper mechanism cannot reach inside a bundle tx, and the
// semantic it pinned no longer exists on this backend.

func TestItemSingleChargePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckItemSingleCharge(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestDuplicateItemDeliveryPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckDuplicateItemDelivery(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestItemRenewalStanddownPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckItemRenewalStanddown(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestConflictRedriveConvergePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckConflictRedriveConverge(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestConflictingListsPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckConflictingLists(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestOrderingEnforcedPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckOrderingEnforced(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

func TestRetryExhaustionReportPostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckRetryExhaustionReport(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	})
}

// TestCheckConstraintsEnforced proves Row 24 at the database level:
// every CHECK constraint fires on raw SQL independent of Go
// validation (the schema — not the caller — is the last word).
func TestCheckConstraintsEnforced(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	for _, tc := range []struct {
		name string
		sql  string
	}{
		{"audit-empty-tenant",
			`INSERT INTO kernel_audit_events (tenant, actor, action, outcome, details, at) VALUES ('', 'a', 'x', 'ok', '{}', now())`},
		{"idempotency-both",
			`INSERT INTO kernel_idempotency (tenant, namespace, key, completed, failed) VALUES ('t', 'n', 'k-both', true, true)`},
		{"effects-bad-state",
			`INSERT INTO kernel_effects (tenant, namespace, op, state) VALUES ('t', 'n', 'k-fx', 'BOGUS')`},
		{"attempts-bad-state",
			`INSERT INTO kernel_attempts (tenant, namespace, op, attempt, state) VALUES ('t', 'n', 'k-at', 1, 'BOGUS')`},
		{"attempts-zero-number",
			`INSERT INTO kernel_attempts (tenant, namespace, op, attempt, state) VALUES ('t', 'n', 'k-at0', 0, 'ATTEMPTING')`},
		{"receipts-zero-attempt",
			`INSERT INTO kernel_receipts (tenant, namespace, op, attempt, outcome) VALUES ('t', 'n', 'k-rc', 0, 'CONFIRMED')`},
		{"cursors-bad-status",
			`INSERT INTO kernel_cursors (tenant, namespace, batch, "offset", status, report) VALUES ('t', 'n', 'k-cu', 0, 'bogus', '{}')`},
		{"cursors-negative-offset",
			`INSERT INTO kernel_cursors (tenant, namespace, batch, "offset", status, report) VALUES ('t', 'n', 'k-cu2', -1, 'running', '{}')`},
		{"cursors-negative-version",
			`INSERT INTO kernel_cursors (tenant, namespace, batch, "offset", status, report, version) VALUES ('t', 'n', 'k-cu3', 0, 'running', '{}', -1)`},
		{"idempotency-zero-generation",
			`INSERT INTO kernel_idempotency (tenant, namespace, key, generation) VALUES ('t', 'n', 'k-gen', 0)`},
		{"effects-zero-version",
			`INSERT INTO kernel_effects (tenant, namespace, op, state, version) VALUES ('t', 'n', 'k-ver', 'PENDING', 0)`},
	} {
		if _, err := st.pool.Exec(ctx, tc.sql); err == nil {
			t.Fatalf("%s: CHECK did not fire", tc.name)
		} else if !strings.Contains(err.Error(), "violates check constraint") {
			t.Fatalf("%s: err=%v (want CHECK violation)", tc.name, err)
		}
	}
	// Tenant leads the composite primary keys (key scoping is
	// structural, not conventional). kernel_audit_events is the
	// deliberate exception (BIGSERIAL id PK + tenant index).
	for _, table := range []string{"kernel_idempotency", "kernel_effects", "kernel_attempts", "kernel_receipts", "kernel_cursors"} {
		var first string
		if err := st.pool.QueryRow(ctx, `
SELECT a.attname FROM pg_index i
JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = i.indkey[0]
JOIN pg_class c ON c.oid = i.indrelid
WHERE c.relname = $1 AND i.indisprimary`, table).Scan(&first); err != nil {
			t.Fatalf("%s: pk lookup: %v", table, err)
		}
		if first != "tenant" {
			t.Fatalf("%s: pk leads with %q, want tenant", table, first)
		}
	}
	var hasTenantIdx bool
	if err := st.pool.QueryRow(ctx,
		`SELECT true FROM pg_indexes WHERE tablename = 'kernel_audit_events' AND indexname = 'kernel_audit_tenant_idx'`).Scan(&hasTenantIdx); err != nil || !hasTenantIdx {
		t.Fatalf("audit tenant index missing: %v", err)
	}
	truncateRunner(t, st)
}

// TestPurePathsLeaveNoRows proves Row 28 at runtime: pure tick and
// batch handlers (no DoEffect) leave the journal, attempts, and
// receipts tables empty — K5/K6/K8 journaling happens only for
// external effects, never for pure control flow.
func TestPurePathsLeaveNoRows(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	s := kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	if _, _, err := minirun.Tick(ctx, s, "t", "pure", "fire-1", "op",
		minirun.TickPolicy{Await: time.Second, Lease: time.Minute, MaxDuration: time.Minute},
		func(minirun.HandlerCtx) ([]byte, error) { return []byte("v"), nil }); err != nil {
		t.Fatal(err)
	}
	if _, _, err := minirun.RunBatch(ctx, s, "t", "pure", "batch-1",
		[]minirun.Item{{ID: "i-0"}, {ID: "i-1"}},
		minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute, MaxDuration: time.Minute,
			ItemTimeout: time.Minute, MaxPayloadBytes: 1 << 20, MaxConcurrency: 1}, "op",
		func(minirun.HandlerCtx, minirun.Item) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"kernel_effects", "kernel_attempts", "kernel_receipts"} {
		var n int
		if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s holds %d rows after pure runs (want 0)", table, n)
		}
	}
	truncateRunner(t, st)
}

// pgCancelAdvisoryKey serializes the PG conformance policy's checks
// against its revokes (single-flight conformance — subtests run
// sequentially, so one constant key suffices; no schema, production
// migrations stay test-free).
const pgCancelAdvisoryKey int64 = 0xCA9CE1

// pgCancelPolicy is the PG kerneltest.CancelTestPolicy: exact-match
// grants in a Go map. The Kernel owns the bundle tx; userland owns
// production grant rows — the fake proves the BUNDLE side: tx
// polarity (nil tx refused), in-tx evaluation, rollback on denial,
// and revoke serialization against the check window. Serialization
// uses a Postgres advisory lock: AllowsTx takes the
// transaction-scoped lock inside the bundle tx (held to
// commit/rollback); Revoke takes the session lock on a separate
// connection (blocks until the bundle tx ends). ParkCheck parks the
// check AFTER taking the xact lock (a parked check holds
// serialization, like Memory's mutex-held park).
type pgCancelPolicy struct {
	pool        *pgxpool.Pool
	grants      sync.Map // authz.Grant -> bool (presence = granted)
	mu          sync.Mutex
	checkHook   chan authz.Permission
	releaseHook chan struct{}
}

func newPGCancelPolicy(st *Store) *pgCancelPolicy {
	return &pgCancelPolicy{pool: st.pool}
}

func (p *pgCancelPolicy) Allows(_ context.Context, perm authz.Permission) (bool, error) {
	// Runner entry always allows (cancellation mechanics, not entry
	// authorization — same rationale as the Memory fake).
	if perm.Operation == minirun.OpTickExecute || perm.Operation == minirun.OpBatchExecute {
		return true, nil
	}
	_, ok := p.grants.Load(authz.Grant{Subject: perm.Subject, Object: perm.Object, Operation: perm.Operation})
	return ok, nil
}

func (p *pgCancelPolicy) AllowsTx(ctx context.Context, tx pgx.Tx, perm authz.Permission) (bool, error) {
	if tx == nil {
		return false, fmt.Errorf("pgCancelPolicy: pg polarity requires a live tx")
	}
	if perm.Operation == minirun.OpTickExecute || perm.Operation == minirun.OpBatchExecute {
		return true, nil
	}
	// Transaction-scoped serialization, held to commit/rollback.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, pgCancelAdvisoryKey); err != nil {
		return false, err
	}
	p.mu.Lock()
	hook, release := p.checkHook, p.releaseHook
	p.mu.Unlock()
	if hook != nil {
		hook <- perm
		<-release
	}
	_, ok := p.grants.Load(authz.Grant{Subject: perm.Subject, Object: perm.Object, Operation: perm.Operation})
	return ok, nil
}

func (p *pgCancelPolicy) Grant(subject, object, operation string) {
	p.grants.Store(authz.Grant{Subject: subject, Object: object, Operation: operation}, true)
}

func (p *pgCancelPolicy) Revoke(subject, object, operation string) {
	ctx := context.Background()
	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		// Degraded: pool sick (the suite fails loudly on its next
		// bundle Begin anyway) — delete without serialization.
		p.grants.Delete(authz.Grant{Subject: subject, Object: object, Operation: operation})
		return
	}
	defer conn.Release()
	// Blocks while any bundle tx holds the xact lock (the check
	// window) — this blocking IS the serialization proof.
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, pgCancelAdvisoryKey); err != nil {
		p.grants.Delete(authz.Grant{Subject: subject, Object: object, Operation: operation})
		return
	}
	p.grants.Delete(authz.Grant{Subject: subject, Object: object, Operation: operation})
	_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, pgCancelAdvisoryKey)
}

// ParkCheck implements kerneltest.CancelHookPolicy.
func (p *pgCancelPolicy) ParkCheck() (entered <-chan authz.Permission, release chan<- struct{}) {
	p.mu.Lock()
	defer p.mu.Unlock()
	checkHook := make(chan authz.Permission, 1)
	releaseHook := make(chan struct{})
	p.checkHook = checkHook
	p.releaseHook = releaseHook
	return checkHook, releaseHook
}

// TestCancelLifecyclePostgres runs the ADR-Kernel-0001 conformance
// suite against the adapter (same suite as Memory — grant→
// lifecycle→K6 order, typed replays, races, and the Decision 7
// revoke-vs-cancel proof, all against real transactions).
func TestCancelLifecyclePostgres(t *testing.T) {
	st, _ := testStore(t)
	truncateRunner(t, st)
	kerneltest.CheckCancelLifecycle(t, "pg", func() *minirun.Stores {
		return kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	}, readRunnerAudit(t, st), func(*minirun.Stores) kerneltest.CancelTestPolicy {
		return newPGCancelPolicy(st)
	})
	truncateRunner(t, st)
}

func pgAuditHas(t *testing.T, st *Store, action, key string) bool {
	t.Helper()
	for _, e := range readRunnerAudit(t, st)(nil) {
		if e.Action != action {
			continue
		}
		for _, v := range e.Details {
			if v == key {
				return true
			}
		}
	}
	return false
}

// TestLifecycleDeniedRollbackPostgres pins denial atomicity: a denied
// cancel rolls its tx back (zero lifecycle/K6 rows) while the denial
// audit persists (post-rollback emission — Memory parity).
func TestLifecycleDeniedRollbackPostgres(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	s := kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	s.Authz = newPGCancelPolicy(st) // zero grants: denies everything
	if err := minirun.RequestTickCancel(ctx, s, "t", "deny", "d-1", "op", "why"); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("tick deny: %v, want ErrDenied", err)
	}
	if err := minirun.CancelBatch(ctx, s, "t", "deny", "d-1", "op", "why"); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("batch deny: %v, want ErrDenied", err)
	}
	if !pgAuditHas(t, st, "tick.cancel_denied", "d-1") {
		t.Fatal("no tick.cancel_denied audit (denial evidence lost to rollback)")
	}
	if !pgAuditHas(t, st, "batch.cancel_denied", "d-1") {
		t.Fatal("no batch.cancel_denied audit (denial evidence lost to rollback)")
	}
	if _, err := st.TickControls().Load(ctx, minirun.TickControlKey{Tenant: "t", Namespace: "deny", Tick: "d-1"}); !errors.Is(err, minirun.ErrNoTickControl) {
		t.Fatalf("denied tick left control state: %v", err)
	}
	if _, err := st.Cursors().Load(ctx, minirun.CursorKey{Tenant: "t", Namespace: "deny", Batch: "d-1"}); !errors.Is(err, minirun.ErrNoCursor) {
		t.Fatalf("denied batch left cursor state: %v", err)
	}
	var n int
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM kernel_idempotency`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("denied cancels left %d K6 rows", n)
	}
	truncateRunner(t, st)
}

// TestLifecycleCommitFailureRollbackPostgres pins crash-atomicity:
// a failure before commit rolls EVERYTHING back (control/cursor,
// K6, and in-tx audits vanish together — PG never produces
// decided-ahead for new writes). Red-then-green: the same inputs
// succeed after disarming, proving the seam (not the inputs) failed.
func TestLifecycleCommitFailureRollbackPostgres(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	boom := errors.New("commit drill")
	beforeLifecycleCommit = func() error { return boom }
	defer func() { beforeLifecycleCommit = nil }()
	s := kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	p := newPGCancelPolicy(st)
	p.Grant("op", minirun.TickObject("t", "rb", "r-1"), minirun.OpTickCancel)
	p.Grant("op", minirun.BatchObject("t", "rb", "r-1"), minirun.OpBatchCancel)
	s.Authz = p
	// Request paths roll back whole (control + in-tx audit).
	if err := minirun.RequestTickCancel(ctx, s, "t", "rb", "r-1", "op", "why"); !errors.Is(err, boom) {
		t.Fatalf("tick request: %v, want the drill", err)
	}
	if err := minirun.CancelBatch(ctx, s, "t", "rb", "r-1", "op", "why"); !errors.Is(err, boom) {
		t.Fatalf("batch request: %v, want the drill", err)
	}
	if _, err := st.TickControls().Load(ctx, minirun.TickControlKey{Tenant: "t", Namespace: "rb", Tick: "r-1"}); !errors.Is(err, minirun.ErrNoTickControl) {
		t.Fatalf("rolled-back tick left control: %v", err)
	}
	if _, err := st.Cursors().Load(ctx, minirun.CursorKey{Tenant: "t", Namespace: "rb", Batch: "r-1"}); !errors.Is(err, minirun.ErrNoCursor) {
		t.Fatalf("rolled-back batch left cursor: %v", err)
	}
	if pgAuditHas(t, st, "tick.canceled", "r-1") || pgAuditHas(t, st, "batch.canceled", "r-1") {
		t.Fatal("rolled-back requests left audits (partial tx persisted)")
	}
	// Record paths roll back whole (lifecycle + K6 + audit). Stage
	// directly through the bundle (no handler choreography).
	key := idempotency.Key{Tenant: "t", Namespace: "rb", Key: "rec-1"}
	ctl := minirun.TickControlKey{Tenant: "t", Namespace: "rb", Tick: "rec-1"}
	beforeLifecycleCommit = nil // stage outside the drill
	held, _, err := st.ClaimTickGated(ctx, key, ctl, time.Minute)
	if err != nil || !held {
		t.Fatalf("stage claim: held=%v err=%v", held, err)
	}
	beforeLifecycleCommit = func() error { return boom }
	if err := st.RecordTickOutcome(ctx, minirun.TickOutcomeRecord{
		Key: key, Ctl: ctl, Tenant: "t", Actor: "op",
		Outcome: minirun.TickOutcomeCompleted, Result: []byte("v"),
	}); !errors.Is(err, boom) {
		t.Fatalf("record tick: %v, want the drill", err)
	}
	// Skew-free partial check: control still running, K6 undecided,
	// no terminal audit.
	got, err := st.TickControls().Load(ctx, ctl)
	if err != nil || got.State != minirun.TickControlRunning {
		t.Fatalf("control after rollback: %+v, %v", got, err)
	}
	out, err := st.Idempotency().Lookup(ctx, key)
	if err != nil || out.Completed || out.Failed {
		t.Fatalf("K6 after rollback: %+v, %v", out, err)
	}
	if pgAuditHas(t, st, "tick.completed", "rec-1") {
		t.Fatal("rolled-back record left its audit")
	}
	// Red-then-green: disarm, the same inputs succeed.
	beforeLifecycleCommit = nil
	if err := st.RecordTickOutcome(ctx, minirun.TickOutcomeRecord{
		Key: key, Ctl: ctl, Tenant: "t", Actor: "op",
		Outcome: minirun.TickOutcomeCompleted, Result: []byte("v"),
	}); err != nil {
		t.Fatalf("record after disarm: %v", err)
	}
	if err := minirun.RequestTickCancel(ctx, s, "t", "rb", "r-1", "op", "why"); err != nil {
		t.Fatalf("request after disarm: %v", err)
	}
	truncateRunner(t, st)
}

// TestEvidenceFailureTickFailedPostgres is the PG-native twin of the
// shared tick-fn-failure subtest (which deadens s.Audit —
// unreachable for PG in-tx audits, so skipped there): the audit
// table is renamed away for real, so the bundle's audit INSERT
// fails inside its tx. M4 holds natively: the handler error AND the
// audit failure are BOTH attached, and the op records NOTHING
// (control still running, K6 undecided — rollback, not partial
// state). Red-then-green on restore.
func TestEvidenceFailureTickFailedPostgres(t *testing.T) {
	st, ctx := testStore(t)
	truncateRunner(t, st)
	s := kerneltest.AllowRunnerAuthz(pgRunnerStores(st))
	restore := func() {
		if _, err := st.pool.Exec(ctx, `ALTER TABLE IF EXISTS kernel_audit_events_hidden RENAME TO kernel_audit_events`); err != nil {
			t.Fatalf("restore audit table: %v", err)
		}
	}
	defer restore()
	// The table vanishes AFTER tick.started lands (emitted before
	// fn runs) but BEFORE the record bundle runs: the handler's
	// failure then meets a dead audit INSERT inside its tx.
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	done := make(chan error, 1)
	go func() {
		_, _, err := minirun.Tick(ctx, s, "t", "evpg", "ev-2", "op",
			minirun.TickPolicy{Await: time.Second, Lease: time.Minute, MaxDuration: time.Minute},
			func(minirun.HandlerCtx) ([]byte, error) {
				once.Do(func() { close(started) })
				<-release
				return nil, errors.New("boom")
			})
		done <- err
	}()
	<-started
	if _, err := st.pool.Exec(ctx, `ALTER TABLE kernel_audit_events RENAME TO kernel_audit_events_hidden`); err != nil {
		t.Fatal(err)
	}
	close(release)
	err := <-done
	restore()
	if err == nil || !strings.Contains(err.Error(), "boom") || !strings.Contains(err.Error(), "audit") {
		t.Fatalf("err=%v, want boom+audit joined", err)
	}
	// Rollback: nothing recorded (the claim row stands — claimed in
	// its own tx before the handler ran — but undecided).
	ctl, cerr := st.TickControls().Load(ctx, minirun.TickControlKey{Tenant: "t", Namespace: "evpg", Tick: "ev-2"})
	if cerr != nil || ctl.State != minirun.TickControlRunning {
		t.Fatalf("control after audit failure: %+v, %v", ctl, cerr)
	}
	out, kerr := st.Idempotency().Lookup(ctx, idempotency.Key{Tenant: "t", Namespace: "evpg", Key: "ev-2"})
	if kerr != nil || out.Completed || out.Failed {
		t.Fatalf("K6 after audit failure: %+v, %v", out, kerr)
	}
}
