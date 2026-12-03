package minirun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/PithomLabs/miniapp-kernel/idempotency"
)

// OnError decides batch behavior when one item fails.
type OnError int

const (
	// OnErrorAbort stops at the first failure (cursor stays on it).
	OnErrorAbort OnError = iota
	// OnErrorContinue records the failure and proceeds; the report
	// carries every item error.
	OnErrorContinue
)

// BatchPolicy bounds one batch run.
type BatchPolicy struct {
	// MaxItems caps batch size. Batches are BOUNDED by contract:
	// oversized input is refused before anything runs, never
	// silently truncated or streamed unbounded. Must be >= 1.
	MaxItems int
	// OnError governs item failure handling.
	OnError OnError
	// Lease arms each item's K6 claim (must be positive — unbounded
	// claims never issue). Redrive adopts past its expiry; until
	// then it bounds how long a crashed item stays unadoptable.
	Lease time.Duration
}

// Item is one batch element: stable ID (unique within the batch,
// durable across resumes) plus an opaque payload the handler decodes.
type Item struct {
	ID      string
	Payload []byte
}

// BatchReport is the durable outcome: completed item IDs plus
// per-item errors keyed by item ID. Counts derive from set sizes,
// so recounting after a crash can never double-count: an ID is in
// Done at most once and in Errors at most once.
type BatchReport struct {
	Total     int               `json:"total"`
	Completed int               `json:"completed"`
	Failed    int               `json:"failed"`
	Done      []string          `json:"done"`
	Errors    map[string]string `json:"errors"`
}

// recount derives counts from the ID sets.
func (r *BatchReport) recount() {
	r.Completed = len(r.Done)
	r.Failed = len(r.Errors)
}

func (r *BatchReport) markDone(id string) {
	for _, d := range r.Done {
		if d == id {
			return
		}
	}
	r.Done = append(r.Done, id)
	r.recount()
}

// DriverConflictError reports a lost driver race: another driver
// holds the item (or advanced the cursor). Redrivable — the
// scheduler retries later and the run resumes from the cursor;
// never a poisoned batch, never silent double-execution.
type DriverConflictError struct {
	Batch string
	Item  string
}

func (e *DriverConflictError) Error() string {
	if e.Item == "" {
		return fmt.Sprintf("kernel: batch %q cursor advanced by another driver (redrive)", e.Batch)
	}
	return fmt.Sprintf("kernel: batch %q item %q held by another driver (redrive)", e.Batch, e.Item)
}

