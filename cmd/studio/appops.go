// Read and execution verbs: run-release, status, runs, logs (S8).
// Action verbs (run-release) keep the S1 envelope; read verbs return
// JSON report documents in --format json (the envelope cannot hold
// listings) and human cards in text mode. Errors always use the
// envelope, so agents can rely on one failure shape.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

// opsBackend resolves the release backend for read/execute verbs.
// Local backends read the workspace directory; sprite backends need
// --live from an owner terminal plus token and sprite name.
func opsBackend(o deployOpts, op string, live bool) (deploy.Releaser, error) {
	workspace := filepath.Join(o.root, o.appID)
	switch o.target {
	case "local":
		return deploy.NewLocalBackend(filepath.Join(workspace, ".studio", "local-backend")), nil
	case "sprite":
		if !live {
			return nil, fmt.Errorf("sprite %s needs --live (owner terminal queries live state)", op)
		}
		if !approveTerminal() {
			return nil, fmt.Errorf("sprite %s needs an owner terminal", op)
		}
		if o.tokenFile == "" || o.sprite == "" {
			return nil, fmt.Errorf("sprite %s needs --sprites-token-file and --sprite", op)
		}
		token, err := loadStrictToken(o.tokenFile)
		if err != nil {
			return nil, fmt.Errorf("sprites token: %w", err)
		}
		return deploy.NewSpriteBackend(context.Background(), fly.NewSpriteAdapter(token, ""), o.sprite)
	default:
		return nil, fmt.Errorf("unknown target %q (local|sprite)", o.target)
	}
}

func appRunRelease(_ appVerb, args []string, out io.Writer) error {
	var backendDir, relid, fixture, workflow, appID, owner string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&backendDir, "backend-dir", "", "backend base directory (local execution)")
		fs.StringVar(&relid, "release", "current", "release id (default: current)")
		fs.StringVar(&fixture, "fixture", "", "fixture inputs (with --workflow; omit both to verify only)")
		fs.StringVar(&workflow, "workflow", "", "workflow to execute (with --fixture; omit both to verify only)")
		fs.StringVar(&appID, "app-id", "", "owning app id (verified against the release)")
		fs.StringVar(&owner, "owner", "", "owning tenant (verified against the release)")
	})
	if err != nil {
		return err
	}
	_ = fs
	if backendDir == "" || appID == "" || owner == "" {
		return failApp(out, format, appID, AppErrUsage,
			"verb run-release: --backend-dir, --app-id, and --owner are required",
			NextFixUsage, AppExitUsage)
	}
	if err := wizard.CheckAppID(appID); err != nil {
		return failApp(out, format, appID, AppErrUsage, fmt.Sprintf("verb run-release: %v", err), NextFixUsage, AppExitUsage)
	}
	if (fixture == "") != (workflow == "") {
		return failApp(out, format, appID, AppErrUsage,
			"verb run-release: --fixture and --workflow go together (omit both to verify only)",
			NextFixUsage, AppExitUsage)
	}
	backend := deploy.NewLocalBackend(backendDir)
	if relid == "current" {
		link, err := backend.ReadLink(context.Background(), backend.Base()+"/"+deploy.CurrentLinkFor(appID))
		if err != nil {
			return failApp(out, format, appID, AppErrConflict, "verb run-release: nothing deployed (no current release)", NextInspectStatus, AppExitError)
		}
		relid = strings.TrimPrefix(link, "releases/")
	}
	if fixture == "" {
		if _, digest, err := deploy.VerifyRelease(context.Background(), backend, appID, owner, relid); err != nil {
			return failApp(out, format, appID, AppErrUnauthorized, err.Error(), NextInspectStatus, AppExitError)
		} else if format == "json" {
			_ = renderEnvelope(out, AppEnvelope{State: "verified", Miniapp: appID, SpecDigest: digest, Deployment: relid, NextAction: NextInspectStatus})
		} else {
			fmt.Fprintf(out, "release %s verified for %s/%s (spec %.12s)\n", relid, appID, owner, digest)
		}
		return &silentExit{Code: AppExitOK}
	}
	rec, err := deploy.RunRelease(context.Background(), backend, appID, owner, relid, fixture, workflow)
	if err != nil {
		return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
	}
	if format == "json" {
		env := AppEnvelope{State: "ran", Miniapp: appID, Deployment: relid + " ran",
			Validation: "passed", Test: "fixture", RunID: rec.RunID, NextAction: NextInspectStatus}
		_ = renderEnvelope(out, env)
	} else {
		fmt.Fprintf(out, "run %s\n", rec.RunID)
		fmt.Fprintf(out, "release: %s (spec %.12s)\n", rec.RelID, rec.SpecDigest)
		fmt.Fprintf(out, "workflow: %s  fixture: %s  completed: %v\n", rec.Workflow, rec.Fixture, rec.Completed)
		fmt.Fprintf(out, "outputs: %s\n", strings.Join(rec.Outputs, ", "))
		for _, m := range rec.Messages {
			fmt.Fprintf(out, "  | %s\n", m)
		}
	}
	return &silentExit{Code: AppExitOK}
}

