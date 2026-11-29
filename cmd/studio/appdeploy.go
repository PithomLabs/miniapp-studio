// Live `studio app` verbs: deploy-request, stop, rollback (S7). The CLI
// assembles authority (owner check, approval record, backend) and hands
// mutation to the broker; agents can request but never bypass the
// broker's verify-consume-execute chain.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

// deployOpts carries the shared deployment flags.
type deployOpts struct {
	appID     string
	owner     string
	root      string
	target    string
	approval  string
	tokenFile string
	sprite    string
	release   string
	format    string
}

func deployFlags(verb string, args []string, out io.Writer) (deployOpts, *flag.FlagSet, error) {
	var o deployOpts
	fs, format, err := appFlags(verb, args, out, func(fs *flag.FlagSet) {
		fs.StringVar(&o.appID, "app-id", "", "miniapp id")
		fs.StringVar(&o.owner, "owner", "", "tenant anchor (deploy-request only)")
		fs.StringVar(&o.root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&o.target, "target", "", "deployment target (local, sprite)")
		fs.StringVar(&o.approval, "approval", "", "approval record path (default: auto-discover)")
		fs.StringVar(&o.tokenFile, "sprites-token-file", "", "sprites token file, 0600 (sprite target)")
		fs.StringVar(&o.sprite, "sprite", "", "sprite name (sprite target)")
		fs.StringVar(&o.release, "release", "", "release id (rollback only)")
	})
	if err != nil {
		return o, nil, err
	}
	o.format = format
	return o, fs, nil
}

// prepareDeploy validates shared inputs, checks workspace ownership,
// and builds the backend. Sprite targets additionally require an
// owner terminal: live mutations never run from piped input.
func prepareDeploy(o deployOpts, out io.Writer, needOwner bool) (string, deploy.Releaser, error) {
	fail := func(code, msg, next string, exit int) (string, deploy.Releaser, error) {
		return "", nil, &deployRefusal{code: code, msg: msg, next: next, exit: exit}
	}
	if o.appID == "" || o.target == "" {
		return fail(AppErrUsage, "verb requires --app-id and --target", NextFixUsage, AppExitUsage)
	}
	if err := wizard.CheckAppID(o.appID); err != nil {
		return fail(AppErrUsage, err.Error(), NextFixUsage, AppExitUsage)
	}
	if needOwner && o.owner == "" {
		return fail(AppErrUsage, "verb requires --owner", NextFixUsage, AppExitUsage)
	}
	switch o.target {
	case "local", "sprite":
	case "machine":
		return fail(AppErrUsage, "target machine not implemented in POC", NextInspectStatus, AppExitUsage)
	default:
		return fail(AppErrUsage, fmt.Sprintf("unknown target %q (local|sprite)", o.target), NextFixUsage, AppExitUsage)
	}
	workspace := filepath.Join(o.root, o.appID)
	if err := approve.CheckOwner(workspace); err != nil {
		return fail(AppErrUnauthorized, err.Error(), NextInspectStatus, AppExitError)
	}
	if o.target == "local" {
		return workspace, deploy.NewLocalBackend(filepath.Join(workspace, ".studio", "local-backend")), nil
	}
	// P1-4 fail-closed: sprite (live) mutations stay disabled until
	// independent owner authorization exists. When P1-4 resolves, the
	// live branch is restored here: owner-terminal gate, strict token
	// load, then deploy.NewSpriteBackend. Until then there is
	// deliberately no path from these flags to a live backend.
	return fail(AppErrUnauthorized, deploy.ErrLiveDisabled.Error(), NextInspectStatus, AppExitError)
}

type deployRefusal struct {
	code, msg, next string
	exit            int
}

func (e *deployRefusal) Error() string { return e.msg }

// runDeployRefusal renders a preparation refusal as an envelope.
func runDeployRefusal(out io.Writer, format, appID string, err error) error {
	var r *deployRefusal
	if !errors.As(err, &r) {
		return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
	}
	return failApp(out, format, appID, r.code, r.msg, r.next, r.exit)
}

// resolveApproval returns the explicit record or the unambiguous latest.
func resolveApproval(o deployOpts, operation string) (string, error) {
	if o.approval != "" {
		return o.approval, nil
	}
	workspace := filepath.Join(o.root, o.appID)
	return deploy.FindApproval(workspace, operation)
}

// loadStrictToken reads a secret file, refusing group/other-readable
// permissions. Secrets arrive via files, never flags or logs.
func loadStrictToken(path string) (string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("token file %s must be owner-only (0600)", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", fmt.Errorf("token file %s is empty", path)
	}
	return token, nil
}

