package w1pilot

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	dbos "github.com/dbos-inc/dbos-transact-golang/dbos"
)

// BootstrapSystemDB prepares one database to run pilot executors:
// it initializes the DBOS system schema with owner privilege, then
// grants the named roles full use of it. Test setup calls this on
// run databases before constructing app-role executors: DBOS runs
// its system migrations at executor init (CREATE SCHEMA + tables),
// which least-privilege roles cannot perform (live 42501).
//
// The grants are deliberately broad (documented, not accidental):
// DBOS system-table needs are third-party internals (including
// janitor/retention writes), and under-granting fails mysteriously
// deep inside workflow execution. A least-privilege tightening
// pass (measure actual usage, then narrow) is an explicit
// follow-up before any production use. Default privileges cover
// tables the SDK's future migrations may add.
//
// Production implication (§7.8): any shared database that runs
// executors needs this same owner-run bootstrap; app boot must
// never assume it can self-migrate the system schema. This helper
// is reusable for that procedure; no CLI wraps it in the pilot.
func BootstrapSystemDB(ctx context.Context, owner *pgxpool.Pool, logger *slog.Logger, roles ...string) error {
	if owner == nil {
		return fmt.Errorf("w1pilot: bootstrap requires an owner pool")
	}
	if len(roles) == 0 {
		return fmt.Errorf("w1pilot: bootstrap requires at least one role")
	}
	// Real executor init as owner: identical config to production
	// construction (same version line), discarded after the system
	// migrations land. No parallel migration-driving code exists
	// to drift from the SDK.
	svc, err := NewVersion(owner, logger, CompatVersion)
	if err != nil {
		return fmt.Errorf("w1pilot: bootstrap executor: %w", err)
	}
	if err := svc.Shutdown(30 * time.Second); err != nil {
		return fmt.Errorf("w1pilot: bootstrap shutdown: %w", err)
	}
	// Pre-migrate the APP datasource schema as owner. Executor init
	// only migrates the system schema; the app datasource (used by
	// every RunAsTransaction step) migrates lazily on first use —
	// and any cross-engine step would attempt that DDL as an
	// unprivileged role (live 42501 in the version-drain test,
	// where the shared pilotDS global points steps at the
	// last-registered executor's pool). SDK-prescribed procedure;
	// access stays covered by the grant block below.
	if err := dbos.MigrateDataSource(ctx, owner, dbos.WithMigrateSchema("dbos")); err != nil {
		return fmt.Errorf("w1pilot: bootstrap app datasource: %w", err)
	}
	var ownerRole string
	if err := owner.QueryRow(ctx, `SELECT current_user`).Scan(&ownerRole); err != nil {
		return fmt.Errorf("w1pilot: bootstrap owner: %w", err)
	}
	quoted := make([]string, len(roles))
	for i, r := range roles {
		if strings.TrimSpace(r) == "" {
			return fmt.Errorf("w1pilot: bootstrap role %d is empty", i)
		}
		quoted[i] = quoteIdent(r)
	}
	roleList := strings.Join(quoted, ", ")
	stmts := []string{
		`GRANT USAGE ON SCHEMA dbos TO ` + roleList,
		`GRANT ALL ON ALL TABLES IN SCHEMA dbos TO ` + roleList,
		`GRANT ALL ON ALL SEQUENCES IN SCHEMA dbos TO ` + roleList,
		`GRANT ALL ON ALL FUNCTIONS IN SCHEMA dbos TO ` + roleList,
		`ALTER DEFAULT PRIVILEGES FOR ROLE ` + quoteIdent(ownerRole) + ` IN SCHEMA dbos GRANT ALL ON TABLES TO ` + roleList,
		`ALTER DEFAULT PRIVILEGES FOR ROLE ` + quoteIdent(ownerRole) + ` IN SCHEMA dbos GRANT ALL ON SEQUENCES TO ` + roleList,
		`ALTER DEFAULT PRIVILEGES FOR ROLE ` + quoteIdent(ownerRole) + ` IN SCHEMA dbos GRANT ALL ON FUNCTIONS TO ` + roleList,
	}
	for _, s := range stmts {
		if _, err := owner.Exec(ctx, s); err != nil {
			return fmt.Errorf("w1pilot: bootstrap grant: %w", err)
		}
	}
	return nil
}

// quoteIdent quotes one identifier. Local copy (not dbenv's): this
// package must not import dbenv (production import guard).
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
