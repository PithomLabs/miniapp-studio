package kerneltest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-kernel/audit"
	"github.com/PithomLabs/miniapp-kernel/authz"
	"github.com/PithomLabs/miniapp-kernel/idempotency"
	"github.com/PithomLabs/miniapp-kernel/journal"
	"github.com/PithomLabs/miniapp-kernel/minirun"
)

// CheckTick pins Class B over any Stores: first claim runs once,
// concurrent redeliveries collapse onto the winner's outcome, and
// terminal failures replay instead of re-executing.
func CheckTick(t *testing.T, name string, newStores func() *minirun.Stores) {
	t.Helper()
	ctx := context.Background()
	s := newStores()
	ns := "tick-" + name

	runs := 0
	out, dup, err := minirun.Tick(ctx, s, "t", ns, "fire-1", "op",
		minirun.TickPolicy{Await: 5 * time.Second, Lease: time.Minute}, func(minirun.HandlerCtx) ([]byte, error) {
			runs++
			return []byte("done"), nil
		})
	if err != nil || dup || string(out) != "done" || runs != 1 {
		t.Fatalf("%s: first = %q dup=%v err=%v runs=%d", name, out, dup, err, runs)
	}
	out2, dup2, err := minirun.Tick(ctx, s, "t", ns, "fire-1", "op",
		minirun.TickPolicy{Await: 5 * time.Second, Lease: time.Minute}, func(minirun.HandlerCtx) ([]byte, error) {
			runs++
			return []byte("again"), nil
		})
	if err != nil || !dup2 || string(out2) != "done" || runs != 1 {
		t.Fatalf("%s: replay = %q dup=%v err=%v runs=%d", name, out2, dup2, err, runs)
	}
	// Concurrent redelivery: N racers, one execution, all read it.
	var wg sync.WaitGroup
	type res struct {
		out []byte
		dup bool
		err error
	}
	got := make([]res, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			o, d, e := minirun.Tick(ctx, s, "t", ns, "fire-race", "op",
				minirun.TickPolicy{Await: 10 * time.Second, Lease: time.Minute}, func(minirun.HandlerCtx) ([]byte, error) {
					time.Sleep(200 * time.Millisecond)
					return []byte("winner"), nil
				})
			got[i] = res{o, d, e}
		}(i)
	}
	wg.Wait()
	for i, r := range got {
		if r.err != nil || string(r.out) != "winner" {
			t.Fatalf("%s: racer %d = %q, %v", name, i, r.out, r.err)
		}
	}
	// Terminal failure replays (no silent re-execution).
	_, _, err = minirun.Tick(ctx, s, "t", ns, "fire-fail", "op",
		minirun.TickPolicy{Lease: time.Minute}, func(minirun.HandlerCtx) ([]byte, error) {
			return nil, fmt.Errorf("provider down")
		})
	if err == nil {
		t.Fatalf("%s: failing tick succeeded", name)
	}
	_, _, err = minirun.Tick(ctx, s, "t", ns, "fire-fail", "op",
		minirun.TickPolicy{Lease: time.Minute}, func(minirun.HandlerCtx) ([]byte, error) {
			return []byte("x"), nil
		})
	if err == nil {
		t.Fatalf("%s: failed tick re-executed on replay", name)
	}
}

