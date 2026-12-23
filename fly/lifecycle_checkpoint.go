package fly

// GG-24-1 (v0.2.4): checkpoint/restore/fork capabilities on the existing
// Sprite lifecycle controller. The lifecycle state machine, per-transition
// authorization, idempotent replay and receipts stay unchanged; these are
// new gated transitions behind OPTIONAL provider capabilities.
//
// Fail-closed rules:
//   - A provider that cannot checkpoint/fork refuses with
//     *UnsupportedError; it never silently succeeds.
//   - Restore and fork require the provider to attest post-effect
//     isolation (credentials, labels, networking, inherited permissions)
//     BEFORE the effect runs. A provider that cannot attest is refused
//     up front, so a restore is never performed on an unverifiable basis.
//   - If the attestation fails after the effect, the controller does not
//     advance its state or record a success receipt; the caller must
//     reconcile or destroy the sprite.

import (
	"context"
	"fmt"
)

// Checkpoint/restore/fork transitions.
const (
	TransitionCheckpoint Transition = "checkpoint"
	TransitionRestore    Transition = "restore"
	TransitionFork       Transition = "fork"
)

// ReasonIsolationUnverified names a failed post-restore/fork isolation
// attestation.
const ReasonIsolationUnverified = "isolation-unverified"

// CheckpointProvider is the optional checkpoint capability. A checkpoint
// captures the sprite filesystem; restore replaces it. Neither changes the
// power/session position.
type CheckpointProvider interface {
	CreateCheckpoint(ctx context.Context, sprite, comment string) (string, error)
	RestoreCheckpoint(ctx context.Context, sprite, checkpointID string) error
}

// ForkProvider is the optional fork capability: a NEW sprite is created from
// an existing checkpoint of the source. The source is never modified.
type ForkProvider interface {
	ForkSprite(ctx context.Context, source, checkpointID, target string) error
}

// IsolationVerifier attests post-restore/fork isolation. Its reach is
// provider-specific: an implementation MUST fail closed on any fact it
// cannot establish and MUST document what it actually proves. The Sprites
// adapter attests label hygiene and a readable, valid network policy only
// (fly/lifecycle_adapter.go); the deterministic fake attests existence plus
// injected failure. Neither proves credential-file absence or permission
// inheritance, and callers must not read them as such.
type IsolationVerifier interface {
	VerifyIsolation(ctx context.Context, sprite string) error
}

// Checkpoint captures one awake sprite's filesystem. The idempotency key is
// per intention; replay returns the recorded receipt.
func (l *Lifecycle) Checkpoint(ctx context.Context, sprite, key string, d *AuthDecision, comment string) (LifecycleReceipt, error) {
	if _, ok := l.provider.(CheckpointProvider); !ok {
		return LifecycleReceipt{}, &UnsupportedError{Op: string(TransitionCheckpoint), Detail: "provider has no checkpoint mechanism"}
	}
	return l.doExtra(ctx, TransitionCheckpoint, sprite, key, d, StateAwake, StateAwake,
		func(ctx context.Context) (string, error) {
			return l.provider.(CheckpointProvider).CreateCheckpoint(ctx, sprite, comment)
		})
}

// Restore replaces one awake sprite's filesystem from a checkpoint. The
// provider must be able to attest post-restore isolation; otherwise the
// transition is refused before any effect.
func (l *Lifecycle) Restore(ctx context.Context, sprite, key string, d *AuthDecision, checkpointID string) (LifecycleReceipt, error) {
	if checkpointID == "" {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonKeyMissing, Detail: "restore needs a checkpoint id"}
	}
	if _, ok := l.provider.(CheckpointProvider); !ok {
		return LifecycleReceipt{}, &UnsupportedError{Op: string(TransitionRestore), Detail: "provider has no checkpoint mechanism"}
	}
	iv, ok := l.provider.(IsolationVerifier)
	if !ok {
		return LifecycleReceipt{}, &UnsupportedError{Op: string(TransitionRestore), Detail: "provider cannot attest post-restore isolation"}
	}
	var restored bool
	r, err := l.doExtra(ctx, TransitionRestore, sprite, key, d, StateAwake, StateAwake,
		func(ctx context.Context) (string, error) {
			if err := l.provider.(CheckpointProvider).RestoreCheckpoint(ctx, sprite, checkpointID); err != nil {
				return "", err
			}
			restored = true
			if err := iv.VerifyIsolation(ctx, sprite); err != nil {
				// Runs under the controller lock: pin the intention and
				// consume the approval (the effect already ran), so a retry
				// cannot re-run the non-idempotent restore.
				l.failed[key] = failedEffect{sprite: sprite, err: err}
				l.usedRefs[refKey(d, TransitionRestore, sprite)] = true
				return "", &RefusalError{Reason: ReasonIsolationUnverified,
					Detail: fmt.Sprintf("post-restore isolation attestation failed: %v", err)}
			}
			return checkpointID, nil
		})
	if err != nil {
		if restored {
			// The effect happened but could not be attested: never report
			// success, and force the caller through reconcile.
			return LifecycleReceipt{}, fmt.Errorf("%w (restore performed; reconcile or destroy %q)", err, sprite)
		}
		return LifecycleReceipt{}, err
	}
	// Replay scope includes the checkpoint: the same key for a different
	// restore intention is a conflict, never a silent old receipt.
	if r.Checkpoint != checkpointID {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonReplayConflict,
			Detail: fmt.Sprintf("key %q already recorded checkpoint %q, not %q; mint a fresh key per intention", key, r.Checkpoint, checkpointID)}
	}
	return r, nil
}