// RunBatch executes items under batchKey with cursor resume: each
// item runs at most once per committed outcome (per-item
// idempotency keys), the cursor advances durably, and a repeat run
// with the same key resumes (running/aborted) or replays
// (completed) instead of re-executing.
//
// Item handlers MUST be idempotent: a crash between an item's
// side effect and its completion record redrives that item on
// resume. The runner guarantees at-least-once per item and
// exactly-once per committed outcome — it cannot make a
// non-idempotent handler safe.
//
// Multi-instance story: any number of drivers may run the same batch
// concurrently. Per-item K6 claims serialize execution (first
// claimer runs; redrive adopts past expiry, single-winner);
// versioned cursor saves serialize position (losers get
// ErrStaleCursor and redrive); live-lease losers fail fast with
// DriverConflictError (no worker holds a batch run waiting on
// another — the scheduler redrives, and committed items skip).
// Progress is monotonic (cursor offsets never retreat; terminal
// reports never change), so interleaved drivers converge instead of
// livelocking.
//
// Layering (effect safety lives INSIDE the handler): batch-level
// Adopt covers DRIVER mechanics only. Whether a redriven item's
// provider call may re-fire is governed by the handler's DoEffect
// under the K6 capability contract — a keyless-irreversible item
// redrives into UNKNOWN + owner path (EffectUnknownError surfaces
// as the item error) instead of silently re-firing. Handlers
// performing external effects MUST route through DoEffect.
//
// tenant/namespace/batchKey must be stable across resume attempts
// of the same logical batch. actor attributes the audit trail.
func RunBatch(ctx context.Context, s *Stores, tenant, namespace, batchKey string, items []Item, pol BatchPolicy, actor string, handler BatchFunc) (BatchReport, bool, error) {
	var zero BatchReport
	if pol.MaxItems < 1 {
		return zero, false, fmt.Errorf("kernel: batch MaxItems must be >= 1")
	}
	if pol.Lease <= 0 {
		return zero, false, fmt.Errorf("kernel: batch lease must be positive")
	}
	if actor == "" {
		return zero, false, fmt.Errorf("kernel: batch actor required (unattributed batches never claim)")
	}
	if handler == nil {
		return zero, false, fmt.Errorf("kernel: batch handler required")
	}
	seen := map[string]bool{}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			return zero, false, fmt.Errorf("kernel: batch item with empty ID")
		}
		if seen[it.ID] {
			return zero, false, fmt.Errorf("kernel: duplicate batch item ID %q", it.ID)
		}
		seen[it.ID] = true
		ids = append(ids, it.ID)
	}
	if len(items) > pol.MaxItems {
		return zero, false, fmt.Errorf("kernel: batch of %d exceeds MaxItems %d (split it, do not stream it)", len(items), pol.MaxItems)
	}
	ck := CursorKey{Tenant: tenant, Namespace: namespace, Batch: batchKey}
	if err := ck.Validate(); err != nil {
		return zero, false, err
	}
	digest := itemsDigest(ids)
	cur, err := s.Cursors.Load(ctx, ck)
	if err != nil && err != ErrNoCursor {
		return zero, false, err
	}
	startedFresh := err == ErrNoCursor
	var rep BatchReport
	offset := 0
	version := int64(0)
	if !startedFresh {
		// Resume identity BEFORE any fast path: the presented list
		// must be byte-identical (order + membership) to the
		// recorded one — reordered, substituted, and prefix-shifted
		// same-length lists all refuse (a bare count cannot see
		// them). Empty stored digests (pre-R2 rows) refuse: re-run
		// legacy batches under a new batch key.
		if cur.ItemsDigest == "" {
			return zero, false, fmt.Errorf("kernel: batch %q cursor predates resume identity (re-run under a new batch key)", batchKey)
		}
		if cur.ItemsDigest != digest {
			return zero, false, fmt.Errorf("kernel: batch %q resumed with a different item list (digest mismatch)", batchKey)
		}
		if err := json.Unmarshal(cur.Report, &rep); err != nil {
			return zero, false, fmt.Errorf("kernel: stored batch report unreadable: %w", err)
		}
		if rep.Errors == nil {
			rep.Errors = map[string]string{}
		}
		offset = cur.Offset
		version = cur.Version
		if cur.Status == CursorCompleted {
			// Terminal stability: a completed replay re-asserts
			// coherence (a corrupt stored report refuses instead
			// of replaying a lie).
			rep.recount()
			if rep.Completed+rep.Failed != rep.Total {
				return zero, false, fmt.Errorf("kernel: stored batch report incoherent (completed %d + failed %d != total %d)",
					rep.Completed, rep.Failed, rep.Total)
			}
			return rep, true, nil
		}
	} else {
		rep = BatchReport{Total: len(items), Errors: map[string]string{}}
		if err := emit(ctx, s, tenant, actor, "batch.started", "ok",
			map[string]string{"batch": batchKey, "total": fmt.Sprintf("%d", len(items))}); err != nil {
			return zero, false, err
		}
	}
	save := func(status string) error {
		rep.recount()
		raw, _ := json.Marshal(rep)
		if err := s.Cursors.Save(ctx, ck, Cursor{Offset: offset, Status: status, Report: raw, Version: version, ItemsDigest: digest}); err != nil {
			if errors.Is(err, ErrStaleCursor) || errors.Is(err, ErrTerminalCursor) {
				return &DriverConflictError{Batch: batchKey}
			}
			return err
		}
		version++
		return nil
	}
	// withItem attributes a driver conflict to the item in play
	// (cursor-save conflicts otherwise name only the batch).
	withItem := func(err error, id string) error {
		var dc *DriverConflictError
		if errors.As(err, &dc) {
			return &DriverConflictError{Batch: batchKey, Item: id}
		}
		return err
	}
	for offset < len(items) {
		it := items[offset]
		// H8: escaped composition (never batchKey + "/" + it.ID —
		// separator-bearing IDs would alias distinct items onto one
		// claim and silently skip work).
		ikey := idempotency.Key{Tenant: tenant, Namespace: namespace, Key: idempotency.Join(batchKey, it.ID)}
		gen, decided, err := acquireItem(ctx, s, ikey, pol.Lease)
		if err != nil {
			var dc *DriverConflictError
			if errors.As(err, &dc) {
				return rep, false, &DriverConflictError{Batch: batchKey, Item: it.ID}
			}
			if errors.Is(err, errItemDecided) {
				// Decided outcomes advance without running.
				if decided.Completed {
					rep.markDone(it.ID)
					offset++
					continue
				}
				rep.Errors[it.ID] = decided.ErrText
				rep.recount()
				offset++
				continue
			}
			return zero, false, err
		}
		if err := runItem(ctx, s, ikey, gen, it, pol.Lease, handler); err != nil {
			var dc *DriverConflictError
			if errors.As(err, &dc) {
				return rep, false, &DriverConflictError{Batch: batchKey, Item: it.ID}
			}
			if aerr := emit(ctx, s, tenant, actor, "batch.item.failed", "failed",
				map[string]string{"batch": batchKey, "item": it.ID, "error": err.Error()}); aerr != nil {
				err = errors.Join(err, aerr)
			}
			if pol.OnError == OnErrorAbort {
				// Abort leaves the item UNDECIDED (claimed, no
				// result): resume redrives it instead of wedging
				// on a poisoned decision. Nothing is counted. A
				// stale cursor here means another driver owns
				// the position — conflict (redrive), not abort.
				if serr := save(CursorAborted); serr != nil {
					return rep, false, withItem(serr, it.ID)
				}
				return rep, false, fmt.Errorf("kernel: batch aborted at %q: %w", it.ID, err)
			}
			if ferr := s.Idempotency.Fail(ctx, ikey, err.Error()); ferr != nil {
				return zero, false, errors.Join(err, wrapErr("fail-record", ferr))
			}
			rep.Errors[it.ID] = err.Error()
			offset++
			if err := save(CursorRunning); err != nil {
				return rep, false, withItem(err, it.ID)
			}
			continue
		}
		rep.markDone(it.ID)
		offset++
		if err := save(CursorRunning); err != nil {
			return rep, false, withItem(err, it.ID)
		}
	}
	rep.recount()
	if rep.Completed+rep.Failed != rep.Total {
		return zero, false, fmt.Errorf("kernel: batch report incoherent (completed %d + failed %d != total %d)",
			rep.Completed, rep.Failed, rep.Total)
	}
	if err := save(CursorCompleted); err != nil {
		return rep, false, err
	}
	if err := emit(ctx, s, tenant, actor, "batch.completed", "ok",
		map[string]string{"batch": batchKey,
			"completed": fmt.Sprintf("%d", rep.Completed),
			"failed":    fmt.Sprintf("%d", rep.Failed)}); err != nil {
		return zero, false, err
	}
	return rep, false, nil
}

