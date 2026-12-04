package durable

// Store conformance suite (RTD2/RTD3). Every Store implementation must pass
// every subtest: Memory runs here and now; pgStore runs owner-terminal
// against Neon (same suite, no fork). RED-first against stubs.

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func mkWorkflow(id, tenant string) Workflow {
	return Workflow{ID: id, Tenant: tenant, Kind: "k", Version: "v1",
		Status: StatusPending, Input: []byte(`{}`)}
}

func conformanceStore(t *testing.T, open func(t *testing.T) Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("CreateGet", func(t *testing.T) {
		s := open(t)
		w := mkWorkflow("w1", "t1")
		if err := s.CreateWorkflow(ctx, w); err != nil {
			t.Fatalf("create: %v", err)
		}
		if err := s.CreateWorkflow(ctx, w); !errors.Is(err, ErrExists) {
			t.Errorf("duplicate create must fail ErrExists, got %v", err)
		}
		got, err := s.GetWorkflow(ctx, "t1", "w1")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if got.Kind != "k" || got.Status != StatusPending {
			t.Errorf("round trip mismatch: %+v", got)
		}
		if _, err := s.GetWorkflow(ctx, "t1", "nope"); !errors.Is(err, ErrNotFound) {
			t.Errorf("unknown id must fail ErrNotFound, got %v", err)
		}
		if _, err := s.GetWorkflow(ctx, "other", "w1"); !errors.Is(err, ErrNotFound) {
			t.Errorf("cross-tenant get must fail ErrNotFound, got %v", err)
		}
	})

	t.Run("CompareAndSwap", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("w2", "t1"))
		if err := s.CompareAndSwapStatus(ctx, "t1", "w2", 0,
			[]Status{StatusCanceled}, StatusRunning); !errors.Is(err, ErrBadTransition) {
			t.Errorf("wrong from-set must fail ErrBadTransition, got %v", err)
		}
		if err := s.CompareAndSwapStatus(ctx, "t1", "w2", 0,
			[]Status{StatusPending}, StatusRunning); err != nil {
			t.Fatalf("valid transition: %v", err)
		}
		if err := s.CompareAndSwapStatus(ctx, "other", "w2", 0,
			[]Status{StatusRunning}, StatusCanceled); !errors.Is(err, ErrNotFound) {
			t.Errorf("cross-tenant CAS must fail ErrNotFound, got %v", err)
		}
		if err := s.CompareAndSwapStatus(ctx, "t1", "w2", 0,
			[]Status{StatusRunning}, StatusCompleted); err != nil {
			t.Fatal(err)
		}
		if err := s.CompareAndSwapStatus(ctx, "t1", "w2", 0,
			[]Status{StatusCompleted, StatusRunning}, StatusFailed); !errors.Is(err, ErrTerminal) {
			t.Errorf("terminal transition must fail ErrTerminal, got %v", err)
		}
	})

	t.Run("Checkpoint", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("w3", "t1"))
		rec := StepRecord{WorkflowID: "w3", Name: "s1", Status: "completed", Result: []byte("r")}
		if err := s.Checkpoint(ctx, "t1", "w3", 0, 1, 0, StatusRunning, rec); err != nil {
			t.Fatalf("checkpoint: %v", err)
		}
		got, _ := s.GetWorkflow(ctx, "t1", "w3")
		if got.NextStep != 1 {
			t.Errorf("pointer must advance, got %+v", got)
		}
		steps, err := s.ListSteps(ctx, "t1", "w3")
		if err != nil || len(steps) != 1 || steps[0].Name != "s1" {
			t.Errorf("step row must persist: %+v err=%v", steps, err)
		}
		_ = s.CompareAndSwapStatus(ctx, "t1", "w3", 0, []Status{StatusRunning}, StatusCompleted)
		if err := s.Checkpoint(ctx, "t1", "w3", 0, 2, 1, StatusRunning, rec); !errors.Is(err, ErrTerminal) {
			t.Errorf("checkpoint on terminal must fail ErrTerminal, got %v", err)
		}
	})

	t.Run("Attempts", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("w4", "t1"))
		for want := 1; want <= 3; want++ {
			n, err := s.IncrementAttempts(ctx, "t1", "w4", 0)
			if err != nil || n != want {
				t.Fatalf("attempt %d: n=%d err=%v", want, n, err)
			}
		}
	})

	t.Run("Signals", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("w5", "t1"))
		sig := SignalRecord{WorkflowID: "w5", Channel: "c", Payload: []byte("p")}
		if err := s.InsertSignal(ctx, "t1", sig); err != nil {
			t.Fatalf("insert: %v", err)
		}
		// Park AFTER the signal arrived: must consume, never park.
		payload, arrived, err := s.ParkWait(ctx, "t1", "w5", 0, "c", nil)
		if err != nil || !arrived || string(payload) != "p" {
			t.Fatalf("signal-before-park must arrive: %q %v %v", payload, arrived, err)
		}
		got, _ := s.GetWorkflow(ctx, "t1", "w5")
		if got.Status == StatusWaiting {
			t.Error("arrived signal must not park the workflow")
		}
		if got.WaitChan != "" || got.WaitTimer != nil {
			t.Errorf("consume must clear wait fields: %+v", got)
		}
		// Park with nothing pending: parks; late signal is consumable after.
		payload, arrived, err = s.ParkWait(ctx, "t1", "w5", 0, "c2", nil)
		if err != nil || arrived {
			t.Fatalf("clean park must wait: %v %v", arrived, err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "w5")
		if got.Status != StatusWaiting || got.WaitChan != "c2" {
			t.Fatalf("park must record wait state: %+v", got)
		}
		// Late signal on the parked channel: consume must clear the
		// recorded wait (the row previously held c2, so this bites).
		_ = s.InsertSignal(ctx, "t1", SignalRecord{WorkflowID: "w5", Channel: "c2", Payload: []byte("late")})
		payload, arrived, err = s.ParkWait(ctx, "t1", "w5", 0, "c2", nil)
		if err != nil || !arrived || string(payload) != "late" {
			t.Fatalf("late signal must arrive: %q %v %v", payload, arrived, err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "w5")
		if got.WaitChan != "" || got.WaitTimer != nil {
			t.Errorf("consume must clear recorded wait: %+v", got)
		}
	})

	t.Run("ParkWaitDueTimer", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("d1", "t1"))
		_ = s.CreateWorkflow(ctx, mkWorkflow("d2", "t1"))
		_ = s.CreateWorkflow(ctx, mkWorkflow("d3", "t1"))
		// Already-due timer: satisfied immediately, never parked.
		past := time.Now().UTC().Add(-time.Hour)
		payload, arrived, err := s.ParkWait(ctx, "t1", "d1", 0, "", &past)
		if err != nil || !arrived || payload != nil {
			t.Fatalf("due timer must arrive with empty payload: %q %v %v", payload, arrived, err)
		}
		got, _ := s.GetWorkflow(ctx, "t1", "d1")
		if got.Status == StatusWaiting || got.WaitTimer != nil {
			t.Errorf("arrived timer must not park: %+v", got)
		}
		// Future timer: parks.
		future := time.Now().UTC().Add(time.Hour)
		if _, arrived, err := s.ParkWait(ctx, "t1", "d2", 0, "", &future); err != nil || arrived {
			t.Fatalf("future timer must park: %v %v", arrived, err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "d2")
		if got.Status != StatusWaiting || got.WaitTimer == nil || !got.WaitTimer.Equal(future.Truncate(time.Microsecond)) {
			t.Errorf("park must record the deadline: %+v", got)
		}
		// Precision parity: sub-microsecond components truncate (pg
		// timestamptz granularity is microseconds; memory matches by
		// contract, never by tolerance). Nanos explicit: deterministic.
		// Fraction .789µs exceeds half a microsecond, so backends that
		// ROUND instead of truncating observably fail this case.
		_ = s.CreateWorkflow(ctx, mkWorkflow("d4", "t1"))
		nano := time.Now().UTC().Truncate(time.Second).Add(time.Hour).Add(123789 * time.Nanosecond)
		if _, arrived, err := s.ParkWait(ctx, "t1", "d4", 0, "", &nano); err != nil || arrived {
			t.Fatalf("nano timer must park: %v %v", arrived, err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "d4")
		if got.WaitTimer == nil || !got.WaitTimer.Equal(nano.Truncate(time.Microsecond)) {
			t.Errorf("stored deadline must truncate to microseconds: %+v", got)
		}
		// Stored deadline wins: park short, let it lapse, re-park with a
		// far-future deadline (a relative sleep recomputed on the wake
		// turn). Must still fire on the FIRST deadline, never extend.
		// Real time must pass here (each backend uses its own clock, and
		// the app clock may skew from database time): deadline +2s with
		// a 5s sleep tolerates skew in (-3s, +2s). Beyond that NTP is
		// broken, which is out of scope for this suite.
		short := time.Now().UTC().Add(2 * time.Second)
		if _, arrived, err := s.ParkWait(ctx, "t1", "d3", 0, "", &short); err != nil || arrived {
			t.Fatalf("short timer must park: %v %v", arrived, err)
		}
		time.Sleep(5 * time.Second)
		later := time.Now().UTC().Add(time.Hour)
		if _, arrived, err := s.ParkWait(ctx, "t1", "d3", 0, "", &later); err != nil || !arrived {
			t.Fatalf("lapsed stored deadline must arrive despite later re-park: %v %v", arrived, err)
		}
		// Arrival is non-destructive (F-minor-3): the stored deadline
		// survives so a crash before Checkpoint retries against the
		// ORIGINAL deadline instead of re-parking later. Clearing
		// happens atomically in Checkpoint (asserted below).
		got, _ = s.GetWorkflow(ctx, "t1", "d3")
		if got.WaitTimer == nil || !got.WaitTimer.Equal(short.Truncate(time.Microsecond)) {
			t.Errorf("arrival must preserve the stored deadline: %+v", got)
		}
		if err := s.Checkpoint(ctx, "t1", "d3", 0, 1, 0, StatusRunning,
			StepRecord{WorkflowID: "d3", Name: "s", Status: "completed"}); err != nil {
			t.Fatalf("checkpoint: %v", err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "d3")
		if got.WaitChan != "" || got.WaitTimer != nil {
			t.Errorf("checkpoint must clear the recorded wait: %+v", got)
		}
	})

	t.Run("DueWakeups", func(t *testing.T) {
		s := open(t)
		base := time.Now().UTC().Truncate(time.Second)
		_ = s.CreateWorkflow(ctx, mkWorkflow("due", "t1"))
		_ = s.CreateWorkflow(ctx, mkWorkflow("future", "t1"))
		_ = s.CreateWorkflow(ctx, mkWorkflow("stale", "t1"))
		// "due" parks a near timer; the sweep instant postdates it, so it
		// is listed. Parking an already-past timer arrives immediately
		// (ParkWaitDueTimer) and never enters the waiting set.
		soon := base.Add(time.Minute)
		future := base.Add(2 * time.Hour)
		if _, arrived, err := s.ParkWait(ctx, "t1", "due", 0, "", &soon); err != nil || arrived {
			t.Fatalf("near timer must park: %v %v", arrived, err)
		}
		if _, _, err := s.ParkWait(ctx, "t1", "future", 0, "", &future); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.ParkWait(ctx, "t1", "stale", 0, "sig", nil); err != nil {
			t.Fatal(err)
		}
		// Stale signal: insert then backdate is implementation-private;
		// conformance uses a zero grace to make any signal immediately due.
		_ = s.InsertSignal(ctx, "t1", SignalRecord{WorkflowID: "stale", Channel: "sig", Payload: []byte("x")})
		// Sweep instant postdates the near timer but predates the far
		// one (fixed base-relative offsets: no wall-clock race).
		now := base.Add(time.Hour)
		got, err := s.DueWakeups(ctx, now, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]bool{}
		for _, w := range got {
			ids[w.ID] = true
		}
		if !ids["due"] || !ids["stale"] || ids["future"] {
			t.Errorf("due set wrong: %v", ids)
		}
		got, err = s.DueWakeups(ctx, now, 0, 1)
		if err != nil || len(got) != 1 {
			t.Errorf("limit must cap at 1: %+v err=%v", got, err)
		}
		// Sweep is system-wide: a due row in another tenant lists too.
		_ = s.CreateWorkflow(ctx, mkWorkflow("xdue", "t2"))
		xsoon := base.Add(30 * time.Minute)
		if _, arrived, err := s.ParkWait(ctx, "t2", "xdue", 0, "", &xsoon); err != nil || arrived {
			t.Fatalf("x-tenant near timer must park: %v %v", arrived, err)
		}
		got, err = s.DueWakeups(ctx, now, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		ids = map[string]bool{}
		for _, w := range got {
			ids[w.Tenant+"/"+w.ID] = true
		}
		if !ids["t2/xdue"] {
			t.Errorf("sweep must cross tenants: %v", ids)
		}
	})

	t.Run("LastConsumed", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("lc", "t1"))
		// Nothing consumed: not found (not an error).
		if _, _, found, err := s.LastConsumedSignal(ctx, "t1", "lc", "c"); err != nil || found {
			t.Fatalf("fresh workflow must report none: found=%v err=%v", found, err)
		}
		// Consume at pointer 0: recorded with the pointer.
		_ = s.InsertSignal(ctx, "t1", SignalRecord{WorkflowID: "lc", Channel: "c", Payload: []byte("p1")})
		if _, arrived, err := s.ParkWait(ctx, "t1", "lc", 0, "c", nil); err != nil || !arrived {
			t.Fatalf("consume: %v %v", arrived, err)
		}
		payload, step, found, err := s.LastConsumedSignal(ctx, "t1", "lc", "c")
		if err != nil || !found || string(payload) != "p1" || step != 0 {
			t.Fatalf("must report (p1, 0): %q %d %v %v", payload, step, found, err)
		}
		// Advance the pointer, consume again: latest wins with its step.
		_ = s.Checkpoint(ctx, "t1", "lc", 0, 1, 0, StatusRunning,
			StepRecord{WorkflowID: "lc", Name: "s1", Status: "completed", Attempts: 1})
		_ = s.InsertSignal(ctx, "t1", SignalRecord{WorkflowID: "lc", Channel: "c", Payload: []byte("p2")})
		if _, arrived, err := s.ParkWait(ctx, "t1", "lc", 0, "c", nil); err != nil || !arrived {
			t.Fatalf("consume2: %v %v", arrived, err)
		}
		payload, step, found, err = s.LastConsumedSignal(ctx, "t1", "lc", "c")
		if err != nil || !found || string(payload) != "p2" || step != 1 {
			t.Fatalf("must report latest (p2, 1): %q %d %v %v", payload, step, found, err)
		}
		// Other channel: none. Cross-tenant / unknown: NotFound.
		if _, _, found, err := s.LastConsumedSignal(ctx, "t1", "lc", "other"); err != nil || found {
			t.Errorf("foreign channel must report none: %v %v", found, err)
		}
		if _, _, _, err := s.LastConsumedSignal(ctx, "mallory", "lc", "c"); !errors.Is(err, ErrNotFound) {
			t.Errorf("cross-tenant must fail NotFound, got %v", err)
		}
		if _, _, _, err := s.LastConsumedSignal(ctx, "t1", "nope", "c"); !errors.Is(err, ErrNotFound) {
			t.Errorf("unknown workflow must fail NotFound, got %v", err)
		}
	})

	t.Run("ParkWaitTerminal", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("term", "t1"))
		_ = s.CompareAndSwapStatus(ctx, "t1", "term", 0, []Status{StatusPending}, StatusCanceled)
		timer := time.Now().UTC().Add(time.Hour)
		if _, _, err := s.ParkWait(ctx, "t1", "term", 0, "", &timer); !errors.Is(err, ErrTerminal) {
			t.Errorf("timer park on terminal must fail ErrTerminal, got %v", err)
		}
		if _, _, err := s.ParkWait(ctx, "t1", "term", 0, "c", nil); !errors.Is(err, ErrTerminal) {
			t.Errorf("signal park on terminal must fail ErrTerminal, got %v", err)
		}
		got, _ := s.GetWorkflow(ctx, "t1", "term")
		if got.Status != StatusCanceled || got.WaitChan != "" || got.WaitTimer != nil {
			t.Errorf("refused park must not mutate: %+v", got)
		}
	})

	t.Run("SignalRace", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("race", "t1"))
		const producers, perProducer, consumers = 5, 10, 3
		const total = producers * perProducer
		var pwg sync.WaitGroup
		for p := 0; p < producers; p++ {
			pwg.Add(1)
			go func(p int) {
				defer pwg.Done()
				for i := 0; i < perProducer; i++ {
					payload := []byte(fmt.Sprintf("p%d-%d", p, i))
					if err := s.InsertSignal(ctx, "t1", SignalRecord{WorkflowID: "race", Channel: "c", Payload: payload}); err != nil {
						t.Errorf("insert: %v", err)
						return
					}
				}
			}(p)
		}
		var mu sync.Mutex
		seen := map[string]int{}
		var consumed atomic.Int64
		done := make(chan struct{})
		var cwg sync.WaitGroup
		for c := 0; c < consumers; c++ {
			cwg.Add(1)
			go func() {
				defer cwg.Done()
				for {
					if consumed.Load() >= total {
						return
					}
					select {
					case <-done:
						return
					default:
					}
					payload, arrived, err := s.ParkWait(ctx, "t1", "race", 0, "c", nil)
					if err != nil {
						t.Errorf("parkwait: %v", err)
						return
					}
					if arrived {
						mu.Lock()
						seen[string(payload)]++
						mu.Unlock()
						consumed.Add(1)
					} else {
						time.Sleep(5 * time.Millisecond)
					}
				}
			}()
		}
		pwg.Wait()
		// Generous deadline: the pg leg serializes ParkWaits on one row
		// lock over real network RTT (4 round trips per ParkWait), so 50
		// signals take ~100s across regions. The suite proves
		// exact-once under that latency; it is not a speed test.
		deadline := time.Now().Add(150 * time.Second)
		for consumed.Load() < total && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		close(done)
		cwg.Wait()
		if got := consumed.Load(); got != total {
			t.Fatalf("consumed %d of %d signals (loss or stall)", got, total)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(seen) != total {
			t.Fatalf("duplicate or lost payloads: %d distinct of %d", len(seen), total)
		}
		for payload, n := range seen {
			if n != 1 {
				t.Errorf("payload %q consumed %d times", payload, n)
			}
		}
	})

	t.Run("AdoptVersion", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("w7", "t1"))
		if err := s.AdoptVersion(ctx, "t1", "w7", "v2"); err == nil {
			t.Error("adopt from non-held must fail")
		}
		_ = s.CompareAndSwapStatus(ctx, "t1", "w7", 0, []Status{StatusPending}, StatusHeld)
		if err := s.AdoptVersion(ctx, "t1", "w7", "v2"); err != nil {
			t.Fatalf("adopt from held: %v", err)
		}
		got, _ := s.GetWorkflow(ctx, "t1", "w7")
		if got.Version != "v2" || got.Status != StatusPending {
			t.Errorf("adopt must set version + re-arm: %+v", got)
		}
	})

	t.Run("StuckWorkflows", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("st1", "t1"))
		_ = s.CreateWorkflow(ctx, mkWorkflow("st2", "t1"))
		_ = s.CreateWorkflow(ctx, mkWorkflow("st3", "t1"))
		rec := StepRecord{WorkflowID: "st1", Name: "s", Status: "completed"}
		// st1 RUNNING (stuck candidate); st2 stays pending; st3 parks.
		if err := s.Checkpoint(ctx, "t1", "st1", 0, 1, 0, StatusRunning, rec); err != nil {
			t.Fatal(err)
		}
		future := time.Now().UTC().Add(time.Hour)
		if _, _, err := s.ParkWait(ctx, "t1", "st3", 0, "", &future); err != nil {
			t.Fatal(err)
		}
		// A future cutoff makes every touched row stale: only status filters.
		// (pg shares one store across subtests, so other RUNNING rows may
		// appear — assert membership + status purity, like DueWakeups.)
		got, err := s.StuckWorkflows(ctx, time.Now().UTC().Add(2*time.Hour), 10)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]bool{}
		for _, w := range got {
			ids[w.ID] = true
			if w.Status != StatusRunning {
				t.Fatalf("only RUNNING rows may list: %+v", got)
			}
		}
		if !ids["st1"] || ids["st2"] || ids["st3"] {
			t.Fatalf("stuck set must include st1, exclude pending/waiting: %+v", got)
		}
		// Limit respected even with several candidates present.
		got, err = s.StuckWorkflows(ctx, time.Now().UTC().Add(2*time.Hour), 1)
		if err != nil || len(got) != 1 {
			t.Fatalf("limit must cap at 1: %+v %v", got, err)
		}
		// A past cutoff lists nothing (nothing is that stale).
		got, err = s.StuckWorkflows(ctx, time.Now().UTC().Add(-time.Hour), 10)
		if err != nil || len(got) != 0 {
			t.Fatalf("fresh rows must not list: %+v %v", got, err)
		}
		if _, err := s.StuckWorkflows(ctx, time.Now().UTC(), 0); err == nil {
			t.Error("non-positive limit must fail")
		}
		// NOTE: oldest-first ordering is asserted structurally, not by
		// rows: wall-clock UpdatedAt ties are timing-dependent, and both
		// backends share one ORDER shape (updated_at ASC, id ASC).
	})

	t.Run("InstallFence", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("fz", "t1"))
		got, _ := s.GetWorkflow(ctx, "t1", "fz")
		if got.Fence != 0 {
			t.Fatalf("fresh rows carry fence 0, got %+v", got)
		}
		if err := s.InstallFence(ctx, "t1", "fz", 1); err != nil {
			t.Fatalf("install gen 1: %v", err)
		}
		// Same generation reinstalls idempotently (lost-response retry).
		if err := s.InstallFence(ctx, "t1", "fz", 1); err != nil {
			t.Errorf("reinstall same gen must succeed: %v", err)
		}
		// Newer wins...
		if err := s.InstallFence(ctx, "t1", "fz", 2); err != nil {
			t.Fatalf("install gen 2: %v", err)
		}
		// ...and a delayed older generation can never overwrite it.
		if err := s.InstallFence(ctx, "t1", "fz", 1); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("older install must fail ErrStaleTurn, got %v", err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "fz")
		if got.Fence != 2 {
			t.Errorf("fence must stay 2 after rejected older install: %+v", got)
		}
		if err := s.InstallFence(ctx, "t1", "nope", 1); !errors.Is(err, ErrNotFound) {
			t.Errorf("unknown id must fail ErrNotFound, got %v", err)
		}
		if err := s.InstallFence(ctx, "mallory", "fz", 9); !errors.Is(err, ErrNotFound) {
			t.Errorf("cross-tenant install must fail ErrNotFound, got %v", err)
		}
	})

	t.Run("InstallFenceConverges", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("fc", "t1"))
		const racers = 8
		start := make(chan struct{})
		var wg sync.WaitGroup
		errs := make([]error, racers)
		for i := 0; i < racers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				errs[i] = s.InstallFence(ctx, "t1", "fc", int64(i+1))
			}(i)
		}
		close(start)
		wg.Wait()
		got, _ := s.GetWorkflow(ctx, "t1", "fc")
		if got.Fence != racers {
			t.Fatalf("concurrent installs must converge on max generation, got %+v", got)
		}
		// The max install always succeeds; losers either failed stale or
		// succeeded-then-were-overwritten — both correct, final value rules.
		if errs[racers-1] != nil {
			t.Errorf("max install must succeed: %v", errs[racers-1])
		}
		for i, err := range errs[:racers-1] {
			if err != nil && !errors.Is(err, ErrStaleTurn) {
				t.Errorf("loser %d: only stale-or-nil allowed, got %v", i+1, err)
			}
		}
	})

	t.Run("FenceEnforced", func(t *testing.T) {
		s := open(t)
		_ = s.CreateWorkflow(ctx, mkWorkflow("fe", "t1"))
		_ = s.InstallFence(ctx, "t1", "fe", 5)
		rec := StepRecord{WorkflowID: "fe", Name: "s1", Status: "completed", Result: []byte("r")}
		// Wrong generation on every turn mutation → ErrStaleTurn.
		if err := s.Checkpoint(ctx, "t1", "fe", 4, 1, 0, StatusRunning, rec); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("stale checkpoint must fail, got %v", err)
		}
		if err := s.CompareAndSwapStatus(ctx, "t1", "fe", 4, []Status{StatusPending}, StatusRunning); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("stale CAS must fail, got %v", err)
		}
		if _, _, err := s.ParkWait(ctx, "t1", "fe", 4, "c", nil); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("stale park must fail, got %v", err)
		}
		if _, err := s.IncrementAttempts(ctx, "t1", "fe", 4); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("stale increment must fail, got %v", err)
		}
		got, _ := s.GetWorkflow(ctx, "t1", "fe")
		if got.Status != StatusPending || got.NextStep != 0 || got.Attempts != 0 {
			t.Fatalf("stale writes must change nothing: %+v", got)
		}
		// Right generation proceeds.
		if _, err := s.IncrementAttempts(ctx, "t1", "fe", 5); err != nil {
			t.Fatalf("fenced increment: %v", err)
		}
		if err := s.Checkpoint(ctx, "t1", "fe", 5, 1, 0, StatusRunning, rec); err != nil {
			t.Fatalf("fenced checkpoint: %v", err)
		}
		// Wrong expected pointer → ErrStaleTurn even with the right fence
		// (no repeat, no regress, no skip).
		if err := s.Checkpoint(ctx, "t1", "fe", 5, 1, 0, StatusRunning, rec); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("repeat checkpoint must fail stale, got %v", err)
		}
		rec2 := StepRecord{WorkflowID: "fe", Name: "s2", Status: "completed", Result: []byte("r")}
		if err := s.Checkpoint(ctx, "t1", "fe", 5, 3, 2, StatusRunning, rec2); !errors.Is(err, ErrStaleTurn) {
			t.Errorf("skipping checkpoint must fail stale, got %v", err)
		}
		// Supervisory writes bypass the match WITHOUT touching the fence
		// (operator actions must never perturb turn ownership).
		if err := s.CompareAndSwapStatus(ctx, "t1", "fe", FenceSupervisory, []Status{StatusRunning}, StatusHeld); err != nil {
			t.Fatalf("supervisory CAS: %v", err)
		}
		got, _ = s.GetWorkflow(ctx, "t1", "fe")
		if got.Fence != 5 || got.Status != StatusHeld {
			t.Fatalf("supervisory write must leave the fence alone: %+v", got)
		}
		if _, err := s.IncrementAttempts(ctx, "t1", "fe", 5); err != nil {
			t.Errorf("installed generation must still match after supervisory write, got %v", err)
		}
		// Terminal rows refuse even supervisory writes.
		_ = s.CompareAndSwapStatus(ctx, "t1", "fe", FenceSupervisory, []Status{StatusHeld}, StatusCanceled)
		if err := s.CompareAndSwapStatus(ctx, "t1", "fe", FenceSupervisory, []Status{StatusCanceled}, StatusRunning); !errors.Is(err, ErrTerminal) {
			t.Errorf("supervisory write on terminal must fail ErrTerminal, got %v", err)
		}
	})
}

func TestStoreConformanceMemory(t *testing.T) {
	conformanceStore(t, func(t *testing.T) Store { return NewMemoryStore() })
}
