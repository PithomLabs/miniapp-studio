package fx

// ADR-0021 proof legs (B1-GATE): grant store behavior +
// authorization-tx linearization, incl. deterministic dual-tx
// interleavings orchestrated through real row locks (barrier =
// pg_stat_activity lock-wait observation, bounded, fail-closed).
// DB legs need TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/tenantctx"
)

func fxWorld(t *testing.T) (*pgxpool.Pool, *GrantStore) {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := MigrateTestDB(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, tbl := range []string{"miniapp_effect_attempt_authz", "miniapp_effect_grants"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	g, err := NewGrantStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	return pool, g
}

var fxPerm = authz.Permission{Subject: "u1", Object: "op:fx", Operation: "effect.execute"}

func TestGrantRevokeAllows(t *testing.T) {
	pool, g := fxWorld(t)
	// F-01: Allows scopes by ambient trusted identity; the test
	// installs the tenant it then grants under.
	ctx := tenantctx.Install(context.Background(), "ten1", "u1")
	if ok, _ := g.Allows(ctx, fxPerm); ok {
		t.Fatal("unknown grant allowed (must default-deny)")
	}
	if err := g.Grant(ctx, "ten1", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	if ok, err := g.Allows(ctx, fxPerm); err != nil || !ok {
		t.Fatalf("granted: ok=%v err=%v", ok, err)
	}
	if err := g.Revoke(ctx, "ten1", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := g.Allows(ctx, fxPerm); ok {
		t.Fatal("revoked grant allowed")
	}
	// Revoking absent grant: idempotent success.
	if err := g.Revoke(ctx, "ten1", "ghost", "op:fx", "effect.execute"); err != nil {
		t.Fatalf("revoke-absent: %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_grants`).Scan(&n)
	if n != 1 {
		t.Fatalf("grant rows = %d, want 1", n)
	}
}

func TestAuthorizeAllowDenyConverge(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	// Denied without a grant; no row written.
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 1, "sha256:reqA"); !errors.Is(err, ErrAttemptDenied) {
		t.Fatalf("ungranted err = %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n)
	if n != 0 {
		t.Fatalf("denied attempt wrote %d rows", n)
	}
	if err := g.Grant(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	a1, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 1, "sha256:reqA")
	if err != nil {
		t.Fatal(err)
	}
	if a1.Principal != "u1" || a1.Version != 1 || a1.Attempt != 1 {
		t.Fatalf("authz = %+v", a1)
	}
	// Idempotent re-authorization converges on the same row.
	a2, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 1, "sha256:reqA")
	if err != nil {
		t.Fatal(err)
	}
	if *a1 != *a2 {
		t.Fatalf("re-auth diverged: %+v vs %+v", a1, a2)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n)
	if n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	// Different principal authorizes INDEPENDENTLY (per-principal key).
	other := authz.Permission{Subject: "u2", Object: "op:fx", Operation: "effect.execute"}
	if err := g.Grant(ctx, "t", "u2", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	a3, err := AuthorizeAttempt(ctx, pool, g, other, "t", "ns", "k1", 1, "sha256:reqA")
	if err != nil {
		t.Fatal(err)
	}
	if a3.Principal != "u2" {
		t.Fatalf("cross-principal row returned: %+v (ride-along BUG)", a3)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n)
	if n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
}

// waitBlocked polls pg_stat_activity until the given backend waits
// on a lock (deterministic barrier — no sleeps). Fails the test on
// timeout (10s): a missing block is a test-harness failure, and
// failing loudly beats asserting on an unordered interleaving.
func waitBlocked(t *testing.T, pool *pgxpool.Pool, pid int32) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for {
		var waiting bool
		err := pool.QueryRow(ctx, `SELECT wait_event_type = 'Lock' FROM pg_stat_activity WHERE pid = $1`, pid).Scan(&waiting)
		if err == nil && waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("backend %d never blocked on a lock", pid)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func backendPid(t *testing.T, tx pgx.Tx) int32 {
	t.Helper()
	var pid int32
	if err := tx.QueryRow(context.Background(), `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatalf("backend pid: %v", err)
	}
	return pid
}

// TestRevokeWinsCommittedOrder: revoke commits FIRST, authorize
// runs after → denied, no row. (One side of the defined order.)
func TestRevokeWinsCommittedOrder(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	if err := g.Grant(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	if err := g.Revoke(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 1, "sha256:reqA"); !errors.Is(err, ErrAttemptDenied) {
		t.Fatalf("post-revoke authorize err = %v", err)
	}
}

// TestAuthorizeWinsCommittedOrder: authorize commits FIRST, revoke
// after → the committed authorization stands (may complete once).
func TestAuthorizeWinsCommittedOrder(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	if err := g.Grant(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	a, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 1, "sha256:reqA")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Revoke(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n)
	if n != 1 || a.Version != 1 {
		t.Fatalf("authorized-first lost: rows=%d auth=%+v", n, a)
	}
}

// TestLiveRaceRevokeHoldsLock: the TRUE interleaving — a revoke tx
// holds the grant row lock while an authorize attempt is in flight.
// The authorizer MUST block (not decide on stale state), then deny
// once the revocation commits. Order is DEFINED by lock acquisition.
func TestLiveRaceRevokeHoldsLock(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	if err := g.Grant(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	// Conn A: open tx, take the grant row lock, hold it.
	connA, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer connA.Release()
	txA, err := connA.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(ctx)
	var dummy bool
	var v int
	if err := txA.QueryRow(ctx, `SELECT revoked_at IS NOT NULL, version FROM miniapp_effect_grants
WHERE tenant='t' AND subject='u1' AND object='op:fx' AND operation='effect.execute' FOR UPDATE`).Scan(&dummy, &v); err != nil {
		t.Fatalf("lock grant row: %v", err)
	}
	// Conn B: authorize in the background — must BLOCK on the lock.
	type res struct {
		a   *Authorization
		err error
	}
	done := make(chan res, 1)
	pidCh := make(chan int32, 1)
	go func() {
		connB, err := pool.Acquire(context.Background())
		if err != nil {
			done <- res{err: err}
			return
		}
		defer connB.Release()
		txB, err := connB.Begin(context.Background())
		if err != nil {
			done <- res{err: err}
			return
		}
		defer txB.Rollback(context.Background())
		pidCh <- backendPid(t, txB)
		// Same statements AuthorizeAttempt runs (grant check under lock).
		var revoked bool
		var ver int
		rerr := txB.QueryRow(context.Background(), `SELECT revoked_at IS NOT NULL, version FROM miniapp_effect_grants
WHERE tenant='t' AND subject='u1' AND object='op:fx' AND operation='effect.execute' FOR UPDATE`).Scan(&revoked, &ver)
		if rerr != nil {
			done <- res{err: rerr}
			return
		}
		if revoked {
			done <- res{err: ErrAttemptDenied}
			return
		}
		done <- res{a: &Authorization{Version: ver}}
	}()
	pidB := <-pidCh
	waitBlocked(t, pool, pidB) // barrier: B is DEFINITELY waiting on A
	// A now revokes + commits. B must wake and DENY (sees revoked).
	if _, err := txA.Exec(ctx, `UPDATE miniapp_effect_grants SET revoked_at = now(), version = version + 1
WHERE tenant='t' AND subject='u1' AND object='op:fx' AND operation='effect.execute'`); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if err := txA.Commit(ctx); err != nil {
		t.Fatalf("commit revoke: %v", err)
	}
	r := <-done
	if !errors.Is(r.err, ErrAttemptDenied) {
		t.Fatalf("racy authorize err = %v (want denied — revoke won the lock order)", r.err)
	}
}

// TestLiveRaceAuthorizeHoldsLock: mirror image — the authorizer
// holds the lock while a revocation is in flight. Revocation MUST
// block, then commit after; the committed authorization stands.
func TestLiveRaceAuthorizeHoldsLock(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	if err := g.Grant(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	connA, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer connA.Release()
	txA, err := connA.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(ctx)
	var dummy bool
	var v int
	if err := txA.QueryRow(ctx, `SELECT revoked_at IS NOT NULL, version FROM miniapp_effect_grants
WHERE tenant='t' AND subject='u1' AND object='op:fx' AND operation='effect.execute' FOR UPDATE`).Scan(&dummy, &v); err != nil {
		t.Fatalf("lock grant row: %v", err)
	}
	if v != 1 || dummy {
		t.Fatalf("grant state = revoked=%v v=%d", dummy, v)
	}
	done := make(chan error, 1)
	pidCh := make(chan int32, 1)
	go func() {
		connB, err := pool.Acquire(context.Background())
		if err != nil {
			done <- err
			return
		}
		defer connB.Release()
		var p int32
		if err := connB.QueryRow(context.Background(), `SELECT pg_backend_pid()`).Scan(&p); err != nil {
			done <- err
			return
		}
		pidCh <- p
		_, err = connB.Exec(context.Background(), `UPDATE miniapp_effect_grants SET revoked_at = now(), version = version + 1
WHERE tenant='t' AND subject='u1' AND object='op:fx' AND operation='effect.execute'`)
		done <- err
	}()
	pidB := <-pidCh
	waitBlocked(t, pool, pidB) // barrier: revoke DEFINITELY waits on A
	// A authorizes + commits (wins the order).
	if _, err := txA.Exec(ctx, `INSERT INTO miniapp_effect_attempt_authz
(tenant, namespace, op_key, attempt, principal, version, request_digest)
VALUES ('t','ns','k1',1,'u1',$1,'sha256:reqA')`, v); err != nil {
		t.Fatalf("authz insert: %v", err)
	}
	if err := txA.Commit(ctx); err != nil {
		t.Fatalf("commit authz: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("revoke after: %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz`).Scan(&n)
	if n != 1 {
		t.Fatalf("authz rows = %d, want 1 (authorized-first stands)", n)
	}
}

func TestAuthorizeAttemptPayloadConflict(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	if err := g.Grant(ctx, "t", "u1", "op:fx", "effect.execute"); err != nil {
		t.Fatal(err)
	}
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 1, "sha256:payloadA"); err != nil {
		t.Fatal(err)
	}
	// Same identity, new attempt, same payload: converges.
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 2, "sha256:payloadA"); err != nil {
		t.Fatalf("same payload denied: %v", err)
	}
	// Same identity, different payload: denied before any provider call.
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k1", 3, "sha256:payloadB"); !errors.Is(err, ErrAttemptDenied) {
		t.Fatalf("conflicting payload err = %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz WHERE attempt = 3`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("conflicting payload wrote %d rows", n)
	}
	// Legacy rows predating the digest ('' ) never conflict.
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_effect_attempt_authz
(tenant, namespace, op_key, attempt, principal, version, request_digest, legacy)
VALUES ('t','ns','k2',1,'u1',1,'',true)`); err != nil {
		t.Fatal(err)
	}
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k2", 2, "sha256:payloadA"); err != nil {
		t.Fatalf("legacy row conflicted: %v", err)
	}
}
