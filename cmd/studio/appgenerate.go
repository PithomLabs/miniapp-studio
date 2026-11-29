// Live `studio app` verb: generate (S8). Headless intent-to-spec for
// agents managing their own workspaces: the workspace must already
// exist (init first), and no spec may exist yet (delete to regenerate).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/generate"
	"github.com/PithomLabs/miniapp-studio/models"
	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

func appGenerate(_ appVerb, args []string, out io.Writer) error {
	var intent, intentFile, appID, owner, model, root, dotenvPath string
	var delegate bool
	var socketPath, tokenFile string
	fs, format, err := appFlags(args[0], args[1:], out, func(fs *flag.FlagSet) {
		fs.StringVar(&intent, "intent", "", "plain-English intent")
		fs.StringVar(&intentFile, "intent-file", "", "read intent from file")
		fs.StringVar(&appID, "app-id", "", "miniapp id")
		fs.StringVar(&owner, "owner", "", "tenant anchor")
		fs.StringVar(&model, "model", "", "model id (default: STUDIO_DEFAULT_MODEL or openrouter/free)")
		fs.StringVar(&root, "dir", "apps", "workspace parent directory")
		fs.StringVar(&dotenvPath, "dotenv", "", "dotenv file with config values")
		fs.BoolVar(&delegate, "delegate", false, "generate via the control plane (no local credentials)")
		fs.StringVar(&socketPath, "control-socket", "", "control socket (default "+DefaultControlSocket+")")
		fs.StringVar(&tokenFile, "operator-token-file", "", "delegation token file (default ~/.config/miniapp-studio/operator-token.txt)")
	})
	if err != nil {
		return err
	}
	_ = fs
	if (intent == "") == (intentFile == "") {
		return failApp(out, format, appID, AppErrUsage,
			"verb generate: exactly one of --intent, --intent-file",
			NextFixUsage, AppExitUsage)
	}
	if appID == "" || owner == "" {
		return failApp(out, format, appID, AppErrUsage,
			"verb generate: --app-id and --owner are required",
			NextFixUsage, AppExitUsage)
	}
	dotenv, err := loadDotenvOpt(dotenvPath)
	if err != nil {
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb generate: %v", err), NextFixUsage, AppExitUsage)
	}
	model, err = models.Resolve(model, dotenv)
	if err != nil {
		return failApp(out, format, appID, AppErrUsage,
			fmt.Sprintf("verb generate: %v", err), NextFixUsage, AppExitUsage)
	}
	// Delegated mode bypasses local credential materialization entirely:
	// the key never enters this process. Direct mode keeps the legacy
	// owner-explicit path (documented residual, never the agent default).
	if !delegate {
		if err := secrets.MaterializeForChildren(secrets.StudioRegistry(), dotenv, "OPENROUTER_API_KEY"); err != nil {
			return failApp(out, format, appID, AppErrUnauthorized,
				fmt.Sprintf("verb generate: %v (set OPENROUTER_API_KEY, *_FILE, or --dotenv)", err),
				NextFixUsage, AppExitError)
		}
	}
	if err := wizard.CheckAppID(appID); err != nil {
		return failApp(out, format, appID, AppErrUsage, err.Error(), NextFixUsage, AppExitUsage)
	}
	workspace := filepath.Join(root, appID)
	if _, err := os.Lstat(filepath.Join(workspace, "intent.md")); err != nil {
		return failApp(out, format, appID, AppErrConflict,
			"verb generate: workspace missing (run init first)", NextDescribeIntent, AppExitError)
	}
	specPath := filepath.Join(workspace, "miniappspec.json")
	if _, err := os.Lstat(specPath); err == nil {
		return failApp(out, format, appID, AppErrConflict,
			"verb generate: spec exists (delete it explicitly to regenerate)", NextRunValidate, AppExitError)
	}
	text := intent
	if intentFile != "" {
		raw, err := readBoundedFile(intentFile, generate.MaxIntentBytes+1)
		if err != nil {
			return failApp(out, format, appID, AppErrIO, fmt.Sprintf("verb generate: %v", err), NextFixUsage, AppExitUsage)
		}
		if len(raw) > generate.MaxIntentBytes {
			return failApp(out, format, appID, AppErrValidation, "verb generate: intent file exceeds size bound", NextFixUsage, AppExitUsage)
		}
		text = string(raw)
	}
	if delegate {
		return appGenerateDelegated(out, format, appID, owner, model, text, specPath, socketPath, tokenFile)
	}
	ag, err := newWizardAgent(filepath.Join(root, ".wizard-state"))
	if err != nil {
		return failApp(out, format, appID, AppErrInternal, fmt.Sprintf("verb generate: %v", err), NextInspectStatus, AppExitError)
	}
	res, err := generate.Generate(context.Background(), ag, generate.Request{
		Intent: text, AppID: appID, Owner: owner, Model: model,
		BuildID: appID + "-gen", WorkDir: root,
	})
	if err != nil {
		return failGenerate(out, format, appID, err)
	}
	raw, err := json.MarshalIndent(res.Spec, "", "  ")
	if err != nil {
		return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
	}
	if err := os.WriteFile(specPath, append(raw, '\n'), 0o600); err != nil {
		return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
	}
	env := AppEnvelope{
		State: "generated", Miniapp: appID,
		SpecVersion: specMajor(res.Spec.App.AppVersion), SpecDigest: res.Digest,
		Validation: "passed", Test: "not_run", Deployment: "not_started",
		NextAction: NextRunValidate,
	}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
	}
	return &silentExit{Code: AppExitOK}
}

func failGenerate(out io.Writer, format, appID string, err error) error {
	var ge *generate.GenerateError
	if errors.As(err, &ge) {
		e := ge
		switch e.Code {
		case generate.ErrAmbiguous:
			return failApp(out, format, appID, AppErrNeedsInput,
				"intent needs clarification: "+e.Question, NextClarifyIntent, AppExitError)
		case generate.ErrInvalidSpec:
			return failApp(out, format, appID, AppErrValidation, e.Message, NextInspectStatus, AppExitError)
		case generate.ErrCanceled:
			return failApp(out, format, appID, AppErrCanceled, e.Message, NextInspectStatus, AppExitError)
		default:
			return failApp(out, format, appID, AppErrInternal, e.Message, NextInspectStatus, AppExitError)
		}
	}
	if strings.HasPrefix(err.Error(), "wizard:") {
		return failApp(out, format, appID, AppErrUsage, err.Error(), NextFixUsage, AppExitUsage)
	}
	return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
}
