package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/store"
)

// Dev-only UI integration seed (dev seed-ui): inserts one minimal,
// clearly-labeled SOS row set so the Developer Workspace integration
// gate can prove bucket/ceremony/read-only behavior against real
// rows. Owner terminal, dev branches only: production bindings
// refuse, and every ID carries a ui-seed-<date>- prefix.
//
// Deliberately never seeded: approval DECISIONS (no fabricated human
// approvals, even in dev). Apps-lineage rows (app, deployment, run)
// ARE seeded as negative controls per mapping decision (iii): they
// must render nowhere, so bucket counts must still match the
// SOS-only design exactly. Ruling R8: Studio-owned dev tooling
// lives in Studio — a Studio-DB writer must not live in the
// read-only UI module.
type seedIDs struct {
	Tenant         string
	ProjectA       string
	ProjectB       string
	Intent         string
	IntentTitle    string
	IntentDigest   string
	Plan           string
	PlanSummary    string
	PlanDigest     string
	Approval       string
	ApprovalDigest string
	Snapshot       string
	RunRunning     string
	RunPassed      string
	RunFailed      string
	App            string
	AppSlug        string
	Deployment     string
	Run            string
}

func seedPlan(date, tenant string) seedIDs {
	hexOf := func(s string) string {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:])
	}
	p := "ui-seed-" + date + "-"
	return seedIDs{
		Tenant:         tenant,
		ProjectA:       p + "proj-a",
		ProjectB:       p + "proj-b",
		Intent:         p + "intent-1",
		IntentTitle:    "[seed] Handle invoices",
		IntentDigest:   hexOf("ui-seed-intent:" + date),
		Plan:           p + "plan-1",
		PlanSummary:    "[seed] Two phases",
		PlanDigest:     hexOf("ui-seed-plan:" + date),
		Approval:       p + "appr-1",
		ApprovalDigest: "sha256:" + hexOf("ui-seed-approval:"+date),
		Snapshot:       "sha256:" + hexOf("ui-seed-snap:"+date),
		RunRunning:     p + "run-active",
		RunPassed:      p + "run-passed",
		RunFailed:      p + "run-failed",
		App:            p + "app-1",
		AppSlug:        "ui-seed-excluded-" + date,
		Deployment:     p + "dep-1",
		Run:            p + "run-1",
	}
}

