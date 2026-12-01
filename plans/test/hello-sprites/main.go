// Command hello-sprites is the Miniapp Studio "hello world" for Fly.io Sprites.
//
// It connects to one existing sprite and runs `echo hello world` on it,
// printing the sprite's output locally. It is the smallest possible
// sprites-go program: no provisioning, no services, no LLM calls.
//
// Configuration (environment, names only — never pass secrets as flags):
//
//	SPRITE_TOKEN   Fly Sprites API token (required)
//	SPRITE_NAME    Name of an existing sprite (required)
//	SPRITE_BASE_URL
//	               Optional API endpoint override. Defaults to the SDK
//	               default (https://api.sprites.dev).
//
// Run it (owner terminal — this makes live Fly API calls):
//
//	export SPRITE_TOKEN="<redacted>"
//	export SPRITE_NAME="my-sprite"
//	go run ./           # sprite must already exist
//	go run ./ -create   # create SPRITE_NAME first if it is missing
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	sprites "github.com/superfly/sprites-go"
)

const commandTimeout = 30 * time.Second

func main() {
	log.SetFlags(0)

	create := flag.Bool("create", false, "create SPRITE_NAME before running if it does not exist")
	flag.Parse()

	token, err := requiredEnv("SPRITE_TOKEN")
	if err != nil {
		log.Fatal(err)
	}
	name, err := requiredEnv("SPRITE_NAME")
	if err != nil {
		log.Fatal(err)
	}

	var opts []sprites.Option
	if baseURL := strings.TrimSpace(os.Getenv("SPRITE_BASE_URL")); baseURL != "" {
		opts = append(opts, sprites.WithBaseURL(baseURL))
	}

	client := sprites.New(token, opts...)

	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	if *create {
		ensureSprite(ctx, client, name)
	}

	sprite := client.Sprite(name)

	output, err := sprite.CommandContext(ctx, "echo", "hello", "world").Output()
	if err != nil {
		var exitErr *sprites.ExitError
		if errors.As(err, &exitErr) {
			// The command ran on the sprite but exited non-zero.
			// Output() still returns whatever stdout it captured.
			log.Fatalf("remote command exited with code %d: %s", exitErr.ExitCode(), strings.TrimSpace(string(output)))
		}
		// Connection, auth, timeout, or other SDK-level error.
		hint := ""
		if strings.Contains(err.Error(), "sprite not found") {
			hint = " (sprite does not exist — re-run with -create)"
		}
		log.Fatalf("run hello world on sprite %q: %v%s", name, err, hint)
	}

	fmt.Printf("sprite %q says: %s", name, output)
}

// ensureSprite creates the sprite with default config if GetSprite reports it
// missing. Any other lookup failure is fatal, and a 409 from a racing create
// is treated as "already exists".
func ensureSprite(ctx context.Context, client *sprites.Client, name string) {
	if _, err := client.GetSprite(ctx, name); err == nil {
		fmt.Printf("sprite %q already exists, continuing...\n", name)
		return
	} else if !strings.Contains(err.Error(), "sprite not found") {
		log.Fatalf("look up sprite %q: %v", name, err)
	}

	fmt.Printf("sprite %q not found, creating...\n", name)
	if _, err := client.CreateSprite(ctx, name, nil); err != nil {
		var apiErr *sprites.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			fmt.Printf("sprite %q already exists, continuing...\n", name)
			return
		}
		log.Fatalf("create sprite %q: %v", name, err)
	}
	fmt.Printf("sprite %q created\n", name)
}

// requiredEnv returns the trimmed value of a required environment variable.
// The error names the variable but never its value.
func requiredEnv(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("missing required environment variable %s (export %s=... and retry)", key, key)
	}
	return value, nil
}
