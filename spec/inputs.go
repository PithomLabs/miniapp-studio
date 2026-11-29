// Package spec run-input support: ${input.<name>} path templates.
//
// A connector-read step path may embed declared run inputs, e.g.
// "/repos/${input.repo}/actions/runs/${input.run_id}/jobs". Static
// validation proves the template safe (sentinel substitution +
// allowlist); runtime resolution kind-validates, encodes, and
// re-checks every concrete path. Both layers share this parser so
// "valid" means the same thing in both.
package spec

import (
	"fmt"
	"strings"
)

// MaxInputValueBytes bounds a single input value (and TotalInputBytes
// all of them) so a hostile caller cannot blow memory via inputs.
const (
	MaxInputValueBytes = 256
	MaxInputsPerRun    = 32
)

// InputPlaceholderPrefix is the literal opening every path template
// reference; the remainder is an input name plus "}".
const InputPlaceholderPrefix = "${input."

// InputRef is one parsed ${input.<name>} occurrence: the declared
// input name plus the exact literal token to substitute.
type InputRef struct {
	Name  string
	Token string
}

// ParseInputRefs extracts the ${input.*} references in a step path,
// in order. It rejects malformed placeholders (unclosed, empty name,
// non-identifier name) and — in paths — any other ${...} form, so a
// typo cannot silently survive as a literal path segment.
func ParseInputRefs(path string) ([]InputRef, error) {
	var refs []InputRef
	rest := path
	for {
		i := strings.Index(rest, "${")
		if i < 0 {
			return refs, nil
		}
		if !strings.HasPrefix(rest[i:], InputPlaceholderPrefix) {
			return nil, fmt.Errorf("unsupported placeholder in path %q: only ${input.<name>} is allowed", path)
		}
		name := rest[i+len(InputPlaceholderPrefix):]
		end := strings.IndexByte(name, '}')
		if end < 0 {
			return nil, fmt.Errorf("unclosed ${input.*} placeholder in path %q", path)
		}
		name = name[:end]
		if !rxIdent.MatchString(name) {
			return nil, fmt.Errorf("invalid input name %q in path %q (must be an identifier)", name, path)
		}
		refs = append(refs, InputRef{Name: name, Token: InputPlaceholderPrefix + name + "}"})
		rest = rest[i+len(InputPlaceholderPrefix)+end+1:]
	}
}

// SentinelForInput returns the static-validation substitute for an
// input kind: a value with the same segment structure as every valid
// runtime value, so template allowlist checks prove concrete safety.
// The caller guarantees kind is one of the declared Input* consts.
func SentinelForInput(kind string) string {
	if kind == InputScopedName {
		return "o/r"
	}
	if kind == InputIntegerID {
		return "1"
	}
	return "s"
}

// SubstituteInputs replaces each parsed token with its resolved value.
// refs must come from ParseInputRefs on the same template; resolved
// maps input name → encoded value segment(s).
func SubstituteInputs(template string, refs []InputRef, resolved map[string]string) string {
	out := template
	for _, r := range refs {
		out = strings.ReplaceAll(out, r.Token, resolved[r.Name])
	}
	return out
}
