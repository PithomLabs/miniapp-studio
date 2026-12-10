package pgutil

import (
	"context"
	"embed"
	"encoding/hex"
	"testing"

	"github.com/jackc/pgx/v5"
)

//go:embed testmigrations/*.sql
var testMigrationsFS embed.FS

func TestRandomHexShape(t *testing.T) {
	s, err := RandomHex(16)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(s)
	if err != nil || len(raw) != 16 {
		t.Fatalf("RandomHex(16) = %q, want 32 hex chars", s)
	}
	s2, err := RandomHex(16)
	if err != nil {
		t.Fatal(err)
	}
	if s == s2 {
		t.Fatal("RandomHex returned identical values")
	}
}

func TestInTenantTxRefusesEmptyTenant(t *testing.T) {
	// Refusal precedes any pool use: nil pool is safe here by construction.
	err := InTenantTx(context.Background(), nil, "", func(pgx.Tx) error { return nil })
	if err == nil {
		t.Fatal("empty tenant accepted")
	}
}

func TestValidTableName(t *testing.T) {
	for _, ok := range []string{"grants_schema_migrations", "public.schema_migrations"} {
		if !validTableName(ok) {
			t.Errorf("validTableName(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "a;b", "a b", "A", `"quoted"`, "x--y", "schema.tbl;DROP"} {
		if validTableName(bad) {
			t.Errorf("validTableName(%q) = true, want false", bad)
		}
	}
}

func TestLatestVersionFixture(t *testing.T) {
	v, err := LatestVersion(testMigrationsFS, "testmigrations")
	if err != nil {
		t.Fatal(err)
	}
	if v != 2 {
		t.Fatalf("LatestVersion = %d, want 2", v)
	}
}
