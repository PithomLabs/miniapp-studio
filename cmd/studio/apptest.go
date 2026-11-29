// Live `studio app` verb: test (S6). Runs the fixture-backed dry-run
// suite, persists the labeled report, and points at review or repair.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/PithomLabs/miniapp-studio/testrun"
)

func appTest(_ appVerb, args []string, out io.Writer) error {
	var appID, owner, root, fixture, workflow string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&owner, "owner", "", "tenant anchor (must match spec owner)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&fixture, "fixture", "", "run one fixture (requires --workflow)")
		fs.StringVar(&workflow, "workflow", "", "run one workflow (requires --fixture)")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" || owner == "" {
		return failApp(out, format, appID, AppErrUsage, "verb test: --app-id and --owner are required", NextFixUsage, AppExitUsage)
	}
	if (fixture == "") != (workflow == "") {
		return failApp(out, format, appID, AppErrUsage, "verb test: --fixture and --workflow go together", NextFixUsage, AppExitUsage)
	}
	admitted, _, err := admittedSpec(root, appID, owner)
	if err != nil {
		return failReview(out, format, appID, err)
	}
	var rep testrun.Report
	if fixture != "" {
		rep, err = testrun.EvaluateSingle(admitted, fixture, workflow)
	} else {
		rep, err = testrun.EvaluateFixtures(admitted)
	}
	if err != nil {
		return failApp(out, format, appID, AppErrUsage, fmt.Sprintf("verb test: %v", err), NextFixUsage, AppExitUsage)
	}
	workspace := filepath.Join(root, appID)
	if err := testrun.WriteReport(workspace, rep); err != nil {
		return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
	}
	// Exit code reports runner health; the verdict string reports the
	// suite outcome. Failed suites exit nonzero; inconclusive suites
	// complete honestly (verdict says so; the card shows it) and let
	// the human reviewer decide.
	next := NextRequestReview
	code := AppExitOK
	if rep.Verdict() == "failed" {
		next = NextFixSpec
		code = AppExitError
	}
	if format == "json" {
		env := AppEnvelope{
			State: "tested", Miniapp: appID,
			SpecVersion: specMajorMust(admitted), SpecDigest: admitted.Hash(),
			Validation: "passed", Test: rep.Verdict(), Deployment: "not_started",
			NextAction: next,
		}
		_ = renderEnvelope(out, env)
	} else {
		testrun.RenderText(out, rep)
	}
	return &silentExit{Code: code}
}

// loadTestStatus reads the persisted suite verdict: not_run when no
// report exists, unreadable report when the file is corrupt,
// stale report when the spec moved on, else the verdict.
// Contract delta (P2-5): "stale (spec changed)" is now "stale
// report"; corrupt reports surface distinctly instead of hiding
// behind not_run.
func loadTestStatus(workspace, digest string) string {
	rep, err := testrun.ReadReport(workspace)
	if err != nil {
		if os.IsNotExist(err) {
			return "not_run"
		}
		return "unreadable report"
	}
	if rep.SpecDigest != digest {
		return "stale report"
	}
	return rep.Verdict()
}
