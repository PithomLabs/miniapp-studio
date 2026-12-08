package main

import (
	"context"

	"github.com/PithomLabs/miniapp-studio/kernel/pgstore"
)

func handle(ctx context.Context, st *pgstore.Store) {
	_ = ctx
	_ = st
}
