package r0

import "testing"

func TestTriggerTaxonomyClosed(t *testing.T) {
	for _, s := range []TriggerSource{TriggerManual, TriggerAPI, TriggerInternal, TriggerSchedule, TriggerPoll, TriggerWebhook} {
		if !s.Valid() {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range []TriggerSource{"", "cron", "email", "poll", "webhook"} {
		if s.Valid() {
			t.Errorf("%q should be invalid", s)
		}
	}
}

func TestWebhookLifecycle(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     bool
	}{
		{"registered", "received", true},
		{"registered", "verified", false},
		{"received", "verified", true},
		{"received", "quarantined", true},
		{"received", "persisted", false},  // verify before persist
		{"received", "dispatched", false}, // unverified never dispatches
		{"verified", "persisted", true},
		{"verified", "quarantined", true},
		{"verified", "dispatched", false}, // persist before dispatch
		{"persisted", "dispatched", true},
		{"persisted", "quarantined", true},
		{"dispatched", "received", false},
		{"quarantined", "disabled", true},
		{"quarantined", "dispatched", false},
		{"quarantined", "verified", false},
		{"disabled", "registered", false},
	} {
		if got := WebhookState(tc.from).CanTransition(WebhookState(tc.to)); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestWebhookUnverifiedNeverDispatches(t *testing.T) {
	// Every path to dispatched passes through verified AND
	// persisted: no direct or quarantined edge may exist.
	for _, from := range []WebhookState{WebhookRegistered, WebhookReceived, WebhookVerified, WebhookQuarantined, WebhookDisabled} {
		if from.CanTransition(WebhookDispatched) {
			t.Errorf("%s must not transition directly to dispatched", from)
		}
	}
	if !WebhookPersisted.CanTransition(WebhookDispatched) {
		t.Error("persisted must transition to dispatched")
	}
}

func TestFlowSubsetFrozen(t *testing.T) {
	for _, o := range []FlowOp{FlowSequence, FlowBranch, FlowWait, FlowTerminal} {
		if !o.Valid() {
			t.Errorf("%q should be valid", o)
		}
	}
	for _, o := range []FlowOp{"", "loop", "parallel", "fanout", "eval", "compensate"} {
		if o.Valid() {
			t.Errorf("%q should be rejected (needs ADR)", o)
		}
	}
}

func TestAvailabilityGatesInvocation(t *testing.T) {
	if !AvailabilityAttested.Invocable() {
		t.Error("attested should be invocable")
	}
	for _, a := range []Availability{AvailabilityRegistered, AvailabilityConnected, AvailabilitySupported, AvailabilityCredentialed, AvailabilityDeprecated, AvailabilityRevoked, AvailabilityUnavailable} {
		if a.Invocable() {
			t.Errorf("%q must not be invocable", a)
		}
	}
}

func TestAgentAuthority(t *testing.T) {
	for _, a := range []AgentAuthority{AgentAdvisory, AgentDecision, AgentAction} {
		if !a.Valid() {
			t.Errorf("%q should be valid", a)
		}
	}
	if AgentAuthority("execute").Valid() {
		t.Error("unconstrained execute authority must be rejected")
	}
}

func TestIdentityApprovalRule(t *testing.T) {
	for _, c := range []IdentityClass{IdentityHuman, IdentityAgent, IdentitySprite, IdentityService, IdentityProvider, IdentitySystem} {
		if !c.Valid() {
			t.Errorf("%q should be valid", c)
		}
	}
	if !IdentityHuman.MayApprove() {
		t.Error("human must be able to approve")
	}
	for _, c := range []IdentityClass{IdentityAgent, IdentitySprite, IdentityService, IdentityProvider, IdentitySystem} {
		if c.MayApprove() {
			t.Errorf("%q must never satisfy a human-approval gate", c)
		}
	}
}

func TestDeploymentProfiles(t *testing.T) {
	services := []string{"ui", "api", "webhooks", "db", "mcp-bridge", ""}
	machineWant := map[string]bool{"ui": true, "api": true, "webhooks": true, "db": true}
	for _, service := range services {
		if got := ProfileMachineControlPlane.AllowsService(service); got != machineWant[service] {
			t.Errorf("machine service %q = %v, want %v", service, got, machineWant[service])
		}
	}
	for _, service := range services {
		want := service == "mcp-bridge"
		if got := ProfileSpriteWorkspace.AllowsService(service); got != want {
			t.Errorf("sprite service %q = %v, want %v", service, got, want)
		}
	}
	// Client availability is distinct from service exposure:
	// the CLI runs everywhere; the bridge is Sprite-local.
	for _, p := range []DeploymentProfile{ProfileMachineControlPlane, ProfileSpriteWorkspace} {
		if !p.AllowsClient("studio-cli") {
			t.Errorf("%s must allow the studio-cli client", p)
		}
	}
	if !ProfileSpriteWorkspace.AllowsClient("mcp-bridge") {
		t.Error("sprite must allow the local mcp-bridge client")
	}
	if ProfileMachineControlPlane.AllowsClient("mcp-bridge") {
		t.Error("machine must not host the sprite-local bridge client")
	}
	for _, p := range []DeploymentProfile{ProfileMachineControlPlane, ProfileSpriteWorkspace} {
		if p.AllowsClient("") || p.AllowsClient("direct-db") {
			t.Errorf("%s allows an unknown client", p)
		}
	}
}

func TestTenantScopesAndModes(t *testing.T) {
	for _, k := range []TenantScopeKind{ScopeOrganization, ScopeTenant, ScopeWorkspace} {
		if !k.Valid() {
			t.Errorf("%q should be valid", k)
		}
	}
	if TenantScopeKind("department").Valid() {
		t.Error("undeclared scope must be rejected")
	}
	for _, m := range []ConnectionMode{ModeSandbox, ModeLive} {
		if !m.Valid() {
			t.Errorf("%q should be valid", m)
		}
	}
	for _, tc := range []struct {
		conn ConnectionMode
		env  string
		want bool
	}{
		{ModeSandbox, "dev", true},
		{ModeSandbox, "preview", true},
		{ModeSandbox, "staging", false},
		{ModeSandbox, "production", false},
		{ModeLive, "staging", true},
		{ModeLive, "production", true},
		{ModeLive, "dev", false},
		{ModeSandbox, "", false},
		{ModeLive, "prod", false},
	} {
		if got := LeasePairPermitted(tc.conn, tc.env); got != tc.want {
			t.Errorf("%s/%s = %v, want %v", tc.conn, tc.env, got, tc.want)
		}
	}
}

func TestVersionPinRules(t *testing.T) {
	if err := ValidateVersionPin("party.contact.upsert", "1.4.2", "hubspot/3.1.0"); err != nil {
		t.Errorf("exact pin rejected: %v", err)
	}
	for _, tc := range [][3]string{
		{"", "1.0.0", "x/1.0.0"},
		{"cap", "", "x/1.0.0"},
		{"cap", "1.0.0", ""},
		{"cap", "latest", "x/1.0.0"},
		{"cap", "*", "x/1.0.0"},
		{"cap", "1.0.0", "latest"},
	} {
		if err := ValidateVersionPin(tc[0], tc[1], tc[2]); err == nil {
			t.Errorf("pin %q accepted, want rejection", tc)
		}
	}
}
