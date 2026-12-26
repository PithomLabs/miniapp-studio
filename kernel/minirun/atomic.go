package minirun

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/PithomLabs/miniapp-studio/kernel/journal"
)

// AtomicDecision is one fenced decide + receipt + audit bundle: every
// input the atomic step needs, as data (no store handles cross the
// boundary — the decider owns its stores).
type AtomicDecision struct {
	Op       Key
	Attempt  int
	Outcome  string
	Evidence string
	// FenceGeneration is the holder's K6 generation, re-verified
	// inside the atomic step (mismatch or decided K6 row → fenced,
	// zero writes).
	FenceGeneration int64
	Actor           string
	AuditDetails    map[string]string
	Audit           AuditRef
}

// AtomicEffectDecider performs fenced decide + receipt + audit as ONE
// atomic step (the closure-1 K6↔K5 binding). PG: a single tx (lock
// K6, lock K5 in fixed K6→K5 order for deadlock-freedom, re-verify
// the generation, conditional decide, receipt, audit, commit).
// Memory: one bundle mutex around the same sequence. Attempt-number
// fencing stays as defense in depth beneath both.
type AtomicEffectDecider interface {
	DecideAtomic(ctx context.Context, d AtomicDecision) error
}

// AtomicEffectBinder performs the fenced PENDING → ATTEMPTING transition in
// the same atomic step that verifies the caller still holds the K6 generation.
// PG: lock K6 then K5 in one transaction. Memory: check and transition while
// holding the K6 store's generation guard.
type AtomicEffectBinder interface {
	BeginAttemptAtomic(ctx context.Context, op Key, generation int64) (journal.Attempt, error)
}

// AtomicEffectSender serializes one external send under an exclusive permit
// bound to the caller's live K6 generation. A takeover must contend on the
// same permit. The lease is refreshed before the permit is released.
type AtomicEffectSender interface {
	WithSendPermit(ctx context.Context, op Key, generation int64, lease time.Duration, fn func(context.Context) error) error
}

// memoryDecider is the memory AtomicEffectDecider: one mutex
// serializes concurrent bundle decisions (the production race shape
// — concurrent DoEffects). Scope, stated plainly: direct store
// mutation racing a bundle decide on memory is excluded by test
// construction (deterministic interleavings) — production (PG)
// serializes fully via row locks. Memory is test-only; the suite
// never races direct mutation against a decide.
type memoryDecider struct {
	stores *Stores
	mu     sync.Mutex
}

// NewMemoryDecider builds the memory bundle decider over one Stores.
// Assemblies that need it (tests wiring Stores literally) call this;
// MemoryStores wires it automatically.
func NewMemoryDecider(s *Stores) AtomicEffectDecider {
	return &memoryDecider{stores: s}
}

func (d *memoryDecider) DecideAtomic(ctx context.Context, dec AtomicDecision) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	kkey := idempotency.Key{Tenant: dec.Op.Tenant, Namespace: dec.Op.Namespace, Key: dec.Op.Key}
	guard, ok := d.stores.Idempotency.(idempotency.GenerationGuard)
	if !ok {
		return fmt.Errorf("kernel: in-memory idempotency store lacks generation guard (fail closed)")
	}
	return guard.WithGeneration(ctx, kkey, dec.FenceGeneration, func() error {
		if err := d.stores.Journal.Decide(ctx, dec.Op, dec.Attempt, dec.Outcome, dec.Evidence); err != nil {
			return err
		}
		digest := EffectDigest(dec.Op, dec.Attempt, dec.Outcome, dec.Evidence)
		if err := d.stores.Receipts.Append(ctx, receiptKeyFor(dec.Op, dec.Attempt),
			receiptFor(dec.Actor, dec.Outcome, dec.Evidence, digest)); err != nil {
			return fmt.Errorf("receipt: %w", err)
		}
		dec.Audit.Digest = digest
		return emitFull(ctx, d.stores, dec.Op.Tenant, dec.Actor, "effect.decided", "ok", dec.AuditDetails, dec.Audit)
	})
}

// BeginAttemptAtomic implements AtomicEffectBinder for the memory stores.
func (d *memoryDecider) BeginAttemptAtomic(ctx context.Context, op Key, generation int64) (journal.Attempt, error) {
	kkey := idempotency.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key}
	guard, ok := d.stores.Idempotency.(idempotency.GenerationGuard)
	if !ok {
		return journal.Attempt{}, fmt.Errorf("kernel: in-memory idempotency store lacks generation guard (fail closed)")
	}
	var att journal.Attempt
	err := guard.WithGeneration(ctx, kkey, generation, func() error {
		var beginErr error
		att, beginErr = d.stores.Journal.BeginAttempt(ctx, op)
		return beginErr
	})
	return att, err
}

// WithSendPermit implements AtomicEffectSender for the memory stores.
func (d *memoryDecider) WithSendPermit(ctx context.Context, op Key, generation int64, lease time.Duration, fn func(context.Context) error) error {
	kkey := idempotency.Key{Tenant: op.Tenant, Namespace: op.Namespace, Key: op.Key}
	guard, ok := d.stores.Idempotency.(idempotency.SendPermitGuard)
	if !ok {
		return fmt.Errorf("kernel: in-memory idempotency store lacks send permit guard (fail closed)")
	}
	return guard.WithSendPermit(ctx, kkey, generation, lease, fn)
}

// receiptKeyFor derives a receipt key (single construction site).
func receiptKeyFor(op Key, attempt int) ReceiptKey {
	return ReceiptKey{Tenant: op.Tenant, Namespace: op.Namespace, Op: op.Key, Attempt: attempt}
}

// receiptFor builds a decided receipt (single construction site).
func receiptFor(actor, outcome, evidence string, digest string) Receipt {
	return Receipt{Outcome: outcome, Actor: actor, Digest: digest,
		Evidence: map[string]string{"evidence": evidence}, At: time.Now().UTC()}
}
