package orch

// W2-attributed tests for additive W1-gap closures (W2-F1/F2). No
// existing W1 test or behavior is modified by these changes.

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

func TestClaimKindFiltersDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-claimkind-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		if _, ins, err := Enqueue(ctx, tx, tn, "k-poll", "box-poll", nil); err != nil || !ins {
			t.Fatalf("enqueue poll: %v %v", ins, err)
		}
		if _, ins, err := Enqueue(ctx, tx, tn, "k-agent", "agent-turn", nil); err != nil || !ins {
			t.Fatalf("enqueue agent: %v %v", ins, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		got, err := ClaimKind(ctx, tx, tn, "poll-worker", "box-poll", 10, 60)
		if err != nil {
			t.Fatalf("claimkind: %v", err)
		}
		if len(got) != 1 || got[0].Kind != "box-poll" {
			t.Fatalf("claimed %+v, want exactly the box-poll job", got)
		}
		got, err = ClaimKind(ctx, tx, tn, "poll-worker", "box-poll", 10, 60)
		if err != nil {
			t.Fatalf("reclaim: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("reclaim got %+v, want none (agent job is foreign)", got)
		}
		got, err = ClaimKind(ctx, tx, tn, "agent-worker", "agent-turn", 10, 60)
		if err != nil {
			t.Fatalf("agent claim: %v", err)
		}
		if len(got) != 1 || got[0].Kind != "agent-turn" {
			t.Fatalf("agent claimed %+v", got)
		}
		if _, err := ClaimKind(ctx, tx, tn, "w", "", 10, 60); err == nil {
			t.Fatal("empty kind accepted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestJournalObservedAppendDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "o-observed-1"
	err := store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
		l, err := Acquire(ctx, tx, tn, "cursor", "c/f", "ticktest", 60)
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		if _, err := Append(ctx, tx, tn, "cursor", "c/f", JournalObserved, l.Owner, l.Epoch, []byte(`{"file":"x"}`)); err != nil {
			t.Fatalf("append observed: %v", err)
		}
		got, err := ListSince(ctx, tx, tn, "cursor", "c/f", 0, 10)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if len(got) != 1 || got[0].Record != JournalObserved {
			t.Fatalf("listed %+v, want one observed row", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
