package intake

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

type captureCommander struct {
	target, manifest, digest, ref string
	calls                         int
	err                           error
}

func (c *captureCommander) Deliver(_ context.Context, target, manifestID, digest, ref string) error {
	c.target, c.manifest, c.digest, c.ref = target, manifestID, digest, ref
	c.calls++
	return c.err
}

func TestDeliverOnceHappyDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-deliver-1"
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
	payload, _ := json.Marshal(DeliverPayload{ManifestID: digest, Target: "https://gen.example/gw"})
	var jobID int64
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		id, ins, err := orch.Enqueue(ctx, tx, tn, "dl-1", DeliverKind, payload)
		jobID, _ = id, ins
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	cmd := &captureCommander{}
	claimed, err := DeliverOnce(ctx, pool, tn, "worker-1", 600, testFetchKey(), 5*time.Minute, cmd)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed || cmd.calls != 1 || cmd.manifest != digest {
		t.Fatalf("deliver calls = %d manifest = %q", cmd.calls, cmd.manifest)
	}
	// The minted ref verifies and names the bundle.
	claims, err := VerifyStateless(testFetchKey(), cmd.ref, time.Now().UTC())
	if err != nil || claims.Manifest != digest || claims.Digest != digest {
		t.Fatalf("ref claims = %+v %v", claims, err)
	}
	var state string
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE id = $1`, jobID).Scan(&state)
	})
	if state != orch.OutboxDone {
		t.Fatalf("job state = %q", state)
	}
}

func TestDeliverOnceMissingBundleDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-deliver-2"
	payload, _ := json.Marshal(DeliverPayload{ManifestID: "nope", Target: "https://gen.example/gw"})
	var jobID int64
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		id, _, err := orch.Enqueue(ctx, tx, tn, "dl-2", DeliverKind, payload)
		jobID = id
		return err
	})
	cmd := &captureCommander{}
	claimed, err := DeliverOnce(ctx, pool, tn, "worker-1", 600, testFetchKey(), 5*time.Minute, cmd)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed || cmd.calls != 0 {
		t.Fatal("missing bundle delivered")
	}
	var state string
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE id = $1`, jobID).Scan(&state)
	})
	if state != orch.OutboxError {
		t.Fatalf("job state = %q, want terminal", state)
	}
}
