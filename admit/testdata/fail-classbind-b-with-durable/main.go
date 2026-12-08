package main

import (
	"context"
	"time"

	"github.com/PithomLabs/miniapp-studio/kernel/minirun"
	"github.com/PithomLabs/miniapp-studio/t1/durable"
	"github.com/riverqueue/river"
)

// runTick drives one scheduled tick through the Class B runner.
func runTick(ctx context.Context, b *minirun.Bundle) {
	_, _, _ = b.Tick(ctx, "t", "ns", "fire-1", "op",
		minirun.TickPolicy{Lease: time.Minute, MaxDuration: time.Minute},
		func(minirun.HandlerCtx) ([]byte, error) { return []byte("ok"), nil })
}

var _ = river.QueueConfig{MaxWorkers: 1}

// A B+river workflow importing the durable runtime is a misclassified
// D: durable markers have no meaning under class B (must fail
// class/runtime-mismatch naming durable).
var _ = durable.MaxIDLen