// CheckBatch pins Class C over any Stores: bounded refusal,
// exactly-once per item, cursor resume after abort, partial-failure
// reports under Continue, replay without re-execution, and
// resume-with-different-items rejected.
func CheckBatch(t *testing.T, name string, newStores func() *minirun.Stores) {
	t.Helper()
	ctx := context.Background()
	s := newStores()
	ns := "batch-" + name
	items := func(n int) []minirun.Item {
		var out []minirun.Item
		for i := 0; i < n; i++ {
			out = append(out, minirun.Item{ID: fmt.Sprintf("i-%d", i)})
		}
		return out
	}
	okHandler := func(minirun.HandlerCtx, minirun.Item) error { return nil }

	// Bound enforced before anything runs.
	if _, _, err := minirun.RunBatch(ctx, s, "t", ns, "big", items(5),
		minirun.BatchPolicy{MaxItems: 2, Lease: time.Minute}, "op", okHandler); err == nil {
		t.Fatalf("%s: oversized batch accepted", name)
	}
	// Happy path with per-item execution counting.
	runs := map[string]int{}
	rep, replayed, err := minirun.RunBatch(ctx, s, "t", ns, "b1", items(4),
		minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute}, "op", func(_ minirun.HandlerCtx, it minirun.Item) error {
			runs[it.ID]++
			return nil
		})
	if err != nil || replayed || rep.Completed != 4 || rep.Failed != 0 || rep.Total != 4 {
		t.Fatalf("%s: happy = %+v replayed=%v err=%v", name, rep, replayed, err)
	}
	// Replay: no re-execution, same report.
	rep2, replayed2, err := minirun.RunBatch(ctx, s, "t", ns, "b1", items(4),
		minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute}, "op", func(_ minirun.HandlerCtx, it minirun.Item) error {
			runs[it.ID]++
			return nil
		})
	if err != nil || !replayed2 || rep2.Completed != 4 {
		t.Fatalf("%s: replay = %+v replayed=%v err=%v", name, rep2, replayed2, err)
	}
	for id, n := range runs {
		if n != 1 {
			t.Fatalf("%s: item %s ran %d times", name, id, n)
		}
	}
	// Abort: stops at first failure; resume redrives and completes.
	// Redrive adopts past expiry (short lease + polled lapse keep
	// the test fast and deterministic).
	flaky := map[string]int{}
	abortPol := minirun.BatchPolicy{MaxItems: 10, Lease: 150 * time.Millisecond, OnError: minirun.OnErrorAbort}
	_, _, err = minirun.RunBatch(ctx, s, "t", ns, "b2", items(3), abortPol, "op",
		func(_ minirun.HandlerCtx, it minirun.Item) error {
			flaky[it.ID]++
			if it.ID == "i-1" && flaky[it.ID] == 1 {
				return fmt.Errorf("boom")
			}
			return nil
		})
	if err == nil {
		t.Fatalf("%s: abort batch succeeded", name)
	}
	waitLeaseExpired(t, s.Idempotency, idempotency.Key{Tenant: "t", Namespace: ns, Key: idempotency.Join("b2", "i-1")})
	rep3, replayed3, err := minirun.RunBatch(ctx, s, "t", ns, "b2", items(3), abortPol, "op",
		func(_ minirun.HandlerCtx, it minirun.Item) error {
			flaky[it.ID]++
			if it.ID == "i-1" && flaky[it.ID] == 1 {
				return fmt.Errorf("boom")
			}
			return nil
		})
	if err != nil || replayed3 || rep3.Completed != 3 || rep3.Failed != 0 {
		t.Fatalf("%s: resumed = %+v replayed=%v err=%v", name, rep3, replayed3, err)
	}
	if flaky["i-0"] != 1 || flaky["i-1"] != 2 || flaky["i-2"] != 1 {
		t.Fatalf("%s: run counts = %v (want 1/2/1)", name, flaky)
	}
	// Continue: partial failure completes with per-item errors.
	rep4, _, err := minirun.RunBatch(ctx, s, "t", ns, "b3", items(3),
		minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute, OnError: minirun.OnErrorContinue}, "op",
		func(_ minirun.HandlerCtx, it minirun.Item) error {
			if it.ID == "i-1" {
				return fmt.Errorf("bad row")
			}
			return nil
		})
	if err != nil {
		t.Fatalf("%s: continue batch errored: %v", name, err)
	}
	if rep4.Completed != 2 || rep4.Failed != 1 || rep4.Errors["i-1"] != "bad row" {
		t.Fatalf("%s: partial = %+v", name, rep4)
	}
	// Resume with a different item list is refused.
	if _, _, err := minirun.RunBatch(ctx, s, "t", ns, "b1", items(5),
		minirun.BatchPolicy{MaxItems: 10, Lease: time.Minute}, "op", okHandler); err == nil {
		t.Fatalf("%s: shape-changed resume accepted", name)
	}
}

