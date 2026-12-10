package broker

import (
	"context"
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/pgutil"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrationsTable isolates this chain's version tracking; one version
// table per chain so chains never collide.
const MigrationsTable = "broker_schema_migrations"

// Migrate applies pending broker-chain migrations. Chain prerequisites
// (studio_app role) are harness-owned and fail loudly when missing.
func Migrate(ctx context.Context, dsn string, pol dbenv.EndpointPolicy) error {
	return pgutil.MigrateFS(ctx, dsn, pol, "broker", migrationFiles, "migrations", MigrationsTable)
}

// NOTE (A1): the MigrateOnce test-setup wrapper lands in A2 with the test
// switches (YAGNI until then; TestMigrateOnceTestOnly pins Once-references
// to tests + own implementation, and this wrapper would trip it).

// LatestVersion returns the highest embedded broker migration version.
func LatestVersion() (uint, error) {
	return pgutil.LatestVersion(migrationFiles, "migrations")
}

// CurrentVersion reads the applied broker-chain version (0 when never migrated).
func CurrentVersion(ctx context.Context, pool *pgxpool.Pool) (uint, bool, error) {
	return pgutil.CurrentVersion(ctx, pool, MigrationsTable)
}
