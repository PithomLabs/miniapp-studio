package minirun

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Checker is the cooperative stand-down handle: Check verifies the
// caller still owns its generation. RU-R1's concrete K6 Fence
// satisfies this interface structurally (compile-time asserted in
// lease.go); minirun defines it here so handler contexts never
// import upward (no import cycle by construction — minirun is the
// leaf). Check takes a context (deviation from the plan's spelling:
// store-backed checks need cancellation; a context-free check would
// hide it).
type Checker interface {
	Check(ctx context.Context) error
}

// (No unchecked Checker exists: every attempt context carries a
// real K6 fence from its claim or adoption. Pre-fence code paths
// were interim and are gone.)

// HandlerCtx is the sealed batch/tick handler context: DoEffect plus
// read-only outcome accessors and NOTHING ELSE (reflect-asserted in
// kerneltest — no Store/pool/tx-returning method). It embeds
// context.Context, so handlers use it wherever a ctx fits. The
// stores travel in an unexported field: Miniapp code cannot reach
// raw journal/receipt/cursor/pool handles from here by construction.
type HandlerCtx struct {
	context.Context
	stores *Stores
	// effects tracks this handler's DoEffect confirmations for the
	// Row 18 ordering rule (nil outside runner execution — the zero
	// value stays usable; see note()).
	effects *effectTracker
}

// effectTracker records which of one handler's DoEffect calls
// confirmed. Shared by value copies of HandlerCtx (the mutex lives
// behind the pointer, like AttemptCtx's call log).
type effectTracker struct {
	mu          sync.Mutex
	unconfirmed []Key
}

// note records one DoEffect return: nil means CONFIRMED (DoEffect
// returns nil only for CONFIRMED — every other outcome is a typed
// error), anything else leaves the op unconfirmed.
func (t *effectTracker) note(op Key, err error) {
	if err == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.unconfirmed = append(t.unconfirmed, op)
}

// pending returns the ops left unconfirmed (a copy — callers never
// alias the tracker's slice).
func (t *effectTracker) pending() []Key {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]Key(nil), t.unconfirmed...)
}

// TickFunc is one tick's handler: it receives the sealed context
// (use it as the ctx; effectful work goes through DoEffect).
type TickFunc func(HandlerCtx) ([]byte, error)

// BatchFunc is one batch item's handler under the sealed context.
type BatchFunc func(HandlerCtx, Item) error

// DoEffect executes one effectful operation from a handler through
// the full safety stack (same contract as the package-level
// DoEffect). The return is tracked: a handler that swallows a
// DoEffect error and reports success fails the Row 18 ordering rule
// (the runner refuses to advance past the unconfirmed effect).
func (h HandlerCtx) DoEffect(spec EffectSpec, attempt AttemptFunc) error {
	err := DoEffect(h.Context, h.stores, spec, attempt)
	if h.effects != nil {
		h.effects.note(spec.Op, err)
	}
	return err
}

// UnconfirmedEffectError reports a handler that returned success
// while one of its DoEffect calls did not confirm (failed, unknown,
// or still owned elsewhere). Returning the DoEffect error instead
// records the outcome honestly through the normal failure path;
// swallowing it never advances silently.
type UnconfirmedEffectError struct {
	Op Key
}

func (e *UnconfirmedEffectError) Error() string {
	return fmt.Sprintf("kernel: handler returned success with unconfirmed effect %s/%s/%s (return the DoEffect error instead of swallowing it)",
		e.Op.Tenant, e.Op.Namespace, e.Op.Key)
}

// TickResult replays one tick's committed outcome (duplicates read,
// never re-execute).
func (h HandlerCtx) TickResult(tenant, namespace, tickID string) ([]byte, error) {
	return tickResult(h.Context, h.stores, tenant, namespace, tickID)
}

// BatchReport reads one batch's durable report.
func (h HandlerCtx) BatchReport(tenant, namespace, batchKey string) (BatchReport, error) {
	return batchReport(h.Context, h.stores, tenant, namespace, batchKey)
}

// EffectOutcome reads one operation's journal record (ErrNoEffect
// when nothing was journaled — e.g. a denied effect).
func (h HandlerCtx) EffectOutcome(op Key) (Effect, error) {
	return h.stores.Journal.Lookup(h.Context, op)
}

// AttemptFunc is one effect attempt: it receives the sealed attempt
// context (use it as the ctx; provider calls go through HTTP()) and
// returns the observed journal outcome plus evidence.
type AttemptFunc func(AttemptCtx) (outcome, evidence string, err error)

