// Command studio flow: Flow translator (build-time verification +
// order-manifest extraction, ADR-0019 (a′)).
//
//	studio flow check <dir> [--emit-manifest]
//
// Verifies every Flow handler under <dir> against the AP1-D
// straight-line subset and extracts ordered site manifests.
// Without --emit-manifest, prints the manifests as JSON (agents
// record them; CI re-runs and byte-compares — the fidelity gate).
// Exit 0 = all handlers verify; exit 1 = any diagnostic (printed
// with file:line + rule + fix). Read-only: writes nothing.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
)

const flowUsageText = `usage: studio flow check <dir> [--emit-manifest]

verbs:
  check           verify Flow handlers and emit ordered site manifests`

func runFlow(args []string) error {
	return runFlowTo(args, os.Stdout)
}

func runFlowTo(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] != "check" {
		return fmt.Errorf("%s", flowUsageText)
	}
	rest := args[1:]
	if len(rest) == 0 {
		return fmt.Errorf("%s", flowUsageText)
	}
	dir := rest[0]
	for _, a := range rest[1:] {
		if a != "--emit-manifest" {
			return fmt.Errorf("studio flow check: unknown flag %q\n%s", a, flowUsageText)
		}
	}
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "third_party" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("studio flow check: %v", err)
	}
	ms, err := flowtranslate.Translate(dir, files)
	if err != nil {
		fmt.Fprintf(out, "flow: FAIL\n  - %v\n", err)
		return fmt.Errorf("flow: translator diagnostics (see above)")
	}
	raw, err := json.MarshalIndent(ms, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "flow: OK (%d flows)\n%s\n", len(ms), raw)
	return nil
}
