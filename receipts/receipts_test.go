package receipts

import (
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
