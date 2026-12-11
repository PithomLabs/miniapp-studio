// Shared CLI secret resolution: one uniform entry point for verbs that
// accept a secret via --*-file flag or environment.
//
// Registered names resolve through Registry.Load (env → _FILE → dotenv
// map when supplied by the caller, multi-source refusal, tenant-scope
// guard); unregistered names (dev-bootstrap variables outside the
// server-surface registry — currently only TEST_DATABASE_URL) resolve
// env-only with the same refusal shape. File reads always go through
// the audited opener. Errors name the variable, never its bytes.
//
// Uniform access must not mean uniform security treatment: sensitivity,
// scope, and rotation stay per-entry in the registry, and this helper
// adds no resolution source beyond what each entry allows.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// redactDSN rewrites err so a wrapped library error can never echo DSN
// credential material back to the operator's terminal. F13 pins this.
// The error chain is preserved untouched when nothing needed redacting;
// a redacted error is necessarily flattened, because the wrapped text
// itself held the secret. Span collection lives in secrets so dbenv
// redacts at the source too.
// (v0.2.0 G0: relocated verbatim from the removed migrate.go; used by
// collectFingerprint and covered by poolredact_test.go.)
func redactDSN(err error, dsn string) error {
	msg := err.Error()
	if redacted := secrets.RedactDSNText(msg, dsn); redacted != msg {
		return errors.New(redacted)
	}
	return err
}

// loadCLISecret resolves one CLI secret. name is the canonical env var
// name, flagName names the --*-file flag for diagnostics (e.g.
// "--dsn-file"), flagFile is its value ("" when unset).
func loadCLISecret(reg *secrets.Registry, name, flagName, flagFile string) (string, error) {
	if _, ok := reg.Lookup(name); ok {
		return loadRegisteredSecret(reg, name, flagName, flagFile)
	}
	// The bootstrap path exists for exactly one dev variable; every
	// other unregistered name fails closed as unknown.
	if name != "TEST_DATABASE_URL" {
		return "", fmt.Errorf("unknown variable %q (not in the registry)", name)
	}
	return loadBootstrapSecret(name, flagName, flagFile)
}

func loadRegisteredSecret(reg *secrets.Registry, name, flagName, flagFile string) (string, error) {
	if flagFile != "" {
		// A Provenance error means the non-flag sources already
		// conflict with each other: fail here, never fall through
		// to the flag read and mask it.
		if prov, err := reg.Provenance(name, secrets.LoadOpts{}); err != nil {
			return "", err
		} else if prov != "" {
			return "", fmt.Errorf("%s: set from multiple sources (%s flag and %s)", name, flagName, prov)
		}
		return readSecretFlagFile(flagName, flagFile)
	}
	v, err := reg.Load(name, secrets.LoadOpts{})
	if err != nil {
		return "", err
	}
	if v == "" {
		return "", fmt.Errorf("set %s or %s", name, flagName)
	}
	return v, nil
}

func loadBootstrapSecret(name, flagName, flagFile string) (string, error) {
	envVal := strings.TrimSpace(os.Getenv(name))
	if flagFile != "" && envVal != "" {
		return "", fmt.Errorf("%s: set from multiple sources (%s flag and environment)", name, flagName)
	}
	if flagFile != "" {
		return readSecretFlagFile(flagName, flagFile)
	}
	if envVal == "" {
		return "", fmt.Errorf("set %s or %s", name, flagName)
	}
	return envVal, nil
}

func readSecretFlagFile(flagName, flagFile string) (string, error) {
	raw, _, err := secrets.ReadSecureFile(flagFile, secrets.MaxValueBytes)
	if err != nil {
		return "", fmt.Errorf("read %s file: %w", strings.TrimPrefix(flagName, "--"), err)
	}
	v := strings.TrimSpace(string(raw))
	if v == "" {
		return "", fmt.Errorf("%s file %s is empty", strings.TrimPrefix(flagName, "--"), flagFile)
	}
	return v, nil
}
