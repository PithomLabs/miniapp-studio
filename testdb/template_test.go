package testdb

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

func TestProvisionFromTemplate_RefusesMissingFP(t *testing.T) {
	t.Setenv(TemplateEnv, "studio_test_run_1_1_abcd")
	t.Setenv(TemplateFPEnv, "")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	_, err = provisionFromTemplate(t, "postgres://x@127.0.0.1:1/y?sslmode=disable", pol, "studio_test_run_1_1_abcd")
	if err == nil || !strings.Contains(err.Error(), TemplateFPEnv) {
		t.Fatalf("err = %v, want missing-fingerprint refusal", err)
	}
}

func TestProvisionFromTemplate_RefusesFPMismatch(t *testing.T) {
	t.Setenv(TemplateEnv, "studio_test_run_1_1_abcd")
	t.Setenv(TemplateFPEnv, "deadbeef")
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	_, err = provisionFromTemplate(t, "postgres://x@127.0.0.1:1/y?sslmode=disable", pol, "studio_test_run_1_1_abcd")
	if err == nil || !strings.Contains(err.Error(), "fingerprint mismatch") {
		t.Fatalf("err = %v, want fingerprint-mismatch refusal", err)
	}
}

func TestFrameworkMigrationFingerprint_Stable(t *testing.T) {
	a, err := frameworkMigrationFingerprint()
	if err != nil {
		t.Fatal(err)
	}
	b, err := frameworkMigrationFingerprint()
	if err != nil {
		t.Fatal(err)
	}
	// Three 64-hex chain fingerprints, colon-joined (mirrors buildTemplate).
	if a != b || len(a) != 194 {
		t.Fatalf("unstable: %q vs %q", a, b)
	}
}

func TestProvisionFromTemplate_RefusesMissingTemplate(t *testing.T) {
	if !dockerAvailable() {
		t.Skip("needs Docker (template-existence refusal proof)")
	}
	fp, err := frameworkMigrationFingerprint()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(TemplateFPEnv, fp)
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	// Under the local gate TEST_DATABASE_URL is the Docker
	// bootstrap DSN, so this refusal proof runs every gate.
	// Elsewhere it skips honestly: it needs the gate's own
	// cluster shape (127.0.0.1-pinned policy), which a bare
	// URL cannot provide (G3B: local-gate-only, allowlisted).
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL unset (template-existence refusal needs a live cluster)")
	}
	if strings.TrimSpace(os.Getenv(LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (template-existence refusal needs the gate cluster)")
	}
	_, err = provisionFromTemplate(t, dsn, pol, "studio_test_run_9_9_nodbhere")
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("err = %v, want missing-template refusal", err)
	}
}

func TestClosureProbe_CatchesEscapee(t *testing.T) {
	if !dockerAvailable() {
		t.Skip("needs Docker (closure negative control)")
	}
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL unset (closure negative control needs a live cluster)")
	}
	if strings.TrimSpace(os.Getenv(LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (closure probe needs the gate cluster)")
	}
	ctx := context.Background()
	pol, err := dbenv.LocalTestPolicy("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	// Refuse to run this anywhere but loopback, even if miswired.
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Hostname() != "127.0.0.1" && parsed.Hostname() != "localhost") {
		t.Skip("closure probe runs loopback-only")
	}
	admin, err := dbenv.Pool(ctx, base, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	db := fmt.Sprintf("studio_closure_probe_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+dbenv.QuoteIdent(db)); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec(ctx, `DROP DATABASE IF EXISTS `+dbenv.QuoteIdent(db)+` WITH (FORCE)`)
	parsed.Path = "/" + db
	pool, err := dbenv.Pool(ctx, parsed.String(), pol)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	mustExec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`CREATE SCHEMA studio`)
	mustExec(`CREATE TABLE studio.parent (id TEXT PRIMARY KEY)`)
	mustExec(`CREATE TABLE studio.outsider (id TEXT PRIMARY KEY, pid TEXT REFERENCES studio.parent (id))`)
	// Escapee present, set claims closure: must fail NAMING it.
	if err := verifyClosure(ctx, pool, []string{"studio.parent"}); err == nil {
		t.Fatal("escapee not caught")
	} else if !strings.Contains(err.Error(), "studio.outsider") {
		t.Fatalf("wrong error: %v", err)
	}
	// Complete set: passes.
	if err := verifyClosure(ctx, pool, []string{"studio.parent", "studio.outsider"}); err != nil {
		t.Fatalf("closed set refused: %v", err)
	}
}