func runDevSeedUI(args []string) error {
	fs := flag.NewFlagSet("dev seed-ui", flag.ContinueOnError)
	metadata := fs.String("metadata-file", defaultConfigJSON("dev-neon.json"), "branch binding JSON (required)")
	dsnFile := fs.String("dsn-file", defaultConfigJSON("dev.dsn"), "owner branch DSN file (required)")
	markerFile := fs.String("marker-file", defaultConfigJSON("dev-serve.json"), "serve-init marker (db + tenant)")
	pwFile := fs.String("app-password-file", defaultConfigJSON("app-role.pw"), "app-role password file")
	tenant := fs.String("tenant", "", "seed tenant (default: marker tenant)")
	date := fs.String("date", time.Now().UTC().Format("20060102"), "seed date suffix (YYYYMMDD)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pol, err := dbenv.PolicyFromFile(*metadata)
	if err != nil {
		return err
	}
	if err := dbenv.RefuseProductionBranch(pol); err != nil {
		return err
	}
	raw, err := os.ReadFile(*markerFile)
	if err != nil {
		return fmt.Errorf("dev seed-ui: missing marker %s — run task dev:serve-init first: %w", *markerFile, err)
	}
	var marker serveMarker
	if err := json.Unmarshal(raw, &marker); err != nil {
		return fmt.Errorf("dev seed-ui: marker: %w", err)
	}
	if *tenant == "" {
		*tenant = marker.Tenant
	}
	if strings.TrimSpace(*tenant) == "" || strings.TrimSpace(marker.DB) == "" {
		return fmt.Errorf("dev seed-ui: marker lacks tenant/db — run task dev:serve-init first")
	}
	base, err := readSecret(*dsnFile)
	if err != nil {
		return fmt.Errorf("dev seed-ui: owner DSN: %w", err)
	}
	password, err := readSecret(*pwFile)
	if err != nil {
		return fmt.Errorf("dev seed-ui: app password: %w", err)
	}
	_, appDSN, err := serveDSNs(base, marker.DB, password)
	if err != nil {
		return err
	}
	if _, err := dbenv.CheckEndpoint(appDSN, pol); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := dbenv.Pool(ctx, appDSN, pol)
	if err != nil {
		return redactDSN(fmt.Errorf("dev seed-ui: %w", err), appDSN)
	}
	defer pool.Close()
	n, err := seedUI(ctx, pool, *tenant, *date)
	if err != nil {
		return redactDSN(fmt.Errorf("dev seed-ui: %w", err), appDSN)
	}
	fmt.Printf("dev seed-ui: %d rows ensured for tenant %q (prefix ui-seed-%s-)\n", n, *tenant, *date)
	return nil
}

// seedUI inserts the integration row set idempotently (fixed IDs per
// date suffix; re-runs converge via ON CONFLICT DO NOTHING). It
// writes through the app role: exactly the privilege the UI itself
// holds, so a successful seed also proves the role can read its own
// rows back.
func seedUI(ctx context.Context, pool *pgxpool.Pool, tenant, date string) (int, error) {
	p := seedPlan(date, tenant)
	now := time.Now().UTC()
	// Explicit distinct instants: B1-latest is deterministic
	// (passed wins) regardless of insert order or clock granularity.
	tFailStart, tFailFin := now.Add(-3*time.Hour), now.Add(-2*time.Hour)
	tRunStart := now.Add(-time.Hour)
	tPassStart, tPassFin := now.Add(-30*time.Minute), now.Add(-10*time.Minute)
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO studio.projects (tenant_id, id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.ProjectA, "[seed] UI integration A"}},
		{`INSERT INTO studio.projects (tenant_id, id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.ProjectB, "[seed] UI integration B"}},
		{`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, digest) VALUES ($1, $2, $3, $4, 'submitted', $5) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.Intent, p.ProjectA, p.IntentTitle, p.IntentDigest}},
		{`INSERT INTO studio.intents (tenant_id, id, project_id, title, state, digest) VALUES ($1, $2, $3, $4, 'submitted', $5) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.Intent + "-b", p.ProjectB, "[seed] Second project intent", p.IntentDigest}},
		{`INSERT INTO studio.plans (tenant_id, id, intent_id, version, summary, state, plan_digest) VALUES ($1, $2, $3, 1, $4, 'proposed', $5) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.Plan, p.Intent, p.PlanSummary, p.PlanDigest}},
		{`INSERT INTO studio.approval_requests (tenant_id, id, project_id, subject_type, subject_id, subject_digest, state, expires_at, idempotency_key) VALUES ($1, $2, $3, 'plan', $4, $5, 'pending', $6, $7) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.Approval, p.ProjectA, p.Plan, p.ApprovalDigest, now.Add(15 * time.Minute), p.Approval}},
		{`INSERT INTO studio.source_snapshots (tenant_id, digest, project_id, plan_id, plan_version, manifest, file_count) VALUES ($1, $2, $3, $4, 1, '{}', 0) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.Snapshot, p.ProjectA, p.Plan}},
		{`INSERT INTO studio.validation_runs (tenant_id, id, project_id, snapshot_digest, state, started_at) VALUES ($1, $2, $3, $4, 'running', $5) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.RunRunning, p.ProjectA, p.Snapshot, tRunStart}},
		{`INSERT INTO studio.validation_runs (tenant_id, id, project_id, snapshot_digest, state, started_at, finished_at) VALUES ($1, $2, $3, $4, 'passed', $5, $6) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.RunPassed, p.ProjectA, p.Snapshot, tPassStart, tPassFin}},
		{`INSERT INTO studio.validation_runs (tenant_id, id, project_id, snapshot_digest, state, started_at, finished_at) VALUES ($1, $2, $3, $4, 'failed', $5, $6) ON CONFLICT DO NOTHING`,
			[]any{tenant, p.RunFailed, p.ProjectA, p.Snapshot, tFailStart, tFailFin}},
		{`INSERT INTO studio.validation_checks (tenant_id, run_id, name, verdict) VALUES ($1, $2, 'admit', 'pass') ON CONFLICT DO NOTHING`,
			[]any{tenant, p.RunPassed}},
		{`INSERT INTO studio.validation_checks (tenant_id, run_id, name, verdict) VALUES ($1, $2, 'admit', 'fail') ON CONFLICT DO NOTHING`,
			[]any{tenant, p.RunFailed}},
		// Negative controls (mapping decision iii): adversarial
		// states — a "succeeded" run and "live" deployment that must
		// still render nowhere on any project page.
		{`INSERT INTO studio.apps (id, tenant_id, slug, name, description, owner_identity) VALUES ($1, $2, $3, $4, '', $2) ON CONFLICT DO NOTHING`,
			[]any{p.App, tenant, p.AppSlug, "[seed] Excluded app"}},
		{`INSERT INTO studio.deployments (id, tenant_id, app_id, slug, resource_kind, resource_name, status) VALUES ($1, $2, $3, $4, 'fly-machine', 'seed-machine', 'live') ON CONFLICT DO NOTHING`,
			[]any{p.Deployment, tenant, p.App, p.AppSlug}},
		{`INSERT INTO studio.runs (id, tenant_id, app_id, spec_hash, workflow_id, status, completed_at) VALUES ($1, $2, $3, 'sha256:seed', 'seed-wf', 'succeeded', $4) ON CONFLICT DO NOTHING`,
			[]any{p.Run, tenant, p.App, now}},
		// Budget envelope (dev-only ceiling): SubmitIntent refuses
		// tenants without one, so the seed ensures it — otherwise
		// the composer could never verify against a fresh dev DB.
		{`INSERT INTO studio.orch_budgets (tenant_id, scope, unit, ceiling, consumed) VALUES ($1, 'plan', 'minor', 1000000, 0) ON CONFLICT DO NOTHING`,
			[]any{tenant}},
	}
	n := 0
	err := store.InTenantTx(ctx, pool, tenant, func(tx pgx.Tx) error {
		for _, s := range stmts {
			tag, err := tx.Exec(ctx, s.sql, s.args...)
			if err != nil {
				return err
			}
			n += int(tag.RowsAffected())
		}
		return nil
	})
	return n, err
}
