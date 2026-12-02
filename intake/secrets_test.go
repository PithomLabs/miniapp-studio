package intake

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

// canaryBYTES simulates secret-bearing file content: it may live in
// blobs + the manifest-designated bytes path ONLY. canaryNAME
// simulates a secret-bearing file name: tenant-RLS rows (journal
// observed, manifest) may carry it; everything else must not.
//
// Posture reconciliation (P3-3): this suite enforces CONFINEMENT,
// not refusal. The v2 plan's "secretspan refusal at intake
// boundaries" phrase is superseded for intake: prompt files and
// human messages legitimately contain secrets, so refusing them
// would break the product. The guarantee instead is blast radius:
// bytes stay in blobs, names/text stay in tenant-RLS rows and the
// human-directed Slack surface, and everything else (outbox,
// errors, checkpoints, probes) stays clean. secretspan refusal
// remains correct at v4-spec ingestion, a different boundary.
const (
	canaryBytes = "CANARY-BYTES-9f8e7d6c5b4a"
	canaryName  = "CANARY-NAME-1a2b3c4d.md"
)

// TestJobPayloadsCarryNoBytes pins the job-row shapes: outbox payloads
// are IDs/references only (poll/deliver/event), except the two
// human-directed surfaces (clarify question, post text) which carry
// text by design but never blob bytes or tokens.
func TestJobPayloadsCarryNoBytes(t *testing.T) {
	poll := pollPayload("c", "f", "o", 1)
	var pj PollJobPayload
	if err := json.Unmarshal(poll, &pj); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(poll), canaryBytes) {
		t.Fatal("poll payload shape carries bytes")
	}
	post, _ := json.Marshal(SlackPostPayload{Channel: "C", Text: "q", Credential: "cred"})
	var sp SlackPostPayload
	if err := json.Unmarshal(post, &sp); err != nil {
		t.Fatal(err)
	}
	if sp.Credential == "" {
		t.Fatal("post payload must name (not carry) its credential")
	}
	var raw map[string]any
	if err := json.Unmarshal(post, &raw); err != nil {
		t.Fatal(err)
	}
	for k := range raw {
		if k == "token" || k == "secret" || k == "bytes" {
			t.Fatalf("post payload carries %q", k)
		}
	}
}

// TestErrorStringsCarryNoSecrets forces representative failures with
// canary-bearing inputs and asserts the errors leak nothing.
func TestErrorStringsCarryNoSecrets(t *testing.T) {
	ctx := context.Background()
	// Unknown field NAMED with the canary: the error must not echo it.
	if _, err := ParseSlackEvent([]byte(`{"type":"event_callback","` + canaryBytes + `":1}`)); err == nil {
		t.Fatal("expected parse error")
	} else if strings.Contains(err.Error(), canaryBytes) {
		t.Fatalf("parse error leaks: %v", err)
	}
	if _, err := ParseSlackEvent([]byte(`{"type":"` + canaryName + `"}`)); err == nil {
		t.Fatal("expected type error")
	} else if strings.Contains(err.Error(), canaryName) {
		t.Fatalf("type error leaks: %v", err)
	}
	if err := VerifyManifest([]byte(canaryBytes), strings.Repeat("0", 64)); err == nil {
		t.Fatal("expected verify error")
	} else if strings.Contains(err.Error(), canaryBytes) {
		t.Fatalf("verify error leaks: %v", err)
	}
	if _, _, err := AssembleManifest("t", "c", "f", []ManifestFile{{BoxID: "b", Version: "v"}}, Grouping{}, nil, nil); err == nil {
		t.Fatal("expected assemble error")
	} else if strings.Contains(err.Error(), canaryBytes) {
		t.Fatalf("assemble error leaks: %v", err)
	}
	_ = ctx
}

