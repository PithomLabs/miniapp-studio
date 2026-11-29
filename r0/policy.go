package r0

import "fmt"

// TriggerSource is the closed taxonomy of event sources that may
// start or resume an Automation Run.
type TriggerSource string

const (
	TriggerManual   TriggerSource = "manual"
	TriggerAPI      TriggerSource = "api"
	TriggerInternal TriggerSource = "internal-event"
	TriggerSchedule TriggerSource = "schedule"
	TriggerPoll     TriggerSource = "poll-source"
	TriggerWebhook  TriggerSource = "inbound-webhook"
)

// Valid reports whether the source is a known trigger.
func (s TriggerSource) Valid() bool {
	switch s {
	case TriggerManual, TriggerAPI, TriggerInternal,
		TriggerSchedule, TriggerPoll, TriggerWebhook:
		return true
	}
	return false
}

// WebhookState is the endpoint/delivery lifecycle for first-class
// webhook ingress. Ordering is mandatory: receive raw bytes,
// verify the signature, persist the verified delivery, then
// acknowledge, then dispatch asynchronously. A "received"
// record is bounded untrusted intake — never a trusted
// delivery, never an authorized Trigger Event, and never
// dispatchable.
type WebhookState string

const (
	WebhookRegistered  WebhookState = "registered"
	WebhookReceived    WebhookState = "received"
	WebhookVerified    WebhookState = "verified"
	WebhookPersisted   WebhookState = "persisted"
	WebhookDispatched  WebhookState = "dispatched"
	WebhookQuarantined WebhookState = "quarantined"
	WebhookDisabled    WebhookState = "disabled"
)

var webhookTransitions = map[WebhookState][]WebhookState{
	WebhookRegistered:  {WebhookReceived, WebhookDisabled},
	WebhookReceived:    {WebhookVerified, WebhookQuarantined},
	WebhookVerified:    {WebhookPersisted, WebhookQuarantined},
	WebhookPersisted:   {WebhookDispatched, WebhookQuarantined},
	WebhookDispatched:  {},
	WebhookQuarantined: {WebhookDisabled},
	WebhookDisabled:    {},
}

// CanTransition reports whether a webhook delivery/endpoint may move states.
func (s WebhookState) CanTransition(to WebhookState) bool {
	for _, n := range webhookTransitions[s] {
		if n == to {
			return true
		}
	}
	return false
}

// FlowOp is the bounded control-flow subset frozen for v1. Anything
// else (unbounded iteration, parallel fan-out, rich expressions,
// engine-level compensation) requires an ADR and is rejected here.
type FlowOp string

const (
	FlowSequence FlowOp = "sequence"
	FlowBranch   FlowOp = "branch"   // typed conditional over validated step outputs
	FlowWait     FlowOp = "wait"     // durable wait-for-event with mandatory timeout
	FlowTerminal FlowOp = "terminal" // completed | failed | cancelled | expired
)

// Valid reports whether the op is in the frozen v1 subset.
func (o FlowOp) Valid() bool {
	switch o {
	case FlowSequence, FlowBranch, FlowWait, FlowTerminal:
		return true
	}
	return false
}

// Availability is the tenant-facing readiness of a capability.
// Registration (the contract exists) never implies readiness
// (this tenant can invoke it now).
type Availability string

const (
	AvailabilityRegistered   Availability = "registered"
	AvailabilityConnected    Availability = "connected"
	AvailabilitySupported    Availability = "supported"
	AvailabilityCredentialed Availability = "credentialed"
	AvailabilityAttested     Availability = "attested"
	AvailabilityDeprecated   Availability = "deprecated"
	AvailabilityRevoked      Availability = "revoked"
	AvailabilityUnavailable  Availability = "unavailable"
)

// Invocable reports whether the state permits invocation.
func (a Availability) Invocable() bool {
	return a == AvailabilityAttested
}

// AgentAuthority classes the outputs an agent step may produce.
// Advisory outputs inform; decisions route to gates; action
// requests resolve to registered capability invocations. None
// executes effects directly or holds credentials.
type AgentAuthority string

const (
	AgentAdvisory AgentAuthority = "advisory"
	AgentDecision AgentAuthority = "decision"
	AgentAction   AgentAuthority = "action-request"
)

// Valid reports whether the authority class is known.
func (a AgentAuthority) Valid() bool {
	switch a {
	case AgentAdvisory, AgentDecision, AgentAction:
		return true
	}
	return false
}

