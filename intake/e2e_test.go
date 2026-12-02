package intake

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

// TestJourneyHappyDB drives the full spine on fake surfaces: seed →
// tick → poll (2 pages) → assemble → freeze, via Runner.Once. Asserts
// the connected outcome: job done, bundle frozen with verified
// digest, watermark advanced, no clarification raised.
func TestJourneyHappyDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-e2e-happy"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	bridge := &scriptBridge{
		pages: map[string]PollResponse{
			"":   {Entries: []BoxEntry{{ID: "f1", Name: "a.md", Type: "file", Version: "v1", Size: 2}}, NextMarker: "m2"},
			"m2": {Entries: []BoxEntry{{ID: "f2", Name: "b.md", Type: "file", Version: "v1", Size: 2}}},
		},
		downloads: map[string][]byte{"f1": []byte("aa"), "f2": []byte("bb")},
	}
	r := &Runner{
		Pool: pool, Tenant: tn, Owner: "e2e", Batch: 5, LeaseTTL: 600,
		FetchKey: testFetchKey(), FetchTTL: 5 * time.Minute,
		Bridge: bridge, Commander: &captureCommander{},
		Tokens: &stubTokens{token: "tok"},
		Poster: func(_ context.Context, _, _, _, _ string) (string, error) { return "1.0", nil },
	}
	if err := r.Once(ctx); err != nil {
		t.Fatal(err)
	}
	var bundles, jobs, clarifies int
	var watermark int64
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&bundles); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND state = 'done'`, tn).Scan(&jobs); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, ClarifyKind).Scan(&clarifies); err != nil {
			return err
		}
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT COALESCE(page_checkpoint, '{}') FROM studio.poll_cursors WHERE tenant_id = $1`, tn).Scan(&raw); err != nil {
			return err
		}
		var cp struct {
			Assembled int64 `json:"assembled_seq"`
		}
		_ = json.Unmarshal(raw, &cp)
		watermark = cp.Assembled
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if bundles != 1 || jobs < 1 || clarifies != 0 || watermark == 0 {
		t.Fatalf("bundles = %d jobs-done = %d clarifies = %d watermark = %d", bundles, jobs, clarifies, watermark)
	}
	// The frozen bundle verifies end to end.
	var manifest, digest []byte
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		var m []byte
		var d string
		if err := tx.QueryRow(ctx, `SELECT manifest, digest FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&m, &d); err != nil {
			return err
		}
		manifest, digest = m, []byte(d)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifest(manifest, string(digest)); err != nil {
		t.Fatalf("frozen bundle fails verify: %v", err)
	}
	// Second pass is quiescent: nothing due, nothing new.
	if err := r.Once(ctx); err != nil {
		t.Fatal(err)
	}
	var bundles2 int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&bundles2)
	})
	if bundles2 != 1 {
		t.Fatalf("second pass froze %d bundles, want still 1", bundles2)
	}
}

// TestJourneyAmbiguousDB drives the clarify path: a root-split scan
// with no conventions freezes nothing, raises one stable question,
// routes it to Slack, and records the simulated answer.
func TestJourneyAmbiguousDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-e2e-ambig"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE studio.poll_cursors SET notify_channel = 'C9', notify_credential = 'cred-9' WHERE tenant_id = $1`, tn)
		return err
	})
	bridge := &scriptBridge{
		pages: map[string]PollResponse{
			"": {Entries: []BoxEntry{
				{ID: "f1", Name: "web/a.md", Type: "file", Version: "v1", Size: 2},
				{ID: "f2", Name: "api/b.md", Type: "file", Version: "v1", Size: 2},
			}},
		},
		downloads: map[string][]byte{"f1": []byte("aa"), "f2": []byte("bb")},
	}
	var posted []string
	r := &Runner{
		Pool: pool, Tenant: tn, Owner: "e2e", Batch: 5, LeaseTTL: 600,
		FetchKey: testFetchKey(), FetchTTL: 5 * time.Minute,
		Bridge: bridge, Commander: &captureCommander{},
		Tokens: &stubTokens{token: "tok"},
		Poster: func(_ context.Context, _, channel, _, text string) (string, error) {
			posted = append(posted, channel+":"+text)
			return "1.0", nil
		},
	}
	if err := r.Once(ctx); err != nil {
		t.Fatal(err)
	}
	var bundles, questions int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.prompt_bundles WHERE tenant_id = $1`, tn).Scan(&bundles); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, ClarifyKind).Scan(&questions)
	})
	if bundles != 0 || questions != 1 || len(posted) != 1 {
		t.Fatalf("bundles = %d questions = %d posted = %d", bundles, questions, len(posted))
	}
	// The human answers in-thread; the answer lands on the spine.
	if err := AnswerClarification(ctx, pool, tn, "C9", "1.0", "U9", "1.5", "web team owns both"); err != nil {
		t.Fatal(err)
	}
	var answers int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_journal WHERE tenant_id = $1 AND entity_kind = 'slack-thread'`, tn).Scan(&answers)
	})
	if answers != 1 {
		t.Fatalf("answers = %d, want 1", answers)
	}
}
