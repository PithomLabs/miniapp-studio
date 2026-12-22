package agentchannel

// PG18 leg: the K6-backed replay store claims a turn token exactly once per
// tenant. Skips honestly without TEST_MINIAPP_DATABASE_URL.

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	kpgstore "github.com/PithomLabs/miniapp-studio/kernel/pgstore"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
)

func TestKernelReplayClaimsOnceDB(t *testing.T) {
	dsn := mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL")
	ctx := context.Background()
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	modDir, err := dbenv.FrameworkModuleDir(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}
	if err := dbenv.ApplyFrameworkBaseline(ctx, dsn, modDir, pol); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	ks, err := kpgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer ks.Close()
	r := KernelReplay{Store: ks.Idempotency(), TTL: time.Minute}
	id := fmt.Sprintf("turn-%d", time.Now().UnixNano())
	if held, err := r.Claim(ctx, "ten1", id); err != nil || !held {
		t.Fatalf("first claim = %v, %v; want held", held, err)
	}
	if held, err := r.Claim(ctx, "ten1", id); err != nil || held {
		t.Fatalf("second claim = %v, %v; want replay", held, err)
	}
	// Tenant-local identity: the same token id in another tenant is a
	// different claim.
	if held, err := r.Claim(ctx, "ten2", id); err != nil || !held {
		t.Fatalf("other-tenant claim = %v, %v; want held", held, err)
	}
}
