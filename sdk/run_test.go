package sdk

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRunDispatch(t *testing.T) {
	h := RunHooks{
		TaskHooks: TaskHooks{
			Effect: func(site string, cap CapabilityRef, in any) (any, error) { return "e", nil },
			Load:   func(site string, fn any) ([]byte, error) { return []byte(`1`), nil },
			Tx:     func(site string, fn any) ([]byte, error) { return []byte(`2`), nil },
		},
		Wait:  func(site, signal string) ([]byte, error) { return []byte(`{"v":` + signal + `}`), nil },
		Sleep: func(site string, d time.Duration) error { return nil },
	}
	run := NewRun("ten1", "u1", h)
	if run.Context() == nil {
		t.Fatal("run ctx nil")
	}
	// Task verbs dispatch through Run (hookCarrier).
	if _, err := Effect(run, "es", CapabilityRef{ID: "c"}, nil); err != nil {
		t.Fatalf("effect: %v", err)
	}
	if _, err := Load(run, "ls", func(LoadReader) (int, error) { return 0, nil }); err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, err := Tx(run, "ts", func(Writer) (int, error) { return 0, nil }); err != nil {
		t.Fatalf("tx: %v", err)
	}
	// Wait/Sleep dispatch (string + Signal[T] forms).
	if _, err := Wait(run, "w", "sig"); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if _, err := Wait(run, "w", Signal[string]{Name: "sig"}); err != nil {
		t.Fatalf("wait typed: %v", err)
	}
	type P struct {
		V string `json:"v"`
	}
	// Note: hook returns {"v":sig} (unquoted) — decode fails loudly, not silently.
	if _, err := WaitAs[P](run, "w", "sig"); err == nil {
		t.Fatal("bad payload decoded silently")
	}
	if err := Sleep(run, "sl", time.Second); err != nil {
		t.Fatalf("sleep: %v", err)
	}
	// Control signals propagate (hooks surface them; verbs don't swallow).
	ph := h
	ph.Wait = func(site, signal string) ([]byte, error) { return nil, &Park{SignalChannel: signal} }
	ph.Sleep = func(site string, d time.Duration) error { return &Park{TimerAt: time.Now()} }
	parked := NewRun("t", "u", ph)
	if _, err := Wait(parked, "w", "s"); err == nil {
		t.Fatal("park swallowed")
	} else if p, ok := AsPark(err); !ok || p.SignalChannel != "s" {
		t.Fatalf("park = %+v %v", p, ok)
	}
	if err := Sleep(parked, "s", time.Second); err == nil {
		t.Fatal("sleep park swallowed")
	} else if _, ok := AsPark(err); !ok {
		t.Fatalf("sleep park not a Park: %v", err)
	}
	var sd *StepDone
	if !errors.As(&StepDone{Result: []byte("r")}, &sd) || string(sd.Result) != "r" {
		t.Fatal("StepDone assert broken")
	}
	if _, ok := AsStepDone(&StepDone{}); !ok {
		t.Fatal("AsStepDone broken")
	}
	// Flow-only enforcement: Task/Item refused (v3 §2.4).
	task := NewTask("t", "u", TaskHooks{})
	mustPanic(t, "wait on task", func() { _, _ = Wait(task, "w", "s") })
	mustPanic(t, "sleep on task", func() { _ = Sleep(task, "s", time.Second) })
	item := NewItem("t", "u", "r", TaskHooks{})
	mustPanic(t, "wait on item", func() { _, _ = Wait(item, "w", "s") })
	mustPanic(t, "sleep on item", func() { _ = Sleep(item, "s", time.Second) })
	// Refusals.
	mustPanic(t, "unbound wait", func() {
		_, _ = Wait(NewRun("t", "u", RunHooks{}), "w", "s")
	})
	mustPanic(t, "unbound sleep", func() { _ = Sleep(NewRun("t", "u", RunHooks{}), "s", 0) })
	mustPanic(t, "empty site", func() { _, _ = Wait(run, "", "s") })
	mustPanic(t, "empty signal", func() { _, _ = Wait(run, "w", "") })
	mustPanic(t, "bad signal", func() { _, _ = Wait(run, "w", 42) })
	mustPanic(t, "neg sleep", func() { _ = Sleep(run, "s", -1) })
	mustPanic(t, "empty tenant", func() { NewRun("", "u", h) })
}

func TestReplayCursor(t *testing.T) {
	sites := []SiteExpect{{Name: "a", Verb: "Load"}, {Name: "b", Verb: "Effect"}, {Name: "c", Verb: "Tx"}}
	// Step 1: a replays, b executes, c unreachable.
	c := NewReplayCursor(sites, 1)
	if m, err := c.Visit("a", "Load"); err != nil || m != VisitReplay {
		t.Fatalf("a = %v %v", m, err)
	}
	if m, err := c.Visit("b", "Effect"); err != nil || m != VisitExecute {
		t.Fatalf("b = %v %v", m, err)
	}
	if _, err := c.Visit("c", "Tx"); err == nil {
		t.Fatal("past-current accepted")
	} else if _, ok := AsDivergence(err); !ok {
		t.Fatalf("past-current not divergence: %v", err)
	}
	// Wrong order / wrong verb / beyond definition.
	c = NewReplayCursor(sites, 0)
	if _, err := c.Visit("b", "Effect"); err == nil {
		t.Fatal("skipped site accepted")
	} else if _, ok := AsDivergence(err); !ok {
		t.Fatalf("skip not divergence: %v", err)
	}
	c = NewReplayCursor(sites, 0)
	if _, err := c.Visit("a", "Tx"); err == nil {
		t.Fatal("verb swap accepted")
	}
	c = NewReplayCursor(sites[:1], 0)
	if _, err := c.Visit("a", "Load"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Visit("b", "Effect"); err == nil {
		t.Fatal("beyond-definition accepted")
	}
	// Wedge: first error sticks.
	c = NewReplayCursor(sites, 0)
	if _, err := c.Visit("zzz", "Load"); err == nil {
		t.Fatal("unknown accepted")
	}
	if _, err := c.Visit("a", "Load"); err == nil {
		t.Fatal("post-divergence recovery accepted")
	}
	var nilCursor *ReplayCursor
	if _, err := nilCursor.Visit("a", "Load"); err == nil {
		t.Fatal("nil cursor accepted")
	}
	var d *DivergenceError
	if !errors.As(&DivergenceError{Msg: "x"}, &d) {
		t.Fatal("DivergenceError assert broken")
	}
}

func TestTimeoutError(t *testing.T) {
	due := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	err := &TimeoutError{Due: due}
	got, ok := AsTimeout(err)
	if !ok || !got.Due.Equal(due) {
		t.Fatalf("AsTimeout = %v,%v", got, ok)
	}
	if !strings.Contains(err.Error(), "2026-12-07") {
		t.Fatalf("message = %q", err.Error())
	}
	if _, ok := AsTimeout(errors.New("x")); ok {
		t.Fatal("foreign error asserted as timeout")
	}
	// Wrapped forms assert (handlers wrap with context).
	if _, ok := AsTimeout(fmt.Errorf("wait: %w", err)); !ok {
		t.Fatal("wrapped timeout not asserted")
	}
}
