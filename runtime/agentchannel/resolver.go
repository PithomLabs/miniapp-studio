package agentchannel

// The Core-side ingress adapter. It maps a verified turn token onto the
// trusted (tenant, principal) binding consumed by runtime/ingress. It never
// reads the body or a query parameter: the token is the only identity source.

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/PithomLabs/miniapp-studio/runtime/ingress"
)

// BearerToken extracts a strict bearer credential from the Authorization
// header.
func BearerToken(r *http.Request) (string, error) {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(h, prefix) {
		return "", fmt.Errorf("agentchannel: bearer token required")
	}
	tok := strings.TrimPrefix(h, prefix)
	if tok == "" || strings.ContainsAny(tok, " \t") {
		return "", fmt.Errorf("agentchannel: malformed bearer token")
	}
	return tok, nil
}

// Resolver adapts the verifier to runtime/ingress. Authentication only:
// the executor and grants still authorize every operation.
//
// It is the legacy two-value resolver: only tenant/principal cross the
// boundary, so an operation declaring RequiredStrength denies agent-channel
// traffic as unknown assurance. A V2 resolver forwarding the token's verified
// claims (including AuthStrength) is future work; a token is authentication,
// never authorization.
func (v Verifier) Resolver() ingress.IdentityResolver {
	return func(r *http.Request) (tenant, principal string, err error) {
		tok, err := BearerToken(r)
		if err != nil {
			return "", "", err
		}
		c, err := v.Verify(r.Context(), tok)
		if err != nil {
			return "", "", err
		}
		return c.Tenant, c.Principal, nil
	}
}
