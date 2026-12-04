package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/store"
)

// runWorkloadBind provisions (or activates/deactivates) one workload
// binding for a tenant. Owner-terminal only: bindings authorize
// workload identity issuance, so only the owner creates them.
// Idempotent: re-running with the same inputs is a no-op.
func runWorkloadBind(args []string) error {
	var tenant, binding, dsnFile string
	var active bool
	fs := flag.NewFlagSet("workload-bind", flag.ContinueOnError)
	fs.StringVar(&tenant, "tenant", "", "workspace tenant id (required)")
	fs.StringVar(&binding, "binding", "", "workload binding id, e.g. miniapp slug (required)")
	fs.BoolVar(&active, "active", true, "set binding active (false deactivates)")
	fs.StringVar(&dsnFile, "dsn-file", "", "file holding the owner database URL (or STUDIO_OWNER_DATABASE_URL)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if tenant == "" || binding == "" {
		return fmt.Errorf("workload-bind: --tenant and --binding are required")
	}
	ctx := context.Background()
	dsn, err := loadCLISecret(secrets.StudioRegistry(), "STUDIO_OWNER_DATABASE_URL", "--dsn-file", dsnFile)
	if err != nil {
		return fmt.Errorf("workload-bind: %w", err)
	}
	pol, err := ownerPolicy()
	if err != nil {
		return fmt.Errorf("workload-bind: %w", err)
	}
	pool, err := store.NewPoolChecked(ctx, dsn, 0, pol)
	if err != nil {
		return redactDSN(fmt.Errorf("workload-bind: connect: %w", err), dsn)
	}
	defer pool.Close()
	if err := store.UpsertWorkloadBinding(ctx, pool, tenant, binding, active); err != nil {
		return redactDSN(fmt.Errorf("workload-bind: %w", err), dsn)
	}
	fmt.Printf("workload binding %s/%s active=%v\n", tenant, binding, active)
	return nil
}
