// Live `studio app` verbs: validate, review, approve (S5).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

// Additive next-action hints.
const (
	NextRunDeploy   = "run_deploy"
	NextRunStop     = "run_stop"
	NextRunRollback = "run_rollback"
	NextFixSpec     = "fix_spec"
)

// newApproveStdin and approveTerminal are seams for tests. Production
// always reads the real stdin and probes the real terminal; there is
// no flag or env var that bypasses either.
var newApproveStdin = func() io.Reader { return os.Stdin }

var approveTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// admittedSpec loads a workspace spec and admits it for owner. It maps
// failures precisely: malformed specs are validation errors, tenant
// mismatch is unauthorized.
func admittedSpec(root, appID, owner string) (runner.ValidatedSpec, *spec.MiniappSpec, error) {
	if err := wizard.CheckAppID(appID); err != nil {
		return runner.ValidatedSpec{}, nil, err
	}
	raw, err := spec.ReadSpecFile(filepath.Join(root, appID, "miniappspec.json"))
	if err != nil {
		return runner.ValidatedSpec{}, nil, fmt.Errorf("app: read workspace: %w", err)
	}
	parsed, errs := spec.Validate(raw)
	if len(errs) != 0 {
		return runner.ValidatedSpec{}, nil, &appSpecError{errs: errs}
	}
	if parsed.App.Owner != owner {
		return runner.ValidatedSpec{}, nil, &appOwnerError{want: parsed.App.Owner, got: owner}
	}
	admitted, err := runner.Admit(raw, owner)
	if err != nil {
		return runner.ValidatedSpec{}, nil, fmt.Errorf("app: admit: %w", err)
	}
	return admitted, parsed, nil
}

type appSpecError struct{ errs []spec.Error }

func (e *appSpecError) Error() string {
	return fmt.Sprintf("spec rejected (%d errors, first: %v)", len(e.errs), e.errs[0])
}

type appOwnerError struct{ want, got string }

func (e *appOwnerError) Error() string {
	return fmt.Sprintf("spec owner %q does not match calling tenant %q", e.want, e.got)
}

func appValidate(_ appVerb, args []string, out io.Writer) error {
	var appID, owner, root string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&owner, "owner", "", "tenant anchor (must match spec owner)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || owner == "" {
		return failApp(out, format, appID, AppErrUsage, "verb validate: --app-id and --owner are required", NextFixUsage, AppExitUsage)
	}
	admitted, _, err := admittedSpec(root, appID, owner)
	if err != nil {
		return failReview(out, format, appID, err)
	}
	env := AppEnvelope{
		State: "valid", Miniapp: appID,
		SpecVersion: specMajorMust(admitted), SpecDigest: admitted.Hash(),
		Validation: "passed", Test: "not_run", Deployment: "not_started",
		NextAction: NextRequestReview,
	}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
	}
	return &silentExit{Code: AppExitOK}
}

func specMajorMust(v runner.ValidatedSpec) int {
	parsed, err := v.Spec()
	if err != nil {
		return 0
	}
	return specMajor(parsed.App.AppVersion)
}

func appReview(_ appVerb, args []string, out io.Writer) error {
	var appID, owner, root string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&owner, "owner", "", "tenant anchor (must match spec owner)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || owner == "" {
		return failApp(out, format, appID, AppErrUsage, "verb review: --app-id and --owner are required", NextFixUsage, AppExitUsage)
	}
	admitted, parsed, err := admittedSpec(root, appID, owner)
	if err != nil {
		return failReview(out, format, appID, err)
	}
	testStatus := loadTestStatus(filepath.Join(root, appID), admitted.Hash())
	if format == "json" {
		env := AppEnvelope{
			State: "review_ready", Miniapp: appID,
			SpecVersion: specMajor(parsed.App.AppVersion), SpecDigest: admitted.Hash(),
			Validation: "passed", Test: testStatus, Deployment: "not_started",
			NextAction: NextRequestApproval,
		}
		_ = renderEnvelope(out, env)
		return &silentExit{Code: AppExitOK}
	}
	approve.RenderCard(out, parsed, approve.CardStatus{
		Validation: "passed", Test: testStatus, Deployment: "not_started", Digest: admitted.Hash(),
	})
	return &silentExit{Code: AppExitOK}
}

// failReview maps workspace/admission failures to contract errors.
func failReview(out io.Writer, format, appID string, err error) error {
	var se *appSpecError
	if errors.As(err, &se) {
		return failApp(out, format, appID, AppErrValidation, se.Error(), NextFixSpec, AppExitError)
	}
	var oe *appOwnerError
	if errors.As(err, &oe) {
		return failApp(out, format, appID, AppErrUnauthorized, oe.Error(), NextFixUsage, AppExitError)
	}
	return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
}

