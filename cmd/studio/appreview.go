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
	"time"

	"golang.org/x/term"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/testrun"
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
	// H1: Go admission runs when the workspace carries a
	// miniapp.json manifest, and validate RECORDS the admitted
	// snapshot (review/approve recompute + compare — post-validate
	// mutation invalidates). Go code WITHOUT a manifest never
	// validates silently; spec-only workspaces keep the behavior
	// above.
	appDir := filepath.Join(root, appID)
	var admission, admissionDigest, testDigest string
	raw, present, err := admit.ReadManifestFile(appDir)
	if err != nil {
		return failReview(out, format, appID, err)
	}
	if present {
		findings, err := admit.CheckEx(raw, appDir, goCheckOptions(root, appID, owner, "", false))
		if err != nil {
			return failReview(out, format, appID, err)
		}
		if len(findings) > 0 {
			msgs := admissionFindings(findings)
			return failReview(out, format, appID,
				fmt.Errorf("admission rejected (%d findings): %s", len(findings), strings.Join(msgs, "; ")))
		}
		closure, err := admit.Digest(appDir, "")
		if err != nil {
			return failReview(out, format, appID, err)
		}
		if err := admit.WriteValidation(appDir, appID, closure, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return failReview(out, format, appID, err)
		}
		admission, admissionDigest, testDigest = "passed", closure.BuildDigest, closure.TestDigest
	} else if admit.HasGoFiles(appDir) {
		return failReview(out, format, appID,
			fmt.Errorf("admit: Go sources present without miniapp.json (declare the manifest or remove the code)"))
	} else {
		admission = "no_manifest"
	}
	env := AppEnvelope{
		State: "valid", Miniapp: appID,
		SpecVersion: specMajorMust(admitted), SpecDigest: admitted.Hash(),
		Validation: "passed", Admission: admission,
		AdmissionDigest: admissionDigest, TestDigest: testDigest,
		Test: "not_run", Deployment: "not_started",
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
	// H1: Go workspaces recompute the live closure and compare it
	// to the recorded validation — review never blesses drifted
	// source.
	if err := reverifyGoSnapshot(filepath.Join(root, appID)); err != nil {
		return failReview(out, format, appID, err)
	}
	// M12: review runs admission and flags invalid declarations
	// in-card (display, not refusal — refusal is validate's and
	// approve's job).
	admission, admissionDigest, testDigest, admFindings := reviewAdmission(root, appID, owner)
	testStatus := loadTestStatus(filepath.Join(root, appID), admitted.Hash())
	if format == "json" {
		env := AppEnvelope{
			State: "review_ready", Miniapp: appID,
			SpecVersion: specMajor(parsed.App.AppVersion), SpecDigest: admitted.Hash(),
			Validation: "passed", Admission: admission,
			AdmissionDigest: admissionDigest, TestDigest: testDigest,
			AdmissionFindings: admFindings,
			Test:              testStatus, Deployment: "not_started",
			NextAction: NextRequestApproval,
		}
		_ = renderEnvelope(out, env)
		return &silentExit{Code: AppExitOK}
	}
	approve.RenderCard(out, parsed, approve.CardStatus{
		Validation: "passed", Test: testStatus, Deployment: "not_started", Digest: admitted.Hash(),
	})
	// WU-DRY: workspaces carrying a Go manifest get the manifest
	// review section (workflows, dependencies, implied approvals);
	// spec-only workspaces keep the card above unchanged.
	if raw, err := os.ReadFile(filepath.Join(root, appID, "miniapp.json")); err == nil {
		sum, err := admit.Summarize(raw, parsed, filepath.Join(root, appID))
		if err != nil {
			return failReview(out, format, appID, err)
		}
		fmt.Fprintln(out, "")
		admit.RenderSummary(out, sum)
		fmt.Fprintln(out, "")
		if admission == "passed" {
			fmt.Fprintln(out, "Admission: passed")
		} else {
			fmt.Fprintf(out, "Admission: rejected (%d findings)\n", len(admFindings))
			for _, line := range admFindings {
				fmt.Fprintf(out, "  - %s\n", line)
			}
		}
	}
	return &silentExit{Code: AppExitOK}
}

// reviewAdmission runs CheckEx for review display: the verdict,
// recorded digests when a validation exists, and finding lines.
// A Check error degrades to a single rejected line (loudly — the
// card never shows passed when admission could not run).
func reviewAdmission(root, appID, owner string) (admission, admissionDigest, testDigest string, findings []string) {
	appDir := filepath.Join(root, appID)
	raw, present, err := admit.ReadManifestFile(appDir)
	if err != nil || !present {
		if err == nil && !present && !admit.HasGoFiles(appDir) {
			return "no_manifest", "", "", nil
		}
		if err != nil {
			return "rejected", "", "", []string{err.Error()}
		}
		return "rejected", "", "", []string{"admit: Go sources present without miniapp.json"}
	}
	if rec, err := admit.ReadValidation(appDir); err == nil {
		admissionDigest, testDigest = rec.BuildDigest, rec.TestDigest
	}
	fs, err := admit.CheckEx(raw, appDir, goCheckOptions(root, appID, owner, "", false))
	if err != nil {
		return "rejected", admissionDigest, testDigest, []string{err.Error()}
	}
	if len(fs) > 0 {
		return "rejected", admissionDigest, testDigest, admissionFindings(fs)
	}
	return "passed", admissionDigest, testDigest, nil
}