// StatusDoc is the JSON read shape for `status`.
type StatusDoc struct {
	App        string `json:"app"`
	Lifecycle  string `json:"lifecycle"`
	Release    string `json:"release,omitempty"`
	Service    string `json:"service,omitempty"`
	Spec       string `json:"spec"`
	Test       string `json:"test"`
	Approvals  int    `json:"approvalsPending"`
	Runs       int    `json:"runs"`
	LastOp     string `json:"lastOp,omitempty"`
	BackendErr string `json:"backendErr,omitempty"`
}

func appStatus(_ appVerb, args []string, out io.Writer) error {
	var appID, root, target, tokenFile, sprite string
	var live bool
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&target, "target", "", "local|sprite")
		fs.BoolVar(&live, "live", false, "query live sprite state (owner terminal)")
		fs.StringVar(&tokenFile, "sprites-token-file", "", "sprites token file, 0600")
		fs.StringVar(&sprite, "sprite", "", "sprite name")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || target == "" {
		return failApp(out, format, appID, AppErrUsage, "verb status: --app-id and --target are required", NextFixUsage, AppExitUsage)
	}
	if err := wizard.CheckAppID(appID); err != nil {
		return failApp(out, format, appID, AppErrUsage, fmt.Sprintf("verb status: %v", err), NextFixUsage, AppExitUsage)
	}
	workspace := filepath.Join(root, appID)
	doc := StatusDoc{App: appID}
	// Spec validity (no tenant binding: status is descriptive).
	raw, err := spec.ReadSpecFile(filepath.Join(workspace, "miniappspec.json"))
	if err != nil {
		doc.Spec = "missing"
	} else if _, errs := spec.Validate(raw); len(errs) != 0 {
		doc.Spec = fmt.Sprintf("invalid (%d errors)", len(errs))
	} else {
		doc.Spec = "valid"
	}
	if raw != nil {
		if h, herr := spec.ContentHashOf(raw); herr == nil {
			doc.Test = loadTestStatus(workspace, h)
		} else {
			doc.Test = "not_run"
		}
	} else {
		doc.Test = "not_run"
	}
	doc.Approvals = countPendingApprovals(workspace)
	if receipts, err := deploy.ListReceipts(workspace); err == nil && len(receipts) > 0 {
		last := receipts[len(receipts)-1]
		doc.LastOp = last.Operation + " " + last.RelID + " " + last.At
	}
	backend, err := opsBackend(deployOpts{appID: appID, root: root, target: target, tokenFile: tokenFile, sprite: sprite}, "status", live)
	if err != nil {
		if target == "sprite" && !live {
			doc.Lifecycle = "unknown (live state needs --live from an owner terminal)"
			return renderStatus(out, format, doc)
		}
		doc.BackendErr = err.Error()
		doc.Lifecycle = "unknown"
		return renderStatus(out, format, doc)
	}
	ctx := context.Background()
	cur, err := backend.ReadLink(ctx, backend.Base()+"/"+deploy.CurrentLinkFor(appID))
	if err != nil {
		doc.Lifecycle = "not deployed"
		return renderStatus(out, format, doc)
	}
	doc.Release = strings.TrimPrefix(cur, "releases/")
	svc, _ := backend.ServiceStatus(ctx, deploy.ServiceName(appID))
	doc.Service = svc
	if runs, err := deploy.ListRuns(ctx, backend, appID); err == nil {
		doc.Runs = len(runs)
	}
	switch svc {
	case "running":
		doc.Lifecycle = "running " + doc.Release
	case "absent":
		doc.Lifecycle = "stopped " + doc.Release
	default:
		doc.Lifecycle = svc + " " + doc.Release
	}
	return renderStatus(out, format, doc)
}

func renderStatus(out io.Writer, format string, doc StatusDoc) error {
	if format == "json" {
		raw, _ := json.MarshalIndent(doc, "", "  ")
		fmt.Fprintln(out, string(raw))
		return &silentExit{Code: AppExitOK}
	}
	fmt.Fprintf(out, "%s: %s\n", doc.App, doc.Lifecycle)
	if doc.Release != "" {
		fmt.Fprintf(out, "  release: %s  service: %s\n", doc.Release, doc.Service)
	}
	fmt.Fprintf(out, "  spec: %s  test: %s\n", doc.Spec, doc.Test)
	fmt.Fprintf(out, "  approvals pending: %d  runs: %d\n", doc.Approvals, doc.Runs)
	if doc.LastOp != "" {
		fmt.Fprintf(out, "  last op: %s\n", doc.LastOp)
	}
	if doc.BackendErr != "" {
		fmt.Fprintf(out, "  backend: %s\n", doc.BackendErr)
	}
	return &silentExit{Code: AppExitOK}
}

