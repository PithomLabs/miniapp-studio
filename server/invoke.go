package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/runtime"

	"github.com/PithomLabs/miniapp-studio/tools"
)

// invokeToolTenant invokes one Studio tool for an already-verified tenant,
// such as a tenant authenticated by HMAC envelope or a background worker
// provisioned from an authenticated request. The tenant must always
// originate server-side, never from input.
// RunTool invokes one Studio tool for an explicit tenant outside any HTTP
// request. It exists for operator commands (the gateway runbook drives
// provisioning through it).
func (s *Server) RunTool(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	return s.invokeToolTenant(ctx, tenant, tool, input, key)
}

func (s *Server) invokeToolTenant(ctx context.Context, tenant, tool string, input any, key string) (map[string]any, error) {
	if tenant == "" {
		return nil, fmt.Errorf("server: missing tenant context")
	}
	cred, ok := s.FrameworkCredential(tenant)
	if !ok {
		return nil, fmt.Errorf("server: no framework credential for tenant")
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("server: encode input: %w", err)
	}
	out, err := s.svc.Invoke(ctx, runtime.InvokeRequest{
		MiniappID: tools.MiniappID, Version: tools.Version, Tool: tool,
		Input: raw, IdempotencyKey: key,
		Credential: cred, RequestedTrust: contract.TrustAutonomous,
	})
	if err != nil {
		return nil, err
	}
	if out.Status != contract.RunSucceeded {
		return nil, fmt.Errorf("server: tool %s ended %s", tool, out.Status)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out.Result, &decoded); err != nil {
		return nil, fmt.Errorf("server: decode result: %w", err)
	}
	return decoded, nil
}

// newOpKey mints one fresh, unpredictable idempotency key per intentional
// operation. Retries reuse it and attach to the original outcome. The key
// identifies the intention; the framework binds it to the payload
// fingerprint and rejects same-key-different-payload as a conflict.
func newOpKey() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("server: random: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}
