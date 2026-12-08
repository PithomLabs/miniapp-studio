package orch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func fakeReceipt() fly.LifecycleReceipt {
	return fly.LifecycleReceipt{
		Key: "k-1", Transition: fly.TransitionProvision, Sprite: "sp-1",
		From: "absent", To: "present", At: time.Now().UTC(),
		Approver: "test", Provider: "fake",
	}
}

// testPool provisions the isolated run database (once per process) and
// migrates it. Skips without TEST_DATABASE_URL like every DB suite.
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

func TestLeaseAcquireFenceDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-lease-1"
	var first Lease
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		var err error
		first, err = Acquire(ctx, tx, tn, "task", "t1", "o1", 60)
		return err
	})
	if err != nil || first.Epoch != 1 {
		t.Fatalf("acquire = %+v %v", first, err)
	}
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		again, err := Acquire(ctx, tx, tn, "task", "t1", "o1", 60)
		if err != nil || again.Epoch != 1 {
			t.Fatalf("renew = %+v %v", again, err)
		}
		_, err = Acquire(ctx, tx, tn, "task", "t1", "o2", 60)
		if !errors.Is(err, ErrHeld) {
			t.Fatalf("contend err = %v, want ErrHeld", err)
		}
		if err := Verify(ctx, tx, tn, "task", "t1", "o1", 1); err != nil {
			t.Fatalf("verify holder: %v", err)
		}
		if err := Verify(ctx, tx, tn, "task", "t1", "o1", 2); !errors.Is(err, ErrFenced) {
			t.Fatalf("stale epoch err = %v, want ErrFenced", err)
		}
		return Release(ctx, tx, tn, "task", "t1", "o2") // foreign release: no-op
	})
	if err != nil {
		t.Fatal(err)
	}
	// Expired lease transfers with epoch+1 (ttl 0 expires immediately).
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if _, err := Acquire(ctx, tx, tn, "task", "t2", "o1", 0); err != nil {
			return err
		}
		got, err := Acquire(ctx, tx, tn, "task", "t2", "o2", 60)
		if err != nil || got.Epoch != 2 || got.Owner != "o2" {
			t.Fatalf("takeover = %+v %v", got, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLeaseConcurrentDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-lease-2"
	var winners int64
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			owner := string(rune('a' + n))
			_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
				_, err := Acquire(ctx, tx, tn, "task", "race", owner, 60)
				if err == nil {
					atomic.AddInt64(&winners, 1)
				} else if !errors.Is(err, ErrHeld) {
					t.Errorf("owner %s err = %v", owner, err)
				}
				return nil
			})
		}(i)
	}
	wg.Wait()
	if winners != 1 {
		t.Fatalf("winners = %d, want 1", winners)
	}
}

func TestJournalAppendListDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-journal-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if _, err := Acquire(ctx, tx, tn, "task", "j1", "o1", 60); err != nil {
			return err
		}
		s1, err := Append(ctx, tx, tn, "task", "j1", JournalEffect, "o1", 1, []byte(`{"ok":true}`))
		if err != nil || s1 != 1 {
			t.Fatalf("append = %d %v", s1, err)
		}
		if _, err := Append(ctx, tx, tn, "task", "j1", JournalRefusal, "o1", 1, nil); err != nil {
			t.Fatalf("refusal append: %v", err)
		}
		if _, err := Append(ctx, tx, tn, "task", "j1", JournalEffect, "o2", 9, nil); !errors.Is(err, ErrFenced) {
			t.Fatalf("stale append err = %v, want ErrFenced", err)
		}
		got, err := ListSince(ctx, tx, tn, "task", "j1", 0, 10)
		if err != nil || len(got) != 2 || got[0].Seq+1 != got[1].Seq {
			t.Fatalf("list = %+v %v", got, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOutboxClaimDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-outbox-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		for _, k := range []string{"a", "b", "c"} {
			if _, ins, err := Enqueue(ctx, tx, tn, k, "poll", nil); err != nil || !ins {
				t.Fatalf("enqueue %s: %v %v", k, ins, err)
			}
		}
		if _, ins, err := Enqueue(ctx, tx, tn, "a", "poll", nil); err != nil || ins {
			t.Fatalf("dup enqueue: %v %v", ins, err)
		}
		got, err := Claim(ctx, tx, tn, "w1", 2, 60)
		if err != nil || len(got) != 2 {
			t.Fatalf("claim = %d %v", len(got), err)
		}
		if err := Done(ctx, tx, got[0].ID); err != nil {
			return err
		}
		if err := Fail(ctx, tx, got[1].ID, false); err != nil {
			return err
		}
		rest, err := Claim(ctx, tx, tn, "w1", 10, 60)
		if err != nil || len(rest) != 2 {
			t.Fatalf("reclaim = %d %v", len(rest), err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDedupFirstWinsDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-dedup-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		ins, _, err := TryInsert(ctx, tx, tn, "k1", []byte(`{"v":1}`))
		if err != nil || !ins {
			t.Fatalf("first = %v %v", ins, err)
		}
		ins, prior, err := TryInsert(ctx, tx, tn, "k1", []byte(`{"v":2}`))
		if err != nil || ins {
			t.Fatalf("repeat = %v %s %v", ins, prior, err)
		}
		// Compare semantically: Postgres normalizes jsonb whitespace.
		var got map[string]any
		if err := json.Unmarshal(prior, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, map[string]any{"v": float64(1)}) {
			t.Fatalf("prior = %v", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDedupConcurrentDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-dedup-2"
	var wins int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
				ins, _, err := TryInsert(ctx, tx, tn, "race", []byte(`{}`))
				if err == nil && ins {
					atomic.AddInt64(&wins, 1)
				}
				return nil
			})
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("wins = %d, want 1", wins)
	}
}

func TestFreezeTenantDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-freeze-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		frozen, err := IsFrozen(ctx, tx, tn)
		if err != nil || frozen {
			t.Fatalf("fresh frozen = %v %v", frozen, err)
		}
		if err := SetTenantFreeze(ctx, tx, tn, "drill", "op-1"); err != nil {
			return err
		}
		if err := CheckFrozen(ctx, tx, tn); !errors.Is(err, ErrFrozen) {
			t.Fatalf("check err = %v, want ErrFrozen", err)
		}
		if err := ClearTenantFreeze(ctx, tx, tn); err != nil {
			return err
		}
		if frozen, _ := IsFrozen(ctx, tx, tn); frozen {
			t.Fatal("still frozen after clear")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBudgetConsumeDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-budget-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if _, err := TryConsume(ctx, tx, tn, "run", UnitTokens, 1); !errors.Is(err, ErrNoBudget) {
			t.Fatalf("missing err = %v, want ErrNoBudget", err)
		}
		if err := SetCeiling(ctx, tx, tn, "run", UnitTokens, 10); err != nil {
			return err
		}
		if c, err := TryConsume(ctx, tx, tn, "run", UnitTokens, 4); err != nil || c != 4 {
			t.Fatalf("consume = %d %v", c, err)
		}
		if _, err := TryConsume(ctx, tx, tn, "run", UnitTokens, 7); !errors.Is(err, ErrBudgetExhausted) {
			t.Fatalf("over err = %v, want ErrBudgetExhausted", err)
		}
		if c, err := TryConsume(ctx, tx, tn, "run", UnitTokens, 6); err != nil || c != 10 {
			t.Fatalf("top-up = %d %v", c, err)
		}
		// Scopes are independent caps sharing one table.
		if err := SetCeiling(ctx, tx, tn, "other", UnitTokens, 100); err != nil {
			return err
		}
		if c, err := TryConsume(ctx, tx, tn, "other", UnitTokens, 50); err != nil || c != 50 {
			t.Fatalf("other scope = %d %v", c, err)
		}
		if _, err := TryConsume(ctx, tx, tn, "run", UnitTokens, 1); !errors.Is(err, ErrBudgetExhausted) {
			t.Fatalf("scope leak: run = %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnknownRecordReconcileDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-unknown-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		id, ins, err := Record(ctx, tx, tn, "fly", "m1", "k1", []byte(`{"op":"create"}`))
		if err != nil || !ins {
			t.Fatalf("record = %d %v %v", id, ins, err)
		}
		id2, ins, err := Record(ctx, tx, tn, "fly", "m1", "k1", nil)
		if err != nil || ins || id2 != id {
			t.Fatalf("rerecord = %d %v %v", id2, ins, err)
		}
		open, err := ListOpen(ctx, tx, tn, 10)
		if err != nil || len(open) != 1 {
			t.Fatalf("open = %d %v", len(open), err)
		}
		if err := Reconcile(ctx, tx, tn, "k1", UnknownReconciled); err != nil {
			return err
		}
		open, _ = ListOpen(ctx, tx, tn, 10)
		if len(open) != 0 {
			t.Fatalf("open after reconcile = %d", len(open))
		}
		if err := Reconcile(ctx, tx, tn, "k1", UnknownExpired); err == nil {
			t.Fatal("double reconcile accepted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBridgeRegisterCheckDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-bridge-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := Register(ctx, tx, tn, "w", "box", "br-1", []string{"folder-9"}); err != nil {
			return err
		}
		if ok, _ := CheckConnection(ctx, tx, tn, "w", "box", "folder-9"); ok {
			t.Fatal("provisioning bridge serves traffic")
		}
		if err := SetState(ctx, tx, tn, "w", "box", "ready"); err != nil {
			return err
		}
		if ok, _ := CheckConnection(ctx, tx, tn, "w", "box", "folder-9"); !ok {
			t.Fatal("listed connection refused")
		}
		if ok, _ := CheckConnection(ctx, tx, tn, "w", "box", "folder-evil"); ok {
			t.Fatal("unlisted connection served")
		}
		if err := SetState(ctx, tx, tn, "w", "box", "retired"); err != nil {
			return err
		}
		if err := SetState(ctx, tx, tn, "w", "box", "ready"); err == nil {
			t.Fatal("retired->ready resurrection accepted")
		}
		if err := Register(ctx, tx, tn, "w", "box", "br-1", []string{"folder-9"}); err == nil {
			t.Fatal("same-identity re-register on retired accepted")
		}
		if err := Register(ctx, tx, tn, "w", "box", "br-2", []string{"folder-9"}); err != nil {
			t.Fatalf("recommission with new identity refused: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestResumePositionDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-recover-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if s, _ := LatestSeq(ctx, tx, tn, "task", "r1"); s != 0 {
			t.Fatalf("empty seq = %d", s)
		}
		if _, err := Acquire(ctx, tx, tn, "task", "r1", "o1", 60); err != nil {
			return err
		}
		// seq is table-global, so assert relative to our own append,
		// never an absolute value.
		s1, err := Append(ctx, tx, tn, "task", "r1", JournalEffect, "o1", 1, nil)
		if err != nil {
			return err
		}
		if s, _ := LatestSeq(ctx, tx, tn, "task", "r1"); s != s1 {
			t.Fatalf("seq = %d, want %d", s, s1)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestRestartReplayDB simulates a crash as an abandoned (rolled-back)
// transaction: committed rows survive, uncommitted work replays cleanly.
func TestRestartReplayDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-recover-2"
	mustTx := func(fn func(pgx.Tx) error) {
		t.Helper()
		if err := store.InTenantTx(ctx, pool, tn, fn); err != nil {
			t.Fatal(err)
		}
	}
	mustTx(func(tx pgx.Tx) error {
		_, err := Acquire(ctx, tx, tn, "task", "c1", "o1", 600)
		return err
	})
	var committed int64
	mustTx(func(tx pgx.Tx) error {
		var err error
		committed, err = Append(ctx, tx, tn, "task", "c1", JournalEffect, "o1", 1, nil)
		return err
	})
	// Crash: append then roll back by returning an error. The rolled-back
	// row consumes an identity value that must stay invisible.
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if _, err := Append(ctx, tx, tn, "task", "c1", JournalEffect, "o1", 1, nil); err != nil {
			t.Fatal(err)
		}
		return errors.New("simulated crash")
	})
	mustTx(func(tx pgx.Tx) error {
		s, err := LatestSeq(ctx, tx, tn, "task", "c1")
		if err != nil || s != committed {
			t.Fatalf("resume seq = %d, want %d (%v)", s, committed, err)
		}
		replayed, err := Append(ctx, tx, tn, "task", "c1", JournalEffect, "o1", 1, nil)
		if err != nil {
			t.Fatalf("replay: %v", err)
		}
		if replayed <= committed {
			t.Fatalf("replay seq = %d, want > %d", replayed, committed)
		}
		return nil
	})
}

func TestCrossTenantOrchNegativeDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	err := store.InTenantTx(ctx, pool, "o-x-a", func(tx pgx.Tx) error {
		if _, err := Acquire(ctx, tx, "o-x-a", "task", "s1", "o1", 60); err != nil {
			return err
		}
		_, err := Append(ctx, tx, "o-x-a", "task", "s1", JournalEffect, "o1", 1, nil)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = store.InTenantTx(ctx, pool, "o-x-b", func(tx pgx.Tx) error {
		got, err := ListSince(ctx, tx, "o-x-b", "task", "s1", 0, 10)
		if err != nil || len(got) != 0 {
			t.Fatalf("cross-tenant rows = %+v %v", got, err)
		}
		if err := Verify(ctx, tx, "o-x-b", "task", "s1", "o1", 1); !errors.Is(err, ErrFenced) {
			t.Fatalf("cross-tenant verify = %v, want ErrFenced", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReaperDryRunPurgeDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-reap-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		id, _, err := Enqueue(ctx, tx, tn, "old-1", "poll", nil)
		if err != nil {
			return err
		}
		if err := Done(ctx, tx, id); err != nil {
			return err
		}
		// Backdate genuinely: non-positive windows now refuse, so the
		// test ages rows instead of gaming the cutoff.
		if _, err := tx.Exec(ctx, `UPDATE studio.orch_outbox
SET created_at = now() - make_interval(hours => $1) WHERE id = $2`, float64(2), id); err != nil {
			return err
		}
		n, err := DryRunOutbox(ctx, tx, tn, 3600)
		if err != nil || n != 1 {
			t.Fatalf("dry-run = %d %v", n, err)
		}
		purged, err := PurgeOutbox(ctx, tx, tn, 3600, 10)
		if err != nil || purged != 1 {
			t.Fatalf("purge = %d %v", purged, err)
		}
		n, _ = DryRunOutbox(ctx, tx, tn, 3600)
		if n != 0 {
			t.Fatalf("residue = %d", n)
		}
		if _, _, err := TryInsert(ctx, tx, tn, "old-k", nil); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE studio.orch_dedup
SET created_at = now() - make_interval(hours => $1)
WHERE tenant_id = $2 AND dedup_key = 'old-k'`, float64(2), tn); err != nil {
			return err
		}
		if p, err := PurgeDedup(ctx, tx, tn, 3600, 10); err != nil || p != 1 {
			t.Fatalf("dedup purge = %d %v", p, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestJournalRecorderDB(t *testing.T) {
	pool := testPool(t)
	rec := &JournalRecorder{Pool: pool}
	rec.Record(fakeReceipt())
	// Read back under the global scope the recorder writes.
	ctx := context.Background()
	var n int64
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', 'global', true)`); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_journal
WHERE tenant_id = 'global' AND entity_kind = 'sprite' AND entity_id = 'sp-1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("recorded rows = %d", n)
	}
}

func TestOutboxConcurrentClaimDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-outbox-race"
	const n = 20
	// Three rounds: one race pass can hide an intermittent SKIP LOCKED
	// regression; three fresh row sets give it three chances to surface.
	for round := 0; round < 3; round++ {
		err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
			for i := 0; i < n; i++ {
				if _, ins, err := Enqueue(ctx, tx, tn, fmt.Sprintf("r-%d-%d", round, i), "poll", nil); err != nil || !ins {
					t.Fatalf("round %d enqueue %d: %v %v", round, i, ins, err)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		var mu sync.Mutex
		seen := map[int64]int{}
		var wg sync.WaitGroup
		for w := 0; w < 2; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
					items, err := Claim(ctx, tx, tn, fmt.Sprintf("race-w-%d", round), n, 60)
					if err != nil {
						t.Errorf("round %d claim: %v", round, err)
						return err
					}
					mu.Lock()
					for _, it := range items {
						seen[it.ID]++
					}
					mu.Unlock()
					return nil
				})
			}()
		}
		wg.Wait()
		if len(seen) != n {
			t.Fatalf("round %d claimed union = %d, want %d", round, len(seen), n)
		}
		for id, c := range seen {
			if c != 1 {
				t.Fatalf("round %d item %d claimed %d times", round, id, c)
			}
		}
	}
}

func TestBridgeGatewayOnly(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-bridge-ro"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := Register(ctx, tx, tn, "w", "box", "br-ro", []string{"f1"}); err != nil {
			return err
		}
		if err := SetState(ctx, tx, tn, "w", "box", "ready"); err != nil {
			return err
		}
		var before time.Time
		if err := tx.QueryRow(ctx, `SELECT updated_at FROM studio.bridge_lifecycle
WHERE tenant_id = $1 AND workspace = 'w' AND connection = 'box'`, tn).Scan(&before); err != nil {
			return err
		}
		if ok, _ := CheckConnection(ctx, tx, tn, "w", "box", "f1"); !ok {
			t.Fatal("listed connection refused")
		}
		if ok, _ := CheckConnection(ctx, tx, tn, "w", "box", "evil"); ok {
			t.Fatal("unlisted connection served")
		}
		var after time.Time
		if err := tx.QueryRow(ctx, `SELECT updated_at FROM studio.bridge_lifecycle
WHERE tenant_id = $1 AND workspace = 'w' AND connection = 'box'`, tn).Scan(&after); err != nil {
			return err
		}
		if !after.Equal(before) {
			t.Fatal("CheckConnection wrote to the row")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBudgetPrecheckDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-precheck-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := PrecheckSpend(ctx, tx, tn, "plan", UnitMinor, 100); !errors.Is(err, ErrNoBudget) {
			t.Fatalf("missing err = %v, want ErrNoBudget", err)
		}
		if err := SetCeiling(ctx, tx, tn, "plan", UnitMinor, 500); err != nil {
			return err
		}
		if err := PrecheckSpend(ctx, tx, tn, "plan", UnitMinor, 500); err != nil {
			t.Fatalf("exact fit err = %v", err)
		}
		if err := PrecheckSpend(ctx, tx, tn, "plan", UnitMinor, 501); !errors.Is(err, ErrBudgetExhausted) {
			t.Fatalf("over err = %v, want ErrBudgetExhausted", err)
		}
		if err := PrecheckSpend(ctx, tx, tn, "plan", UnitMinor, 0); err != nil {
			t.Fatalf("zero err = %v", err)
		}
		// Precheck consumes nothing.
		if err := PrecheckSpend(ctx, tx, tn, "plan", UnitMinor, 500); err != nil {
			t.Fatalf("repeat err = %v (precheck consumed?)", err)
		}
		if err := PrecheckSpend(ctx, tx, tn, "plan", "dollars", 1); err == nil {
			t.Fatal("bad unit accepted")
		}
		if err := PrecheckSpend(ctx, tx, tn, "plan", UnitMinor, -1); err == nil {
			t.Fatal("negative delta accepted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
