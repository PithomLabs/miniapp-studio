// Command studio runs Miniapp Studio's operational commands (local
// development, verification, admission, and operator tooling). Secrets
// always arrive via files or environment, never flags, so credentials
// never appear in process listings. (v0.2.0 G0: the hosted control-plane
// server, agent gateway, and app-management verbs were removed; this
// binary is operator/dev tooling only.)
package main

import (
	"errors"
	"fmt"
	"os"
)

// AppExitUsage is the process exit code for CLI usage errors.
// (Relocated from the removed appcontract.go; retained callers:
// contract.go, dev.go, devtest runners.)
const AppExitUsage = 2

// silentExit carries a process exit code with no further output.
// (Relocated from the removed appcontract.go.)
type silentExit struct{ Code int }

func (e *silentExit) Error() string { return fmt.Sprintf("exit %d", e.Code) }

func main() {
	if err := run(os.Args[1:]); err != nil {
		var se *silentExit
		if errors.As(err, &se) {
			// Already rendered; exit with its code.
			os.Exit(se.Code)
		}
		fmt.Fprintf(os.Stderr, "studio: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: studio <dev|config|contract|flow> [flags]")
	}
	switch args[0] {
	case "dev":
		return runDev(args[1:])
	case "config":
		return runConfig(args[1:])
	case "contract":
		return runContract(args[1:])
	case "flow":
		return runFlow(args[1:])
	default:
		return fmt.Errorf("unknown command %q (want dev|config|contract|flow)", args[0])
	}
}
