// Command studio app: the canonical miniapp lifecycle interface.
//
//	studio app <init|new|generate|validate|test|review|approve|deploy-request|status|runs|logs|stop|rollback> [flags]
//
// Every verb accepts --format text|json (default text). Agents use
// --format json and key off state/next_action (see appcontract.go).
//
// Verb notes:
//   - `deploy-request` (not `deploy`) because the agent-facing command
//     executes only through the trusted broker after owner
//     authorization (D4).
//   - All 15 verbs are live (14 as of S8 plus additive preflight);
//     the S1 stub table is retired.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

const appUsageText = `usage: studio app <init|new|generate|validate|test|review|approve|deploy-request|status|runs|logs|stop|rollback|run-release> [flags]

lifecycle (each verb: --format text|json):
  preflight       verify declared dependencies before generation
  init            scaffold a new miniapp workspace
  new             declare a miniapp from intent (wizard)
  generate        intent-to-spec generation (headless)
  validate        deterministic admission
  test            dry-run and test evidence
  review          human-readable review card
  approve         request/confirm owner authorization
  deploy-request  deploy via the trusted broker
  status          lifecycle state and evidence summary
  runs            execution history
  logs            execution output [--run]
  stop            halt a running miniapp (kill switch)
  rollback        re-point to a prior release [--release]
  run-release     execute a deployed release (service entrypoint)`

type appVerb struct {
	name string
	run  func(v appVerb, args []string, out io.Writer) error
}

var appVerbs = []appVerb{
	{"preflight", appPreflight},
	{"init", appInit},
	{"new", appNew},
	{"generate", appGenerate},
	{"validate", appValidate},
	{"test", appTest},
	{"review", appReview},
	{"approve", appApprove},
	{"deploy-request", appDeployRequest},
	{"status", appStatus},
	{"runs", appRuns},
	{"logs", appLogs},
	{"stop", appStop},
	{"rollback", appRollback},
	{"run-release", appRunRelease},
}

func runApp(args []string) error {
	return runAppTo(args, os.Stdout)
}

func runAppTo(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, appUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	format := appFormat(args)
	for _, v := range appVerbs {
		if args[0] == v.name {
			return v.run(v, args, out)
		}
	}
	return failApp(out, format, "", AppErrUsage,
		fmt.Sprintf("unknown verb %q", args[0]), NextFixUsage, AppExitUsage)
}

// appFormat sniffs --format/--format= before FlagSet parsing so
// usage failures still honor the requested rendering.
func appFormat(args []string) string {
	for i, a := range args {
		if a == "--format" && i+1 < len(args) {
			if args[i+1] == "json" || args[i+1] == "text" {
				return args[i+1]
			}
			return "text"
		}
		if rest, ok := strings.CutPrefix(a, "--format="); ok {
			if rest == "json" || rest == "text" {
				return rest
			}
			return "text"
		}
	}
	return "text"
}

// appFlags builds the shared FlagSet; define adds verb flags before
// parsing. Usage errors render through failApp so agents get
// envelopes, not flag-package prose.
func appFlags(verb string, args []string, out io.Writer, define func(*flag.FlagSet)) (*flag.FlagSet, string, error) {
	fs := flag.NewFlagSet("app "+verb, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "text", "output format: text|json")
	if define != nil {
		define(fs)
	}
	if err := fs.Parse(args); err != nil {
		_ = failApp(out, appFormat(args), "", AppErrUsage,
			fmt.Sprintf("verb %s: %v", verb, err), NextFixUsage, AppExitUsage)
		return nil, "", &silentExit{Code: AppExitUsage}
	}
	if *format != "text" && *format != "json" {
		_ = failApp(out, "text", "", AppErrUsage,
			fmt.Sprintf("verb %s: --format must be text|json", verb),
			NextFixUsage, AppExitUsage)
		return nil, "", &silentExit{Code: AppExitUsage}
	}
	return fs, *format, nil
}

// loadDotenvOpt parses an optional --dotenv file through the registry.
// Empty path yields nil (no dotenv source) without error.
func loadDotenvOpt(path string) (map[string]string, error) {
	if path == "" {
		return nil, nil
	}
	return secrets.LoadDotEnvFile(path, secrets.StudioRegistry())
}
