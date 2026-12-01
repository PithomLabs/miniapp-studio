// Delegated CLI operations: the agent-invoked CLI talks to the trusted
// control socket instead of touching privileged credentials. The only
// agent-side secret-adjacent artifact is the operator token file
// (scoped, revocable, audited) — raw keys never enter this process.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/control"
	"github.com/PithomLabs/miniapp-studio/secrets"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// DefaultControlSocket is the conventional control-socket path. Override
// with --control-socket (tests, alternate installs).
const DefaultControlSocket = "/run/miniapp-studio/control.sock"

// DefaultOperatorTokenFile locates the delegation credential under the
// invoking user's config dir. Override with --operator-token-file.
func DefaultOperatorTokenFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "miniapp-studio", "operator-token.txt")
}

// readOperatorToken loads the delegation credential through the audited
// secure reader (0600 regular file, no symlinks). The value travels
// only inside the local socket request body — never argv, env, or logs.
func readOperatorToken(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("delegation requires --operator-token-file")
	}
	raw, _, err := secrets.ReadSecureFile(path, 4096)
	if err != nil {
		return "", fmt.Errorf("delegation: read token file: %w", err)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", fmt.Errorf("delegation: token file %q is empty", path)
	}
	return token, nil
}

// dialControl builds the socket client for delegated verbs.
func dialControl(socketPath string) control.Client {
	if socketPath == "" {
		socketPath = DefaultControlSocket
	}
	return control.Client{SocketPath: socketPath}
}

// dialDispatchControl builds the socket client for generation
// dispatch: same socket, but the long shared DispatchTimeout —
// dispatches run for minutes while every other op keeps ioTimeout.
func dialDispatchControl(socketPath string) control.Client {
	c := dialControl(socketPath)
	c.Timeout = control.DispatchTimeout
	return c
}

// dispatchAppErr maps a dispatch failure's subsystem stage to the
// envelope code. Unknown and codeless failures keep internal.
func dispatchAppErr(err error) string {
	switch control.CallCode(err) {
	case control.StageLaunch:
		return AppErrAgentLaunch
	case control.StageRuntime:
		return AppErrAgentRuntime
	case control.StageExecute:
		return AppErrAgentExecute
	case control.StageCollect:
		return AppErrArtifactColl
	case control.CodeBudgetExhausted:
		return AppErrBudget
	case control.CodeValidation:
		return AppErrValidation
	default:
		return AppErrInternal
	}
}

// dispatchNext maps a dispatch failure's stage to its next action.
func dispatchNext(err error) string {
	switch control.CallCode(err) {
	case control.StageLaunch:
		return NextInspectLaunch
	case control.StageRuntime:
		return NextInspectRuntime
	case control.StageExecute:
		return NextInspectExecution
	case control.StageCollect:
		return NextInspectArtifact
	default:
		return NextInspectStatus
	}
}

// appGenerateDelegated runs generation on the control plane and writes
// the validated spec locally. No local agent, no local credentials.
func appGenerateDelegated(out io.Writer, format, appID, owner, model, text, specPath, socketPath, tokenFile string) error {
	if tokenFile == "" {
		tokenFile = DefaultOperatorTokenFile()
	}
	token, err := readOperatorToken(tokenFile)
	if err != nil {
		return failApp(out, format, appID, AppErrUnauthorized, fmt.Sprintf("verb generate: %v", err), NextFixUsage, AppExitError)
	}
	var res control.DispatchResult
	client := dialDispatchControl(socketPath)
	if err := client.Call(control.OpGenerateDispatch, token, control.GenerateDispatchPayload{
		AppID: appID, Intent: text, Model: model, Owner: owner,
	}, &res); err != nil {
		return failApp(out, format, appID, dispatchAppErr(err),
			fmt.Sprintf("verb generate: dispatch failed: %v", err), dispatchNext(err), AppExitError)
	}
	parsed, errs := spec.Validate(res.Spec)
	if len(errs) != 0 {
		return failApp(out, format, appID, AppErrValidation,
			fmt.Sprintf("verb generate: dispatched spec invalid: %v", errs[0]), NextInspectStatus, AppExitError)
	}
	raw, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return failApp(out, format, appID, AppErrInternal, err.Error(), NextInspectStatus, AppExitError)
	}
	if err := os.WriteFile(specPath, append(raw, '\n'), 0o600); err != nil {
		return failApp(out, format, appID, AppErrIO, err.Error(), NextInspectStatus, AppExitError)
	}
	env := AppEnvelope{
		State: "generated", Miniapp: appID,
		SpecVersion: specMajor(parsed.App.AppVersion), SpecDigest: res.Digest,
		Validation: "passed", Test: "not_run", Deployment: "not_started",
		Attempts: res.Attempts, Repaired: res.Repaired,
		NextAction: NextRunValidate,
	}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
	}
	return &silentExit{Code: AppExitOK}
}
