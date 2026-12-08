package main

import (
	"context"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/riverqueue/river"
)

// runTick drives one scheduled tick through the Class B runner.
func runTick(ctx context.Context, b *minirun.Bundle) {
	_, _, _ = b.Tick(ctx, "t", "ns", "fire-1", "op",
		minirun.TickPolicy{Lease: time.Minute, MaxDuration: time.Minute},
		func(minirun.HandlerCtx) ([]byte, error) { return []byte("ok"), nil })
}

// queueShape pins the B+river delivery marker: this workflow enqueues
// through River (the import is the admission-visible marker; the call
// shape is illustrative — fixtures never compile).
var _ = river.QueueConfig{MaxWorkers: 1}
