package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// runDevSpriteSmoke is the minimal live Sprite proof: provision one
// uniquely-named Sprite, exec echo, assert exact output, destroy it.
// Cleanup targets only the created name, on success and failure paths
// alike. Live execution is owner-terminal only with prior Fly login
// (flyctl built-in `fly sprite` uses the Fly login token by default).
func runDevSpriteSmoke(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("dev sprite-smoke", flag.ContinueOnError)
	tokenFile := fs.String("token-file", "", "sprites token file, 0600 (or STUDIO_SPRITES_TOKEN_FILE)")
	prefix := fs.String("prefix", "smoke-", "sprite name prefix")
	region := fs.String("region", "iad", "sprite region (live smoke runs same-region-ish by default)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	path, err := secrets.StudioRegistry().Load("STUDIO_SPRITES_TOKEN_FILE",
		secrets.LoadOpts{FlagSet: *tokenFile != "", FlagValue: *tokenFile})
	if err != nil {
		return fmt.Errorf("dev sprite-smoke: %w", err)
	}
	if path == "" {
		return fmt.Errorf("dev sprite-smoke: set --token-file or STUDIO_SPRITES_TOKEN_FILE (0600 Fly login token file, e.g. via task dev:fly-bind)")
	}
	raw, _, err := secrets.ReadSecureFile(path, secrets.MaxValueBytes)
	if err != nil {
		return fmt.Errorf("dev sprite-smoke: token file: %w", err)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return fmt.Errorf("dev sprite-smoke: token file %s is empty", path)
	}
	// P2-8 operational gate: live provisioning needs a real terminal
	// plus a typed acknowledgment naming the exact sprite. Scripted
	// input refuses here, before any live call.
	if !smokeTerminal() {
		return fmt.Errorf("dev sprite-smoke: live provisioning requires an interactive terminal")
	}
	name := smokeNamer(*prefix)
	if err := confirmLiveProvision(out, smokeStdin(), name); err != nil {
		return err
	}
	// P1-4 LIFTED by explicit owner authorization (Isagani
	// Mendoza/Miniapp Studio, 2026-12-13, G6 acceptance): live
	// execution resumes here with the validated token. The
	// token-file/TTY/typed-phrase gates above remain enforced in
	// order; the deploy.ErrLiveDisabled gate on the Deploy path
	// (deploy/consume.go) is untouched — this command provisions
	// directly via the SpriteManager adapter as designed.
	return smokeRun(context.Background(), smokeManager(token), name, *region, out)
}

// smokeManager builds the live adapter from the validated token; a
// seam so tests substitute the fake without live calls.
var smokeManager = func(token string) fly.SpriteManager {
	return fly.NewSpriteAdapter(token, "")
}

// smokeTerminal and smokeStdin are seams for tests. Production always
// probes the real terminal and reads real stdin; no flag bypasses either.
var smokeTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

var smokeStdin = func() io.Reader { return os.Stdin }

// smokeNamer mints run-unique sprite names; tests pin it for exact-phrase tests.
var smokeNamer = smokeName

// confirmLiveProvision demands the exact typed phrase for the sprite
// about to be provisioned. Anything else — including EOF — refuses.
func confirmLiveProvision(out io.Writer, in io.Reader, name string) error {
	want := "provision live sprite " + name
	fmt.Fprintf(out, "About to provision live Sprite %s.\nType %q to proceed: ", name, want)
	rd := bufio.NewReader(in)
	line, err := rd.ReadString('\n')
	if err != nil && len(line) == 0 {
		return fmt.Errorf("dev sprite-smoke: input ended; refusing live provisioning")
	}
	if strings.TrimRight(line, "\r\n") != want {
		return fmt.Errorf("dev sprite-smoke: acknowledgment mismatch; refusing live provisioning")
	}
	return nil
}

// smokeName mints a unique sprite name per run so cleanup can target
// exactly what this run created — never a sibling or prior run.
func smokeName(prefix string) string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Uniqueness degrades to timestamp+pid, still run-scoped.
		return fmt.Sprintf("%s%s-%d", prefix, time.Now().UTC().Format("20060102-150405"), os.Getpid())
	}
	return fmt.Sprintf("%s%s-%s", prefix, time.Now().UTC().Format("20060102-150405"), hex.EncodeToString(b[:]))
}

// smokeRun executes provision → echo → destroy against any manager.
// The receipt is secret-free: names, timestamps, and match booleans.
func smokeRun(ctx context.Context, mgr fly.SpriteManager, name, region string, out io.Writer) error {
	started := time.Now().UTC().Format(time.RFC3339)
	fmt.Fprintf(out, "smoke: provisioning %s (region %q)\n", name, region)
	if _, err := mgr.CreateSprite(ctx, name, fly.SpriteOptions{Region: region}); err != nil {
		return fmt.Errorf("smoke: provision %s: %w", name, err)
	}
	destroyed := false
	defer func() {
		if destroyed {
			return
		}
		if err := mgr.DeleteSprite(context.Background(), name); err != nil {
			fmt.Fprintf(out, "smoke: WARNING: destroy %s failed: %v (manual cleanup required)\n", name, err)
			return
		}
		destroyed = true
	}()
	nonce := name[len(name)-8:]
	want := "hello-world-" + nonce
	res, err := mgr.Exec(ctx, name, []string{"echo", want})
	if err != nil {
		return fmt.Errorf("smoke: exec: %w", err)
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("smoke: echo exited %d: %s", res.ExitCode, res.Stderr)
	}
	if strings.TrimSpace(res.Stdout) != want {
		return fmt.Errorf("smoke: echo mismatch: got %q, want %q", strings.TrimSpace(res.Stdout), want)
	}
	fmt.Fprintf(out, "smoke: echo matched %q\n", want)
	fmt.Fprintf(out, "smoke: destroying %s\n", name)
	if err := mgr.DeleteSprite(ctx, name); err != nil {
		return fmt.Errorf("smoke: destroy %s: %w", name, err)
	}
	destroyed = true
	fmt.Fprintf(out, "smoke: receipt name=%s started=%s finished=%s echo_ok=true destroyed=%v\n",
		name, started, time.Now().UTC().Format(time.RFC3339), destroyed)
	return nil
}