// CallRecord is one instrumented provider call (method + host ONLY —
// never bodies, paths, or query strings).
type CallRecord struct {
	Method string
	Host   string
}

// HTTPRequest is one instrumented provider request in plain types:
// handlers build these WITHOUT importing net/http (the transport
// denylist forbids that import in handler files).
type HTTPRequest struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
}

// HTTPResponse is one instrumented provider response in plain types.
type HTTPResponse struct {
	Status  int
	Headers map[string]string
	Body    []byte
}

// AttemptHTTP is the ONLY HTTP capability handlers receive (owner
// requirement: a method-limited interface, never a mutable
// *http.Client — handlers cannot replace the instrumented transport
// or bypass idempotency-key injection; there is simply no method
// for it).
type AttemptHTTP interface {
	Do(ctx context.Context, req HTTPRequest) (HTTPResponse, error)
}

// maxResponseBody bounds instrumented response reads (unbounded
// provider bodies are a memory-exhaustion vector).
const maxResponseBody = 4 << 20

// attemptHTTP is the unexported instrumented implementation: it
// injects the stable K6-derived Idempotency-Key header, enforces the
// fence grant (pre-call ownership check plus lease-context
// cancellation for mid-flight aborts), and counts calls
// (method+host) via record.
//
// Enforcement is LIVE ownership, not a fixed timestamp: renewal
// extends the lease while attempts run, so a fixed deadline would
// falsely abort healthy long attempts. Calls cannot start fenced
// (pre-call Check) and cannot outlive fence loss (the lease context
// cancels on renewal failure).
type attemptHTTP struct {
	client     *http.Client
	key        string
	fence      Checker
	record     func(CallRecord)
	withPermit func(context.Context, func(context.Context) error) error
	ambiguous  func(error)
}

// newAttemptHTTP builds the instrumented client over a default
// transport. The transport is framework-owned and unreachable from
// handlers (unexported field behind the narrow interface).
func newAttemptHTTP(key string, fence Checker, record func(CallRecord), withPermit func(context.Context, func(context.Context) error) error, ambiguous func(error)) *attemptHTTP {
	return &attemptHTTP{
		client:     &http.Client{},
		key:        key,
		fence:      fence,
		record:     record,
		withPermit: withPermit,
		ambiguous:  ambiguous,
	}
}

// Do implements AttemptHTTP.
func (c *attemptHTTP) Do(ctx context.Context, req HTTPRequest) (HTTPResponse, error) {
	var zero HTTPResponse
	if req.Method == "" || req.URL == "" {
		return zero, fmt.Errorf("kernel: instrumented request needs method and url")
	}
	if c.fence != nil {
		if err := c.fence.Check(ctx); err != nil {
			return zero, fmt.Errorf("kernel: provider call refused (fence lost): %w", err)
		}
	}
	var (
		status  int
		headers map[string]string
		raw     []byte
	)
	send := func(sendCtx context.Context) error {
		var body io.Reader
		if len(req.Body) > 0 {
			body = bytes.NewReader(req.Body)
		}
		hreq, err := http.NewRequestWithContext(sendCtx, req.Method, req.URL, body)
		if err != nil {
			return fmt.Errorf("kernel: instrumented request: %w", err)
		}
		for k, v := range req.Headers {
			hreq.Header.Set(k, v)
		}
		hreq.Header.Set("Idempotency-Key", c.key)
		if c.record != nil {
			c.record(CallRecord{Method: req.Method, Host: hreq.URL.Host})
		}
		resp, err := c.client.Do(hreq)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody+1))
		if err != nil {
			return fmt.Errorf("kernel: instrumented response: %w", err)
		}
		if len(b) > maxResponseBody {
			return fmt.Errorf("kernel: instrumented response exceeds %d bytes", maxResponseBody)
		}
		status = resp.StatusCode
		raw = b
		headers = map[string]string{}
		for k := range resp.Header {
			headers[k] = resp.Header.Get(k)
		}
		return nil
	}
	if c.withPermit != nil {
		var sendErr error
		permitErr := c.withPermit(ctx, func(sendCtx context.Context) error {
			sendErr = send(sendCtx)
			return sendErr
		})
		if permitErr != nil {
			if sendErr == nil && c.ambiguous != nil {
				c.ambiguous(permitErr)
			}
			return zero, permitErr
		}
	} else if err := send(ctx); err != nil {
		return zero, err
	}
	return HTTPResponse{Status: status, Body: raw, Headers: headers}, nil
}

