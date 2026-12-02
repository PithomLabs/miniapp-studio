package intake

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTickerValidation(t *testing.T) {
	ctx := context.Background()
	// Everything invalid at once must still fail closed (nil pool
	// first — no DB touch on any path below).
	bad := &Ticker{}
	if _, err := bad.Once(ctx); err == nil {
		t.Fatal("nil pool accepted")
	}
	if got := (func() (panicked bool) {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		bad.Loop(ctx, nil)
		return false
	})(); got {
		t.Fatal("Loop with nil report panicked")
	}
	var reported error
	bad.Loop(ctx, func(err error) { reported = err })
	if reported == nil {
		t.Fatal("Loop swallowed validation failure")
	}
}

func TestPollJobKeyUniquePerCycle(t *testing.T) {
	a := pollJobKey("c", "f", 100)
	b := pollJobKey("c", "f", 101)
	c := pollJobKey("c", "g", 100)
	if a == b || a == c {
		t.Fatalf("job keys collide: %q %q %q", a, b, c)
	}
	if !strings.HasPrefix(a, "poll-") {
		t.Fatalf("unexpected key shape %q", a)
	}
	if again := pollJobKey("c", "f", 100); again != a {
		t.Fatal("same cycle yields different keys")
	}
	// P3-1 separator collisions (reconstructed reviewer cases).
	if pollJobKey("a:b", "c", 7) == pollJobKey("a", "b:c", 7) {
		t.Fatal("colon-join collision across (conn, folder)")
	}
	if pollJobKey("a", "b", 7) == pollJobKey("a", "b7", 7) {
		t.Fatal("key collision across folder IDs")
	}
}

func TestScopeIDNoAlias(t *testing.T) {
	if scopeID("a/b", "c") == scopeID("a", "b/c") {
		t.Fatal("lease alias across slash-bearing IDs")
	}
	if scopeID("box-1", "folder-1") != "box-1/folder-1" {
		t.Fatalf("simple IDs changed shape: %q", scopeID("box-1", "folder-1"))
	}
	if scopeID("C", "1.0") != "C/1.0" {
		t.Fatalf("thread IDs changed shape: %q", scopeID("C", "1.0"))
	}
}

func TestStableQuestionIDNoCollision(t *testing.T) {
	a := stableQuestionID([]ManifestFile{{BoxID: "a:b", Version: "c"}})
	b := stableQuestionID([]ManifestFile{{BoxID: "a", Version: "b:c"}})
	if a == b {
		t.Fatal("question-ID collision across separator-bearing IDs")
	}
	// Stable across input order.
	one := []ManifestFile{{BoxID: "x", Version: "1"}, {BoxID: "y", Version: "2"}}
	two := []ManifestFile{{BoxID: "y", Version: "2"}, {BoxID: "x", Version: "1"}}
	if stableQuestionID(one) != stableQuestionID(two) {
		t.Fatal("question ID unstable across order")
	}
}

func TestPollPayloadCarriesIdentityOnly(t *testing.T) {
	var body PollJobPayload
	if err := json.Unmarshal(pollPayload("c", "f", "tick-a", 3), &body); err != nil {
		t.Fatal(err)
	}
	if body.ConnectionID != "c" || body.FolderID != "f" || body.Owner != "tick-a" || body.Epoch != 3 {
		t.Fatalf("payload lost fields: %+v", body)
	}
	var raw map[string]any
	if err := json.Unmarshal(pollPayload("c", "f", "tick-a", 3), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != 4 {
		t.Fatalf("payload carries unexpected fields: %v", raw)
	}
}

func TestChunkEntries(t *testing.T) {
	mk := func(n int, size int64) []BoxEntry {
		out := make([]BoxEntry, n)
		for i := range out {
			out[i] = BoxEntry{ID: fmt.Sprintf("f%d", i), Type: "file", Version: "v", Size: size}
		}
		return out
	}
	if got := chunkEntries(nil); len(got) != 1 || len(got[0]) != 0 {
		t.Fatalf("empty page = %d chunks, want one empty", len(got))
	}
	if got := chunkEntries(mk(50, 10)); len(got) != 1 {
		t.Fatalf("small page split into %d chunks", len(got))
	}
	if got := chunkEntries(mk(MaxChunkEntries+1, 10)); len(got) != 2 {
		t.Fatalf("101-entry page = %d chunks, want 2", len(got))
	}
	big := mk(3, MaxChunkBytes)
	if got := chunkEntries(big); len(got) != 3 {
		t.Fatalf("3×chunk-bytes page = %d chunks, want 3", len(got))
	}
	folders := make([]BoxEntry, MaxChunkEntries+5)
	for i := range folders {
		folders[i] = BoxEntry{ID: fmt.Sprintf("d%d", i), Type: "folder", Version: "v"}
	}
	if got := chunkEntries(folders); len(got) != 2 {
		t.Fatalf("folder-heavy page = %d chunks, want 2 (count-capped)", len(got))
	}
}

func TestAttemptsFailsClosed(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://localhost:1/closed")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	if _, err := attempts(ctx, pool, "t", 1); err == nil {
		t.Fatal("attempts on dead pool returned no error (cap defeated)")
	}
}

func TestLoopStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		(&Ticker{}).Loop(ctx, func(error) {})
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Loop did not stop")
	}
}
