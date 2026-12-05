package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/store"
)

// runMigrate applies pending Studio migrations. The owner DSN arrives via
// file or environment so the password never appears in process listings.
// The DSN names the maintenance database by design, so migrate resolves
// its target exactly like dev:init does (shared dev database by default,
// run-pattern scratch on --db-name): every migratable database is
// init-preparable, and the maintenance database can never be migrated.
func runMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	dsnFile := fs.String("dsn-file", "", "path to a file holding the owner database URL")
	metadataFile := fs.String("metadata-file", "", "branch binding JSON from dev bind (or NEON_* env)")
	dbName := fs.String("db-name", "", "target database (default: shared dev database; explicit names must match the run pattern, same rule as dev init)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dsn, err := loadCLISecret(secrets.StudioRegistry(), "STUDIO_OWNER_DATABASE_URL", "--dsn-file", *dsnFile)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	pol, err := devPolicy(*metadataFile)
	if err != nil {
		return err
	}
	// migrate always resolves a binding (devPolicy fails closed), so the
	// production guard engages unconditionally: raw migrate-against-prod
	// must go through a future governed promotion path, never this verb.
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	// Owner-terminal migrate never runs under a test-local policy.
	if err := pol.RequireNeon(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	name, _, err := resolveInitDB(*dbName)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	target, err := resolveTargetDSN(dsn, name)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	fmt.Printf("studio: migrating database %s\n", name)
	if err := store.Migrate(context.Background(), target, pol); err != nil {
		return redactDSN(err, target)
	}
	version, err := store.LatestVersion()
	if err != nil {
		return err
	}
	fmt.Printf("studio schema at v%d\n", version)
	return nil
}

// redactDSN rewrites err so a wrapped library error can never echo DSN
// credential material back to the operator's terminal. F13 pins this.
// The error chain is preserved untouched when nothing needed redacting;
// a redacted error is necessarily flattened, because the wrapped text
// itself held the secret. Span collection lives in secrets so dbenv
// redacts at the source too.
func redactDSN(err error, dsn string) error {
	msg := err.Error()
	if redacted := secrets.RedactDSNText(msg, dsn); redacted != msg {
		return errors.New(redacted)
	}
	return err
}
