package voice

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// streamBufCap sizes producer channels for the drain-after-close
// consumer pattern: producers emit while the consumer has not started
// draining, so the buffer must absorb a whole utterance (observed
// single digits; utterances are seconds of audio).
const streamBufCap = 256

// streamEmitTimeout bounds one reliable emit: a final that cannot be
// delivered within this window fails loudly instead of hanging or
// shedding silently. A test-only override (same package).
var streamEmitTimeout = 5 * time.Second

// streamSender is the race-free teardown discipline for SDK-callback
// streams: provider callbacks emit from SDK goroutines while the owner
// shuts the stream down on another.
//
// Delivery is split by item kind: emit sheds past capacity (STT
// partials: interim by nature); emitReliable delivers or returns an
// explicit error (STT finals, TTS chunks: loss would corrupt
// downstream results). emitReliable unblocks on shutdown and context
// cancellation (quiet drops: nothing downstream runs there); only a
// live-stream stall fails loudly via timeout.
type streamSender[T any] struct {
	mu       sync.RWMutex
	ch       chan T
	done     chan struct{}
	once     sync.Once
	wg       sync.WaitGroup
	closed   bool
	shutting bool
}

func newStreamSender[T any]() *streamSender[T] {
	return &streamSender[T]{ch: make(chan T, streamBufCap), done: make(chan struct{})}
}

func (s *streamSender[T]) emit(v T) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return
	}
	select {
	case s.ch <- v:
	default:
	}
}

func (s *streamSender[T]) emitReliable(ctx context.Context, v T) error {
	// Add under RLock: shutdown takes Lock before closing done, so an
	// Add can never land racily against Wait's zero observation — a
	// counted send is either observed by Wait or bails on done.
	s.mu.RLock()
	s.wg.Add(1)
	shutting := s.shutting
	s.mu.RUnlock()
	defer s.wg.Done()
	if shutting {
		return nil
	}
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return nil
	}
	select {
	case s.ch <- v:
		s.mu.RUnlock()
		return nil
	default:
	}
	s.mu.RUnlock()
	timer := time.NewTimer(streamEmitTimeout)
	defer timer.Stop()
	select {
	case s.ch <- v:
		return nil
	case <-s.done:
		return nil
	case <-ctx.Done():
		return nil
	case <-timer.C:
		return fmt.Errorf("voice: reliable emit timed out after %s", streamEmitTimeout)
	}
}

func (s *streamSender[T]) shutdown() {
	s.once.Do(func() {
		s.mu.Lock()
		s.shutting = true
		close(s.done)
		s.mu.Unlock()
	})
	s.wg.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.ch)
	}
}

func (s *streamSender[T]) channel() <-chan T { return s.ch }