// reverifyGoSnapshot recomputes a Go workspace's live closure and
// compares it to the recorded validation — but only once a record
// exists. Review authorizes nothing, so unvalidated workspaces still
// render (with in-card admission flagging); once validate has run,
// drifted source refuses instead of rendering a stale clean card. Go
// sources without a manifest always refuse (H1 owner decision).
func reverifyGoSnapshot(appDir string) error {
	_, present, err := admit.ReadManifestFile(appDir)
	if err != nil {
		return err
	}
	if !present {
		if admit.HasGoFiles(appDir) {
			return fmt.Errorf("admit: Go sources present without miniapp.json (declare the manifest or remove the code)")
		}
		return nil
	}
	if !admit.ValidationExists(appDir) {
		return nil
	}
	rec, err := admit.ReadValidation(appDir)
	if err != nil {
		return err
	}
	live, err := admit.Digest(appDir, rec.Config.Tags)
	if err != nil {
		return err
	}
	return rec.Matches(live)
}

// loadCrashEvidence adapts the Studio runner's crash report (evidence
// dir ONLY — never the workspace) into the verifier's projection.
// Absent or unreadable evidence maps to nil: the gate reports
// missing for Class D workflows (fail closed, with the re-run fix).
func loadCrashEvidence(root, appID string) *admit.CrashEvidence {
	rep, err := testrun.ReadCrashReport(root, appID)
	if err != nil {
		return nil
	}
	ev := &admit.CrashEvidence{
		BuildDigest: rep.BuildDigest, TestDigest: rep.TestDigest,
		Toolchain: rep.Toolchain, Goflags: rep.Goflags, Tags: rep.Tags,
		Command: rep.TestCommand, Grade: rep.Grade, Verdict: rep.Verdict(),
		Files: rep.CrashFiles, FromWorkspace: false,
	}
	for _, c := range rep.Checks {
		ev.Checks = append(ev.Checks, admit.CrashCheck{
			Workflow: c.Workflow, Class: c.Class, Status: string(c.Status),
		})
	}
	return ev
}

// goCheckOptions builds the CheckEx options for one app: identity
// binding plus the runner's crash evidence, with crash proof
// required and the grade gate per verb (approve enforces, validate
// and review iterate).
func goCheckOptions(root, appID, owner, tags string, enforceGrade bool) admit.CheckOptions {
	return admit.CheckOptions{
		AppID: appID, Owner: owner, Tags: tags,
		Crash:        loadCrashEvidence(root, appID),
		RequireCrash: true, EnforceGrade: enforceGrade,
	}
}

// admissionFindings renders CheckEx findings as card/envelope lines.
func admissionFindings(findings []admit.Finding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.String())
	}
	return out
}

// reverifyGoBinding is the H1 approval gate: identity binding, full
// admission with crash proof AND grade enforcement (security-grade
// only), and live-vs-recorded digest match. Empty digests for
// spec-only workspaces, live digests for Go ones.
func reverifyGoBinding(root, appID, owner string) (admission, test string, err error) {
	appDir := filepath.Join(root, appID)
	raw, present, err := admit.ReadManifestFile(appDir)
	if err != nil {
		return "", "", err
	}
	if !present {
		if admit.HasGoFiles(appDir) {
			return "", "", fmt.Errorf("admit: Go sources present without miniapp.json (declare the manifest or remove the code)")
		}
		return "", "", nil
	}
	rec, err := admit.ReadValidation(appDir)
	if err != nil {
		return "", "", err
	}
	findings, err := admit.CheckEx(raw, appDir, goCheckOptions(root, appID, owner, rec.Config.Tags, true))
	if err != nil {
		return "", "", err
	}
	if len(findings) > 0 {
		return "", "", fmt.Errorf("admission rejected (%d findings, first: %s)", len(findings), findings[0])
	}
	live, err := admit.Digest(appDir, rec.Config.Tags)
	if err != nil {
		return "", "", err
	}
	if err := rec.Matches(live); err != nil {
		return "", "", err
	}
	return live.BuildDigest, live.TestDigest, nil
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
	// M12: the approve envelope carries admission like the others.
	admission := "no_manifest"
	if binding.AdmissionDigest != "" {
		admission = "passed"
	}
	env := AppEnvelope{
		State: "approved", Miniapp: appID,
		SpecVersion: admitted.Major, SpecDigest: admitted.Digest,
		Validation: "passed", Admission: admission,
		AdmissionDigest: binding.AdmissionDigest, TestDigest: binding.TestDigest,
		Test: "not_run", Deployment: "not_started",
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
		// H1: Go workspaces re-verify the live snapshot BEFORE the
		// bundle builds, and the approval binds the closure digests.
		admissionDigest, testDigest, err := reverifyGoBinding(root, appID, owner)
		if err != nil {
			return zero, admittedRef{}, bindErr(AppErrValidation, err.Error(), NextFixSpec, AppExitError)
		}
		bundle, err := deploy.Build(workspace)
		if err != nil {
			return zero, admittedRef{}, bindErr(AppErrIO, err.Error(), NextInspectStatus, AppExitError)
		}
		live, err := approve.LiveBindingGo(parsed, target, operation, bundle.Digest, admissionDigest, testDigest)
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