func appDeployRequest(_ appVerb, args []string, out io.Writer) error {
	o, fs, err := deployFlags(args[0], args[1:], out)
	if err != nil {
		return err
	}
	_ = fs
	workspace, backend, err := prepareDeploy(o, out, true)
	if err != nil {
		return runDeployRefusal(out, o.format, o.appID, err)
	}
	admitted, parsed, err := admittedSpec(o.root, o.appID, o.owner)
	if err != nil {
		return failReview(out, o.format, o.appID, err)
	}
	recPath, err := resolveApproval(o, "deploy")
	if err != nil {
		return failApp(out, o.format, o.appID, AppErrUnauthorized, err.Error(), NextRequestApproval, AppExitError)
	}
	rec, err := (&deploy.Broker{Backend: backend}).Deploy(context.Background(), workspace, recPath, parsed, o.target)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "already consumed") {
			return failApp(out, o.format, o.appID, AppErrUnauthorized, msg, NextRequestApproval, AppExitError)
		}
		return failApp(out, o.format, o.appID, AppErrInternal, msg, NextInspectStatus, AppExitError)
	}
	env := AppEnvelope{
		State: "deployed", Miniapp: o.appID,
		SpecVersion: specMajor(parsed.App.AppVersion), SpecDigest: admitted.Hash(),
		Validation: "passed", Test: loadTestStatus(workspace, admitted.Hash()),
		Deployment: rec.RelID + " running", NextAction: NextInspectStatus,
	}
	if o.format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
		fmt.Fprintf(out, "release: %s\n", rec.RelID)
	}
	return &silentExit{Code: AppExitOK}
}

func appStop(_ appVerb, args []string, out io.Writer) error {
	o, fs, err := deployFlags(args[0], args[1:], out)
	if err != nil {
		return err
	}
	_ = fs
	workspace, backend, err := prepareDeploy(o, out, false)
	if err != nil {
		return runDeployRefusal(out, o.format, o.appID, err)
	}
	recPath, err := resolveApproval(o, "stop")
	if err != nil {
		return failApp(out, o.format, o.appID, AppErrUnauthorized, err.Error(), NextRequestApproval, AppExitError)
	}
	rec, err := (&deploy.Broker{Backend: backend}).Stop(context.Background(), workspace, recPath, o.target)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "already consumed") {
			return failApp(out, o.format, o.appID, AppErrUnauthorized, msg, NextRequestApproval, AppExitError)
		}
		return failApp(out, o.format, o.appID, AppErrInternal, msg, NextInspectStatus, AppExitError)
	}
	env := AppEnvelope{
		State: "stopped", Miniapp: o.appID, Deployment: "stopped",
		Validation: "passed", Test: "not_run", NextAction: NextInspectStatus,
	}
	if o.format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
		fmt.Fprintf(out, "release: %s stopped (was %s)\n", rec.RelID, rec.PreState)
	}
	return &silentExit{Code: AppExitOK}
}

func appRollback(_ appVerb, args []string, out io.Writer) error {
	o, fs, err := deployFlags(args[0], args[1:], out)
	if err != nil {
		return err
	}
	_ = fs
	if o.release == "" {
		return failApp(out, o.format, o.appID, AppErrUsage, "verb rollback: --release is required", NextFixUsage, AppExitUsage)
	}
	workspace, backend, err := prepareDeploy(o, out, false)
	if err != nil {
		return runDeployRefusal(out, o.format, o.appID, err)
	}
	recPath, err := resolveApproval(o, "rollback")
	if err != nil {
		return failApp(out, o.format, o.appID, AppErrUnauthorized, err.Error(), NextRequestApproval, AppExitError)
	}
	rec, err := (&deploy.Broker{Backend: backend}).Rollback(context.Background(), workspace, recPath, o.target, o.release)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "already consumed") {
			return failApp(out, o.format, o.appID, AppErrUnauthorized, msg, NextRequestApproval, AppExitError)
		}
		return failApp(out, o.format, o.appID, AppErrInternal, msg, NextInspectStatus, AppExitError)
	}
	env := AppEnvelope{
		State: "rolled_back", Miniapp: o.appID, Deployment: rec.RelID + " running",
		Validation: "passed", Test: "not_run", NextAction: NextInspectStatus,
	}
	if o.format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
		fmt.Fprintf(out, "release: %s\n", rec.RelID)
	}
	return &silentExit{Code: AppExitOK}
}
