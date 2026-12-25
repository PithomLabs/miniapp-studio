package voice

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// blockingReadCloser serves scripted chunks, then blocks in Read until
// Close — like an HTTP response body mid-stream.
type blockingReadCloser struct {
	mu      sync.Mutex
	chunks  [][]byte
	closed  bool
	unblock chan struct{}
}

func newBlockingReadCloser(chunks ...[]byte) *blockingReadCloser {
	return &blockingReadCloser{chunks: chunks, unblock: make(chan struct{})}
}

func (b *blockingReadCloser) Read(p []byte) (int, error) {
	b.mu.Lock()
	if len(b.chunks) > 0 {
		c := b.chunks[0]
		b.chunks = b.chunks[1:]
		b.mu.Unlock()
		return copy(p, c), nil
	}
	b.mu.Unlock()
	<-b.unblock
	return 0, errors.New("read on closed body")
}

func (b *blockingReadCloser) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.closed {
		b.closed = true
		close(b.unblock)
	}
	return nil
}

func (b *blockingReadCloser) isClosed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

func closeSoon(t *testing.T, s *elevenReaderStream) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- s.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("Close hung (pump not joined)")
		return nil
	}
}

// Shutdown closes the body, joins the pump promptly, and reports no
// error for the cancel-induced read failure.
func TestElevenReaderCloseJoinsPump(t *testing.T) {
	rc := newBlockingReadCloser([]byte("aa"), []byte("bb"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &elevenReaderStream{chunks: make(chan []byte, 8), cancel: cancel, body: rc}
	s.wg.Add(1)
	go s.pump(ctx, rc)
	for i := 0; i < 2; i++ {
		select {
		case <-s.Chunks():
		case <-time.After(5 * time.Second):
			t.Fatal("scripted chunks never arrived")
		}
	}
	if err := closeSoon(t, s); err != nil {
		t.Fatalf("Close after shutdown: %v, want nil", err)
	}
	if !rc.isClosed() {
		t.Fatal("underlying body was not closed")
	}
	if _, ok := <-s.Chunks(); ok {
		t.Fatal("chunks channel left open after Close")
	}
}

// Cancellation first, then Close: same guarantees, still quiet.
func TestElevenReaderCancelThenClose(t *testing.T) {
	rc := newBlockingReadCloser()
	ctx, cancel := context.WithCancel(context.Background())
	s := &elevenReaderStream{chunks: make(chan []byte, 8), cancel: cancel, body: rc}
	s.wg.Add(1)
	go s.pump(ctx, rc)
	time.Sleep(50 * time.Millisecond) // let the pump block in Read
	cancel()
	if err := closeSoon(t, s); err != nil {
		t.Fatalf("Close after cancel: %v, want nil", err)
	}
	if !rc.isClosed() {
		t.Fatal("underlying body was not closed")
	}
}

// A genuine mid-stream read failure is reported, not truncated
// silently: failed delivery must not look like success.
func TestElevenReaderReadErrorLoud(t *testing.T) {
	rc := &failReader{err: errors.New("boom")}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &elevenReaderStream{chunks: make(chan []byte, 8), cancel: cancel, body: rc}
	s.wg.Add(1)
	go s.pump(ctx, rc)
	// Drain to termination, then Close must carry the failure.
	for range s.Chunks() {
	}
	if err := closeSoon(t, s); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("Close after read failure: %v, want boom", err)
	}
}

type failReader struct {
	err    error
	closed bool
}

func (f *failReader) Read([]byte) (int, error) { return 0, f.err }
func (f *failReader) Close() error             { f.closed = true; return nil }
