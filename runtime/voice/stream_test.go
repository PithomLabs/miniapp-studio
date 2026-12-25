package voice

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

// Concurrent producers racing shutdown must never panic, deadlock, or
// double-close. Runs under -race in the DB lane.
func TestStreamSenderConcurrentShutdown(t *testing.T) {
	s := newStreamSender[int]()
	const producers = 8
	const perProducer = 500
	var wg sync.WaitGroup
	for p := 0; p < producers; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for i := 0; i < perProducer; i++ {
				s.emit(p*perProducer + i)
			}
		}(p)
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	// Shutdown races the producers and is idempotent.
	s.shutdown()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("producers did not finish (deadlock?)")
	}
	s.shutdown()
	s.shutdown()
	n := 0
	closed := false
	timeout := time.After(30 * time.Second)
	for !closed {
		select {
		case _, ok := <-s.channel():
			if !ok {
				closed = true
			} else {
				n++
			}
		case <-timeout:
			t.Fatal("channel never closed")
		}
	}
	if n > producers*perProducer {
		t.Fatalf("delivered %d, more than emitted", n)
	}
	t.Logf("concurrent shutdown ok: %d delivered, channel closed once", n)
}

func fillSender(s *streamSender[int]) {
	for i := 0; i < streamBufCap; i++ {
		s.emit(i)
	}
}

// A reliable emit into a stalled stream fails loudly within the bound,
// never shed silently and never hung.
func TestStreamSenderReliableTimeout(t *testing.T) {
	old := streamEmitTimeout
	streamEmitTimeout = 50 * time.Millisecond
	defer func() { streamEmitTimeout = old }()
	s := newStreamSender[int]()
	fillSender(s)
	start := time.Now()
	err := s.emitReliable(context.Background(), 999)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("reliable emit on stalled stream: %v, want timeout error", err)
	}
	if time.Since(start) > 10*time.Second {
		t.Fatal("reliable emit hung past its bound")
	}
}

// Shutdown and cancellation unblock a pending reliable emit quietly:
// nothing downstream runs there, so silence is correct.
func TestStreamSenderReliableUnblocked(t *testing.T) {
	old := streamEmitTimeout
	streamEmitTimeout = 30 * time.Second
	defer func() { streamEmitTimeout = old }()

	s := newStreamSender[int]()
	fillSender(s)
	done := make(chan error, 1)
	go func() { done <- s.emitReliable(context.Background(), 1) }()
	time.Sleep(50 * time.Millisecond) // let it block
	s.shutdown()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("emit during shutdown: %v, want quiet nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not unblock reliable emit")
	}

	s2 := newStreamSender[int]()
	fillSender(s2)
	ctx, cancel := context.WithCancel(context.Background())
	done2 := make(chan error, 1)
	go func() { done2 <- s2.emitReliable(ctx, 1) }()
	time.Sleep(50 * time.Millisecond) // let it block
	cancel()
	select {
	case err := <-done2:
		if err != nil {
			t.Fatalf("emit during cancel: %v, want quiet nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not unblock reliable emit")
	}
	s2.shutdown()
}
