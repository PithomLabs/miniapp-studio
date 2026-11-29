// Package models resolves agent model identifiers to a single
// effective value (config plan D1). Empty input falls back to the
// STUDIO_DEFAULT_MODEL environment override, then to the compiled
// default; explicit values win. Shape validation lives here so every
// caller — builds, CLI, future completion paths — shares one rule.
//
// Default provenance: openrouter/free is an OpenRouter router over
// free models (verified against the catalog API: price 0/0, tool
// calls supported), not a pinned model. Never assume its advertised
// context window for any selected model; record requested vs
// responding models where the completion path exposes both.
package models

import (
	"fmt"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// FallbackModel is the compiled default. It must equal the
// STUDIO_DEFAULT_MODEL registry default (locked by test).
const FallbackModel = "openrouter/free"

// EnvVar names the registry variable carrying the configured default.
const EnvVar = "STUDIO_DEFAULT_MODEL"

// Valid accepts provider/model identifiers — provider plus at least
// one non-empty path segment, since real identifiers nest
// (openrouter/deepseek/deepseek-v4.1-flash).
func Valid(model string) bool {
	parts := strings.Split(model, "/")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
	}
	return true
}

// Resolve returns the effective model: an explicit CLI value wins
// outright (invocation override, matching --dsn-file precedent);
// otherwise the canonical secrets precedence applies (env, _FILE,
// dotenv, compiled default) with conflict fail-closed via Load.
// Anything resolved must pass Valid.
func Resolve(given string, dotenv map[string]string) (string, error) {
	if given != "" {
		if !Valid(given) {
			return "", fmt.Errorf("model must look like provider/model, got %q", given)
		}
		return given, nil
	}
	value, err := secrets.StudioRegistry().Load(EnvVar, secrets.LoadOpts{DotEnv: dotenv})
	if err != nil {
		return "", err
	}
	if !Valid(value) {
		return "", fmt.Errorf("model must look like provider/model, got %q", value)
	}
	return value, nil
}
