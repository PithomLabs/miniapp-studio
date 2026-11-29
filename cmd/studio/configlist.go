package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// runConfigListSecrets prints registry secret names, one per line.
// Names only — values are never loaded, let alone printed.
func runConfigListSecrets(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("config list-secrets", flag.ContinueOnError)
	namesOnly := fs.Bool("names-only", false, "required: acknowledge names-only output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !*namesOnly {
		return fmt.Errorf("usage: studio config list-secrets --names-only")
	}
	reg := secrets.StudioRegistry()
	for _, name := range reg.Names() {
		v, _ := reg.Lookup(name)
		if v.Sensitivity == secrets.SensitivitySecret {
			fmt.Fprintln(out, name)
		}
	}
	return nil
}

// runConfigListSecretFiles prints VAR=target pairs from the canonical
// secret-file inventory. Paths only — contents stay provisioned.
func runConfigListSecretFiles(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("config list-secret-files", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(fs.Args()) != 0 {
		return fmt.Errorf("usage: studio config list-secret-files (no arguments)")
	}
	reg := secrets.StudioRegistry()
	if err := secrets.ValidateSecretFiles(reg); err != nil {
		return fmt.Errorf("config list-secret-files: %v", err)
	}
	for _, sf := range secrets.SecretFiles() {
		fmt.Fprintf(out, "%s=%s\n", sf.Var, sf.Target)
	}
	return nil
}

// runConfigValidateSecrets checks a candidate secrets file against the
// registry required set: parses strictly, requires every secret
// present exactly once with a non-placeholder value. Output is names
// and verdicts only — values are never printed.
func runConfigValidateSecrets(args []string, out io.Writer) error {
	var path string
	fs := flag.NewFlagSet("config validate-secrets", flag.ContinueOnError)
	fs.StringVar(&path, "file", "", "candidate secrets file to validate")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if path == "" {
		return fmt.Errorf("usage: studio config validate-secrets --file PATH")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config validate-secrets: %v", err)
	}
	reg := secrets.StudioRegistry()
	parsed, err := secrets.ParseDotEnv(raw, reg)
	if err != nil {
		return fmt.Errorf("config validate-secrets: invalid: %v", err)
	}
	var missing []string
	for _, name := range reg.FlySecrets() {
		if parsed[name] == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("config validate-secrets: missing required secrets: %v", missing)
	}
	fmt.Fprintln(out, "secrets file valid")
	return nil
}
