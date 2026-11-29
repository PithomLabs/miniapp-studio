package main

import (
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/PithomLabs/miniapp-studio/attest"
	"github.com/PithomLabs/miniapp-studio/dbenv"
)

// Attestation verbs are operator ceremonies against the shared dev
// database: record a verification claim, revoke it, or list the
// ledger. Evidence notes carry identities only — never secrets.

func runDevAttestRecord(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev attest-record", flag.ContinueOnError)
	var metadataFile, dsnFile, tenant, provider, ref, by, evidence string
	var ttlHours float64
	fs.StringVar(&metadataFile, "metadata-file", "", "branch binding JSON from dev bind (or NEON_* env)")
	fs.StringVar(&dsnFile, "dsn-file", "", "file holding TEST_DATABASE_URL (or set the env var)")
	fs.StringVar(&tenant, "tenant", "", "tenant id (required)")
	fs.StringVar(&provider, "provider", "", "provider id (required)")
	fs.StringVar(&ref, "ref", "", "subject ref: connection ID (required)")
	fs.StringVar(&by, "by", "", "attester binding id (required)")
	fs.StringVar(&evidence, "evidence", "", "identities-only evidence note (optional)")
	fs.Float64Var(&ttlHours, "ttl-hours", 24, "attestation TTL in hours (max 720)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if tenant == "" || provider == "" || ref == "" || by == "" {
		return fmt.Errorf("usage: studio dev attest-record --tenant T --provider P --ref ID --by OP [--evidence NOTE --ttl-hours N --metadata-file M --dsn-file D]")
	}
	if !(ttlHours > 0 && ttlHours <= 720) {
		return fmt.Errorf("dev attest-record: ttl-hours must be within (0, 720], got %v", ttlHours)
	}
	bf := &brokerFlags{metadataFile: metadataFile, dsnFile: dsnFile}
	ctx, cancel, dsn, pol, err := brokerPool(fs, bf)
	if err != nil {
		return err
	}
	defer cancel()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		return redactDSN(fmt.Errorf("dev attest-record: %w", err), dsn)
	}
	defer pool.Close()
	svc, err := attest.New(pool)
	if err != nil {
		return err
	}
	id, err := svc.Record(ctx, tenant, "", provider, ref, by, evidence, time.Duration(ttlHours*float64(time.Hour)))
	if err != nil {
		return redactDSN(fmt.Errorf("dev attest-record: %w", err), dsn)
	}
	fmt.Fprintf(stdout, "attested %s/%s as %s (expires in %.0fh)\n", provider, ref, id, ttlHours)
	return nil
}

func runDevAttestRevoke(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev attest-revoke", flag.ContinueOnError)
	var metadataFile, dsnFile, tenant, id string
	fs.StringVar(&metadataFile, "metadata-file", "", "branch binding JSON from dev bind (or NEON_* env)")
	fs.StringVar(&dsnFile, "dsn-file", "", "file holding TEST_DATABASE_URL (or set the env var)")
	fs.StringVar(&tenant, "tenant", "", "tenant id (required)")
	fs.StringVar(&id, "id", "", "attestation id (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if tenant == "" || id == "" {
		return fmt.Errorf("usage: studio dev attest-revoke --tenant T --id ID [--metadata-file M --dsn-file D]")
	}
	bf := &brokerFlags{metadataFile: metadataFile, dsnFile: dsnFile}
	ctx, cancel, dsn, pol, err := brokerPool(fs, bf)
	if err != nil {
		return err
	}
	defer cancel()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		return redactDSN(fmt.Errorf("dev attest-revoke: %w", err), dsn)
	}
	defer pool.Close()
	svc, err := attest.New(pool)
	if err != nil {
		return err
	}
	if err := svc.Revoke(ctx, tenant, id); err != nil {
		return redactDSN(fmt.Errorf("dev attest-revoke: %w", err), dsn)
	}
	fmt.Fprintf(stdout, "revoked attestation %s in tenant %s\n", id, tenant)
	return nil
}

func runDevAttestList(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev attest-list", flag.ContinueOnError)
	var metadataFile, dsnFile, tenant string
	fs.StringVar(&metadataFile, "metadata-file", "", "branch binding JSON from dev bind (or NEON_* env)")
	fs.StringVar(&dsnFile, "dsn-file", "", "file holding TEST_DATABASE_URL (or set the env var)")
	fs.StringVar(&tenant, "tenant", "", "tenant id (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if tenant == "" {
		return fmt.Errorf("usage: studio dev attest-list --tenant T [--metadata-file M --dsn-file D]")
	}
	bf := &brokerFlags{metadataFile: metadataFile, dsnFile: dsnFile}
	ctx, cancel, dsn, pol, err := brokerPool(fs, bf)
	if err != nil {
		return err
	}
	defer cancel()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		return redactDSN(fmt.Errorf("dev attest-list: %w", err), dsn)
	}
	defer pool.Close()
	svc, err := attest.New(pool)
	if err != nil {
		return err
	}
	list, err := svc.List(ctx, tenant)
	if err != nil {
		return redactDSN(fmt.Errorf("dev attest-list: %w", err), dsn)
	}
	for _, a := range list {
		state := "live"
		if a.Revoked {
			state = "revoked"
		} else if time.Now().After(a.ExpiresAt) {
			state = "expired"
		}
		fmt.Fprintf(stdout, "%s %s/%s by=%s expires=%s state=%s\n",
			a.ID, a.Provider, a.Ref, a.By, a.ExpiresAt.Format(time.RFC3339), state)
	}
	fmt.Fprintf(stdout, "%d attestation(s) for tenant %s\n", len(list), tenant)
	return nil
}
