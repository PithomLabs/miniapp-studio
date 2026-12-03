// Machine contract for `studio app`: the stable interface coding agents
// must use at every miniapp lifecycle boundary (prompt41 §3, D1).
//
// Envelope shape (JSON, byte-stable field order):
//
//	{"state":..., "miniapp":..., "spec_version":...,
//	 "spec_digest":..., "validation":..., "test":...,
//	 "deployment":..., "requires_human":..., "next_action":...,
//	 "error":{"code":..., "message":...}}
//
// `error` is present if and only if state == "error". `requires_human`
// is data, not process fate: a command that reaches a human gate exits
// 0 — agents key off `state`/`next_action`, not the exit code.
//
// Exit codes: 0 success, 1 operational error, 2 usage error. Codes are
// part of the contract and never change meaning. Error codes and
// next_action values grow additively only: existing strings are frozen.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/PithomLabs/miniapp-studio/secretspan"
)

// Stable exit codes for the app group.
const (
	AppExitOK    = 0
	AppExitError = 1
	AppExitUsage = 2
)

// Error codes (frozen once published).
const (
	AppErrUsage         = "usage"
	AppErrUnimplemented = "unimplemented"
	AppErrValidation    = "validation"
	AppErrIO            = "io"
	AppErrUnauthorized  = "unauthorized"
	AppErrConflict      = "conflict"
	AppErrInternal      = "internal"
	// Dispatch failure stages (Prompt49 additive set): each names the
	// responsible subsystem so a failed stage never marks the others.
	AppErrAgentLaunch  = "agent_launch"
	AppErrAgentRuntime = "agent_runtime"
	AppErrAgentExecute = "agent_execution"
	AppErrArtifactColl = "artifact_collect"
	AppErrBudget       = "budget_exhausted"
)

// Next-action hints (frozen once published; additive only).
const (
	NextFixUsage            = "fix_usage"
	NextAwaitImplementation = "await_implementation"
	NextRunValidate         = "run_validate"
	NextRunTest             = "run_test"
	NextRequestReview       = "request_review"
	NextRequestApproval     = "request_approval"
	NextInspectStatus       = "inspect_status"
	NextInspectLaunch       = "inspect_launch"
	NextInspectRuntime      = "inspect_runtime"
	NextInspectExecution    = "inspect_execution"
	NextInspectArtifact     = "inspect_artifact"
)

// AppErrorInfo is the machine-readable error payload.
type AppErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// AppEnvelope is the single response shape for `studio app --format json`.
type AppEnvelope struct {
	State             string        `json:"state"`
	Miniapp           string        `json:"miniapp,omitempty"`
	SpecVersion       int           `json:"spec_version,omitempty"`
	SpecDigest        string        `json:"spec_digest,omitempty"`
	Validation        string        `json:"validation,omitempty"`
	Admission         string        `json:"admission,omitempty"`
	AdmissionDigest   string        `json:"admission_digest,omitempty"`
	TestDigest        string        `json:"test_digest,omitempty"`
	AdmissionFindings []string      `json:"admission_findings,omitempty"`
	Test              string        `json:"test,omitempty"`
	Deployment        string        `json:"deployment,omitempty"`
	RequiresHuman     bool          `json:"requires_human"`
	NextAction        string        `json:"next_action"`
	RunID             string        `json:"run_id,omitempty"`
	Attempts          int           `json:"attempts,omitempty"`
	Repaired          bool          `json:"repaired,omitempty"`
	Error             *AppErrorInfo `json:"error,omitempty"`
}

// AppError is a rendered failure: the envelope is already written,
// so main must exit silently with ExitCode.
type AppError struct {
	ExitCode int
	Code     string
	Message  string
	Next     string
}

func (e *AppError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// silentExit carries a process exit code with no further output.
type silentExit struct{ Code int }

func (e *silentExit) Error() string { return fmt.Sprintf("exit %d", e.Code) }

// exitCodeOf unwraps the process exit code for an error.
func exitCodeOf(err error) int {
	var se *silentExit
	if errors.As(err, &se) {
		return se.Code
	}
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.ExitCode
	}
	return AppExitError
}

// renderEnvelope writes the JSON envelope (byte-stable).
func renderEnvelope(out io.Writer, env AppEnvelope) error {
	raw, err := json.Marshal(env)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(raw))
	return err
}

// renderText writes the human-readable form of the same data.
// S1 keeps this spare; the S4 wizard builds the OPS experience.
func renderText(out io.Writer, env AppEnvelope) {
	if env.Error != nil {
		fmt.Fprintf(out, "error [%s]: %s\n", env.Error.Code, env.Error.Message)
		fmt.Fprintf(out, "next: %s\n", env.NextAction)
		return
	}
	fmt.Fprintf(out, "state: %s\n", env.State)
	if env.Miniapp != "" {
		fmt.Fprintf(out, "miniapp: %s\n", env.Miniapp)
	}
	if env.SpecDigest != "" {
		fmt.Fprintf(out, "spec: v%d %s\n", env.SpecVersion, env.SpecDigest)
	}
	for _, kv := range [][2]string{
		{"validation", env.Validation},
		{"test", env.Test},
		{"deployment", env.Deployment},
	} {
		if kv[1] != "" {
			fmt.Fprintf(out, "%s: %s\n", kv[0], kv[1])
		}
	}
	if env.RequiresHuman {
		fmt.Fprintf(out, "requires_human: true\n")
	}
	fmt.Fprintf(out, "next: %s\n", env.NextAction)
}

// failApp renders a failure envelope in the requested format and
// returns the silent process exit. Messages pass through DSN
// redaction before rendering (secret hygiene, S1 bar).
func failApp(out io.Writer, format, miniapp, code, msg, next string, exit int) error {
	// P2-6: every error message passes credential-span redaction at
	// this single choke point (token/key/DSN/bearer/JWT/PEM shapes
	// per secretspan/secrets.go — deliberately not universal).
	msg = secretspan.RedactSpans(msg)
	env := AppEnvelope{
		State:         "error",
		Miniapp:       miniapp,
		RequiresHuman: false,
		NextAction:    next,
		Error:         &AppErrorInfo{Code: code, Message: msg},
	}
	if format == "json" {
		_ = renderEnvelope(out, env)
	} else {
		renderText(out, env)
	}
	return &silentExit{Code: exit}
}