// Fork creates target from source's checkpoint. The authorization decision
// scopes the TARGET (the new resource); the source is read-only. The target
// must be absent and the provider must attest the fork's isolation before
// the effect.
func (l *Lifecycle) Fork(ctx context.Context, source, target, key string, d *AuthDecision, checkpointID string) (LifecycleReceipt, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if key == "" {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonKeyMissing,
			Detail: "every lifecycle transition needs a per-intention idempotency key"}
	}
	if fe, ok := l.failed[key]; ok {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonEffectUnattested,
			Detail: fmt.Sprintf("a previous fork attempt on %q ran but failed attestation (%v); reconcile the sprite first (never re-run a non-idempotent effect)", fe.sprite, fe.err)}
	}
	if source == "" || target == "" || source == target {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonSpriteMissing,
			Detail: "fork needs distinct source and target sprites"}
	}
	if checkpointID == "" {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonKeyMissing, Detail: "fork needs a checkpoint id"}
	}
	now := l.clock.Now().UTC()
	if err := l.auth.Authorize(ctx, AuthRequest{Transition: TransitionFork, Sprite: target, Decision: d, Now: now}); err != nil {
		if _, ok := err.(*RefusalError); ok {
			return LifecycleReceipt{}, err
		}
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonAuthMissing,
			Detail: fmt.Sprintf("authorization gate malfunction: %v", err)}
	}
	if prev, ok := l.replayed[key]; ok {
		if prev.Transition != TransitionFork || prev.Sprite != target {
			return LifecycleReceipt{}, &RefusalError{Reason: ReasonReplayConflict,
				Detail: fmt.Sprintf("key already used for %s on %q; mint a fresh key per intention", prev.Transition, prev.Sprite)}
		}
		if prev.Checkpoint != checkpointID || prev.Source != source {
			return LifecycleReceipt{}, &RefusalError{Reason: ReasonReplayConflict,
				Detail: fmt.Sprintf("key %q already recorded fork %q from checkpoint %q, not %q from %q; mint a fresh key per intention", key, prev.Source, prev.Checkpoint, source, checkpointID)}
		}
		if l.stateLocked(target) != prev.To {
			return LifecycleReceipt{}, &RefusalError{Reason: ReasonReplayStale,
				Detail: fmt.Sprintf("key recorded fork to %s but %q is now %s; mint a fresh key", prev.To, target, l.stateLocked(target))}
		}
		return prev, nil
	}
	if l.usedRefs[refKey(d, TransitionFork, target)] {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonAuthAlreadyUsed,
			Detail: fmt.Sprintf("approval reference %q was already consumed for fork on %q; one approval covers one action", d.Reference, target)}
	}
	if l.stateLocked(source) == StateAbsent {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonIllegalTransition,
			Detail: fmt.Sprintf("fork source %q is absent", source)}
	}
	if l.stateLocked(target) != StateAbsent {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonIllegalTransition,
			Detail: fmt.Sprintf("fork target %q already exists", target)}
	}
	// Process-local state is a cache: the provider is authoritative for
	// existence (a restart or a prior unattested effect can make the target
	// real while the cache says absent).
	exists, err := l.provider.Describe(ctx, target)
	if err != nil {
		return LifecycleReceipt{}, fmt.Errorf("fly: lifecycle fork target check %q: %w", target, err)
	}
	if exists {
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonIllegalTransition,
			Detail: fmt.Sprintf("fork target %q exists at the provider; reconcile or destroy it first", target)}
	}
	fp, ok := l.provider.(ForkProvider)
	if !ok {
		return LifecycleReceipt{}, &UnsupportedError{Op: string(TransitionFork), Detail: "provider has no fork mechanism"}
	}
	iv, ok := l.provider.(IsolationVerifier)
	if !ok {
		return LifecycleReceipt{}, &UnsupportedError{Op: string(TransitionFork), Detail: "provider cannot attest post-fork isolation"}
	}
	start := l.clock.Now()
	if err := fp.ForkSprite(ctx, source, checkpointID, target); err != nil {
		return LifecycleReceipt{}, fmt.Errorf("fly: lifecycle fork %q -> %q: %w", source, target, err)
	}
	if err := iv.VerifyIsolation(ctx, target); err != nil {
		// Pin the intention, consume the approval (the fork ran) and adopt
		// the target so the caller can destroy it; a retry must never
		// re-run the fork.
		l.failed[key] = failedEffect{sprite: target, err: err}
		l.usedRefs[refKey(d, TransitionFork, target)] = true
		l.states[target] = StateAwake
		return LifecycleReceipt{}, &RefusalError{Reason: ReasonIsolationUnverified,
			Detail: fmt.Sprintf("post-fork isolation attestation failed: %v (reconcile then destroy %q)", err, target)}
	}
	l.usedRefs[refKey(d, TransitionFork, target)] = true
	r := LifecycleReceipt{
		Key: key, Transition: TransitionFork, Tenant: d.Tenant, Sprite: target, Source: source,
		Checkpoint: checkpointID, From: StateAbsent, To: StateAwake, At: now,
		Approver: d.Approver, AuthRef: d.Reference, Provider: l.provider.Name(),
		Latency: l.clock.Now().Sub(start),
	}
	l.states[target] = StateAwake
	l.replayed[key] = r
	l.rec.Record(r)
	return r, nil
}
