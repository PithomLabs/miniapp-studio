package minirun

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/audit"
	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"
	"github.com/jackc/pgx/v5"
)

// stubTx is a Memory-polarity TxPolicy: fixed allow map plus an
// injectable infrastructure error. tx must be nil (Memory pairing).
type stubTx struct {
	mu     sync.Mutex
	allows map[authz.Permission]bool
	err    error
}

func (p *stubTx) Allows(_ context.Context, perm authz.Permission) (bool, error) {
	return p.eval(perm)
}

func (p *stubTx) AllowsTx(_ context.Context, tx pgx.Tx, perm authz.Permission) (bool, error) {
	if tx != nil {
		return false, fmt.Errorf("stubTx: memory polarity requires nil tx")
	}
	return p.eval(perm)
}

func (p *stubTx) eval(perm authz.Permission) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return false, p.err
	}
	return p.allows[perm], nil
}

func allowCancelTx(perms ...authz.Permission) *stubTx {
	m := map[authz.Permission]bool{}
	for _, p := range perms {
		m[p] = true
	}
	return &stubTx{allows: m}
}

func whiteBoxAudit(t *testing.T, s *Stores) []audit.Event {
	t.Helper()
	m, ok := s.Audit.(*audit.Memory)
	if !ok {
		t.Fatalf("audit sink is %T, want *audit.Memory", s.Audit)
	}
	return m.Events()
}

func auditAction(events []audit.Event, action string) *audit.Event {
	for i := range events {
		if events[i].Action == action {
			return &events[i]
		}
	}
	return nil
}

func TestTickControlTransition(t *testing.T) {
	m := NewMemoryTickControl()
	ck := TickControlKey{Tenant: "t", Namespace: "n", Tick: "k"}
	if _, err := m.transition(ck, 0, TickControlRunning, "", ""); !errors.Is(err, ErrNoTickControl) {
		t.Fatalf("absent transition: %v, want ErrNoTickControl", err)
	}
	mk, err := m.ensure(ck, TickControlRunning, "", "")
	if err != nil || mk.Version != 1 || mk.State != TickControlRunning {
		t.Fatalf("ensure: %+v, %v", mk, err)
	}
	// Idempotent at target: same version, no bump.
	same, err := m.transition(ck, 1, TickControlRunning, "", "")
	if err != nil || same.Version != 1 {
		t.Fatalf("idempotent: %+v, %v", same, err)
	}
	moved, err := m.transition(ck, 1, TickControlCancelRequested, "op", "why")
	if err != nil || moved.Version != 2 || moved.Actor != "op" || moved.Reason != "why" {
		t.Fatalf("move: %+v, %v", moved, err)
	}
	// Stale version loses and observes the current record.
	cur, err := m.transition(ck, 1, TickControlCanceled, "op", "why")
	if !errors.Is(err, ErrTickControlConflict) {
		t.Fatalf("stale: %v, want conflict", err)
	}
	if cur.Version != 2 || cur.State != TickControlCancelRequested {
		t.Fatalf("stale observes %+v, want v2 requested", cur)
	}
}

