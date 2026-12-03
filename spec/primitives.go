package spec

import (
	"fmt"
	"strings"
)

// Primitive registry (D9): the single authority mapping business
// capabilities to internal building blocks. A Uses entry is
// "kind:id". Only registered kinds resolve; anything else —
// including kinds with no v1 substrate yet (scheduling, retries,
// approvals-as-primitives, effects, data-access-as-primitive) — is
// rejected at validation, never silently accepted.
const (
	PrimTrigger     = "trigger"
	PrimConnectorOp = "connector-operation"
	PrimTransform   = "transform"
	PrimCondition   = "condition"
)

// RegisteredKinds lists primitive kinds in deterministic order.
func RegisteredKinds() []string {
	return []string{PrimTrigger, PrimConnectorOp, PrimTransform, PrimCondition}
}

// ResolvePrimitive validates that ref names a registered primitive
// present in the spec: the kind must be registered, the id must
// resolve (operation declared, step present with matching type,
// trigger in use). It returns nil on success.
func ResolvePrimitive(ref string, s *MiniappSpec) error {
	kind, id, ok := strings.Cut(ref, ":")
	if !ok || kind == "" || id == "" || strings.Contains(id, ":") {
		return fmt.Errorf("malformed primitive ref %q, want kind:id", ref)
	}
	switch kind {
	case PrimTrigger:
		return resolveTrigger(id, s)
	case PrimConnectorOp:
		return resolveConnectorOp(id, s)
	case PrimTransform:
		return resolveStep(id, StepTransform, s)
	case PrimCondition:
		return resolveStep(id, StepBranch, s)
	default:
		return fmt.Errorf("unregistered primitive kind %q (registered: %s)",
			kind, strings.Join(RegisteredKinds(), ", "))
	}
}

// resolveTrigger admits trigger:manual only in v1 (the builder
// stamps every workflow manual; no other trigger vocabulary exists
// yet — see genbuild.Build's boundary notes).
func resolveTrigger(id string, s *MiniappSpec) error {
	if id != TriggerManual {
		return fmt.Errorf("trigger %q not admitted in v1 (only trigger:manual exists; see genbuild.Build)", id)
	}
	for _, w := range s.Workflows {
		if w.Trigger.Type == TriggerManual {
			return nil
		}
	}
	return fmt.Errorf("trigger %q not used by any workflow", id)
}

func resolveConnectorOp(id string, s *MiniappSpec) error {
	for i := range s.Capabilities.Operations {
		if s.Capabilities.Operations[i].ID == id {
			return nil
		}
	}
	return fmt.Errorf("connector-operation %q not declared", id)
}

func resolveStep(id, wantType string, s *MiniappSpec) error {
	for _, w := range s.Workflows {
		for _, st := range w.Steps {
			if st.ID == id {
				if st.Type != wantType {
					return fmt.Errorf("step %q is %q, not %q", id, st.Type, wantType)
				}
				return nil
			}
		}
	}
	return fmt.Errorf("step %q not present in any workflow", id)
}