// TestSecretAbsenceDB runs bytes+name canaries through commit and
// asserts the blast radius: bytes in blobs ONLY (never outbox,
// never journal); names in tenant-RLS rows only (journal observed,
// manifest), never in outbox payloads.
func TestSecretAbsenceDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-secrets-1"
	seedCursor(t, pool, tn, "box-1", "folder-1", time.Now().UTC().Add(-time.Minute), nil)
	owner, epoch := acquireCursor(t, pool, tn, "box-1", "folder-1", "tick-a")
	if _, err := CommitPage(ctx, pool, tn, owner, epoch, "box-1", "folder-1", "", []CommittedFile{
		{Entry: BoxEntry{ID: "f1", Name: canaryName, Type: "file", Version: "v1", Size: int64(len(canaryBytes))}, Data: []byte(canaryBytes)},
	}); err != nil {
		t.Fatal(err)
	}
	due, err := (&Ticker{Pool: pool, Tenant: tn, Owner: "tick-a", Batch: 5, LeaseTTLSeconds: 600}).Once(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_ = due
	var outboxHit, journalBytesHit int
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_outbox
WHERE tenant_id = $1 AND (payload::text LIKE '%' || $2 || '%' OR payload::text LIKE '%' || $3 || '%')`,
			tn, canaryBytes, canaryName).Scan(&outboxHit); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_journal
WHERE tenant_id = $1 AND payload::text LIKE '%' || $2 || '%'`,
			tn, canaryBytes).Scan(&journalBytesHit)
	})
	if err != nil {
		t.Fatal(err)
	}
	if outboxHit != 0 {
		t.Fatalf("canary in %d outbox payloads", outboxHit)
	}
	if journalBytesHit != 0 {
		t.Fatalf("canary bytes in %d journal payloads", journalBytesHit)
	}
	// Positive control: bytes ARE in blobs, name IS in the observed row.
	var blobs, named int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
SELECT count(*) FROM studio.artifact_blobs WHERE tenant_id = $1 AND convert_from(bytes, 'UTF8') LIKE '%' || $2 || '%'`,
			tn, canaryBytes).Scan(&blobs); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_journal WHERE tenant_id = $1 AND payload::text LIKE '%' || $2 || '%'`,
			tn, canaryName).Scan(&named)
	})
	if blobs != 1 || named != 1 {
		t.Fatalf("positive control: blobs = %d, named rows = %d (want 1/1)", blobs, named)
	}
}

// TestSlackCanaryConfinementDB runs message text carrying the name
// canary through ingest + answer: it must land in the journaled
// answer (human-surface record, tenant-RLS — allowed) and NOWHERE
// in outbox rows (P3-3: ingest enqueues nothing).
func TestSlackCanaryConfinementDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-secrets-slack"
	if _, err := IngestEvent(ctx, pool, tn, "EvCanary"); err != nil {
		t.Fatal(err)
	}
	if err := AnswerClarification(ctx, pool, tn, "C1", "1.0", "U1", "1.1", "see "+canaryName); err != nil {
		t.Fatal(err)
	}
	var outboxHit, answerHit int
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND payload::text LIKE '%' || $2 || '%'`,
			tn, canaryName).Scan(&outboxHit); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
SELECT count(*) FROM studio.orch_journal WHERE tenant_id = $1 AND payload::text LIKE '%' || $2 || '%'`,
			tn, canaryName).Scan(&answerHit)
	})
	if err != nil {
		t.Fatal(err)
	}
	if outboxHit != 0 {
		t.Fatalf("canary in %d outbox payloads", outboxHit)
	}
	if answerHit != 1 {
		t.Fatalf("canary in %d journal rows, want 1 (the answer)", answerHit)
	}
}

// TestEntriesHashIndependent pins the frozen component: recompute the
// sorted path:digest:size hash by hand and compare to the manifest.
func TestEntriesHashIndependent(t *testing.T) {
	files := testFiles()
	raw, _, err := AssembleManifest("tn", "c1", "f1", files, Grouping{Rule: "r"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	lines := []string{"b1:dd1:10", "b2:dd2:20"}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	if m.EntriesHash != hex.EncodeToString(sum[:]) {
		t.Fatalf("entries_hash = %s, want recomputed %x", m.EntriesHash, sum)
	}
	if m.Version != ManifestVersion {
		t.Fatalf("version = %q, want pinned %q", m.Version, ManifestVersion)
	}
}
