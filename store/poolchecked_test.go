package store

// NewPoolChecked tests (TB7). RED-first: policy-routed pool construction must
// fail until implemented. Hermetic: CheckEndpoint is pure and pgxpool.New is
// lazy (no dial before first acquire), so unroutable fixture hosts are safe.

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

func fixturePolicy() dbenv.EndpointPolicy {
	return dbenv.EndpointPolicy{
		ProjectID: "p-test", BranchID: "b-test", BranchName: "test",
		Hosts: []string{"db.example.test"},
	}
}

func TestNewPoolChecked_ValidEndpointBuildsPool(t *testing.T) {
	pool, err := NewPoolChecked(context.Background(),
		"postgres://u:p@db.example.test:5432/x?sslmode=verify-full", 1, fixturePolicy())
	if err != nil {
		t.Fatalf("valid endpoint refused: %v", err)
	}
	if pool == nil {
		t.Fatal("valid endpoint returned nil pool")
	}
	pool.Close()
}

func TestNewPoolChecked_UnapprovedEndpointFailsClosed(t *testing.T) {
	for _, dsn := range []string{
		"postgres://u:p@127.0.0.1:5432/x?sslmode=verify-full",
		"postgres://u:p@evil.example:5432/x?sslmode=verify-full",
		"postgres://u:p@db.example.test:5432/x?sslmode=require",
	} {
		if _, err := NewPoolChecked(context.Background(), dsn, 1, fixturePolicy()); err == nil {
			t.Errorf("unapproved DSN accepted: %s", dsn)
		}
	}
}
