package main

// checkServerDSNs tests (TB7). RED-first: unbound DSNs must fail until
// dsncheck.go implements the policy check. Hermetic (fixture policy).

import (
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/server"
)

func dsnFixturePolicy() dbenv.EndpointPolicy {
	return dbenv.EndpointPolicy{
		ProjectID: "p-test", BranchID: "b-test", BranchName: "test",
		Hosts: []string{"db.example.test"},
	}
}

func TestCheckServerDSNs_BoundPasses(t *testing.T) {
	cfg := server.Config{
		DatabaseURL:      "postgres://u:p@db.example.test:5432/x?sslmode=verify-full",
		OwnerDatabaseURL: "postgres://u:p@db.example.test:5432/x?sslmode=verify-full",
	}
	if err := checkServerDSNs(cfg, dsnFixturePolicy()); err != nil {
		t.Errorf("bound DSNs refused: %v", err)
	}
}

func TestCheckServerDSNs_UnboundFailsNamingVar(t *testing.T) {
	cfg := server.Config{
		DatabaseURL:      "postgres://u:p@db.example.test:5432/x?sslmode=verify-full",
		OwnerDatabaseURL: "postgres://u:p@127.0.0.1:5432/x?sslmode=verify-full",
	}
	err := checkServerDSNs(cfg, dsnFixturePolicy())
	if err == nil || !strings.Contains(err.Error(), "STUDIO_OWNER_DATABASE_URL") {
		t.Errorf("want owner-DSN refusal naming the var, got: %v", err)
	}
}
