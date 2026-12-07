package store

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// chainWorld provisions a migrated run DB and returns an owner
// pool. Owner role: tamper tests must bypass the app-role
// revoke to simulate a privileged attacker (documented
// honestly — the threat model names this boundary).
func chainWorld(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := testdb.RunDSN(t)
	pol := testdb.Policy(t)
	ctx := context.Background()
	if err := Migrate(ctx, dsn, pol); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func chainInsert(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenant, tool string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(ctx, `INSERT INTO app.audit_events
		(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
		 tool, invocation_id, run_id, action, outcome, details)
		VALUES ($1, 'agent-w1', 'agent-worker', 'w-1', 'studio', 'v2.2',
			$2, gen_random_uuid(), '', 'invoke', 'ok', '{"k":"v"}')
		RETURNING id`, tenant, tool).Scan(&id)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	return id
}

func TestAuditChainHappy(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	for _, tool := range []string{"intent.submit", "plan.submit", "code.register"} {
		chainInsert(t, ctx, pool, "t-chain", tool)
	}
	if err := VerifyAuditChain(ctx, pool, "t-chain"); err != nil {
		t.Fatalf("clean chain fails verify: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM app.audit_events
		WHERE tenant_id = 't-chain' AND this_hash IS NULL OR tenant_id = 't-chain' AND prev_hash IS NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("%d rows lack chain links (trigger not firing)", n)
	}
}

func TestAuditChainDetectsUpdate(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	chainInsert(t, ctx, pool, "t-chain-u", "intent.submit")
	id := chainInsert(t, ctx, pool, "t-chain-u", "plan.submit")
	chainInsert(t, ctx, pool, "t-chain-u", "code.register")
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET outcome = 'forged' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	err := VerifyAuditChain(ctx, pool, "t-chain-u")
	if err == nil {
		t.Fatal("updated row undetected")
	}
	if br, ok := err.(ChainBreakError); !ok || br.RowID != id {
		t.Fatalf("break = %v (must name row %d)", err, id)
	}
}

func TestAuditChainDetectsDelete(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	chainInsert(t, ctx, pool, "t-chain-d", "intent.submit")
	id := chainInsert(t, ctx, pool, "t-chain-d", "plan.submit")
	chainInsert(t, ctx, pool, "t-chain-d", "code.register")
	if _, err := pool.Exec(ctx, `DELETE FROM app.audit_events WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	err := VerifyAuditChain(ctx, pool, "t-chain-d")
	if err == nil {
		t.Fatal("deleted row undetected (dangling successor link)")
	}
}

// TestAuditChainDetectsContentSwap is the test formerly
// misnamed DetectsReorder: it swaps row CONTENTS (outcome),
// which breaks recomputes — it never tested position
// order (ids are immutable). Body unchanged; the TRUE
// reorder test (prev-pointer swap) lives in
// audit_chain_links_test.go as TestAuditChainLinkTrueReorder.
func TestAuditChainDetectsContentSwap(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	a := chainInsert(t, ctx, pool, "t-chain-r", "intent.submit")
	b := chainInsert(t, ctx, pool, "t-chain-r", "plan.submit")
	// Swap contents between two rows (order/content binding).
	var ao, bo string
	if err := pool.QueryRow(ctx, `SELECT outcome FROM app.audit_events WHERE id = $1`, a).Scan(&ao); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT outcome FROM app.audit_events WHERE id = $1`, b).Scan(&bo); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET outcome = $2 WHERE id = $1`, a, bo+"!"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET outcome = $2 WHERE id = $1`, b, ao+"!"); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAuditChain(ctx, pool, "t-chain-r"); err == nil {
		t.Fatal("content swap undetected")
	}
}

func TestAuditChainConcurrentAppends(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const writers = 16
	const perWriter = 5
	errs := make(chan error, writers*perWriter)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				_, err := pool.Exec(ctx, `INSERT INTO app.audit_events
					(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
					 tool, invocation_id, run_id, action, outcome, details)
					VALUES ('t-chain-c', 'a', 'agent-worker', 'w', 'studio', 'v2.2',
						'intent.submit', gen_random_uuid(), '', 'invoke', 'ok', '{}')`)
				if err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent insert: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM app.audit_events WHERE tenant_id = 't-chain-c'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != writers*perWriter {
		t.Fatalf("rows = %d, want %d", n, writers*perWriter)
	}
	if err := VerifyAuditChain(ctx, pool, "t-chain-c"); err != nil {
		t.Fatalf("concurrent appends failed verification: %v", err)
	}
}

func TestAuditChainWriterFailure(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	chainInsert(t, ctx, pool, "t-chain-w", "intent.submit")
	// Constraint violation aborts atomically (no partial row).
	_, err := pool.Exec(ctx, `INSERT INTO app.audit_events (tenant_id) VALUES ('t-chain-w')`)
	if err == nil {
		t.Fatal("bad insert accepted")
	}
	if err := VerifyAuditChain(ctx, pool, "t-chain-w"); err != nil {
		t.Fatalf("chain broken by failed write: %v", err)
	}
}

func TestAuditChainPrologue(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	// Simulate pre-chain-era rows (NULL links): verify must
	// skip them without false positives and still verify the
	// chained suffix.
	id := chainInsert(t, ctx, pool, "t-chain-p", "intent.submit")
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events
		SET prev_hash = NULL, this_hash = NULL WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	chainInsert(t, ctx, pool, "t-chain-p", "plan.submit")
	if err := VerifyAuditChain(ctx, pool, "t-chain-p"); err != nil {
		t.Fatalf("prologue caused false positive: %v", err)
	}
}

func TestAuditChainEmpty(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	if err := VerifyAuditChain(ctx, pool, "t-chain-empty-never-written"); err != nil {
		t.Fatalf("empty chain fails: %v", err)
	}
}

func TestAuditChainCrossTenantIsolation(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	chainInsert(t, ctx, pool, "t-chain-x1", "intent.submit")
	a := chainInsert(t, ctx, pool, "t-chain-x2", "intent.submit")
	if _, err := pool.Exec(ctx, fmt.Sprintf(`UPDATE app.audit_events SET outcome = 'forged' WHERE id = %d`, a)); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAuditChain(ctx, pool, "t-chain-x1"); err != nil {
		t.Fatalf("clean tenant tainted by sibling: %v", err)
	}
	if err := VerifyAuditChain(ctx, pool, "t-chain-x2"); err == nil {
		t.Fatal("tampered tenant verifies clean")
	}
}