func TestTickControlEnsureNeverResets(t *testing.T) {
	m := NewMemoryTickControl()
	ck := TickControlKey{Tenant: "t", Namespace: "n", Tick: "k"}
	if _, err := m.ensure(ck, TickControlCanceled, "op", "why"); err != nil {
		t.Fatal(err)
	}
	got, err := m.ensure(ck, TickControlRunning, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != TickControlCanceled || got.Version != 1 || got.Actor != "op" {
		t.Fatalf("ensure reset: %+v", got)
	}
}

func TestCursorSaveRefusesCancelStates(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryCursor()
	ck := CursorKey{Tenant: "t", Namespace: "n", Batch: "b"}
	if err := m.Save(ctx, ck, Cursor{Status: CursorRunning}); err != nil {
		t.Fatal(err)
	}
	for _, st := range []string{CursorCancelRequested, CursorCanceled} {
		c, _ := m.Load(ctx, ck)
		c.Status = st
		if err := m.Save(ctx, ck, c); err == nil {
			t.Fatalf("plain Save wrote %s", st)
		} else if errors.Is(err, ErrStaleCursor) || errors.Is(err, ErrTerminalCursor) {
			t.Fatalf("Save(%s) misclassified as conflict: %v", st, err)
		}
	}
	// Normal saves still flow (version advances past the refusals).
	c, _ := m.Load(ctx, ck)
	c.Offset = 3
	if err := m.Save(ctx, ck, c); err != nil {
		t.Fatalf("running save: %v", err)
	}
}

func TestCursorTransitionCancelAndEnsure(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryCursor()
	ck := CursorKey{Tenant: "t", Namespace: "n", Batch: "b"}
	if _, err := m.transitionCancel(ck, 0, CursorCanceled); !errors.Is(err, ErrNoCursor) {
		t.Fatalf("absent: %v, want ErrNoCursor", err)
	}
	if err := m.Save(ctx, ck, Cursor{Status: CursorRunning}); err != nil {
		t.Fatal(err)
	}
	mk, err := m.ensureCanceled(ck)
	if err != nil || mk.Status != CursorRunning {
		t.Fatalf("ensureCanceled reset running: %+v, %v", mk, err)
	}
	moved, err := m.transitionCancel(ck, 1, CursorCancelRequested)
	if err != nil || moved.Version != 2 || moved.Status != CursorCancelRequested {
		t.Fatalf("move: %+v, %v", moved, err)
	}
	if cur, err := m.transitionCancel(ck, 1, CursorCanceled); !errors.Is(err, ErrStaleCursor) || cur.Version != 2 {
		t.Fatalf("stale: %+v, %v", cur, err)
	}
	fresh := CursorKey{Tenant: "t", Namespace: "n", Batch: "pre"}
	made, err := m.ensureCanceled(fresh)
	if err != nil || made.Status != CursorCanceled || made.Version != 1 {
		t.Fatalf("preemptive: %+v, %v", made, err)
	}
}

func TestTxPolicyOf(t *testing.T) {
	if _, err := txPolicyOf(nil); err == nil {
		t.Fatal("nil stores accepted")
	}
	s := MemoryStores()
	if _, err := txPolicyOf(s); err == nil {
		t.Fatal("DenyAll accepted as TxPolicy")
	}
	s.Authz = allowCancelTx()
	if _, err := txPolicyOf(s); err != nil {
		t.Fatalf("TxPolicy refused: %v", err)
	}
	if _, err := lifecycleOf(&Stores{}); !errors.Is(err, ErrLifecycleUnavailable) {
		t.Fatalf("bare stores: %v, want ErrLifecycleUnavailable", err)
	}
}

func TestRequestTickCancelDenyVsInfra(t *testing.T) {
	ctx := context.Background()
	// Boolean deny audits tick.cancel_denied and writes nothing else.
	s := MemoryStores()
	s.Authz = allowCancelTx()
	req := TickCancelRequest{Tenant: "t", Namespace: "n", Tick: "k", Actor: "op", Reason: "why"}
	if err := RequestTickCancel(ctx, s, req.Tenant, req.Namespace, req.Tick, req.Actor, req.Reason); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("deny: %v, want ErrDenied", err)
	}
	events := whiteBoxAudit(t, s)
	denied := auditAction(events, "tick.cancel_denied")
	if denied == nil || denied.Outcome != "denied" {
		t.Fatalf("no denied audit: %+v", events)
	}
	if len(events) != 1 {
		t.Fatalf("%d audits, want exactly the denial", len(events))
	}
	if _, err := s.TickControls.Load(ctx, TickControlKey{Tenant: "t", Namespace: "n", Tick: "k"}); !errors.Is(err, ErrNoTickControl) {
		t.Fatalf("denied request left control state: %v", err)
	}
	// Infrastructure failure surfaces raw with ZERO audits (never
	// mislabeled as a denial).
	s2 := MemoryStores()
	s2.Authz = &stubTx{err: errors.New("policy store down")}
	if err := RequestTickCancel(ctx, s2, "t", "n", "k", "op", "why"); err == nil || errors.Is(err, authz.ErrDenied) {
		t.Fatalf("infra: %v, want raw non-denial error", err)
	}
	if events := whiteBoxAudit(t, s2); len(events) != 0 {
		t.Fatalf("infra failure audited: %+v", events)
	}
}

func TestCancelBatchDenyVsInfra(t *testing.T) {
	ctx := context.Background()
	s := MemoryStores()
	s.Authz = allowCancelTx()
	if err := CancelBatch(ctx, s, "t", "n", "b", "op", "why"); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("deny: %v, want ErrDenied", err)
	}
	if denied := auditAction(whiteBoxAudit(t, s), "batch.cancel_denied"); denied == nil || denied.Outcome != "denied" {
		t.Fatal("no denied audit")
	}
	s2 := MemoryStores()
	s2.Authz = &stubTx{err: errors.New("policy store down")}
	if err := CancelBatch(ctx, s2, "t", "n", "b", "op", "why"); err == nil || errors.Is(err, authz.ErrDenied) {
		t.Fatalf("infra: %v, want raw non-denial error", err)
	}
	if events := whiteBoxAudit(t, s2); len(events) != 0 {
		t.Fatalf("infra failure audited: %+v", events)
	}
}

func TestRequestValidationWritesNothing(t *testing.T) {
	ctx := context.Background()
	lc := NewMemoryLifecycle(MemoryStores())
	if err := lc.RequestTickCancel(ctx, allowCancelTx(), TickCancelRequest{}); err == nil {
		t.Fatal("empty tick request accepted")
	}
	if err := lc.CancelBatch(ctx, allowCancelTx(), BatchCancelRequest{}); err == nil {
		t.Fatal("empty batch request accepted")
	}
	if err := lc.RequestTickCancel(ctx, nil, TickCancelRequest{Tenant: "t", Namespace: "n", Tick: "k", Actor: "a", Reason: "r"}); err == nil {
		t.Fatal("nil policy accepted")
	}
	if err := lc.SettleTickCancel(ctx, TickCancelRequest{}); err == nil {
		t.Fatal("empty settle accepted")
	}
	if err := lc.RecordTickOutcome(ctx, TickOutcomeRecord{}); err == nil {
		t.Fatal("empty outcome accepted")
	}
	if err := lc.RecordItemStep(ctx, ItemStepRecord{}); err == nil {
		t.Fatal("empty step accepted")
	}
	if _, _, err := lc.ClaimTickGated(ctx, idempotency.Key{}, TickControlKey{}, 0); err == nil {
		t.Fatal("empty gated claim accepted")
	}
}
