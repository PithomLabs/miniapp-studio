package dapr

// Component validation (G1-09): every registry entry is complete
// for its verdict. Adopted/adapted rows need the full contract
// (mapping, metadata, scope, lifecycle, failure, conformance);
// rejected/deferred rows need rationale + conformance naming
// (usually the freeze). Anything less fails closed — an
// incomplete contract is not a contract.

import (
	"fmt"
	"strings"
)

// Validate checks one component for verdict-appropriate
// completeness.
func (c Component) Validate() error {
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("dapr: component without a name")
	}
	switch c.Verdict {
	case Adopt, Adapt:
		return c.validateOperational()
	case Reject, Defer:
		return c.validatePosition()
	default:
		return fmt.Errorf("dapr: component %q has unknown verdict %q", c.Name, c.Verdict)
	}
}

func (c Component) validateOperational() error {
	if len(c.MapsTo) == 0 {
		return fmt.Errorf("dapr: %s needs its Studio mapping", c.Name)
	}
	if len(c.Metadata) == 0 {
		return fmt.Errorf("dapr: %s needs a typed metadata schema", c.Name)
	}
	for _, f := range c.Metadata {
		if strings.TrimSpace(f.Name) == "" || strings.TrimSpace(f.Type) == "" {
			return fmt.Errorf("dapr: %s has an untyped metadata field", c.Name)
		}
	}
	for field, v := range map[string]string{
		"scope":         c.Scope,
		"secrets rule":  c.Secrets,
		"lifecycle":     c.Lifecycle,
		"health":        c.Health,
		"timeout/retry": c.TimeoutRetry,
		"observability": c.Observability,
		"failure":       c.Failure,
		"rationale":     c.Rationale,
	} {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("dapr: %s needs %s", c.Name, field)
		}
	}
	if len(c.Conformance) == 0 {
		return fmt.Errorf("dapr: %s names no conformance", c.Name)
	}
	return nil
}

func (c Component) validatePosition() error {
	if strings.TrimSpace(c.Rationale) == "" {
		return fmt.Errorf("dapr: %s %s needs its rationale + revisit bar", c.Name, c.Verdict)
	}
	if len(c.Conformance) == 0 {
		return fmt.Errorf("dapr: %s %s names no conformance", c.Name, c.Verdict)
	}
	return nil
}

// ValidateRegistry checks the whole registry: version pinned,
// names unique, every entry valid.
func ValidateRegistry() error {
	if ContractVersion != 1 {
		return fmt.Errorf("dapr: contract version = %d (amend deliberately with compat analysis)", ContractVersion)
	}
	seen := map[string]bool{}
	for _, c := range All() {
		if seen[c.Name] {
			return fmt.Errorf("dapr: duplicate component %q", c.Name)
		}
		seen[c.Name] = true
		if err := c.Validate(); err != nil {
			return err
		}
	}
	return nil
}