// callLog is the attempt's counted-call record, shared by value
// copies of AttemptCtx (the mutex lives behind the pointer, so
// contexts stay freely copyable for handlers).
type callLog struct {
	mu    sync.Mutex
	calls []CallRecord
}

// AttemptCtx is the sealed effect-attempt context: the cooperative
// Checker, the stable idempotency key, the fence-grant deadline, and
// the instrumented HTTP capability. It embeds context.Context.
type AttemptCtx struct {
	context.Context
	checker    Checker
	key        string
	deadline   time.Time
	http       *attemptHTTP
	log        *callLog
	sender     AtomicEffectSender
	op         Key
	generation int64
	lease      time.Duration
	sendState  *attemptSendState
}

// attemptSendState records a provider call whose send permit could not be
// committed. The attempt must then be treated as ambiguous, never no-send.
type attemptSendState struct {
	mu     sync.Mutex
	err    error
	nested bool
}

func (s *attemptSendState) set(err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	if s.err == nil {
		s.err = err
	}
	s.mu.Unlock()
}

func (s *attemptSendState) get() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *attemptSendState) isNested() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nested
}

func (s *attemptSendState) setNested(v bool) {
	s.mu.Lock()
	s.nested = v
	s.mu.Unlock()
}

// newAttemptCtx builds the per-attempt context. key is the stable
// K6-derived idempotency key (canonical derivation — full identity,
// never a bare operation key); deadline is the fence grant at
// attempt start (informational for adapters sizing timeouts;
// enforcement is live ownership, so renewal never stale-aborts).
func newAttemptCtx(ctx context.Context, checker Checker, key string, deadline time.Time, sender AtomicEffectSender, op Key, generation int64, lease time.Duration) *AttemptCtx {
	a := &AttemptCtx{
		Context: ctx, checker: checker, key: key, deadline: deadline, log: &callLog{},
		sender: sender, op: op, generation: generation, lease: lease,
		sendState: &attemptSendState{},
	}
	a.http = newAttemptHTTP(key, checker, func(r CallRecord) {
		a.log.mu.Lock()
		defer a.log.mu.Unlock()
		a.log.calls = append(a.log.calls, r)
	}, a.WithSendPermit, a.sendState.set)
	return a
}

// WithSendPermit runs fn under the attempt's exclusive durable send permit.
// Nested calls made from an already-permitted attempt run directly under the
// outer permit.
func (a AttemptCtx) WithSendPermit(ctx context.Context, fn func(context.Context) error) error {
	if fn == nil {
		return fmt.Errorf("kernel: send permit callback required")
	}
	if a.sendState != nil && a.sendState.isNested() {
		return fn(ctx)
	}
	if a.sender == nil {
		return fmt.Errorf("kernel: send permit unavailable (fail closed)")
	}
	a.sendState.setNested(true)
	defer a.sendState.setNested(false)

	var (
		called bool
		fnErr  error
	)
	err := a.sender.WithSendPermit(ctx, a.op, a.generation, a.lease, func(sendCtx context.Context) error {
		called = true
		fnErr = fn(sendCtx)
		return fnErr
	})
	if err != nil && called && fnErr == nil {
		a.sendState.set(err)
	}
	return err
}

// Checker returns the cooperative stand-down handle.
func (a AttemptCtx) Checker() Checker { return a.checker }

// IdempotencyKey returns the stable key injected into provider calls.
func (a AttemptCtx) IdempotencyKey() string { return a.key }

// GrantDeadline returns the fence-grant deadline (zero when unset).
// Named apart from context.Context.Deadline on purpose: AttemptCtx
// embeds the context AND exposes the grant, and the two must never
// collide (the grant is fence policy; the context deadline is
// cancellation).
func (a AttemptCtx) GrantDeadline() time.Time { return a.deadline }

// HTTP returns the instrumented provider-call capability — the ONLY
// HTTP path handlers hold (method-limited interface, never the
// underlying client).
func (a AttemptCtx) HTTP() AttemptHTTP { return a.http }

// Calls returns the instrumented calls made through this context
// (method+host records, in order).
func (a AttemptCtx) Calls() []CallRecord {
	a.log.mu.Lock()
	defer a.log.mu.Unlock()
	return append([]CallRecord(nil), a.log.calls...)
}
