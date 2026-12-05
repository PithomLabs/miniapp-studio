package main

import (
	"fmt"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/server"
)

// checkServerDSNs enforces Neon endpoint policy on both server DSNs at the
// CLI boundary (TB7). server.New trusts cfg; every production caller below
// runs this first. Tests calling server.New/serveOn directly bypass it by
// design (test DSNs follow testdb conventions instead).
func checkServerDSNs(cfg server.Config, pol dbenv.EndpointPolicy) error {
	if err := pol.RequireNeon(); err != nil {
		return err
	}
	if _, err := dbenv.CheckEndpoint(cfg.DatabaseURL, pol); err != nil {
		return fmt.Errorf("STUDIO_DATABASE_URL: %w", err)
	}
	if _, err := dbenv.CheckEndpoint(cfg.OwnerDatabaseURL, pol); err != nil {
		return fmt.Errorf("STUDIO_OWNER_DATABASE_URL: %w", err)
	}
	return nil
}

// ownerPolicy loads NEON_* branch policy for owner-terminal commands.
// Missing policy fails with setup instructions, never a bypass.
func ownerPolicy() (dbenv.EndpointPolicy, error) {
	pol, err := dbenv.PolicyFromEnv()
	if err != nil {
		return dbenv.EndpointPolicy{}, fmt.Errorf("neon branch binding required (task dev:bind): %w", err)
	}
	return pol, nil
}
