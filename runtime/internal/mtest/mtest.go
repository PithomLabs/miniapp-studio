// Package mtest shares Docker-PG test scaffolding across runtime
// test packages (same module, so internal/ is importable). DB legs
// need TEST_MINIAPP_DATABASE_URL and SKIP honestly without it.
package mtest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

// DSN returns the test database DSN or skips (DB legs never PASS
// without it). Pool construction stays in _test.go files: the
// policy endpoint gate exempts test files but flags pool
// constructors in shared non-test helpers, so this file must
// NEVER construct a pool — callers own pool + cleanup.
func DSN(t *testing.T, envVar string) string {
	t.Helper()
	dsn := os.Getenv(envVar)
	if dsn == "" {
		t.Skipf("%s unset (Docker PG leg NOT RUN here)", envVar)
	}
	return dsn
}

// MigrateRiver applies River's embedded schema (same call t1/river
// makes — the migration SET stays River's; this duplicates only
// the invocation, which no shared helper owns). Serialized by a
// session advisory lock: River's migrator is NOT safe for
// concurrent first-apply on a fresh DB, and several test packages
// share one disposable database. (The task gate also runs packages
// with -p 1; the lock covers manual parallel runs too.)
func MigrateRiver(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("migrate acquire: %v", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext('mtest-river-migrate'))`); err != nil {
		t.Fatalf("migrate lock: %v", err)
	}
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock(hashtext('mtest-river-migrate'))`)
	m, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		t.Fatalf("rivermigrate: %v", err)
	}
	if _, err := m.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		t.Fatalf("river migrate: %v", err)
	}
}

// AppDSN derives the restricted app-role DSN for the SAME
// disposable database DSN() verified (G2-06 harness
// foundation). Safety contract (owner requirement): the
// destination is never changed — derivation verifies the
// target is the disposable lane (loopback literal host +
// explicit sslmode=disable, the test-db.sh container
// contract) and rewrites ONLY the credentials to the fixed
// test app role (dbenv.TestRoleName/TestRolePassword, the
// same pair testdb.AppDSN uses for run databases). Anything
// else fails the test — this helper is deliberately narrower
// than testdb.AppDSN's run-pattern gate, not a bypass of it:
// the runtime lane's disposable DB is named "testdb", which
// the run-pattern gate refuses, so the loopback+plain
// verification here is the target proof for this lane.
func AppDSN(t *testing.T, envVar string) string {
	t.Helper()
	raw := DSN(t, envVar)
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("mtest: app DSN parse: %v", err)
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		t.Fatalf("mtest: refusing app-role derivation for non-loopback host %q (disposable lane only)", host)
	}
	if got := parsed.Query().Get("sslmode"); got != "disable" {
		t.Fatalf("mtest: refusing app-role derivation without explicit sslmode=disable (got %q)", got)
	}
	parsed.User = url.UserPassword(dbenv.TestRoleName, dbenv.TestRolePassword)
	return parsed.String()
}

var rxTestIdent = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// EnsureAppTestRole creates the fixed test app role
// (LOGIN NOBYPASSRLS NOSUPERUSER) when absent. Idempotent.
// The caller supplies the OWNER (superuser) pool — role DDL
// is migrator work, never app-role work.
func EnsureAppTestRole(ctx context.Context, owner *pgxpool.Pool) error {
	var exists bool
	if err := owner.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname = $1)`, dbenv.TestRoleName).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	// TestRolePassword is a fixed hex constant (rxHex64-pinned
	// by dbenv tests); safe to interpolate as a literal.
	_, err := owner.Exec(ctx, fmt.Sprintf(
		`CREATE ROLE %s LOGIN PASSWORD '%s' NOSUPERUSER NOBYPASSRLS`,
		dbenv.TestRoleName, dbenv.TestRolePassword))
	return err
}

// GrantAppTestDML grants the test app role ordinary DML on
// the listed tables plus sequence usage in public — the
// disposable-lane equivalent of production role grants
// (dbenv-provisioned per-app roles). Table names are
// validated identifiers (no injection surface); the role
// itself is the fixed test role.
func GrantAppTestDML(ctx context.Context, owner *pgxpool.Pool, tables ...string) error {
	var dbName string
	if err := owner.QueryRow(ctx, `SELECT current_database()`).Scan(&dbName); err != nil {
		return err
	}
	if !rxTestIdent.MatchString(dbName) {
		return fmt.Errorf("mtest: unexpected database name %q", dbName)
	}
	if _, err := owner.Exec(ctx, fmt.Sprintf(`GRANT CONNECT ON DATABASE %s TO %s`, dbName, dbenv.TestRoleName)); err != nil {
		return err
	}
	if _, err := owner.Exec(ctx, fmt.Sprintf(`GRANT USAGE ON SCHEMA public TO %s`, dbenv.TestRoleName)); err != nil {
		return err
	}
	for _, tbl := range tables {
		if !rxTestIdent.MatchString(tbl) {
			return fmt.Errorf("mtest: invalid table name %q", tbl)
		}
		if _, err := owner.Exec(ctx, fmt.Sprintf(`GRANT SELECT,INSERT,UPDATE,DELETE ON public.%s TO %s`, tbl, dbenv.TestRoleName)); err != nil {
			return err
		}
	}
	_, err := owner.Exec(ctx, fmt.Sprintf(`GRANT USAGE,SELECT,UPDATE ON ALL SEQUENCES IN SCHEMA public TO %s`, dbenv.TestRoleName))
	return err
}
