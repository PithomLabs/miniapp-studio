package runner

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/PithomLabs/miniapp-studio/spec"
)

var (
	rxIntegerID = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)
	rxPathSeg   = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
)

// ResolveRunPath instantiates a connector-read step path template with
// run-supplied inputs. Every placeholder must name a declared input,
// every declared input must have a supplied value (extras rejected),
// and every value is kind-validated then segment-encoded. The caller
// still runs the concrete path through normalization and allowlist
// checks — this stage only makes values structurally safe.
func ResolveRunPath(template string, declared []spec.WorkflowInput, values map[string]string) (string, error) {
	refs, err := spec.ParseInputRefs(template)
	if err != nil {
		return "", err
	}
	if len(refs) == 0 {
		return template, nil
	}
	resolved, err := ResolveRunInputs(declared, values)
	if err != nil {
		return "", err
	}
	for _, r := range refs {
		if _, ok := resolved[r.Name]; !ok {
			return "", fmt.Errorf("runner: path references undeclared input %q", r.Name)
		}
	}
	out := spec.SubstituteInputs(template, refs, resolved)
	if strings.Contains(out, "${") {
		return "", fmt.Errorf("runner: unresolved placeholder in path %q", template)
	}
	return out, nil
}

// ResolveRunInputs validates the full input set for one execution:
// count and size bounds, exact name match with declarations, and
// per-kind value shape. It returns name → encoded replacement text.
func ResolveRunInputs(declared []spec.WorkflowInput, values map[string]string) (map[string]string, error) {
	if len(values) > spec.MaxInputsPerRun {
		return nil, fmt.Errorf("runner: at most %d run inputs", spec.MaxInputsPerRun)
	}
	byName := make(map[string]string, len(declared))
	for _, d := range declared {
		byName[d.Name] = d.Kind
	}
	for name := range values {
		if _, ok := byName[name]; !ok {
			return nil, fmt.Errorf("runner: input %q is not declared by this workflow", name)
		}
	}
	resolved := make(map[string]string, len(declared))
	for _, d := range declared {
		v, ok := values[d.Name]
		if !ok {
			return nil, fmt.Errorf("runner: missing value for declared input %q", d.Name)
		}
		enc, err := EncodeInputValue(d.Kind, v)
		if err != nil {
			return nil, fmt.Errorf("runner: input %q: %w", d.Name, err)
		}
		resolved[d.Name] = enc
	}
	return resolved, nil
}

// EncodeInputValue checks one raw value against its kind and returns
// the path-safe replacement: kind shape first, then per-segment
// percent-encoding (values can never smuggle separators or escapes).
func EncodeInputValue(kind, v string) (string, error) {
	if len(v) == 0 {
		return "", fmt.Errorf("value is required")
	}
	if len(v) > spec.MaxInputValueBytes {
		return "", fmt.Errorf("value exceeds %d bytes", spec.MaxInputValueBytes)
	}
	switch kind {
	case spec.InputIntegerID:
		if !rxIntegerID.MatchString(v) {
			return "", fmt.Errorf("integer id %q must be a positive integer", v)
		}
		return v, nil
	case spec.InputSegment:
		if !validPathSeg(v) {
			return "", fmt.Errorf("segment %q is not a single safe path segment", v)
		}
		return url.PathEscape(v), nil
	case spec.InputScopedName:
		segs := strings.Split(v, "/")
		if len(segs) != 2 {
			return "", fmt.Errorf("scoped name %q must be exactly scope/name", v)
		}
		for _, s := range segs {
			if !validPathSeg(s) {
				return "", fmt.Errorf("scoped name %q has an invalid scope or name segment", v)
			}
		}
		return url.PathEscape(segs[0]) + "/" + url.PathEscape(segs[1]), nil
	default:
		return "", fmt.Errorf("unknown input kind %q", kind)
	}
}

// validPathSeg reports whether s is one safe path segment: constrained
// charset, no separators, never a dot-segment.
func validPathSeg(s string) bool {
	return rxPathSeg.MatchString(s) && s != "." && s != ".."
}