func appApprove(_ appVerb, args []string, out io.Writer) error {
	var appID, owner, root, operation, target, release string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&owner, "owner", "", "tenant anchor (deploy only)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&operation, "operation", "", "operation to authorize (deploy, stop, rollback)")
		fs.StringVar(&target, "target", "", "deployment target (local, sprite)")
		fs.StringVar(&release, "release", "", "release id (rollback only)")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || operation == "" || target == "" {
		return failApp(out, format, appID, AppErrUsage,
			"verb approve: --app-id, --operation, and --target are required",
			NextFixUsage, AppExitUsage)
	}
	switch operation {
	case "deploy", "stop", "rollback":
	default:
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb approve: unknown operation %q (deploy|stop|rollback)", operation),
			NextFixUsage, AppExitUsage)
	}
	switch target {
	case "local", "sprite":
	case "machine":
		return failApp(out, format, appID, AppErrUsage,
			"verb approve: target machine not implemented in POC",
			NextInspectStatus, AppExitUsage)
	default:
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb approve: unknown target %q (local|sprite)", target),
			NextFixUsage, AppExitUsage)
	}
	workspace := filepath.Join(root, appID)
	// Owner authority first: no display, no ceremony, no record when
	// the invoking user cannot be established as workspace owner.
	if err := approve.CheckOwner(workspace); err != nil {
		return failApp(out, format, appID, AppErrUnauthorized, err.Error(), NextInspectStatus, AppExitError)
	}
	binding, admitted, err := approveBinding(root, appID, owner, target, operation, release)
	if err != nil {
		var be *bindError
		if errors.As(err, &be) {
			return failApp(out, format, appID, be.code, be.msg, be.next, be.exit)
		}
		return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
	}
	transcript := out
	if format == "json" {
		transcript = os.Stderr
	}
	rec, err := approve.Ceremony(transcript, newApproveStdin(), approveTerminal(), binding)
	if err != nil {
		msg := err.Error()
		msg = strings.TrimPrefix(msg, "approve: ")
		return failApp(out, format, appID, AppErrUnauthorized, "approval refused: "+msg, NextInspectStatus, AppExitError)
	}
	path, err := approve.WriteFile(workspace, rec)
	if err != nil {
		return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
	}
	_ = path
	next := NextRunDeploy
	if operation == "stop" {
		next = NextRunStop
	} else if operation == "rollback" {
		next = NextRunRollback
	}
	env := AppEnvelope{
		State: "approved", Miniapp: appID,
		SpecVersion: admitted.Major, SpecDigest: admitted.Digest,
		Validation: "passed", Test: "not_run", Deployment: "not_started",
		RequiresHuman: false, NextAction: next,
	}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
	}
	return &silentExit{Code: AppExitOK}
}

// admittedRef carries the identity the envelope reports. Deploy binds
// the live workspace spec; stop and rollback bind the deployed release
// from receipts (robust to workspace drift by design).
type admittedRef struct {
	Digest string
	Major  int
}

// approveBinding assembles the ceremony binding per operation. Deploy
// admits the workspace spec and builds the transfer bundle; stop and
// rollback bind receipt digests and take no --owner or workspace spec.
func approveBinding(root, appID, owner, target, operation, release string) (approve.Binding, admittedRef, error) {
	var zero approve.Binding
	workspace := filepath.Join(root, appID)
	switch operation {
	case "deploy":
		if owner == "" {
			return zero, admittedRef{}, bindErr(AppErrUsage, "verb approve: deploy requires --owner", NextFixUsage, AppExitUsage)
		}
		if release != "" {
			return zero, admittedRef{}, bindErr(AppErrUsage, "verb approve: --release applies to rollback only", NextFixUsage, AppExitUsage)
		}
		admitted, parsed, err := admittedSpec(root, appID, owner)
		if err != nil {
			var se *appSpecError
			if errors.As(err, &se) {
				return zero, admittedRef{}, bindErr(AppErrValidation, se.Error(), NextFixSpec, AppExitError)
			}
			var oe *appOwnerError
			if errors.As(err, &oe) {
				return zero, admittedRef{}, bindErr(AppErrUnauthorized, oe.Error(), NextFixUsage, AppExitError)
			}
			return zero, admittedRef{}, bindErr(AppErrIO, err.Error(), NextInspectStatus, AppExitError)
		}
		bundle, err := deploy.Build(workspace)
		if err != nil {
			return zero, admittedRef{}, bindErr(AppErrIO, err.Error(), NextInspectStatus, AppExitError)
		}
		live, err := approve.LiveBinding(parsed, target, operation, bundle.Digest)
		if err != nil {
			return zero, admittedRef{}, bindErr(AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
		}
		return live, admittedRef{Digest: admitted.Hash(), Major: specMajor(parsed.App.AppVersion)}, nil
	case "stop":
		if owner != "" || release != "" {
			return zero, admittedRef{}, bindErr(AppErrUsage, "verb approve: stop takes neither --owner nor --release (it binds the deployed release)", NextFixUsage, AppExitUsage)
		}
		dep, err := deploy.LatestDeploy(workspace, target)
		if err != nil {
			return zero, admittedRef{}, bindErr(AppErrConflict, err.Error(), NextInspectStatus, AppExitError)
		}
		live := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: target,
			Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
		return live, admittedRef{Digest: dep.SpecDigest}, nil
	case "rollback":
		if owner != "" {
			return zero, admittedRef{}, bindErr(AppErrUsage, "verb approve: rollback takes no --owner (it binds the receipt release)", NextFixUsage, AppExitUsage)
		}
		if release == "" {
			return zero, admittedRef{}, bindErr(AppErrUsage, "verb approve: rollback requires --release", NextFixUsage, AppExitUsage)
		}
		want, err := deploy.FindRelease(workspace, release)
		if err != nil {
			return zero, admittedRef{}, bindErr(AppErrConflict, err.Error(), NextInspectStatus, AppExitError)
		}
		live := approve.Binding{AppID: want.AppID, SpecDigest: want.SpecDigest, Target: target,
			Operation: "rollback", Permissions: want.Permissions, BundleDigest: want.BundleDigest}
		return live, admittedRef{Digest: want.SpecDigest}, nil
	default:
		return zero, admittedRef{}, bindErr(AppErrUsage, "unknown operation", NextFixUsage, AppExitUsage)
	}
}

type bindError struct {
	code, msg, next string
	exit            int
}

func (e *bindError) Error() string { return e.msg }

func bindErr(code, msg, next string, exit int) *bindError {
	return &bindError{code: code, msg: msg, next: next, exit: exit}
}
