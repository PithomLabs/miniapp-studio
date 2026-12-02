package intake

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
)

func TestResolveActorDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-slack-resolve"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO studio.slack_actor_bindings (tenant_id, slack_team_id, slack_user_id, task_scope, credential, created_by)
VALUES ($1, 'T1', 'U1', '*', 'cred-1', 'owner'), ($1, 'T1', 'U2', 'task-a', 'cred-1', 'owner')`,
			tn)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := ResolveActor(ctx, pool, "T1", "U1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Tenant != tn || got[0].Credential != "cred-1" {
		t.Fatalf("bindings = %+v", got)
	}
	// Cross-team user ID matches nothing (team is in the key).
	got, err = ResolveActor(ctx, pool, "T2", "U1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("cross-team resolved: %+v", got)
	}
	got, err = ResolveActor(ctx, pool, "T1", "nobody")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("unknown actor resolved: %+v", got)
	}
}

func TestIngestEventDedupsDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-slack-ingest"
	ins, err := IngestEvent(ctx, pool, tn, "Ev9")
	if err != nil || !ins {
		t.Fatalf("first ingest = %v %v", ins, err)
	}
	ins, err = IngestEvent(ctx, pool, tn, "Ev9")
	if err != nil || ins {
		t.Fatalf("redelivery ingest = %v %v (want collapse)", ins, err)
	}
	// P3-3: ingest persists dedup only — no outbox rows at all.
	var jobs int
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1`, tn).Scan(&jobs)
	}); err != nil {
		t.Fatal(err)
	}
	if jobs != 0 {
		t.Fatalf("ingest enqueued %d outbox jobs, want 0", jobs)
	}
}

func TestClarifyRoundTripDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-slack-clarify"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO studio.poll_cursors (tenant_id, connection_id, folder_id, next_poll_at, notify_channel, notify_credential)
VALUES ($1, 'c', 'f', now(), 'C123', 'cred-1')`, tn)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var owner string
	var epoch int64
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		l, err := orch.Acquire(ctx, tx, tn, CursorLeaseKind, "c/f", "tick-a", 600)
		if err != nil {
			return err
		}
		owner, epoch = l.Owner, l.Epoch
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := RequestClarification(ctx, pool, tn, owner, epoch, "c", "f", "q1", "which task?"); err != nil {
		t.Fatal(err)
	}
	claimed, err := ClarifyOnce(ctx, pool, tn, "worker-1", 600)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("clarify job not claimed")
	}
	var channel string
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		var payload []byte
		if err := tx.QueryRow(ctx, `SELECT payload FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, SlackPostKind).Scan(&payload); err != nil {
			return err
		}
		var p SlackPostPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		channel = p.Channel
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if channel != "C123" {
		t.Fatalf("routed channel = %q", channel)
	}
	// Answer lands durably and idempotently.
	if err := AnswerClarification(ctx, pool, tn, "C123", "1.0", "U1", "1.1", "task A"); err != nil {
		t.Fatal(err)
	}
	if err := AnswerClarification(ctx, pool, tn, "C123", "1.0", "U1", "1.1", "task A"); err != nil {
		t.Fatal(err)
	}
	var answers int
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_journal WHERE tenant_id = $1 AND entity_kind = 'slack-thread'`, tn).Scan(&answers)
	})
	if answers != 1 {
		t.Fatalf("answer rows = %d, want 1 (idempotent)", answers)
	}
}

func TestClarifyOnceSkipsEmptyConfigDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-slack-clarify-empty"
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO studio.poll_cursors (tenant_id, connection_id, folder_id, next_poll_at)
VALUES ($1, 'c', 'f', now())`, tn)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var owner string
	var epoch int64
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		l, err := orch.Acquire(ctx, tx, tn, CursorLeaseKind, "c/f", "tick-a", 600)
		if err != nil {
			return err
		}
		owner, epoch = l.Owner, l.Epoch
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := RequestClarification(ctx, pool, tn, owner, epoch, "c", "f", "q1", "which?"); err != nil {
		t.Fatal(err)
	}
	claimed, err := ClarifyOnce(ctx, pool, tn, "worker-1", 600)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("clarify job not claimed")
	}
	var posts, done int
	if err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2`, tn, SlackPostKind).Scan(&posts); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM studio.orch_outbox WHERE tenant_id = $1 AND kind = $2 AND state = 'done'`, tn, ClarifyKind).Scan(&done)
	}); err != nil {
		t.Fatal(err)
	}
	if posts != 0 || done != 1 {
		t.Fatalf("posts = %d (want 0), clarify-done = %d (want 1)", posts, done)
	}
}

type stubTokens struct {
	token string
	err   error
}

func (s *stubTokens) Token(_ context.Context, _, _ string) (string, error) {
	return s.token, s.err
}

func TestPostOnceDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-slack-post"
	payload, _ := json.Marshal(SlackPostPayload{Channel: "C", Text: "status: ok", Credential: "cred-1"})
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		_, _, err := orch.Enqueue(ctx, tx, tn, "post-1", SlackPostKind, payload)
		return err
	})
	var posted []string
	poster := func(_ context.Context, token, channel, thread, text string) (string, error) {
		posted = append(posted, token+":"+channel+":"+text)
		return "2.0", nil
	}
	claimed, err := PostOnce(ctx, pool, tn, "worker-1", 600, &stubTokens{token: "tok"}, poster)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed || len(posted) != 1 {
		t.Fatalf("posted = %v", posted)
	}
	var state string
	_ = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state FROM studio.orch_outbox WHERE tenant_id = $1 AND dedup_key = 'post-1'`, tn).Scan(&state)
	})
	if state != orch.OutboxDone {
		t.Fatalf("job state = %q", state)
	}
}