func countPendingApprovals(workspace string) int {
	entries, err := os.ReadDir(filepath.Join(workspace, ".studio", "approvals"))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		if _, err := os.Lstat(filepath.Join(workspace, ".studio", "approvals", name+".consumed")); err == nil {
			continue
		}
		n++
	}
	return n
}

func appRuns(_ appVerb, args []string, out io.Writer) error {
	var appID, root, target, tokenFile, sprite string
	var live bool
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&target, "target", "", "local|sprite")
		fs.BoolVar(&live, "live", false, "query live sprite state (owner terminal)")
		fs.StringVar(&tokenFile, "sprites-token-file", "", "sprites token file, 0600")
		fs.StringVar(&sprite, "sprite", "", "sprite name")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || target == "" {
		return failApp(out, format, appID, AppErrUsage, "verb runs: --app-id and --target are required", NextFixUsage, AppExitUsage)
	}
	if err := wizard.CheckAppID(appID); err != nil {
		return failApp(out, format, appID, AppErrUsage, fmt.Sprintf("verb runs: %v", err), NextFixUsage, AppExitUsage)
	}
	backend, err := opsBackend(deployOpts{appID: appID, root: root, target: target, tokenFile: tokenFile, sprite: sprite}, "runs", live)
	if err != nil {
		return failApp(out, format, appID, AppErrUnauthorized, err.Error(), NextInspectStatus, AppExitError)
	}
	runs, err := deploy.ListRuns(context.Background(), backend, appID)
	if err != nil {
		return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
	}
	if format == "json" {
		raw, _ := json.MarshalIndent(map[string]any{"runs": runs}, "", "  ")
		fmt.Fprintln(out, string(raw))
		return &silentExit{Code: AppExitOK}
	}
	if len(runs) == 0 {
		fmt.Fprintln(out, "no runs yet")
		return &silentExit{Code: AppExitOK}
	}
	for _, r := range runs {
		fmt.Fprintf(out, "%s  %s  %s  %s/%s  completed=%v\n", r.RunID, r.At, r.RelID, r.Workflow, r.Fixture, r.Completed)
	}
	return &silentExit{Code: AppExitOK}
}

func appLogs(_ appVerb, args []string, out io.Writer) error {
	var appID, root, target, tokenFile, sprite, run string
	var live bool
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&target, "target", "", "local|sprite")
		fs.BoolVar(&live, "live", false, "query live sprite state (owner terminal)")
		fs.StringVar(&tokenFile, "sprites-token-file", "", "sprites token file, 0600")
		fs.StringVar(&sprite, "sprite", "", "sprite name")
		fs.StringVar(&run, "run", "", "run id (prefix)")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || target == "" || run == "" {
		return failApp(out, format, appID, AppErrUsage, "verb logs: --app-id, --target, and --run are required", NextFixUsage, AppExitUsage)
	}
	if err := wizard.CheckAppID(appID); err != nil {
		return failApp(out, format, appID, AppErrUsage, fmt.Sprintf("verb logs: %v", err), NextFixUsage, AppExitUsage)
	}
	backend, err := opsBackend(deployOpts{appID: appID, root: root, target: target, tokenFile: tokenFile, sprite: sprite}, "logs", live)
	if err != nil {
		return failApp(out, format, appID, AppErrUnauthorized, err.Error(), NextInspectStatus, AppExitError)
	}
	rec, err := deploy.ReadRun(context.Background(), backend, appID, run)
	if err != nil {
		return failApp(out, format, appID, AppErrConflict, err.Error(), NextInspectStatus, AppExitError)
	}
	if format == "json" {
		raw, _ := json.MarshalIndent(map[string]any{"run": rec}, "", "  ")
		fmt.Fprintln(out, string(raw))
		return &silentExit{Code: AppExitOK}
	}
	fmt.Fprintf(out, "run %s (%s)\n", rec.RunID, rec.At)
	fmt.Fprintf(out, "release: %s  spec: %.12s\n", rec.RelID, rec.SpecDigest)
	fmt.Fprintf(out, "workflow: %s  fixture: %s  completed: %v\n", rec.Workflow, rec.Fixture, rec.Completed)
	fmt.Fprintf(out, "outputs: %s\n", strings.Join(rec.Outputs, ", "))
	for _, m := range rec.Messages {
		fmt.Fprintf(out, "  | %s\n", m)
	}
	return &silentExit{Code: AppExitOK}
}
