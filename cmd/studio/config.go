// Command studio config: owner-side configuration management. These
// verbs run with owner privilege in the owner terminal — never
// agent-invoked with values. Token material goes to 0600 files only;
// stdout carries fingerprints and instructions, never token values.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func runConfig(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: studio config <token-issue|token-rotate|doctor|status|template|list-secrets|list-secret-files|validate-secrets|cred-doctor> [flags]")
	}
	switch args[0] {
	case "token-issue":
		return runTokenIssue(args[1:], os.Stdout)
	case "token-rotate":
		return runTokenRotate(args[1:], os.Stdout)
	case "doctor":
		return runConfigDoctor(args[1:], os.Stdout)
	case "status":
		return runConfigStatus(args[1:], os.Stdout)
	case "template":
		return runConfigTemplate(args[1:], os.Stdout)
	case "list-secrets":
		return runConfigListSecrets(args[1:], os.Stdout)
	case "list-secret-files":
		return runConfigListSecretFiles(args[1:], os.Stdout)
	case "validate-secrets":
		return runConfigValidateSecrets(args[1:], os.Stdout)
	case "cred-doctor":
		return runConfigCredDoctor(args[1:], os.Stdout)
	default:
		return fmt.Errorf("unknown config verb %q (want token-issue|token-rotate|doctor|status|template|list-secrets|list-secret-files|validate-secrets|cred-doctor)", args[0])
	}
}

// runTokenIssue mints one operator delegation token into a new 0600
// file and prints only its fingerprint plus registration instructions.
// It refuses to overwrite: rotation is token-rotate's job.
func runTokenIssue(args []string, out io.Writer) error {
	var dest string
	fs := flag.NewFlagSet("config token-issue", flag.ContinueOnError)
	fs.StringVar(&dest, "out", "", "destination file for the token (created 0600, must not exist)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if dest == "" {
		return fmt.Errorf("config token-issue: --out is required")
	}
	return issueTokenTo(dest, out, false)
}

// runTokenRotate replaces the token file's contents (explicitly) and
// prints the new fingerprint plus old-hash removal instructions.
func runTokenRotate(args []string, out io.Writer) error {
	var dest string
	fs := flag.NewFlagSet("config token-rotate", flag.ContinueOnError)
	fs.StringVar(&dest, "out", "", "token file to replace (must already exist)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if dest == "" {
		return fmt.Errorf("config token-rotate: --out is required")
	}
	return issueTokenTo(dest, out, true)
}

func issueTokenTo(dest string, out io.Writer, replace bool) error {
	if _, err := os.Lstat(dest); err == nil && !replace {
		return fmt.Errorf("config: %q exists (refusing to overwrite; use token-rotate)", dest)
	}
	if _, err := os.Lstat(dest); err != nil && replace {
		return fmt.Errorf("config: %q does not exist (nothing to rotate)", dest)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Errorf("config: random token: %w", err)
	}
	token := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	fp := hex.EncodeToString(sum[:])
	if err := writeFileNoClobber(dest, []byte(token+"\n"), replace); err != nil {
		return err
	}
	fmt.Fprintf(out, "operator token written to %s (0600)\n", dest)
	fmt.Fprintf(out, "fingerprint: %.12s\n", fp)
	fmt.Fprintf(out, "register this hash in the service operators file (owner sudo step):\n")
	fmt.Fprintf(out, "  login_token_sha256: %s\n", fp)
	if replace {
		fmt.Fprintf(out, "then remove the previous hash and restart the service\n")
	} else {
		fmt.Fprintf(out, "then restart the service to load it\n")
	}
	return nil
}

// writeFileNoClobber writes mode-0600 via tmp+rename. Unless replace
// is set, an existing destination refuses (no silent rotation).
func writeFileNoClobber(dest string, data []byte, replace bool) error {
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("config: create dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".token-*")
	if err != nil {
		return fmt.Errorf("config: temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("config: write: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("config: chmod: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: close: %w", err)
	}
	if !replace {
		// Atomic no-clobber publish: link(2) fails if dest exists.
		if err := os.Link(tmpName, dest); err != nil {
			return fmt.Errorf("config: %q exists (refusing to overwrite; use token-rotate)", dest)
		}
		return nil
	}
	if err := os.Rename(tmpName, dest); err != nil {
		return fmt.Errorf("config: install: %w", err)
	}
	return nil
}
