package fly

// G4-07 egress resolution (V3 §10 GAP-4, EX-05): Sprites have a
// real provider enforcement point — the NetworkPolicy API
// (A5-verified surface). Machines have none in the owned adapter
// (no egress field or method exists). Resolution adopted here,
// per the binding addendum's fail-closed requirement:
//
//   - Sprites: owned-layer validation + default-deny synthesis at
//     the SpriteAdapter boundary, applied by SpriteRuntime on
//     provision for egress-restricted specs. A restricted spec on
//     a provider without a NetworkPolicyApplier fails closed.
//   - Machines: no enforceable point exists. Admission REJECTS
//     egress-restricted Machine (and local) workloads
//     (admit checkEgress) — they remain disabled, never silently
//     admitted. EX-05 stays bounded-gap until a Machine binding
//     exists; hosted proof is NOT RUN (G6).
//
// Configuration flags, documentation, and fake-provider results
// alone never establish enforcement — validation here refuses
// allow-all wildcards and unknown actions, and synthesis makes
// the default deny explicit rather than implicit.

import (
	"context"
	"fmt"
	"strings"
)

// NetworkPolicyApplier is implemented by lifecycle providers that
// can enforce a Sprite network policy.
type NetworkPolicyApplier interface {
	SetNetworkPolicy(ctx context.Context, sprite string, p NetworkPolicy) error
}

// DefaultDenyNetworkPolicy is the synthesized deny-all policy.
func DefaultDenyNetworkPolicy() NetworkPolicy {
	return NetworkPolicy{Rules: []NetworkPolicyRule{{Domain: "*", Action: "deny"}}}
}

// ValidateNetworkPolicy fail-closes on malformed policies:
// empty/whitespace domains, unknown actions, and allow-all
// wildcards are refused. Deny-all ("*" deny) is the one legal
// wildcard and must be the sole rule.
func ValidateNetworkPolicy(p NetworkPolicy) error {
	if len(p.Rules) == 0 {
		return fmt.Errorf("fly: network policy has no rules (use DefaultDenyNetworkPolicy explicitly)")
	}
	for i, r := range p.Rules {
		d := strings.TrimSpace(r.Domain)
		if d == "" {
			return fmt.Errorf("fly: network policy rule %d has empty domain", i)
		}
		if strings.ContainsAny(d, " \t\r\n") {
			return fmt.Errorf("fly: network policy rule %d domain %q contains whitespace", i, d)
		}
		switch r.Action {
		case "allow", "deny":
		default:
			return fmt.Errorf("fly: network policy rule %d action %q not in {allow,deny}", i, r.Action)
		}
		if d == "*" && r.Action == "allow" {
			return fmt.Errorf("fly: network policy rule %d is allow-all wildcard (refused: egress must be scoped)", i)
		}
		if d == "*" && r.Action == "deny" && len(p.Rules) != 1 {
			return fmt.Errorf("fly: network policy rule %d deny-all must be the sole rule", i)
		}
		if strings.Contains(d, "*") && d != "*" && !strings.HasPrefix(d, "*.") {
			return fmt.Errorf("fly: network policy rule %d domain %q has misplaced wildcard (only leading *. allowed)", i, d)
		}
	}
	return nil
}

// NormalizeNetworkPolicy validates p, synthesizing the explicit
// default-deny policy for an empty rule set.
func NormalizeNetworkPolicy(p NetworkPolicy) (NetworkPolicy, error) {
	if len(p.Rules) == 0 {
		return DefaultDenyNetworkPolicy(), nil
	}
	if err := ValidateNetworkPolicy(p); err != nil {
		return NetworkPolicy{}, err
	}
	return p, nil
}

// SetNetworkPolicy implements NetworkPolicyApplier for the SDK
// adapter provider (validation happens at the SpriteAdapter
// boundary on the way through).
func (a *AdapterLifecycleProvider) SetNetworkPolicy(ctx context.Context, sprite string, p NetworkPolicy) error {
	return a.inner.UpdateNetworkPolicy(ctx, sprite, p)
}

// SetNetworkPolicy implements NetworkPolicyApplier for the fake
// provider: stores the policy verbatim (validation is the
// caller's contract — SpriteRuntime normalizes before applying;
// direct test use may store raw values to prove read-back).
func (f *FakeLifecycleProvider) SetNetworkPolicy(_ context.Context, sprite string, p NetworkPolicy) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls["SetNetworkPolicy"]++
	if err := f.fail("SetNetworkPolicy"); err != nil {
		return err
	}
	if f.Policies == nil {
		f.Policies = map[string]NetworkPolicy{}
	}
	f.Policies[sprite] = p
	return nil
}
