package intake

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/artifact"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

func acquireCursor(t *testing.T, pool *pgxpool.Pool, tn, conn, folder, owner string) (string, int64) {
	t.Helper()
	ctx := context.Background()
	var epoch int64
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		l, err := orch.Acquire(ctx, tx, tn, CursorLeaseKind, conn+"/"+folder, owner, 600)
		if err != nil {
			return err
		}
		epoch = l.Epoch
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return owner, epoch
}

func TestCommitPageDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-page-1"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	files := []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: "a.md", Type: "file", Version: "v1", Size: 5}, Data: []byte("hello")},
		{Entry: BoxEntry{ID: "f2", Name: "b.md", Type: "file", Version: "v1", Size: 5}, Data: []byte("world")},
		{Entry: BoxEntry{ID: "d1", Name: "sub", Type: "folder", Version: "v0"}},
	}
	n, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", files)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("committed = %d, want 3", n)
	}
	// Idempotent rerun collapses to zero.
	n, err = CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", files)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("recommit = %d, want 0", n)
	}
	// New version of f1 with new bytes commits exactly one row (and
	// one blob — identical bytes would content-address to the same
	// blob, which is correct but tests less).
	files[0].Entry.Version = "v2"
	files[0].Data = []byte("hello2")
	n, err = CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", files[:1])
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("version bump commit = %d, want 1", n)
	}
	var blobs, observed int
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.artifact_blobs WHERE tenant_id = $1`, tn).Scan(&blobs); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_journal WHERE tenant_id = $1 AND kind = $2`, tn, orch.JournalObserved).Scan(&observed)
	})
	if err != nil {
		t.Fatal(err)
	}
	if blobs != 3 || observed != 4 {
		t.Fatalf("blobs = %d (want 3), observed = %d (want 4)", blobs, observed)
	}
}

func TestCommitPageParksOversizeDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-page-park"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	huge := []CommittedFile{
		{Entry: BoxEntry{ID: "big", Name: "big.bin", Type: "file", Version: "v1", Size: artifact.MaxFileBytes + 1}},
	}
	n, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", huge)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("parked commit = %d, want 1 (park row, no blob)", n)
	}
	// Re-commit goes quiet (park key); no blob ever lands.
	n, err = CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", huge)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("re-park = %d, want 0", n)
	}
	var blobs int
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.artifact_blobs WHERE tenant_id = $1`, tn).Scan(&blobs)
	})
	if err != nil {
		t.Fatal(err)
	}
	if blobs != 0 {
		t.Fatalf("blobs = %d for parked file, want 0", blobs)
	}
	// Missing bytes under cap is a loud invariant violation, not a park.
	small := []CommittedFile{
		{Entry: BoxEntry{ID: "s", Name: "s", Type: "file", Version: "v1", Size: 5}},
	}
	if _, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", small); err == nil {
		t.Fatal("missing under-cap bytes accepted")
	}
}

func TestCommitPageStatementTimeoutDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-page-timeout"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	// Hold a conflicting lock on the cursor row in an open tx.
	blocker, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Release()
	btx, err := blocker.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer btx.Rollback(ctx)
	if _, err := btx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tn); err != nil {
		t.Fatal(err)
	}
	if _, err := btx.Exec(ctx, `SELECT 1 FROM studio.poll_cursors WHERE tenant_id = $1 FOR UPDATE`, tn); err != nil {
		t.Fatal(err)
	}
	old := stmtTimeout
	stmtTimeout = "100ms"
	defer func() { stmtTimeout = old }()
	_, err = CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: "a", Type: "file", Version: "v1", Size: 2}, Data: []byte("aa")},
	})
	if err == nil || !strings.Contains(err.Error(), "statement timeout") {
		t.Fatalf("want statement-timeout error under contention, got %v", err)
	}
}

func TestRecordBackoffDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-page-backoff"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	until := time.Now().UTC().Add(5 * time.Minute).Truncate(time.Second)
	if err := RecordBackoff(ctx, pool, tn, owner, epoch, "box-1", "folder-1", until, "rate_limited"); err != nil {
		t.Fatal(err)
	}
	var got time.Time
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT backoff_until FROM studio.poll_cursors WHERE tenant_id = $1`, tn).Scan(&got)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Unix() != until.Unix() {
		t.Fatalf("backoff_until = %v, want %v", got, until)
	}
}
