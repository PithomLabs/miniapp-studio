package orch

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/fly"
)

// ProductionLifecycle builds the one production controller: the real SDK
// adapter provider, the injected authorizer, journal-backed receipts, and
// the system clock. Call sites: exactly one (server startup); enforced by
// TestLifecycleWiredOnce.
func ProductionLifecycle(inner *fly.SpriteAdapter, auth fly.Authorizer, pool *pgxpool.Pool) *fly.Lifecycle {
	return fly.NewLifecycle(
		fly.NewAdapterLifecycleProvider(inner),
		auth,
		&JournalRecorder{Pool: pool},
		fly.SystemClock{},
	)
}

// recorderTenant attributes control-plane lifecycle receipts. Lifecycle
// transitions span tenants, so receipts record under the global scope;
// per-tenant attribution arrives with task-bound operations (W2+).
const recorderTenant = "global"

// JournalRecorder sinks lifecycle receipts into orch_journal. The
// ReceiptRecorder interface admits no context or error, so each record
// runs bounded (5s) on a background context; failures log loudly.
// Tenant scope is set explicitly per record: lifecycle receipts are
// control-plane rows no tenant may forge or read as its own.
type JournalRecorder struct {
	Pool *pgxpool.Pool
}

// Record implements fly.ReceiptRecorder.
func (r *JournalRecorder) Record(rc fly.LifecycleReceipt) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		slog.Error("orch: journal recorder begin failed", "err", err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, recorderTenant); err != nil {
		slog.Error("orch: journal recorder scope failed", "err", err)
		return
	}
	if _, err := AppendSystem(ctx, tx, recorderTenant, "sprite", rc.Sprite, JournalEffect, nil); err != nil {
		slog.Error("orch: journal recorder append failed", "err", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		slog.Error("orch: journal recorder commit failed", "err", err)
	}
}
