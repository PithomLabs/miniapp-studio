package policy

import "testing"

// Provider SDKs belong in application/extension libraries, never in framework
// core. This table is the executable companion to the v0.2.11 extension-only
// provider rule.
func TestCheckBoundary_ProviderSDKsConfinedToExtensions(t *testing.T) {
	cfg := DefaultBoundaryConfig()
	providerSDKs := []string{
		"github.com/slack-go/slack",
		"github.com/google/go-github/v68/github",
		"github.com/stripe/stripe-go/v82",
		"github.com/twilio/twilio-go/client",
		"github.com/sendgrid/sendgrid-go/helpers/mail",
		"github.com/resend/resend-go/v3",
		"github.com/box/box-go-sdk",
		"github.com/intercom/intercom-go/client",
		"github.com/hubspot/hubspot-api-go/crm",
		"github.com/cloudwego/eino/components/model",
		"github.com/eino-contrib/jsonschema",
		"github.com/meguminnnnnnnnn/go-openai",
		"github.com/anthropics/anthropic-sdk-go",
		"google.golang.org/genai",
		"github.com/deepgram/deepgram-go-sdk/pkg/client",
		"github.com/elevenlabs/elevenlabs-go/client",
	}
	for _, sdkPath := range providerSDKs {
		core := CheckBoundary([]PackageImports{{
			Dir:     "t1/durable",
			Imports: []string{sdkPath},
		}}, cfg)
		if len(core) == 0 {
			t.Errorf("provider SDK %q was allowed in framework core", sdkPath)
		}
		extension := CheckBoundary([]PackageImports{{
			Dir:     "extensions/vectorstore",
			Imports: []string{sdkPath},
		}}, cfg)
		if len(extension) != 0 {
			t.Errorf("provider SDK %q was blocked in an extension library: %s", sdkPath, joinMessages(extension))
		}
	}
}
