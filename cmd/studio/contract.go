// Command studio contract: derived-contract comparison.
//
//	studio contract check <dir> [--manifest miniapp.json] [--format text|json]
//
// Derives the v3 contract from Go source, compares it against the
// declared contract in miniapp.json, and reports the verdict.
// Exit 0 = match; exit 1 = mismatch or error (details on stdout
// for --format json, stderr otherwise). Read-only: inspects the
// workspace, writes nothing. Agents bootstrap declarations from
// the printed derived form, then re-run to green.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/admit"
)

const contractUsageText = `usage: studio contract check <dir> [--manifest miniapp.json] [--format text|json] [--emit-derived]

verbs:
  check           derive the v3 contract from source and compare with declared`

func runContract(args []string) error {
	return runContractTo(args, os.Stdout)
}

func runContractTo(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	// Flags accepted in any position (same UX as `studio app`).
	format, manifestPath := "text", "miniapp.json"
	emitDerived := false
	var rest []string
	for i := 1; i < len(args); i++ {
		a := args[i]
		if a == "--format" && i+1 < len(args) {
			format = args[i+1]
			i++
		} else if strings.HasPrefix(a, "--format=") {
			format = strings.TrimPrefix(a, "--format=")
		} else if a == "--manifest" && i+1 < len(args) {
			manifestPath = args[i+1]
			i++
		} else if strings.HasPrefix(a, "--manifest=") {
			manifestPath = strings.TrimPrefix(a, "--manifest=")
		} else if a == "--emit-derived" {
			emitDerived = true
		} else if strings.HasPrefix(a, "-") {
			fmt.Fprintln(os.Stderr, contractUsageText)
			return &silentExit{Code: AppExitUsage}
		} else {
			rest = append(rest, a)
		}
	}
	if format != "text" && format != "json" {
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, contractUsageText)
		return &silentExit{Code: AppExitUsage}
	}
	return contractCheckTo(rest[0], manifestPath, format, emitDerived, out)
}

func contractCheckTo(dir, manifestRel, format string, emitDerived bool, out io.Writer) error {
	raw, err := os.ReadFile(absJoin(dir, manifestRel))
	if err != nil {
		return renderContractResult(out, format, false, "", nil, fmt.Sprintf("read manifest: %v", err))
	}
	derived, findings, err := admit.DeriveContractFiles(dir)
	if err != nil {
		return renderContractResult(out, format, false, "", nil, err.Error())
	}
	if emitDerived {
		doc := map[string]any{"operations": derived.Operations, "signals": derived.Signals,
			"fingerprint": derived.Fingerprint()}
		raw, _ := json.MarshalIndent(doc, "", "  ")
		fmt.Fprintln(out, string(raw))
		return nil
	}
	if len(findings) > 0 {
		msgs := make([]string, len(findings))
		for i, f := range findings {
			msgs[i] = f.File + " [" + f.Rule + "] " + f.Message
		}
		return renderContractResult(out, format, false, derived.Fingerprint(), msgs, "extraction findings block comparison")
	}
	var m struct {
		Contract *admit.DeclaredContract `json:"contract"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return renderContractResult(out, format, false, derived.Fingerprint(), nil, fmt.Sprintf("parse manifest: %v", err))
	}
	mismatches := admit.CompareContract(m.Contract, derived)
	if len(mismatches) > 0 {
		msgs := make([]string, len(mismatches))
		for i, f := range mismatches {
			msgs[i] = "[" + f.Rule + "] " + f.Message
		}
		return renderContractResult(out, format, false, derived.Fingerprint(), msgs, "derived/declared mismatch")
	}
	return renderContractResult(out, format, true, derived.Fingerprint(), nil, "")
}

func renderContractResult(out io.Writer, format string, match bool, fingerprint string, findings []string, detail string) error {
	if format == "json" {
		raw, _ := json.Marshal(map[string]any{
			"verdict":     map[bool]string{true: "match", false: "mismatch"}[match],
			"fingerprint": fingerprint,
			"findings":    findings,
		})
		fmt.Fprintln(out, string(raw))
	} else if match {
		fmt.Fprintf(out, "contract: MATCH %s\n", fingerprint)
	} else {
		fmt.Fprintf(out, "contract: MISMATCH %s\n", fingerprint)
		for _, f := range findings {
			fmt.Fprintf(out, "  - %s\n", f)
		}
		if detail != "" {
			fmt.Fprintf(out, "detail: %s\n", detail)
		}
	}
	if !match {
		return fmt.Errorf("contract check: %s", detail)
	}
	return nil
}

func absJoin(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}
