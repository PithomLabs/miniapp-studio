package testdb

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
)

// TemplateEnv names the runner-built migrated template database to
// clone run databases from (local gate only). TemplateFPEnv carries
// its migration fingerprint. Both are set by the runner per run;
// tests never set them by hand.
const (
	TemplateEnv   = "STUDIO_TEST_TEMPLATE"
	TemplateFPEnv = "STUDIO_TEST_TEMPLATE_FP"
)

// provisionFromTemplate verifies a runner-built template and clones
// one run database from it. Verification is threefold, all
// fail-closed: (1) the migration fingerprint recomputed from the
// working tree must match the runner's (catches mid-run tree
// mutation); (2) the template database must exist; (3) the cluster
// must be PG18. Anything else fails loudly — a suspect template is
// never silently reused and never silently rebuilt (a rebuild would
// hide the drift this gate exists to catch).
func provisionFromTemplate(t *testing.T, base string, pol dbenv.EndpointPolicy, name string) (string, error) {
	t.Helper()
	ctx := context.Background()
	if base == "" {
		return "", dbenv.ErrNoDSN
	}
	want := strings.TrimSpace(os.Getenv(TemplateFPEnv))
	if want == "" {
		return "", fmt.Errorf("testdb: template %q provided without %s (runner bug: refusing to clone an unattested template)", name, TemplateFPEnv)
	}
	got, err := frameworkMigrationFingerprint()
	if err != nil {
		return "", err
	}
	if got != want {
		return "", fmt.Errorf("testdb: template %q fingerprint mismatch: tree changed after the template was built (want %.12s, tree %.12s); re-run the gate",
			name, want, got)
	}
	if _, err := dbenv.CheckEndpoint(base, pol); err != nil {
		return "", err
	}
	maint, err := dbenv.Pool(ctx, base, pol)
	if err != nil {
		return "", err
	}
	defer maint.Close()
	if err := dbenv.CheckPGMajor(ctx, maint); err != nil {
		return "", err
	}
	var exists bool
	if err := maint.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return "", fmt.Errorf("testdb: template probe: %w", err)
	}
	if !exists {
		return "", fmt.Errorf("testdb: template database %q does not exist (runner failed to build it?)", name)
	}
	runName, err := dbenv.NewRunDBName()
	if err != nil {
		return "", err
	}
	if _, err := maint.Exec(ctx, `CREATE DATABASE `+dbenv.QuoteIdent(runName)+` TEMPLATE `+dbenv.QuoteIdent(name)); err != nil {
		return "", fmt.Errorf("testdb: clone run database from template: %w", err)
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	parsed.Path = "/" + runName
	return parsed.String(), nil
}

// frameworkMigrationFingerprint hashes the Studio migration chains
// from the working tree (same inputs the runner hashed at build
// time: grants + broker + receipts, colon-joined, mirroring
// buildTemplate).
func frameworkMigrationFingerprint() (string, error) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("testdb: cannot locate package source")
	}
	root := filepath.Join(filepath.Dir(thisFile), "..")
	fpGrants, err := dbenv.MigrationFingerprint(filepath.Join(root, "grants", "migrations"))
	if err != nil {
		return "", err
	}
	fpBroker, err := dbenv.MigrationFingerprint(filepath.Join(root, "broker", "migrations"))
	if err != nil {
		return "", err
	}
	fpReceipts, err := dbenv.MigrationFingerprint(filepath.Join(root, "receipts", "migrations"))
	if err != nil {
		return "", err
	}
	return fpGrants + ":" + fpBroker + ":" + fpReceipts, nil
}