// acquireItem takes execution ownership of one item: fresh claims win
// outright; undecided live claims conflict (another driver runs it —
// fail fast, redrive later); expired claims adopt (single-winner);
// decided claims report decided with their outcome (the caller
// advances without running). Returns the held generation for the
// winner.
func acquireItem(ctx context.Context, s *Stores, ikey idempotency.Key, lease time.Duration) (int64, idempotency.Outcome, error) {
	var zero idempotency.Outcome
	held, out, err := s.Idempotency.Claim(ctx, ikey, lease)
	if err != nil {
		return 0, zero, err
	}
	if held {
		return out.Generation, zero, nil
	}
	if out.Completed || out.Failed {
		return 0, out, errItemDecided
	}
	adopted, err := s.Idempotency.Adopt(ctx, ikey, lease)
	if err == nil {
		return adopted.Generation, zero, nil
	}
	if errors.Is(err, idempotency.ErrAlreadyDecided) {
		decided, lerr := s.Idempotency.Lookup(ctx, ikey)
		if lerr != nil {
			return 0, zero, lerr
		}
		return 0, decided, errItemDecided
	}
	if errors.Is(err, idempotency.ErrLeaseHeld) {
		return 0, zero, &DriverConflictError{}
	}
	return 0, zero, err
}

// errItemDecided is the sentinel for decided items (advance without
// running, using the returned outcome).
var errItemDecided = fmt.Errorf("kernel: item already decided")

// runItem executes one owned item under renewal: fence loss aborts
// with a driver conflict (no result recorded — another driver owns
// it now). Ownership is re-proven before ANY recording (success or
// failure alike): a fenced worker records nothing, even its errors.
func runItem(ctx context.Context, s *Stores, ikey idempotency.Key, gen int64, it Item, lease time.Duration, handler BatchFunc) error {
	leaseCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	r := startRenewal(s.Idempotency, ikey, gen, lease, cancel)
	defer r.Stop()
	herr := handler(HandlerCtx{Context: leaseCtx, stores: s}, it)
	r.Stop()
	if r.Lost() {
		return &DriverConflictError{}
	}
	// Final synchronous ownership proof before any recording
	// (closes the Stop-then-write window, including clock jumps).
	if err := s.Idempotency.Renew(ctx, ikey, gen, lease); err != nil {
		return &DriverConflictError{}
	}
	if herr != nil {
		return herr
	}
	if err := s.Idempotency.Complete(ctx, ikey, []byte("{}")); err != nil {
		return err
	}
	return nil
}
