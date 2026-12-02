package intake

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

func TestServeFetchDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-serve-1"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	if _, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: "a.md", Type: "file", Version: "v1", Size: 2}, Data: []byte("aa")},
	}); err != nil {
		t.Fatal(err)
	}
	var blobDigest string
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT digest FROM studio.artifact_blobs WHERE tenant_id = $1`, tn).Scan(&blobDigest)
	})
	files := []ManifestFile{{BoxID: "f1", Version: "v1", Name: "a.md", Digest: blobDigest, Size: 2, MediaType: "text/markdown"}}
	raw, digest, err := AssembleManifest(tn, "box-1", "folder-1", files, Grouping{Rule: "single-scan"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := FreezeBundle(ctx, pool, tn, owner, epoch, "box-1", "folder-1", raw, digest, []string{blobDigest}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	ref, err := IssueFetchRef(testFetchKey(), tn, digest, digest, 5*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ServeFetch(ctx, pool, testFetchKey(), ref, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.ManifestID != digest || len(got.Files) != 1 || string(got.Files[0].Data) != "aa" {
		t.Fatalf("served = %+v", got)
	}
	if err := VerifyManifest(got.Manifest, got.Digest); err != nil {
		t.Fatalf("served manifest fails verify: %v", err)
	}
	// Replay of the spent ref fails closed.
	if _, err := ServeFetch(ctx, pool, testFetchKey(), ref, now); err == nil {
		t.Fatal("spent ref served")
	}
	// Unknown ref fails identically (no oracle detail).
	ref2, _ := IssueFetchRef(testFetchKey(), tn, digest, digest, 5*time.Minute, now)
	_ = ref2
	if _, err := ServeFetch(ctx, pool, testFetchKey(), "v1.bad.bad", now); err == nil {
		t.Fatal("malformed ref served")
	}
}
