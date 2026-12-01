// Command studio config cred-doctor: unified credential readiness.
//
// One read-only pass over the registry: per-variable presence (via
// Provenance), 0600 audits for file-resolved paths, and an optional
// broker enrollment row. Secret VALUES are never resolved or printed;
// only names, sources, modes, and booleans leave this verb. Exit 0
// on completed observation even with missing rows; only usage and
// internal failures exit nonzero. Gating on states belongs to the
// Taskfile wrapper (task cred:doctor), not the verb.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

type credCheckRow struct {
	Name   string `json:"name"`
	State  string `json:"state"` // ok|missing|conflict|failed|skipped|unknown
	Detail string `json:"detail"`
}

func runConfigCredDoctor(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("config cred-doctor", flag.ContinueOnError)
	format := fs.String("format", "text", "text|json")
	tenant := fs.String("tenant", "", "broker tenant (with --provider enables the broker row)")
	provider := fs.String("provider", "", "broker provider (with --tenant enables the broker row)")
	metadataFile := fs.String("metadata-file", "", "branch binding JSON (broker row input)")
	dsnFile := fs.String("dsn-file", "", "file holding TEST_DATABASE_URL (broker row input)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("usage: studio config cred-doctor --format text|json [--tenant T --provider P --metadata-file M --dsn-file D]")
	}
	reg := secrets.StudioRegistry()
	var rows []credCheckRow
	for _, name := range reg.Names() {
		rows = append(rows, credVarRow(reg, name))
	}
	rows = append(rows, credBrokerRow(fs, *tenant, *provider, *metadataFile, *dsnFile))
	if *format == "json" {
		raw, err := json.MarshalIndent(map[string]any{"rows": rows}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, string(raw))
		return nil
	}
	for _, r := range rows {
		fmt.Fprintf(out, "%-28s %-8s %s\n", r.Name, r.State, r.Detail)
	}
	return nil
}

func credVarRow(reg *secrets.Registry, name string) credCheckRow {
	prov, err := reg.Provenance(name, secrets.LoadOpts{})
	if err != nil {
		return credCheckRow{Name: name, State: "conflict", Detail: err.Error()}
	}
	if prov == "" {
		return credCheckRow{Name: name, State: "missing", Detail: "unset"}
	}
	path, ok := credFileSource(reg, name, prov, secrets.LoadOpts{})
	if !ok {
		return credCheckRow{Name: name, State: "ok", Detail: "via " + prov}
	}
	if err := secrets.CheckFileMode(path); err != nil {
		return credCheckRow{Name: name, State: "failed", Detail: err.Error()}
	}
	return credCheckRow{Name: name, State: "ok", Detail: "via " + prov + " (0600)"}
}

// credFileSource returns the filesystem path to mode-audit when prov
// names a file source: a NAME_FILE companion, or a *_FILE config
// variable's own value (paths are metadata by registry rule).
// Companion lookup mirrors secrets.Load (audit-allowed: the companion
// suffix is a convention, not a registry entry); secret values are
// never resolved here.
func credFileSource(reg *secrets.Registry, name, prov string, opts secrets.LoadOpts) (string, bool) {
	if prov == name+"_FILE" {
		return os.Getenv(prov), true
	}
	// sources() labels are "environment" and "dotenv" (never "env"):
	// match both and resolve through Load with the same options the
	// Provenance call used, so the audited path is the resolved one.
	if (prov == "environment" || prov == "dotenv") && strings.HasSuffix(name, "_FILE") {
		if p, err := reg.Load(name, opts); err == nil {
			return p, true
		}
	}
	return "", false
}

func credBrokerRow(fs *flag.FlagSet, tenant, provider, metadataFile, dsnFile string) credCheckRow {
	const name = "broker/enrollment"
	if tenant == "" || provider == "" {
		return credCheckRow{Name: name, State: "skipped", Detail: "needs --tenant/--provider (+ broker inputs)"}
	}
	bf := brokerFlags{tenant: tenant, provider: provider, metadataFile: metadataFile, dsnFile: dsnFile}
	ctx, cancel, dsn, pol, err := brokerPool(fs, &bf)
	if err != nil {
		return credCheckRow{Name: name, State: "unknown", Detail: "broker inputs: " + err.Error()}
	}
	defer cancel()
	pool, err := dbenv.Pool(ctx, dsn, pol)
	if err != nil {
		return credCheckRow{Name: name, State: "unknown", Detail: redactDSN(fmt.Errorf("pool: %w", err), dsn).Error()}
	}
	defer pool.Close()
	b, err := broker.New(nil, pool, nil)
	if err != nil {
		return credCheckRow{Name: name, State: "unknown", Detail: err.Error()}
	}
	enrolled, revoked, err := b.CredentialState(ctx, tenant, provider)
	if err != nil {
		return credCheckRow{Name: name, State: "unknown", Detail: err.Error()}
	}
	switch {
	case revoked:
		return credCheckRow{Name: name, State: "failed", Detail: tenant + "/" + provider + " revoked"}
	case enrolled:
		return credCheckRow{Name: name, State: "ok", Detail: tenant + "/" + provider + " enrolled"}
	default:
		return credCheckRow{Name: name, State: "missing", Detail: tenant + "/" + provider + " not enrolled"}
	}
}
