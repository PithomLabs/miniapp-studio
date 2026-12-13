package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/term"
)

// runDevFlyBind is the one-time Fly credential bind (owner terminal
// only): it MINTS both credentials itself via the owner's existing
// flyctl login — no token is ever pasted, printed, or placed on
// argv/env outside this process:
//   - Fly API org token (fly tokens create org, whole "FlyV1 ..."
//     string incl. prefix) -> fly-token: od5prove app creation.
//     (Dashboard deploy-any-app tokens cannot create apps.)
//   - Sprites API token (fly tokens create sprites, bare token,
//     narrowed to smoke- prefix): sprite-smoke.
//
// Captured stdout lives only in memory long enough to write the
// 0600 files; stderr is scrubbed of the minted values before any
// error surfaces. Files are O_EXCL; --force rotates (unlink then
// write) — rotation never needs manual file deletion by the owner.
// Expiry defaults to 720h (30d) for both mints; revoke anytime by
// token name in the Fly dashboard / flyctl.
func runDevFlyBind(args []string) error {
	fs := flag.NewFlagSet("dev fly-bind", flag.ContinueOnError)
	tokenOut := fs.String("token-out", "", "where to write the Fly API token file (0600, never overwritten without --force)")
	spritesTokenOut := fs.String("sprites-token-out", "", "where to write the Sprites token file (0600, never overwritten without --force)")
	identityOut := fs.String("identity-out", "", "where to write the Fly identity JSON (org slug, bound_at; no secret values)")
	orgFlag := fs.String("org", "", "Fly org slug (else env FLY_BIND_ORG, else TTY prompt)")
	expiry := fs.String("expiry", "720h", "minted token expiry (go duration, e.g. 720h)")
	forceFlag := fs.String("force", "", "rotation: 1/true rotates; 0/false/empty normal; anything else refused (else env FLY_BIND_FORCE)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	for name, v := range map[string]string{"token-out": *tokenOut, "sprites-token-out": *spritesTokenOut, "identity-out": *identityOut} {
		if v == "" {
			return fmt.Errorf("dev fly-bind: --%s is required", name)
		}
	}
	// Refuse overwrite BEFORE minting anything (minting creates
	// server-side tokens; never mint when the bind will refuse).
	// Force is parsed FIRST (strict values only): an invalid
	// control value fails before prompts, revokes, or mints.
	force, err := parseForceValue(firstNonEmpty(*forceFlag, os.Getenv("FLY_BIND_FORCE")))
	if err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	if !force {
		for _, p := range []string{*tokenOut, *spritesTokenOut} {
			if _, err := os.Stat(p); err == nil {
				return fmt.Errorf("dev fly-bind: refusing to overwrite %q (delete it explicitly to rotate, or pass --force / task FORCE=1, then re-run)", p)
			} else if !os.IsNotExist(err) {
				return fmt.Errorf("dev fly-bind: token file stat: %w", err)
			}
		}
	}
	// Org resolution (canonical contract): flag > env > TTY
	// prompt > fail. Empty env behaves as absent. Validation is
	// a whitelist applied identically on every path, BEFORE any
	// revoke/mint subprocess runs.
	org := strings.TrimSpace(firstNonEmpty(*orgFlag, os.Getenv("FLY_BIND_ORG")))
	if org == "" {
		if !flyStdinIsTerminal() {
			return fmt.Errorf("dev fly-bind: no org slug supplied (pass --org, set FLY_BIND_ORG, or run in a terminal) — refusing to mint")
		}
		var err error
		org, err = flyPromptOrg(os.Stderr, os.Stdin)
		if err != nil {
			return fmt.Errorf("dev fly-bind: %w", err)
		}
	}
	if err := validateOrgSlug(org); err != nil {
		return fmt.Errorf("dev fly-bind: %w", err)
	}
	if _, err := time.ParseDuration(*expiry); err != nil {
		return fmt.Errorf("dev fly-bind: --expiry %q: %w", *expiry, err)
	}
	// Revoke stale same-name tokens from prior failed binds first
	// (best-effort: list/revoke failures never block minting).
	if n := flyRevokeStaleNamed(org); n > 0 {
		fmt.Printf("fly-bind: revoked %d stale token(s) with bind names\n", n)
	}
	// Mint BOTH first (in memory only); nothing is written unless
	// both mints succeed, so a second-mint failure leaves no
	// half-bind files (the first minted token is orphaned
	// server-side — loud note below names it for revocation).
	// Equals-form args everywhere below: immune to value shifting
	// by construction (a following flag can never be consumed as
	// this flag's value).
	flyToken, err := flyMintToken(
		[]string{"tokens", "create", "org", "--org=" + org, "--name=miniapp-studio-g6", "--expiry=" + *expiry})
	if err != nil {
		return fmt.Errorf("dev fly-bind: mint Fly org token: %w", err)
	}
	if !validFlyToken(flyToken) {
		return fmt.Errorf("dev fly-bind: minted Fly token malformed (refused, nothing written; revoke %q in dashboard if needed)", "miniapp-studio-g6")
	}
	// Sprites mint with fallback chain (live-verified on a
	// Sprites 1 org): attempt 1 = named+expiry org-scoped token;
	// if flyctl rejects it as narrowing ("can't be narrowed"),
	// retry org-only (flyctl defaults: default name, NO expiry —
	// valid until revoked; the verb prints the form used so the
	// transcript records the broader lifetime honestly). Other
	// errors never fall back.
	spritesToken, spritesForm, err := flyMintSprites(org, *expiry)
	_ = spritesForm
	if err != nil {
		return fmt.Errorf("dev fly-bind: mint Sprites token: %w (Fly org token %q was minted server-side; revoke it or re-run bind to write it)", err, "miniapp-studio-g6")
	}
	if !validSpritesToken(spritesToken) {
		return fmt.Errorf("dev fly-bind: minted Sprites token malformed (refused, nothing written; revoke %q if needed)", "miniapp-studio-g6-smoke")
	}
	if spritesForm == "org-only-fallback" {
		fmt.Printf("fly-bind: Sprites token minted via org-only fallback (no expiry; revoke by default name in dashboard)\n")
	}
	for _, p := range []string{*tokenOut, *spritesTokenOut, *identityOut} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return fmt.Errorf("dev fly-bind: mkdir %s: %w", filepath.Dir(p), err)
		}
	}
	if force {
		for _, p := range []string{*tokenOut, *spritesTokenOut} {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("dev fly-bind: force-remove %s: %w", p, err)
			}
		}
	}
	writeSecret := func(path, value string) error {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("dev fly-bind: refusing to overwrite %q (delete it explicitly to rotate, or pass --force, then re-run)", path)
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
	if err := writeSecret(*tokenOut, flyToken); err != nil {
		return err
	}
	if err := writeSecret(*spritesTokenOut, spritesToken); err != nil {
		os.Remove(*tokenOut) // no half-bind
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
	back, err := os.ReadFile(*identityOut)
	if err != nil {
		return fmt.Errorf("dev fly-bind: read back identity: %w", err)
	}
	var probe map[string]string
	if err := json.Unmarshal(back, &probe); err != nil || probe["org"] != org {
		return fmt.Errorf("dev fly-bind: identity round-trip mismatch")
	}
	fmt.Printf("fly-bind: org %q bound; Fly token -> %s (mode 0600, %d chars incl. prefix, value not shown)\n",
		org, *tokenOut, len(flyToken))
	fmt.Printf("fly-bind: Sprites token -> %s (mode 0600, %d chars, value not shown)\n",
		*spritesTokenOut, len(spritesToken))
	fmt.Printf("fly-bind: identity at %s (tokens expire in %s; revoke by name in dashboard)\n", *identityOut, *expiry)
	return nil
}

// flyMintExec runs flyctl and returns stdout. Seam for tests;
// production invokes the owner's installed flyctl (existing login).
var flyMintExec = func(args ...string) ([]byte, string, error) {
	cmd := exec.Command("fly", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	return out, stderr.String(), err
}

// flyMintToken mints one token and extracts it from stdout's last
// non-empty line (org: whole "FlyV1 ..." line; sprites: bare token
// is the only stdout line). Stderr is scrubbed of the minted value
// before any error surfaces it.
func flyMintToken(args []string) (string, error) {
	out, stderr, err := flyMintExec(args...)
	lines := strings.Fields(string(out))
	token := ""
	if len(lines) > 0 {
		// Rejoin preserves the internal FlyV1 space: take the trimmed
		// last line rather than fields when it contains the prefix.
		trimmed := strings.TrimSpace(string(out))
		if i := strings.LastIndex(trimmed, "\n"); i >= 0 {
			token = strings.TrimSpace(trimmed[i+1:])
		} else {
			token = trimmed
		}
	}
	if err != nil {
		// Scrub token-shaped substrings from any surfaced stderr:
		// a failed mint issues no token, but defense-in-depth keeps
		// credential-shaped text out of errors/logs regardless.
		scrubbed := tokenShapeRe.ReplaceAllString(stderr, "[redacted]")
		if token != "" {
			scrubbed = strings.ReplaceAll(scrubbed, token, "[redacted]")
		}
		return "", fmt.Errorf("fly tokens create failed: %v: %s", err, strings.TrimSpace(scrubbed))
	}
	return token, nil
}

var tokenShapeRe = regexp.MustCompile(`FlyV1 \S+|fm2_\S+|fo1_\S+`)

// flyMintSprites mints the Sprites token with the narrowing
// fallback chain; returns (token, form, error) where form is
// "named-expiry" or "org-only-fallback" (printed by caller).
func flyMintSprites(org, expiry string) (string, string, error) {
	token, err := flyMintToken([]string{
		"tokens", "create", "sprites", "--org=" + org,
		"--name=miniapp-studio-g6-smoke", "--expiry=" + expiry})
	if err == nil {
		return token, "named-expiry", nil
	}
	if !strings.Contains(err.Error(), "can't be narrowed") {
		return "", "", err
	}
	token2, err2 := flyMintToken([]string{"tokens", "create", "sprites", "--org=" + org})
	if err2 != nil {
		return "", "", fmt.Errorf("sprites mint rejected as narrowing (%v); org-only retry also failed: %w", err, err2)
	}
	return token2, "org-only-fallback", nil
}

// flyRevokeStaleNamed best-effort revokes prior bind tokens by
// exact name (miniapp-studio-g6 / -smoke) so failed bind attempts
// do not accumulate server-side credentials. Returns count
// revoked; any list/parse/revoke failure just reduces the count.
func flyRevokeStaleNamed(org string) int {
	out, _, err := flyMintExec("tokens", "list", "--org="+org, "-j")
	if err != nil {
		return 0
	}
	var items []map[string]any
	if err := json.Unmarshal(out, &items); err != nil {
		return 0
	}
	names := map[string]bool{"miniapp-studio-g6": true, "miniapp-studio-g6-smoke": true}
	n := 0
	for _, it := range items {
		name, _ := it["name"].(string)
		id, _ := it["id"].(string)
		if names[name] && id != "" {
			if _, _, err := flyMintExec("tokens", "revoke", id); err == nil {
				n++
			}
		}
	}
	return n
}

// validFlyToken: either the documented "FlyV1 <token>" form (the
// space after the prefix is part of the credential) or a bare
// single token with no whitespace.
func validFlyToken(v string) bool {
	if rest, ok := strings.CutPrefix(v, "FlyV1 "); ok {
		return rest != "" && !strings.ContainsAny(rest, " \t\r\n")
	}
	return v != "" && !strings.ContainsAny(v, " \t\r\n")
}

func validSpritesToken(v string) bool {
	return v != "" && !strings.ContainsAny(v, " \t\r\n")
}

// flyReadLine is a seam for tests; production reads the org slug
// line from the real terminal stdin.
var flyReadLine = func(rd io.Reader) (string, error) {
	return bufio.NewReader(rd).ReadString('\n')
}

// flyStdinIsTerminal gates the org prompt: interactive input is
// only ever read from a real terminal (seam for tests).
var flyStdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// firstNonEmpty returns the first non-empty string (flag/env
// precedence without ever yielding a flag-like empty shift).
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// parseForceValue is the strict rotation control: only
// ""/0/false (normal) and 1/true (rotate) are accepted; every
// other value is refused before any subprocess runs.
func parseForceValue(s string) (bool, error) {
	switch strings.TrimSpace(s) {
	case "", "0", "false":
		return false, nil
	case "1", "true":
		return true, nil
	default:
		return false, fmt.Errorf("invalid force value %q (want 1/true to rotate, 0/false/empty for normal)", s)
	}
}

// validateOrgSlug is the whitelist gate for every org source
// (flag, env, prompt): [A-Za-z0-9][A-Za-z0-9_-]* — this rejects
// whitespace, leading dashes, shell metacharacters (; $() “
// quotes globs), slashes, and newlines by construction.
func validateOrgSlug(org string) error {
	if org == "" {
		return fmt.Errorf("empty org slug refused")
	}
	for i, r := range org {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || (i > 0 && (r == '-' || r == '_'))
		if !ok {
			return fmt.Errorf("invalid org slug %q (want [A-Za-z0-9][A-Za-z0-9_-]*)", org)
		}
	}
	return nil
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
