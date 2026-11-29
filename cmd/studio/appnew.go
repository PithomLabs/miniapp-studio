// Live `studio app` verbs: init (scaffold) and new (wizard generation).
// Later phases fill the remaining verbs; the stub table in app.go tracks
// which phase owns each surface.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PithomLabs/miniapp-studio/generate"
	"github.com/PithomLabs/miniapp-studio/models"
	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

// Additive contract codes (S1 permits additions, never changes).
const (
	AppErrNeedsInput = "needs_input"
	AppErrCanceled   = "canceled"
)

// Additive next-action hints.
const (
	NextClarifyIntent  = "clarify_intent"
	NextDescribeIntent = "describe_intent"
)

// newWizardAgent builds the builder-lane agent for `app new`. Live runs
// use the local OpenCode agent (owner-gated); tests substitute fakes.
var newWizardAgent = func(stateDir string) (generate.Agent, error) {
	return wizard.NewLocalAgent(stateDir)
}

// newWizardStdin supplies interactive input; tests substitute buffers.
var newWizardStdin = func() io.Reader { return os.Stdin }

func appInit(_ appVerb, args []string, out io.Writer) error {
	var appID, root string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&appID, "app-id", "", "miniapp id (workspace name)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
	})
	if err != nil {
		return err
	}
	_ = fs
	if appID == "" {
		return failApp(out, format, "", AppErrUsage, "verb init: --app-id is required", NextFixUsage, AppExitUsage)
	}
	dir, err := wizard.Scaffold(root, appID)
	if err != nil {
		return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
	}
	env := AppEnvelope{State: "initialized", Miniapp: appID, NextAction: NextDescribeIntent}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
		fmt.Fprintf(out, "workspace: %s\n", dir)
	}
	return &silentExit{Code: AppExitOK}
}

func appNew(_ appVerb, args []string, out io.Writer) error {
	var interactive bool
	var intent, intentFile, appID, owner, model, root, dotenvPath string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.BoolVar(&interactive, "interactive", false, "conversational wizard (reads stdin)")
		fs.StringVar(&intent, "intent", "", "plain-English intent (headless)")
		fs.StringVar(&intentFile, "intent-file", "", "read intent from file (headless)")
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&owner, "owner", "", "tenant anchor")
		fs.StringVar(&model, "model", "", "model id (default: STUDIO_DEFAULT_MODEL or openrouter/free)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&dotenvPath, "dotenv", "", "dotenv file with config values")
	})
	if err != nil {
		return err
	}
	_ = fs
	sources := 0
	if interactive {
		sources++
	}
	if intent != "" {
		sources++
	}
	if intentFile != "" {
		sources++
	}
	if sources != 1 {
		return failApp(out, format, appID, AppErrUsage,
			"verb new: exactly one of --interactive, --intent, --intent-file",
			NextFixUsage, AppExitUsage)
	}
	if appID == "" || owner == "" {
		return failApp(out, format, appID, AppErrUsage,
			"verb new: --app-id and --owner are required",
			NextFixUsage, AppExitUsage)
	}
	dotenv, err := loadDotenvOpt(dotenvPath)
	if err != nil {
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb new: %v", err), NextFixUsage, AppExitUsage)
	}
	model, err = models.Resolve(model, dotenv)
	if err != nil {
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb new: %v", err), NextFixUsage, AppExitUsage)
	}
	// LLM verbs require LLM credentials: materialize for the agent
	// child (env inheritance) or fail with remediation. Non-LLM
	// verbs never take this path.
	if err := secrets.MaterializeForChildren(secrets.StudioRegistry(), dotenv, "OPENROUTER_API_KEY"); err != nil {
		return failApp(out, format, appID, AppErrUnauthorized,
			fmt.Sprintf("verb new: %v (set OPENROUTER_API_KEY, *_FILE, or --dotenv)", err),
			NextFixUsage, AppExitError)
	}
	text := intent
	if intentFile != "" {
		raw, err := readBoundedFile(intentFile, generate.MaxIntentBytes+1)
		if err != nil {
			return failApp(out, format, appID, AppErrIO, fmt.Sprintf("verb new: %v", err), NextFixUsage, AppExitUsage)
		}
		if len(raw) > generate.MaxIntentBytes {
			return failApp(out, format, appID, AppErrValidation, "verb new: intent file exceeds size bound", NextFixUsage, AppExitUsage)
		}
		text = string(raw)
	}
	ag, err := newWizardAgent(filepath.Join(root, ".wizard-state"))
	if err != nil {
		return failApp(out, format, appID, AppErrInternal, fmt.Sprintf("verb new: %v", err), NextInspectStatus, AppExitError)
	}
	var stdin io.Reader = strings.NewReader("")
	if interactive {
		stdin = newWizardStdin()
	}
	// JSON mode keeps stdout a pure envelope: the conversation goes
	// to stderr. Text mode shares the stream.
	transcript := out
	if format == "json" {
		transcript = os.Stderr
	}
	res, err := wizard.Run(context.Background(), stdin, transcript, wizard.Config{
		Agent: ag, Interactive: interactive,
		Intent: text, AppID: appID, Owner: owner, Model: model,
		WorkRoot: root, BuildID: appID + "-gen",
	})
	if err != nil {
		return failNew(out, format, appID, err)
	}
	env := AppEnvelope{
		State: "draft_ready", Miniapp: appID,
		SpecVersion: specMajor(res.Spec.App.AppVersion), SpecDigest: res.Digest,
		Validation: "not_run", Test: "not_run", Deployment: "not_started",
		NextAction: NextRunValidate,
	}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
	}
	return &silentExit{Code: AppExitOK}
}

// failNew maps wizard/generator failures to contract errors. No success
// is reported until generation, validation, and persistence all pass.
func failNew(out io.Writer, format, appID string, err error) error {
	var ni *wizard.NeedsInputError
	if errors.As(err, &ni) {
		return failApp(out, format, appID, AppErrNeedsInput,
			"intent needs clarification: "+ni.Question, NextClarifyIntent, AppExitError)
	}
	var ge *generate.GenerateError
	if errors.As(err, &ge) {
		switch ge.Code {
		case generate.ErrInvalidSpec:
			return failApp(out, format, appID, AppErrValidation, ge.Message, NextInspectStatus, AppExitError)
		case generate.ErrCanceled:
			return failApp(out, format, appID, AppErrCanceled, ge.Message, NextInspectStatus, AppExitError)
		case generate.ErrAmbiguous:
			return failApp(out, format, appID, AppErrNeedsInput, "intent needs clarification: "+ge.Question, NextClarifyIntent, AppExitError)
		default:
			return failApp(out, format, appID, AppErrInternal, ge.Message, NextInspectStatus, AppExitError)
		}
	}
	return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
}

// specMajor extracts the major version for the envelope's spec_version
// (exact identity travels in spec_digest). Unparseable → 0.
func specMajor(appVersion string) int {
	major, _, _ := strings.Cut(appVersion, ".")
	n, err := strconv.Atoi(major)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func readBoundedFile(path string, max int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, int64(max)))
}
