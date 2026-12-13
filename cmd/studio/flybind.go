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
// only): hidden-prompt TWO distinct credentials into separate 0600
// files (O_EXCL each — rotate by explicit delete + re-run, mirroring
// dev bind) plus an identity JSON (org slug + bound_at, no secret
// values):
//   - Fly API org token (fly tokens create org): od5prove app
//     creation + Machines wire (FLY_API_TOKEN in wrappers).
//     Whole "FlyV1 ..." string incl. prefix is the token.
//   - Sprites API token (fly tokens create sprites, bare):
//     sprite-smoke (Sprites API rejects Fly org tokens —
//     prompt40/41 live finding; flyctl `fly sprite` uses Fly
//     login by default or SPRITE_TOKEN for this token type).
//
// Values are never printed, logged, or placed on argv/env of this
// process beyond the prompt reads themselves.
func runDevFlyBind(args []string) error {
	fs := flag.NewFlagSet("dev fly-bind", flag.ContinueOnError)
	tokenOut := fs.String("token-out", "", "where to write the Fly API token file (0600, created outside the repo, never overwritten)")
	spritesTokenOut := fs.String("sprites-token-out", "", "where to write the Sprites token file (0600, from fly tokens create sprites; never overwritten)")
	identityOut := fs.String("identity-out", "", "where to write the Fly identity JSON (org slug, bound_at; no secret values)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	for name, v := range map[string]string{"token-out": *tokenOut, "sprites-token-out": *spritesTokenOut, "identity-out": *identityOut} {
		if v == "" {
			return fmt.Errorf("dev fly-bind: --%s is required", name)
		}
	}
	// Refuse overwrite BEFORE prompting (either credential file):
	// rotation starts with an explicit owner-side delete.
	for _, p := range []string{*tokenOut, *spritesTokenOut} {
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("dev fly-bind: refusing to overwrite %q (delete it explicitly to rotate, then re-run)", p)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("dev fly-bind: token file stat: %w", err)
		}
	}
	org, err := flyPromptOrg(os.Stderr, os.Stdin)
	if err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	token, err := flyPromptToken(os.Stderr, "Paste Fly API org token (whole FlyV1 string, hidden): ")
	if err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	spritesToken, err := flyPromptToken(os.Stderr, "Paste Sprites API token (bare, hidden): ")
	if err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	clean := func(label, v string) (string, error) {
		v = strings.TrimSpace(v)
		if v == "" {
			return "", fmt.Errorf("%s token empty (refused, nothing written)", label)
		}
		if strings.ContainsAny(v, " \t\r\n") {
			return "", fmt.Errorf("%s token contains whitespace (refused, nothing written)", label)
		}
		return v, nil
	}
	if token, err = clean("Fly API", token); err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	if spritesToken, err = clean("Sprites", spritesToken); err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	for _, p := range []string{*tokenOut, *spritesTokenOut, *identityOut} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return fmt.Errorf("dev fly-bind: mkdir %s: %w", filepath.Dir(p), err)
		}
	}
	writeSecret := func(path, value string) error {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("dev fly-bind: refusing to overwrite %q (delete it explicitly to rotate, then re-run)", path)
		}
		if _, err := fmt.Fprintf(f, "%s\n", value); err != nil {
			f.Close()
			os.Remove(path)
			return fmt.Errorf("dev fly-bind: write %s: %w", path, err)
		}
		if err := f.Close(); err != nil {
			os.Remove(path)
			return fmt.Errorf("dev fly-bind: close %s: %w", path, err)
		}
		return nil
	}
	if err := writeSecret(*tokenOut, token); err != nil {
		return err
	}
	if err := writeSecret(*spritesTokenOut, spritesToken); err != nil {
		os.Remove(*tokenOut) // no half-bind: second credential failed
		return err
	}
	identity := map[string]string{
		"org":                org,
		"bound_at":           time.Now().UTC().Format(time.RFC3339),
		"token_file":         filepath.Base(*tokenOut),
		"sprites_token_file": filepath.Base(*spritesTokenOut),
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
	fmt.Printf("fly-bind: org %q bound; Fly token -> %s (mode 0600, %d chars, value not shown)\n",
		org, *tokenOut, len(token))
	fmt.Printf("fly-bind: Sprites token -> %s (mode 0600, %d chars, value not shown)\n",
		*spritesTokenOut, len(spritesToken))
	fmt.Printf("fly-bind: identity at %s (no secret values)\n", *identityOut)
	return nil
}

// flyReadPassword / flyReadLine are seams for tests. Production
// reads hidden tokens from the real terminal fd and the org slug
// as a visible line.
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
