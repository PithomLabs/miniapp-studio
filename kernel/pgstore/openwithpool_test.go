package pgstore

// R-TB7-1 hermetic pins for OpenWithPool: nil pool refused,
// unreachable pool ping fails closed. Live-pool wrapping is
// exercised by the PG18 conformance lane (kernel:test:db).
import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestOpenWithPoolRefusals(t *testing.T) {
	ctx := context.Background()
	if _, err := OpenWithPool(ctx, nil); err == nil {
		t.Fatal("nil pool accepted")
	}
	pool, err := pgxpool.New(ctx, "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, err := OpenWithPool(pctx, pool); err == nil {
		t.Fatal("unreachable pool accepted (ping must fail closed)")
	}
}
