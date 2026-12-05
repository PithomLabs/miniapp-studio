package main

// checkServerDSNs tests (TB7). RED-first: unbound DSNs must fail until
// dsncheck.go implements the policy check. Hermetic (fixture policy).

import (
	"context"
	"os"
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

func TestCheckServerDSNs_RefusesLocalPolicy(t *testing.T) {
	local, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	cfg := server.Config{
		DatabaseURL:      "postgres://u:p@127.0.0.1:5432/x?sslmode=disable",
		OwnerDatabaseURL: "postgres://u:p@127.0.0.1:5432/x?sslmode=disable",
	}
	if err := checkServerDSNs(cfg, local); err == nil {
		t.Fatal("serve boot accepted a test-local policy, want refusal")
	}
}

func TestOwnerPaths_RefuseLocalPolicy(t *testing.T) {
	local, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	// ensureDevDatabase: refusal precedes any connection.
	if _, err := ensureDevDatabase(context.Background(),
		"postgres://u:p@127.0.0.1:5432/x?sslmode=disable", local, "db", true); err == nil {
		t.Fatal("dev init accepted a test-local policy, want refusal")
	}
	// runMigrate with a local binding on disk: refusal precedes dial.
	dir := t.TempDir()
	md := dir + "/bind.json"
	dsn := dir + "/test.dsn"
	if err := os.WriteFile(md, []byte(`{"project_id":"local","branch_id":"t",`+
		`"branch_name":"local-test","protected":false,`+
		`"endpoint_hosts":["127.0.0.1"],"kind":"local-test"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dsn, []byte("postgres://u:p@127.0.0.1:5432/x?sslmode=disable"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runMigrate([]string{"--metadata-file", md, "--dsn-file", dsn}); err == nil {
		t.Fatal("migrate accepted a test-local binding, want refusal")
	}
}
