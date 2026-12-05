package evalkit

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEvalkit_ManualClock(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewManualClock(start)
	if got := c.Now(); !got.Equal(start) {
		t.Fatalf("Now = %v", got)
	}
	c.Advance(90 * time.Second)
	if got := c.Now(); !got.Equal(start.Add(90 * time.Second)) {
		t.Fatalf("Now = %v", got)
	}
	if got := (SystemClock{}.Now()); got.IsZero() {
		t.Fatal("system clock returned zero")
	}
}

func TestEvalkit_FailerScript(t *testing.T) {
	f := NewFailer(nil, errTestBoom, nil)
	if err := f.Next(); err != nil {
		t.Fatalf("call 1 = %v, want nil", err)
	}
	if err := f.Next(); !errors.Is(err, errTestBoom) {
		t.Fatalf("call 2 = %v, want boom", err)
	}
	if err := f.Next(); err != nil {
		t.Fatalf("call 3 = %v, want nil", err)
	}
	if !f.Exhausted() {
		t.Fatal("want exhausted after script ends")
	}
	if err := f.Next(); err != nil {
		t.Fatalf("past-end call = %v, want nil (fail-open past script)", err)
	}
	if got := f.Calls(); got != 4 {
		t.Fatalf("calls = %d, want 4", got)
	}
}

func TestEvalkit_FailerConcurrent(t *testing.T) {
	f := NewFailer(nil, nil, nil, nil)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = f.Next() }()
	}
	wg.Wait()
	if got := f.Calls(); got != 4 {
		t.Fatalf("calls = %d, want 4", got)
	}
}

func TestEvalkit_AdversarialCorpus(t *testing.T) {
	corpus := AdversarialStrings()
	if len(corpus) < 8 {
		t.Fatalf("corpus has %d entries, want >= 8", len(corpus))
	}
	joined := strings.Join(corpus, "\n")
	for _, want := range []string{"", "../", "\x00", "'", "\n", "x"} {
		found := want == "" && len(corpus[0]) == 0
		if !found {
			found = strings.Contains(joined, want)
		}
		if !found {
			t.Fatalf("corpus missing class %q", want)
		}
	}
	var big bool
	for _, s := range corpus {
		if len(s) > 10000 {
			big = true
		}
	}
	if !big {
		t.Fatal("corpus missing oversize entry")
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTestBoom = testErr("boom")
