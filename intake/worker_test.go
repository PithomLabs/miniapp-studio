package intake

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

type scriptBridge struct {
	pages     map[string]PollResponse
	downloads map[string][]byte
	listErr   error
	dlErr     error
	calls     int
}

func (s *scriptBridge) ListPage(_ context.Context, req PollRequest) (PollResponse, error) {
	s.calls++
	if s.listErr != nil {
		return PollResponse{}, s.listErr
	}
	return s.pages[req.Marker], nil
}

func (s *scriptBridge) Download(_ context.Context, req DownloadRequest) (DownloadResponse, error) {
	if s.dlErr != nil {
		return DownloadResponse{}, s.dlErr
	}
	return DownloadResponse{Data: s.downloads[req.FileID]}, nil
}

func TestPollOnceHappyDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-work-happy"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	due, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 600}).Once(ctx)
	if err != nil || len(due) != 1 {
		t.Fatalf("tick = %+v %v", due, err)
	}
	bridge := &scriptBridge{
		pages: map[string]PollResponse{
			"":   {Entries: []BoxEntry{{ID: "f1", Name: "a", Type: "file", Version: "v1", Size: 2}}, NextMarker: "m2"},
			"m2": {Entries: []BoxEntry{{ID: "f2", Name: "b", Type: "file", Version: "v1", Size: 2}}},
		},
		downloads: map[string][]byte{"f1": []byte("aa"), "f2": []byte("bb")},
	}
	claimed, err := PollOnce(ctx, pool, tn, "worker-1", 600, bridge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("no job claimed")
	}
	var state string
	var blobs int
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE id = $1`, due[0].JobID).Scan(&state); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.artifact_blobs WHERE tenant_id = $1`, tn).Scan(&blobs)
	})
	if err != nil {
		t.Fatal(err)
	}
	if state != orch.OutboxDone {
		t.Fatalf("job state = %q, want done", state)
	}
	if blobs != 2 {
		t.Fatalf("blobs = %d, want 2", blobs)
	}
	claimed, err = PollOnce(ctx, pool, tn, "worker-1", 600, bridge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claimed {
		t.Fatal("second poll claimed with empty queue")
	}
}

func TestPollOnceRateLimitedDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-work-rl"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	due, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 600}).Once(ctx)
	if err != nil || len(due) != 1 {
		t.Fatalf("tick = %+v %v", due, err)
	}
	bridge := &scriptBridge{listErr: &RateLimitedError{RetryAfter: 90 * time.Second}}
	claimed, err := PollOnce(ctx, pool, tn, "worker-1", 600, bridge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("no job claimed")
	}
	var state string
	var backoff time.Time
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE id = $1`, due[0].JobID).Scan(&state); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT backoff_until FROM studio.poll_cursors WHERE tenant_id = $1`, tn).Scan(&backoff)
	})
	if err != nil {
		t.Fatal(err)
	}
	if state != orch.OutboxQueued {
		t.Fatalf("job state = %q, want requeued", state)
	}
	if time.Until(backoff) < 80*time.Second {
		t.Fatalf("backoff_until = %v, want ~90s out", backoff)
	}
}

func TestPollOnceFatalBoundsUnknownDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-work-fatalonce"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	tick := func() {
		t.Helper()
		if _, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 600}).Once(ctx); err != nil {
			t.Fatal(err)
		}
	}
	bridge := &scriptBridge{listErr: &ScopeError{Msg: "box auth refused"}}
	// Two full poison cycles: terminal + backoff each time, but the
	// stable UNKNOWN key keeps exactly one row.
	lastTickSec := int64(-1)
	for i := 0; i < 2; i++ {
		// Poll job keys carry second-granularity timestamps: two
		// cycles landing in the same second replay the first
		// cycle's key and trip the already-queued invariant
		// (legitimate product behavior). Slow environments never
		// notice; fast ones collide deterministically. Wait out
		// the second boundary (bounded) instead of assuming
		// cycles are slow. The UNKNOWN assertion is unaffected:
		// its dedup key has no timestamp component.
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Add(-time.Second).Unix() == lastTickSec {
			if time.Now().After(deadline) {
				t.Fatal("second boundary never rolled over")
			}
			time.Sleep(50 * time.Millisecond)
		}
		lastTickSec = time.Now().Add(-time.Second).Unix()
		// Clear the fatal backoff so the tick re-fires immediately
		// (production waits the hour out).
		_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE studio.poll_cursors SET backoff_until = NULL, next_poll_at = now() - interval '1 second' WHERE tenant_id = $1`, tn)
			return err
		})
		tick()
		claimed, err := PollOnce(ctx, pool, tn, "worker-1", 600, bridge, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !claimed {
			t.Fatalf("cycle %d: no job claimed", i)
		}
	}
	var unknown int
	var backoff time.Time
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_unknown WHERE tenant_id = $1`, tn).Scan(&unknown); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT backoff_until FROM studio.poll_cursors WHERE tenant_id = $1`, tn).Scan(&backoff)
	})
	if unknown != 1 {
		t.Fatalf("unknown rows = %d across 2 poison cycles, want 1", unknown)
	}
	if time.Until(backoff) < 50*time.Minute {
		t.Fatalf("backoff_until = %v, want ~1h out", backoff)
	}
}

func TestPollOnceCommitFailureRequeuesDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-work-requeue"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	if _, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 600}).Once(ctx); err != nil {
		t.Fatal(err)
	}
	old := commitPageFn
	commitPageFn = func(context.Context, *pgxpool.Pool, string, string, int64, string, string, string, []CommittedFile) (int, error) {
		return 0, fmt.Errorf("injected tx failure")
	}
	defer func() { commitPageFn = old }()
	bridge := &scriptBridge{
		pages:     map[string]PollResponse{"": {Entries: []BoxEntry{{ID: "f1", Name: "a", Type: "file", Version: "v1", Size: 2}}}},
		downloads: map[string][]byte{"f1": []byte("aa")},
	}
	claimed, err := PollOnce(ctx, pool, tn, "worker-1", 600, bridge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("no job claimed")
	}
	var state string
	var n int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, PollKind).Scan(&state); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT attempts FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, PollKind).Scan(&n)
	})
	if state != orch.OutboxQueued {
		t.Fatalf("job state = %q after injected failure, want requeued", state)
	}
	if n != 1 {
		t.Fatalf("attempts = %d, want 1 (cap still counts)", n)
	}
}

func TestPollOnceFatalDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-work-fatal"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	due, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 600}).Once(ctx)
	if err != nil || len(due) != 1 {
		t.Fatalf("tick = %+v %v", due, err)
	}
	bridge := &scriptBridge{listErr: &ScopeError{Msg: "box auth refused"}}
	claimed, err := PollOnce(ctx, pool, tn, "worker-1", 600, bridge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("no job claimed")
	}
	var state string
	var unknown int
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE id = $1`, due[0].JobID).Scan(&state); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_unknown WHERE tenant_id = $1`, tn).Scan(&unknown)
	})
	if err != nil {
		t.Fatal(err)
	}
	if state != orch.OutboxError {
		t.Fatalf("job state = %q, want terminal error", state)
	}
	if unknown != 1 {
		t.Fatalf("unknown rows = %d, want 1", unknown)
	}
}
