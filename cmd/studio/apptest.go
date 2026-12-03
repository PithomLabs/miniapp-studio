// Live `studio app` verb: test (S6). Runs the fixture-backed dry-run
// suite, persists the labeled report, and points at review or repair.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/PithomLabs/miniapp-studio/admit"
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
	// M14: workspaces declaring Class D crash tests also run them
	// here — this verb is the Studio runner's own report writer,
	// the ONLY producer of qualifying crash evidence (local-dev
	// grade: dev iteration, never the H1 gate).
	testVerdict := rep.Verdict()
	var crashRep *testrun.Report
	if declaresCrashTests(workspace) {
		crep, err := testrun.RunCrashTests(workspace)
		if err != nil {
			return failApp(out, format, appID, AppErrIO, fmt.Sprintf("verb test: crash tests: %v", err), NextFixSpec, AppExitError)
		}
		if err := testrun.WriteCrashReport(root, appID, crep); err != nil {
			return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
		}
		crashRep = &crep
		testVerdict = combineVerdicts(testVerdict, crep.Verdict())
	}
	// Exit code reports runner health; the verdict string reports the
	// suite outcome. Failed suites exit nonzero; inconclusive suites
	// complete honestly (verdict says so; the card shows it) and let
	// the human reviewer decide.
	next := NextRequestReview
	code := AppExitOK
	if testVerdict == "failed" {
		next = NextFixSpec
		code = AppExitError
	}
	if format == "json" {
		env := AppEnvelope{
			State: "tested", Miniapp: appID,
			SpecVersion: specMajorMust(admitted), SpecDigest: admitted.Hash(),
			Validation: "passed", Test: testVerdict, Deployment: "not_started",
			NextAction: next,
		}
		_ = renderEnvelope(out, env)
	} else {
		testrun.RenderText(out, rep)
		if crashRep != nil {
			fmt.Fprintln(out, "")
			testrun.RenderText(out, *crashRep)
		}
	}
	return &silentExit{Code: code}
}

// declaresCrashTests reports whether the workspace manifest declares
// Class D crash tests. Absent or undecodable manifests mean no crash
// scope (validate judges manifest validity, not test).
func declaresCrashTests(workspace string) bool {
	raw, present, err := admit.ReadManifestFile(workspace)
	if err != nil || !present {
		return false
	}
	m, err := admit.DecodeManifest(raw)
	if err != nil {
		return false
	}
	for _, w := range m.Workflows {
		if w.Class == "D" && len(w.CrashTests) > 0 {
			return true
		}
	}
	return false
}

// combineVerdicts folds two suite verdicts (worst wins): failed >
// inconclusive > passed_with_gaps > passed.
func combineVerdicts(a, b string) string {
	rank := map[string]int{"failed": 0, "inconclusive": 1, "passed_with_gaps": 2, "passed": 3}
	ra, oka := rank[a]
	rb, okb := rank[b]
	if !oka || !okb {
		return "inconclusive"
	}
	if ra < rb {
		return a
	}
	return b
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