// CheckDoEffect pins the effectful-operation composition: denied
// permissions journal nothing; CONFIRMED/FAILED/UNKNOWN outcomes
// flow through journal + receipt + audit; terminal replays never
// re-execute; error returns are typed.
func CheckDoEffect(t *testing.T, name string, newStores func() *minirun.Stores) {
	t.Helper()
	ctx := context.Background()
	s := newStores()
	ns := "fx-" + name
	perm := authz.Permission{Subject: "owner", Object: "campaign:7", Operation: "send"}
	spec := func(key string) minirun.EffectSpec {
		return minirun.EffectSpec{
			Op:   journal.Key{Tenant: "t", Namespace: ns, Key: key},
			Perm: perm, Actor: "op", Lease: time.Minute,
		}
	}
	confirm := func(minirun.AttemptCtx) (string, string, error) {
		return journal.StateConfirmed, "provider:ok", nil
	}
	// Happy path: allowed + confirmed.
	if err := minirun.DoEffect(ctx, s, spec("e1"), confirm); err != nil {
		t.Fatalf("%s: confirm: %v", name, err)
	}
	// Replay: no re-execution (the attempt func would fail the test).
	called := false
	if err := minirun.DoEffect(ctx, s, spec("e1"), func(minirun.AttemptCtx) (string, string, error) {
		called = true
		return journal.StateConfirmed, "x", nil
	}); err != nil || called {
		t.Fatalf("%s: replay err=%v called=%v", name, err, called)
	}
	// FAILED terminal with typed error; replay preserves it.
	fail := func(minirun.AttemptCtx) (string, string, error) {
		return "", "", fmt.Errorf("card declined")
	}
	var ferr *minirun.EffectFailedError
	if err := minirun.DoEffect(ctx, s, spec("e2"), fail); !errors.As(err, &ferr) {
		t.Fatalf("%s: failed outcome = %v", name, err)
	} else if !strings.Contains(ferr.Evidence, "card declined") {
		t.Fatalf("%s: evidence = %q", name, ferr.Evidence)
	}
	if err := minirun.DoEffect(ctx, s, spec("e2"), confirm); !errors.As(err, &ferr) {
		t.Fatalf("%s: failed replay = %v", name, err)
	}
	// UNKNOWN quarantines with typed error; replay preserves it.
	ambig := func(minirun.AttemptCtx) (string, string, error) {
		return journal.StateUnknown, "timeout-after-send", nil
	}
	var uerr *minirun.EffectUnknownError
	if err := minirun.DoEffect(ctx, s, spec("e3"), ambig); !errors.As(err, &uerr) {
		t.Fatalf("%s: unknown outcome = %v", name, err)
	}
	if err := minirun.DoEffect(ctx, s, spec("e3"), confirm); !errors.As(err, &uerr) {
		t.Fatalf("%s: unknown replay re-executed: %v", name, err)
	}
	// Denied permission: error, and NO journal row exists.
	badPerm := authz.Permission{Subject: "stranger", Object: "campaign:7", Operation: "send"}
	badSpec := minirun.EffectSpec{Op: journal.Key{Tenant: "t", Namespace: ns, Key: "e4"}, Perm: badPerm, Actor: "op", Lease: time.Minute}
	ran := false
	if err := minirun.DoEffect(ctx, s, badSpec, func(minirun.AttemptCtx) (string, string, error) {
		ran = true
		return journal.StateConfirmed, "x", nil
	}); err == nil || ran {
		t.Fatalf("%s: denied effect ran=%v err=%v", name, ran, err)
	}
	if _, err := s.Journal.Lookup(ctx, badSpec.Op); !errors.Is(err, journal.ErrNoEffect) {
		t.Fatalf("%s: denied effect journaled: %v", name, err)
	}
	// M5 receipt/audit typing: the decided receipt carries actor +
	// canonical digest; same inputs digest identically across runs
	// (framing-injective: separator-bearing identities that naive
	// concatenation would alias digest distinctly).
	digOf := func(key string) string {
		recs, err := s.Receipts.List(ctx, "t", ns, key)
		if err != nil || len(recs) != 1 {
			t.Fatalf("%s: receipts for %s = %+v %v", name, key, recs, err)
		}
		return recs[0].Digest
	}
	d1 := digOf("e1")
	if len(d1) != 64 {
		t.Fatalf("%s: digest shape = %q", name, d1)
	}
	for _, c := range d1 {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			t.Fatalf("%s: digest not lowercase hex: %q", name, d1)
		}
	}
	recs1, _ := s.Receipts.List(ctx, "t", ns, "e1")
	if recs1[0].Actor != "op" {
		t.Fatalf("%s: receipt actor = %q", name, recs1[0].Actor)
	}
	// Same outcome, different evidence → different digest.
	evA := func(minirun.AttemptCtx) (string, string, error) {
		return journal.StateConfirmed, "evidence-A", nil
	}
	if err := minirun.DoEffect(ctx, s, spec("e6"), evA); err != nil {
		t.Fatal(err)
	}
	if d := digOf("e6"); d == d1 {
		t.Fatalf("%s: evidence change invisible in digest", name)
	}
	// Framing ambiguity: (ns=n,key=a/b) vs (ns=n/a,key=b) digest
	// distinctly (naive concatenation aliases them).
	ambA := minirun.EffectSpec{Op: journal.Key{Tenant: "t", Namespace: "n", Key: "a/b"}, Perm: perm, Actor: "op", Lease: time.Minute}
	ambB := minirun.EffectSpec{Op: journal.Key{Tenant: "t", Namespace: "n/a", Key: "b"}, Perm: perm, Actor: "op", Lease: time.Minute}
	same := func(minirun.AttemptCtx) (string, string, error) {
		return journal.StateConfirmed, "same", nil
	}
	if err := minirun.DoEffect(ctx, s, ambA, same); err != nil {
		t.Fatal(err)
	}
	if err := minirun.DoEffect(ctx, s, ambB, same); err != nil {
		t.Fatal(err)
	}
	ra, _ := s.Receipts.List(ctx, "t", "n", "a/b")
	rb, _ := s.Receipts.List(ctx, "t", "n/a", "b")
	if len(ra) != 1 || len(rb) != 1 || ra[0].Digest == rb[0].Digest {
		t.Fatalf("%s: framing alias: %+v vs %+v", name, ra, rb)
	}
	// Audit cross-link (memory leg reads its sink; PG rows flow
	// through the same emit path the K4 suite covers).
	if mem, ok := s.Audit.(*audit.Memory); ok {
		found := false
		for _, e := range mem.Events() {
			if e.Action != "effect.decided" || e.Details["op"] != "e1" {
				continue
			}
			found = true
			if e.Object != idempotency.ProviderKey("t", ns, "e1") {
				t.Fatalf("%s: audit object = %q", name, e.Object)
			}
			if e.CorrelationID != idempotency.Join("t", ns, "e1", "attempt-1") {
				t.Fatalf("%s: audit correlation = %q", name, e.CorrelationID)
			}
			if e.Provenance != "kernel/minirun" {
				t.Fatalf("%s: audit provenance = %q", name, e.Provenance)
			}
			if e.Digest != d1 {
				t.Fatalf("%s: audit digest %q != receipt digest %q", name, e.Digest, d1)
			}
		}
		if !found {
			t.Fatalf("%s: no effect.decided audit for e1", name)
		}
	}

	// M10 abandonment quarantine: a non-terminal attempt outcome
	// decides UNKNOWN with evidence naming the caller bug (never
	// wedges in ATTEMPTING), closes the attempt, and records the
	// receipt; the caller still gets the bug error, loudly.
	bogus := func(minirun.AttemptCtx) (string, string, error) {
		return "BOGUS", "nonsense", nil
	}
	if err := minirun.DoEffect(ctx, s, spec("e5"), bogus); err == nil ||
		!strings.Contains(err.Error(), "non-terminal") {
		t.Fatalf("%s: invalid outcome err = %v", name, err)
	}
	quar, err := s.Journal.Lookup(ctx, journal.Key{Tenant: "t", Namespace: ns, Key: "e5"})
	if err != nil || quar.State != journal.StateUnknown {
		t.Fatalf("%s: quarantined = %+v %v", name, quar, err)
	}
	atts, err := s.Journal.Attempts(ctx, journal.Key{Tenant: "t", Namespace: ns, Key: "e5"})
	if err != nil || len(atts) != 1 || atts[0].State != journal.StateUnknown {
		t.Fatalf("%s: quarantined attempts = %+v %v", name, atts, err)
	}
	if !strings.Contains(atts[0].CloseEvidence, "BOGUS") {
		t.Fatalf("%s: quarantine evidence = %q", name, atts[0].CloseEvidence)
	}
	recs, err := s.Receipts.List(ctx, "t", ns, "e5")
	if err != nil || len(recs) != 1 || recs[0].Outcome != journal.StateUnknown {
		t.Fatalf("%s: quarantine receipts = %+v %v", name, recs, err)
	}
	// Typed-nil Authz denies without panicking (L2: DoEffect's
	// `s.Authz == nil` cannot see a typed nil; authz.Check's
	// reflect guard denies it before Allows is called).
	var typedNil *authz.StaticPolicy
	s.Authz = typedNil
	if err := minirun.DoEffect(ctx, s, spec("e6"), confirm); err == nil ||
		!strings.Contains(err.Error(), "denied") {
		t.Fatalf("%s: typed-nil err = %v", name, err)
	}
}
