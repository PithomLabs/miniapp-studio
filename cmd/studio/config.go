// Command studio config: owner-side configuration management. These
// verbs run with owner privilege in the owner terminal — never
// agent-invoked with values. (v0.2.0 G0: operator-token and
// control-plane verbs removed with the control plane; secret-file
// tooling remains.)
package main

import (
	"fmt"
	"os"
)

func runConfig(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: studio config <template|list-secrets|list-secret-files|validate-secrets> [flags]")
	}
	switch args[0] {
	case "template":
		return runConfigTemplate(args[1:], os.Stdout)
	case "list-secrets":
		return runConfigListSecrets(args[1:], os.Stdout)
	case "list-secret-files":
		return runConfigListSecretFiles(args[1:], os.Stdout)
	case "validate-secrets":
		return runConfigValidateSecrets(args[1:], os.Stdout)
	default:
		return fmt.Errorf("unknown config verb %q (want template|list-secrets|list-secret-files|validate-secrets)", args[0])
	}
}
