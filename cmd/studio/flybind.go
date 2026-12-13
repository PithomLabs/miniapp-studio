package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"
)

// runDevFlyBind is the one-time Fly credential bind (owner terminal
// only): hidden-prompt the Fly API token into a 0600 token file
// (O_EXCL — rotate by explicit delete + re-run, mirroring dev
// bind) and record org identity JSON beside it (identities only,
// never credential values). One Fly login token serves both the
// Machines API (od5prove app creation — org/deploy tokens cannot
// create apps) and the Sprites API (flyctl's built-in `fly sprite`
// authenticates with the Fly login by default; SPRITE_TOKEN is the
// alternative, not a separate login). Wrappers load the file
// in-shell; the token value is never printed, logged, or placed
// on argv/env of this process beyond the prompt read itself.
func runDevFlyBind(args []string) error {
	fs := flag.NewFlagSet("dev fly-bind", flag.ContinueOnError)
	tokenOut := fs.String("token-out", "", "where to write the Fly API token file (0600, created outside the repo, never overwritten)")
	identityOut := fs.String("identity-out", "", "where to write the Fly identity JSON (org slug, bound_at; no secret values)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	for name, v := range map[string]string{"token-out": *tokenOut, "identity-out": *identityOut} {
		if v == "" {
			return fmt.Errorf("dev fly-bind: --%s is required", name)
		}
	}
	// Refuse overwrite BEFORE prompting: rotation starts with an
	// explicit owner-side delete of the token file.
	if _, err := os.Stat(*tokenOut); err == nil {
		return fmt.Errorf("dev fly-bind: refusing to overwrite %q (delete it explicitly to rotate, then re-run)", *tokenOut)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("dev fly-bind: token file stat: %w", err)
	}
	org, err := flyPromptOrg(os.Stderr, os.Stdin)
	if err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	token, err := flyPromptToken(os.Stderr, "Paste Fly API token (hidden, never echoed): ")
	if err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("dev fly-bind: empty token refused (nothing written)")
	}
	if strings.ContainsAny(token, " \t\r\n") {
		return fmt.Errorf("dev fly-bind: token contains whitespace (refused, nothing written)")
	}
	for _, p := range []string{*tokenOut, *identityOut} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return fmt.Errorf("dev fly-bind: mkdir %s: %w", filepath.Dir(p), err)
		}
	}
	f, err := os.OpenFile(*tokenOut, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("dev fly-bind: refusing to overwrite %q (delete it explicitly to rotate, then re-run)", *tokenOut)
	}
	if _, err := fmt.Fprintf(f, "%s\n", token); err != nil {
		f.Close()
		os.Remove(*tokenOut)
		return fmt.Errorf("dev fly-bind: write token file: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(*tokenOut)
		return fmt.Errorf("dev fly-bind: close token file: %w", err)
	}
	identity := map[string]string{
		"org":        org,
		"bound_at":   time.Now().UTC().Format(time.RFC3339),
		"token_file": filepath.Base(*tokenOut),
	}
	raw, err := json.MarshalIndent(identity, "", "  ")
	if err != nil {
		return fmt.Errorf("dev fly-bind: marshal identity: %w", err)
	}
	if err := os.WriteFile(*identityOut, append(raw, '\n'), 0o600); err != nil {
		return fmt.Errorf("dev fly-bind: write identity file: %w", err)
	}
	// Round-trip: the identity must read back through the same
	// shape wrappers consume (org slug only, no secret values).
	back, err := os.ReadFile(*identityOut)
	if err != nil {
		return fmt.Errorf("dev fly-bind: read back identity: %w", err)
	}
	var probe map[string]string
	if err := json.Unmarshal(back, &probe); err != nil || probe["org"] != org {
		return fmt.Errorf("dev fly-bind: identity round-trip mismatch")
	}
	fmt.Printf("fly-bind: org %q bound; token written to %s (mode 0600, %d chars, value not shown)\n",
		org, *tokenOut, len(token))
	fmt.Printf("fly-bind: identity at %s (no secret values)\n", *identityOut)
	return nil
}

// flyReadPassword / flyReadLine are seams for tests. Production
// reads the hidden token from the real terminal fd and the org
// slug as a visible line.
var flyReadPassword = func() (string, error) {
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

var flyReadLine = func(rd io.Reader) (string, error) {
	return bufio.NewReader(rd).ReadString('\n')
}

func flyPromptOrg(out io.Writer, in io.Reader) (string, error) {
	fmt.Fprint(out, "Fly org slug (e.g. personal): ")
	line, err := flyReadLine(in)
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("org prompt: %w", err)
	}
	org := strings.TrimSpace(line)
	if org == "" {
		return "", fmt.Errorf("empty org slug refused")
	}
	if strings.ContainsAny(org, " \t\r\n") {
		return "", fmt.Errorf("org slug contains whitespace (refused)")
	}
	return org, nil
}

func flyPromptToken(out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	return flyReadPassword()
}
