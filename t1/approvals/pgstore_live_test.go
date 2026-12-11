package approvals

// Live PG proofs. Every test gates on testdb.RunDSN (skips without
// TEST_DATABASE_URL + NEON_* policy). IDs are random per Submit so
// reruns against a shared run database converge. NEVER label these
// PASS without executing them against Neon.

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

func livePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.RunDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := MigrateUp(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestPGStoreConformance(t *testing.T) {
	pool := livePool(t)
	Conformance(t, func() Store {
		s, err := NewPGStore(pool)
		if err != nil {
			t.Fatal(err)
		}
		return s
	})
}

func TestPGExpiryTransition(t *testing.T) {
	pool := livePool(t)
	ctx := context.Background()
	s, err := NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	// Deterministic lapsed row (direct seed, no sleeping).
	// G2-06: seed inside a tenant-armed tx (forced RLS WITH
	// CHECK would refuse the bare-pool insert for tenant 'c').
	id := "exp-" + time.Now().UTC().Format("150405.000000000")
	seedTx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seedTx.Exec(ctx, "SELECT set_config('app.tenant_id', 'c', true)"); err != nil {
		t.Fatal(err)
	}
	if _, err := seedTx.Exec(ctx, `
INSERT INTO approvals_requests (id, tenant, subject_kind, subject_id, asked_by, expires_at)
VALUES ($1, 'c', 'k', 's', 'a', now() - interval '1 second')`, id); err != nil {
		t.Fatal(err)
	}
	if err := seedTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, "c", id)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != StateExpired {
		t.Fatalf("state = %q, want expired", got.State)
	}
	if _, err := s.Decide(ctx, "c", id, "mom", true, ""); !errors.Is(err, ErrExpired) {
		t.Fatalf("decide expired = %v, want ErrExpired", err)
	}
}

func TestPGDecideTxRollback(t *testing.T) {
	pool := livePool(t)
	ctx := context.Background()
	s, err := NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := s.Submit(ctx, NewRequest{Tenant: "c", SubjectKind: "k", SubjectID: "s", AskedBy: "a"})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', 'c', true)"); err != nil {
		t.Fatal(err)
	}
	if _, err := DecideTx(ctx, tx, "c", sub.ID, "mom", true, "ok"); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, "c", sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != StatePending {
		t.Fatalf("rolled-back decide visible: %+v", got)
	}
	// And commit persists.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx2.Exec(ctx, "SELECT set_config('app.tenant_id', 'c', true)"); err != nil {
		t.Fatal(err)
	}
	if _, err := DecideTx(ctx, tx2, "c", sub.ID, "mom", true, "ok"); err != nil {
		_ = tx2.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	got, err = s.Get(ctx, "c", sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != StateApproved || got.DecidedBy != "mom" {
		t.Fatalf("committed decide = %+v", got)
	}
}

func TestPGDecideConcurrent(t *testing.T) {
	pool := livePool(t)
	ctx := context.Background()
	s, err := NewPGStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := s.Submit(ctx, NewRequest{Tenant: "c", SubjectKind: "k", SubjectID: "s", AskedBy: "a"})
	if err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins, terminal := 0, 0
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := s.Decide(ctx, "c", sub.ID, "mom", true, "")
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				wins++
			} else if errors.Is(err, ErrTerminal) {
				terminal++
			} else {
				t.Errorf("decide = %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if wins != 1 || terminal != n-1 {
		t.Fatalf("wins=%d terminal=%d, want 1/%d", wins, terminal, n-1)
	}
}
