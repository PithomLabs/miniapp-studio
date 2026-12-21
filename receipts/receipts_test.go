package receipts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidatedDetailsEnforcesAllowlist(t *testing.T) {
	ok := Receipt{Tenant: "t", Tool: ToolBroker, Action: "lease.minted", Outcome: "ok",
		Details: map[string]string{"provider": "p", "capability": "c", "lease": "l", "single_use": "true"}}
	if _, err := validatedDetails(ok); err != nil {
		t.Fatalf("valid receipt rejected: %v", err)
	}
	bad := Receipt{Tenant: "t", Tool: ToolBroker, Action: "lease.minted", Outcome: "ok",
		Details: map[string]string{"provider": "p", "refresh_token": "SECRET-CANARY"}}
	if _, err := validatedDetails(bad); err == nil {
		t.Fatal("secret-bearing detail key accepted")
	}
	unknown := Receipt{Tenant: "t", Action: "lease.hacked", Details: map[string]string{}}
	if _, err := validatedDetails(unknown); err == nil {
		t.Fatal("unknown action accepted")
	}
	// Allowlisted key with a credential-shaped value is refused, never
	// silently redacted into the receipt.
	leaky := Receipt{Tenant: "t", Tool: ToolBroker, Action: "lease.minted", Outcome: "ok",
		Details: map[string]string{"provider": "p", "lease": "sk-live-abcdefghijklmnopqrstuvwx"}}
	if _, err := validatedDetails(leaky); err == nil {
		t.Fatal("credential-shaped detail value accepted")
	}
	// Hostile-but-not-credential values stay DATA: encoded as JSON (no raw
	// C0 controls), and round-trip byte-identical. Terminal safety is the
	// renderer's job; the receipt never interprets its details.
	hostile := "line\x1b[31m\rnext\u202e override"
	raw, err := validatedDetails(Receipt{Tenant: "t", Tool: ToolBroker, Action: "lease.minted",
		Outcome: "ok", Details: map[string]string{"provider": hostile}})
	if err != nil {
		t.Fatalf("hostile value rejected: %v", err)
	}
	if strings.ContainsRune(string(raw), '\x1b') || strings.ContainsRune(string(raw), '\r') {
		t.Fatalf("raw control character in encoded details: %q", raw)
	}
	var back map[string]string
	if err := json.Unmarshal(raw, &back); err != nil || back["provider"] != hostile {
		t.Fatalf("hostile value not preserved as data: %v %q", err, back)
	}
	// Every registered action accepts exactly its declared keys.
	for action, keys := range detailKeys {
		details := map[string]string{}
		for _, k := range keys {
			details[k] = "v"
		}
		r := Receipt{Tenant: "t", Action: action, Details: details}
		if _, err := validatedDetails(r); err != nil {
			t.Errorf("action %q rejects its own keys: %v", action, err)
		}
	}
}
