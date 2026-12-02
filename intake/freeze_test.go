package intake

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

func TestFreezeBundleDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-freeze-1"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	// Commit bytes first so junction FKs resolve.
	n, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: "a.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("aa")},
	})
	if err != nil || n != 1 {
		t.Fatalf("commit = %d %v", n, err)
	}
	var blobDigest string
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT digest FROM studio.artifact_blobs WHERE tenant_id = $1`, tn).Scan(&blobDigest)
	})
	if err != nil {
		t.Fatal(err)
	}
	files := []ManifestFile{{BoxID: "f1", Version: "v1", Name: "a.md", Digest: blobDigest, Size: 2, MediaType: "text/markdown", RetrievedAt: "2026-12-02T00:00:00Z"}}
	raw, digest, err := AssembleManifest(tn, "box-1", "folder-1", files, Grouping{Rule: "single-scan", Inputs: []string{"scan"}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	id, inserted, err := FreezeBundle(ctx, pool, tn, owner, epoch, "box-1", "folder-1", raw, digest, []string{blobDigest})
	if err != nil || !inserted || id != digest {
		t.Fatalf("freeze = %q %v %v", id, inserted, err)
	}
	// Idempotent refreeze.
	id2, inserted2, err := FreezeBundle(ctx, pool, tn, owner, epoch, "box-1", "folder-1", raw, digest, []string{blobDigest})
	if err != nil || inserted2 || id2 != digest {
		t.Fatalf("refreeze = %q %v %v", id2, inserted2, err)
	}
	// Pins: the bundle blob is pinned; a stray digest is not.
	pinned, unpinned, err := FilterPinned(ctx, pool, tn, []string{blobDigest, "deadbeef"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pinned) != 1 || pinned[0] != blobDigest || len(unpinned) != 1 {
		t.Fatalf("pinned = %v unpinned = %v", pinned, unpinned)
	}
	// Tampered bytes never freeze.
	bad := append([]byte(nil), raw...)
	bad[20] ^= 0xff
	if _, _, err := FreezeBundle(ctx, pool, tn, owner, epoch, "box-1", "folder-1", bad, digest, nil); err == nil {
		t.Fatal("tampered manifest froze")
	}
}
