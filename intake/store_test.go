package intake

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func seedCursor(t *testing.T, pool *pgxpool.Pool, tn, conn, folder string, dueAt time.Time, backoffUntil *time.Time) {
	t.Helper()
	ctx := context.Background()
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO studio.poll_cursors (tenant_id, connection_id, folder_id, next_poll_at, interval_seconds, backoff_until)
VALUES ($1, $2, $3, $4, 30, $5)`,
			tn, conn, folder, dueAt, backoffUntil)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func countPollJobs(t *testing.T, pool *pgxpool.Pool, tn string) int {
	t.Helper()
	ctx := context.Background()
	var n int
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`,
			tn, PollKind).Scan(&n)
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// TestTickClaimsAtomicallyDB is the gate-2 proof: due-select, lease
// acquire, job enqueue, and next_poll_at advance compose in ONE tx.
// Concurrent ticks yield exactly one winner, one job, one lease.
func TestTickClaimsAtomicallyDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-tick-race"
	seed := time.Now().UTC().Add(-time.Minute)
	seedCursor(t, pool, tn, "box-1", "folder-1", seed, nil)

	results := make([][]DueCursor, 2)
	var wg sync.WaitGroup
	for i, owner := range []string{"tick-a", "tick-b"} {
		wg.Add(1)
		go func(i int, owner string) {
			defer wg.Done()
			got, err := (&Ticker{Pool: pool, Tenant: tn, Owner: owner, Batch: 5, LeaseTTLSeconds: 60}).Once(ctx)
			if err != nil {
				t.Errorf("tick %s: %v", owner, err)
				return
			}
			results[i] = got
		}(i, owner)
	}
	wg.Wait()
	if total := len(results[0]) + len(results[1]); total != 1 {
		t.Fatalf("claimed total = %d, want exactly 1", total)
	}
	if n := countPollJobs(t, pool, tn); n != 1 {
		t.Fatalf("poll jobs = %d, want 1 (no orphan, no dup)", n)
	}
	var advanced time.Time
	var leaseOwner string
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
SELECT next_poll_at FROM studio.poll_cursors
WHERE tenant_id = $1 AND connection_id = 'box-1' AND folder_id = 'folder-1'`,
			tn).Scan(&advanced); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
SELECT owner FROM studio.orch_leases
WHERE tenant_id = $1 AND entity_kind = 'cursor' AND entity_id = 'box-1/folder-1'`,
			tn).Scan(&leaseOwner)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !advanced.After(seed) {
		t.Fatalf("next_poll_at not advanced: %v (seed %v)", advanced, seed)
	}
	var winner string
	for i, r := range results {
		if len(r) == 1 {
			winner = []string{"tick-a", "tick-b"}[i]
		}
	}
	if leaseOwner != winner {
		t.Fatalf("lease owner = %q, winner = %q", leaseOwner, winner)
	}
}

func TestTickBusyGuardDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-tick-busy"
	seed := time.Now().UTC().Add(-time.Minute)
	seedCursor(t, pool, tn, "box-1", "folder-1", seed, nil)
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, err := orch.Acquire(ctx, tx, tn, CursorLeaseKind, "box-1/folder-1", "other-poller", 3600)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 60}).Once(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("claimed %d despite live foreign lease", len(got))
	}
	if n := countPollJobs(t, pool, tn); n != 0 {
		t.Fatalf("poll jobs = %d, want 0", n)
	}
}

func TestTickSkipsBackoffDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-tick-backoff"
	future := time.Now().UTC().Add(time.Hour)
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), &future)
	got, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 60}).Once(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("claimed %d during backoff", len(got))
	}
}

func TestTickEmptyDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	got, err := (&Ticker{Pool: pool, Tenant: "i-tick-empty", Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 60}).Once(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("claimed %d with no cursors", len(got))
	}
}
