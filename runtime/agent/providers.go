package agent

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	einoclaude "github.com/cloudwego/eino-ext/components/model/claude"
	einogemini "github.com/cloudwego/eino-ext/components/model/gemini"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"google.golang.org/genai"
)

// Provider names for MODEL_PROVIDER. The default is ProviderOpenAI.
const (
	ProviderOpenAI     = "openai"
	ProviderAnthropic  = "anthropic"
	ProviderGoogle     = "google"
	ProviderOpenRouter = "openrouter"
	ProviderMeta       = "meta"
	ProviderSubQ       = "subq"
)

// EnvModelProvider selects the live model provider.
const EnvModelProvider = "MODEL_PROVIDER"

// DefaultProvider is used when MODEL_PROVIDER is unset.
const DefaultProvider = ProviderOpenAI

// Provider describes one live model backend: its sane defaults and how
// to build it. Defaults are best-effort and always overridable via
// MODEL_MODEL / MODEL_BASE_URL.
type Provider struct {
	Name string
	// BaseURLDefault is the OpenAI-compatible endpoint override ("" =
	// the adapter's own default, e.g. api.openai.com).
	BaseURLDefault string
	// ModelDefault is the cost-conscious default model id.
	ModelDefault string
	// build constructs the tool-calling model. baseURL may be "".
	build func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error)
}

// Providers is the supported live-model catalog, in prompt order.
var Providers = []Provider{
	{
		Name: "openai", BaseURLDefault: "", ModelDefault: "gpt-4o-mini",
		build: func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error) {
			cfg := &einoopenai.ChatModelConfig{APIKey: key, Model: model, Timeout: timeout}
			if baseURL != "" {
				cfg.BaseURL = baseURL
			}
			return einoopenai.NewChatModel(ctx, cfg)
		},
	},
	{
		Name: "anthropic", BaseURLDefault: "", ModelDefault: "claude-3-5-haiku-20241022",
		build: func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error) {
			cfg := &einoclaude.Config{APIKey: key, Model: model, RequestTimeout: timeout}
			if baseURL != "" {
				cfg.BaseURL = &baseURL
			}
			return einoclaude.NewChatModel(ctx, cfg)
		},
	},
	{
		Name: "google", BaseURLDefault: "", ModelDefault: "gemini-2.0-flash",
		build: func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error) {
			cfg := googleClientConfig(key, baseURL, timeout)
			client, err := genai.NewClient(ctx, cfg)
			if err != nil {
				return nil, err
			}
			return einogemini.NewChatModel(ctx, &einogemini.Config{Client: client, Model: model})
		},
	},
	{
		Name: "openrouter", BaseURLDefault: "https://openrouter.ai/api/v1", ModelDefault: "openrouter/auto",
		build: func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error) {
			cfg := &einoopenai.ChatModelConfig{APIKey: key, Model: model, Timeout: timeout, BaseURL: baseURL}
			return einoopenai.NewChatModel(ctx, cfg)
		},
	},
	{
		Name: "subq", BaseURLDefault: "https://api.subq.ai/v1", ModelDefault: "subq-savant-latest",
		build: func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error) {
			cfg := &einoopenai.ChatModelConfig{APIKey: key, Model: model, Timeout: timeout, BaseURL: baseURL}
			return einoopenai.NewChatModel(ctx, cfg)
		},
	},
	{
		Name: "meta", BaseURLDefault: "https://api.meta.ai/v1", ModelDefault: "muse-spark-1.3",
		build: func(ctx context.Context, key, model, baseURL string, timeout time.Duration) (Model, error) {
			cfg := &einoopenai.ChatModelConfig{APIKey: key, Model: model, Timeout: timeout, BaseURL: baseURL}
			return einoopenai.NewChatModel(ctx, cfg)
		},
	},
}

func googleClientConfig(key, baseURL string, timeout time.Duration) *genai.ClientConfig {
	cfg := &genai.ClientConfig{APIKey: key}
	cfg.HTTPOptions.BaseURL = baseURL
	if timeout > 0 {
		cfg.HTTPClient = &http.Client{Timeout: timeout}
	}
	return cfg
}

// firstNonEmpty returns the trimmed value or the fallback.
func firstNonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

// ProviderByName resolves a provider or fails with the valid list.
func ProviderByName(name string) (Provider, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, p := range Providers {
		if p.Name == name {
			return p, nil
		}
	}
	var names []string
	for _, p := range Providers {
		names = append(names, p.Name)
	}
	return Provider{}, fmt.Errorf("agent: unknown MODEL_PROVIDER %q (want one of: %s)", name, strings.Join(names, ", "))
}

// ChatModelFromEnv builds the live model for MODEL_PROVIDER (default
// openai) from memory-only env secrets: MODEL_API_KEY is required;
// MODEL_MODEL / MODEL_BASE_URL override the provider defaults;
// MODEL_TIMEOUT (Go duration) bounds OpenAI-compatible API calls.
func ChatModelFromEnv(ctx context.Context) (Model, error) {
	return ChatModelFromEnvModel(ctx, "")
}

// ChatModelFromEnvModel builds the host-selected provider with an optional
// Miniapp-declared model name. Provider and credentials remain operator-owned.
func ChatModelFromEnvModel(ctx context.Context, modelOverride string) (Model, error) {
	prov, err := ProviderByName(firstNonEmpty(os.Getenv(EnvModelProvider), DefaultProvider))
	if err != nil {
		return nil, err
	}
	key := strings.TrimSpace(os.Getenv(EnvModelAPIKey))
	if key == "" {
		return nil, fmt.Errorf("agent: %s not set (live model refused)", EnvModelAPIKey)
	}
	model := firstNonEmpty(modelOverride, firstNonEmpty(os.Getenv(EnvModelName), prov.ModelDefault))
	base := firstNonEmpty(os.Getenv(EnvModelBaseURL), prov.BaseURLDefault)
	var timeout time.Duration
	if raw := strings.TrimSpace(os.Getenv(EnvModelTimeout)); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("agent: %s invalid: %w", EnvModelTimeout, err)
		}
		timeout = d
	}
	m, err := prov.build(ctx, key, model, base, timeout)
	if err != nil {
		return nil, fmt.Errorf("agent: %s model: %w", prov.Name, err)
	}
	return m, nil
}