// IdentityClass enumerates the principals the authorization model
// distinguishes. Co-location with any of these grants nothing.
type IdentityClass string

const (
	IdentityHuman    IdentityClass = "human"
	IdentityAgent    IdentityClass = "agent"
	IdentitySprite   IdentityClass = "sprite-workspace"
	IdentityService  IdentityClass = "service"
	IdentityProvider IdentityClass = "provider-webhook"
	IdentitySystem   IdentityClass = "system"
)

// Valid reports whether the identity class is known.
func (c IdentityClass) Valid() bool {
	switch c {
	case IdentityHuman, IdentityAgent, IdentitySprite,
		IdentityService, IdentityProvider, IdentitySystem:
		return true
	}
	return false
}

// MayApprove reports whether an identity class may ever satisfy a
// human-approval gate. Agents and providers never can.
func (c IdentityClass) MayApprove() bool {
	return c == IdentityHuman
}

// DeploymentProfile names where a Studio surface runs. Client
// availability (what agents operate through) and service
// exposure (what is served) are separate contracts: the CLI
// runs everywhere, while authoritative services live on
// Machines, plus the Sprite-local MCP bridge.
type DeploymentProfile string

const (
	ProfileMachineControlPlane DeploymentProfile = "machine-control-plane"
	ProfileSpriteWorkspace     DeploymentProfile = "sprite-workspace"
)

// AllowsService reports whether a profile may expose a service:
// "ui", "api", "webhooks", "db", "mcp-bridge". Sprites expose
// the local MCP bridge only — never UI, API, webhooks, or DB.
func (p DeploymentProfile) AllowsService(service string) bool {
	switch p {
	case ProfileMachineControlPlane:
		switch service {
		case "ui", "api", "webhooks", "db":
			return true
		case "mcp-bridge":
			return false // optional future remote MCP, not MVP
		}
	case ProfileSpriteWorkspace:
		return service == "mcp-bridge"
	}
	return false
}

// AllowsClient reports whether an agent-facing client may run
// against a profile: "studio-cli" everywhere, "mcp-bridge" as
// the Sprite-local adapter. Clients hold no authority; every
// consequential call is authorized by Machine services.
func (p DeploymentProfile) AllowsClient(client string) bool {
	switch client {
	case "studio-cli":
		return p == ProfileMachineControlPlane || p == ProfileSpriteWorkspace
	case "mcp-bridge":
		return p == ProfileSpriteWorkspace
	}
	return false
}

// TenantScopeKind names the tenancy hierarchy levels whose
// semantics are frozen; flat single-tenant implementation is
// allowed for W1 but must not contradict future hierarchy.
type TenantScopeKind string

const (
	ScopeOrganization TenantScopeKind = "organization"
	ScopeTenant       TenantScopeKind = "tenant"
	ScopeWorkspace    TenantScopeKind = "workspace"
)

// Valid reports whether the scope kind is known.
func (k TenantScopeKind) Valid() bool {
	switch k {
	case ScopeOrganization, ScopeTenant, ScopeWorkspace:
		return true
	}
	return false
}

// ConnectionMode binds a tenant Connection to one environment
// class. The broker refuses sandbox/live mismatches.
type ConnectionMode string

const (
	ModeSandbox ConnectionMode = "sandbox"
	ModeLive    ConnectionMode = "live"
)

// Valid reports whether the mode is known.
func (m ConnectionMode) Valid() bool {
	return m == ModeSandbox || m == ModeLive
}

// LeasePairPermitted reports whether a Connection mode may serve
// a Run environment. Exact match only; cross use is refused.
func LeasePairPermitted(conn ConnectionMode, runEnv string) bool {
	switch runEnv {
	case "sandbox", "dev", "preview":
		return conn == ModeSandbox
	case "staging", "production":
		return conn == ModeLive
	}
	return false
}

// ValidateVersionPin enforces the pinning rule: a Run binds exact
// capability contract versions plus connector contract versions
// for life. Empty pins, mutable tags (e.g. "latest"), and
// version ranges are rejected.
func ValidateVersionPin(capability, version, connectorContract string) error {
	if capability == "" || version == "" || connectorContract == "" {
		return fmt.Errorf("r0: pin requires capability, version, and connector contract")
	}
	for _, v := range []string{version, connectorContract} {
		switch v {
		case "latest", "*", "":
			return fmt.Errorf("r0: mutable version pin %q rejected", v)
		}
	}
	return nil
}
