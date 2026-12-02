package intake

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/artifact"
	"github.com/PithomLabs/miniapp-studio/store"
)

func TestAssembleScanHappyDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-assemble-1"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	if _, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: "a.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("aa")},
		{Entry: BoxEntry{ID: "f2", Name: "b.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("bb")},
	}); err != nil {
		t.Fatal(err)
	}
	bundles, ambiguous, last, err := AssembleScan(ctx, pool, tn, owner, epoch, "box-1", "folder-1", 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bundles != 1 || ambiguous || last == 0 {
		t.Fatalf("assemble = %d %v %d", bundles, ambiguous, last)
	}
	// Second assembly from the watermark finds nothing new.
	bundles, _, _, err = AssembleScan(ctx, pool, tn, owner, epoch, "box-1", "folder-1", last, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bundles != 0 {
		t.Fatalf("reassemble = %d bundles, want 0", bundles)
	}
	var rows int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&rows)
	})
	if rows != 1 {
		t.Fatalf("bundles = %d, want 1", rows)
	}
}

func TestAssembleSkipsParkedDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-assemble-park"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	if _, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "big", Name: "big.bin", Type: "file", Version: "v1", Size: artifact.MaxFileBytes + 1}},
		{Entry: BoxEntry{ID: "f1", Name: "a.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("aa")},
	}); err != nil {
		t.Fatal(err)
	}
	bundles, ambiguous, _, err := AssembleScan(ctx, pool, tn, owner, epoch, "box-1", "folder-1", 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bundles != 1 || ambiguous {
		t.Fatalf("assemble = %d %v, want 1 false", bundles, ambiguous)
	}
	var manifest []byte
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT manifest FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&manifest)
	}); err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Files) != 1 || m.Files[0].BoxID != "f1" {
		t.Fatalf("bundle files = %+v, want only f1", m.Files)
	}
}

func TestAssembleScanAmbiguousDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-assemble-2"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	if _, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: "web/a.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("aa")},
		{Entry: BoxEntry{ID: "f2", Name: "api/b.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("bb")},
	}); err != nil {
		t.Fatal(err)
	}
	bundles, ambiguous, _, err := AssembleScan(ctx, pool, tn, owner, epoch, "box-1", "folder-1", 0,
		[]Convention{{Task: "web", Subpath: "web/"}})
	if err != nil {
		t.Fatal(err)
	}
	if bundles != 0 || !ambiguous {
		t.Fatalf("assemble = %d %v, want 0 true", bundles, ambiguous)
	}
	// Exactly one clarify job (stable question ID — rerun adds none).
	if _, _, _, err := AssembleScan(ctx, pool, tn, owner, epoch, "box-1", "folder-1", 0,
		[]Convention{{Task: "web", Subpath: "web/"}}); err != nil {
		t.Fatal(err)
	}
	var jobs int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, ClarifyKind).Scan(&jobs)
	})
	if jobs != 1 {
		t.Fatalf("clarify jobs = %d, want 1 (stable ID)", jobs)
	}
	var rows int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&rows)
	})
	if rows != 0 {
		t.Fatalf("bundles = %d on ambiguous input, want 0", rows)
	}
}
