package approve

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// CardStatus carries lifecycle state for the review card. Unknown
// phases report honestly ("not_run", "not_started") — never success.
type CardStatus struct {
	Validation string
	Test       string
	Deployment string
	Digest     string
}

// RenderCard writes the human-readable review card in capability
// language only. It takes the full spec for permission derivation
// but prints entity names and capability titles — never operation
// ids, connections, paths, step ids, or primitive kinds. The spec
// must already be validated; resolution failures skip silently
// because validation (not rendering) is the enforcer.
func RenderCard(w io.Writer, s *spec.MiniappSpec, st CardStatus) {
	view := spec.BusinessViewOf(s)
	fmt.Fprintf(w, "%s (v%s)\n\n", spec.SanitizeLine(s.App.Name), spec.SanitizeLine(s.App.AppVersion))
	fmt.Fprintln(w, "It will:")
	for i, c := range view.Capabilities {
		fmt.Fprintf(w, "  %d. %s\n", i+1, spec.SanitizeLine(c.Title))
	}
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Permissions:")
	fmt.Fprintf(w, "  Can read: %s\n", strings.Join(readables(s), ", "))
	fmt.Fprintln(w, "  Can create or modify: nothing — this version only reads data")
	fmt.Fprintln(w, "  Cannot touch: your original documents; it never modifies or deletes source data")
	for _, line := range trustLines(s) {
		fmt.Fprintln(w, "  "+line)
	}
	fmt.Fprintln(w, "  Must ask again when: the spec, permissions, or target changes")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Execution:")
	for _, line := range executionLines(s) {
		fmt.Fprintln(w, "  "+line)
	}
	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "Tenant: %s — all data stays scoped to this tenant\n", spec.SanitizeLine(s.App.Owner))
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Status:")
	fmt.Fprintf(w, "  validation: %s\n", orUnknown(st.Validation))
	fmt.Fprintf(w, "  test: %s\n", orUnknown(st.Test))
	fmt.Fprintf(w, "  deployment: %s\n", orUnknown(st.Deployment))
	if st.Digest != "" {
		fmt.Fprintf(w, "  spec: %.12s\n", st.Digest)
	}
}

// readables lists logical entity names the app reads, sorted.
func readables(s *spec.MiniappSpec) []string {
	set := map[string]bool{}
	for _, e := range s.Data.Entities {
		set[e.Name] = true
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return []string{"nothing"}
	}
	return out
}

// trustLines derives ask-before rows from each capability's effective
// trust modes. Autonomous read-only capabilities need no line.
func trustLines(s *spec.MiniappSpec) []string {
	byOp := map[string]spec.CapabilityOp{}
	for _, op := range s.Capabilities.Operations {
		byOp[op.ID] = op
	}
	var ask, dry []string
	for _, c := range s.Business.Capabilities {
		trust := effectiveCapTrust(c.Uses, byOp)
		switch trust {
		case spec.TrustConfirm:
			ask = append(ask, c.Title)
		case spec.TrustDryRun:
			dry = append(dry, c.Title)
		}
	}
	var lines []string
	if len(ask) > 0 {
		lines = append(lines, "Must ask before: "+strings.Join(sanitizeAll(ask), "; "))
	}
	if len(dry) > 0 {
		lines = append(lines, "Dry-run only (no live data): "+strings.Join(sanitizeAll(dry), "; "))
	}
	return lines
}

// classPhrase renders one execution class in capability language
// (the Class letter stays — the approval binds it — plus a human
// phrase; never the raw field name).
func classPhrase(class string) string {
	switch class {
	case spec.ClassB:
		return "Class B scheduled work"
	case spec.ClassC:
		return "Class C batch work"
	case spec.ClassD:
		return "Class D durable workflow"
	default:
		return "Class A synchronous work"
	}
}

// executionLines derives one execution row per business capability:
// the distinct execution classes and run locations across its
// connector operations, in capability language. Unresolvable refs
// are skipped (validation enforces); capabilities with no resolvable
// operation get no line.
func executionLines(s *spec.MiniappSpec) []string {
	byOp := map[string]spec.CapabilityOp{}
	for _, op := range s.Capabilities.Operations {
		byOp[op.ID] = op
	}
	var lines []string
	for _, c := range s.Business.Capabilities {
		classes := map[string]bool{}
		places := map[string]bool{}
		for _, ref := range c.Uses {
			kind, id, ok := strings.Cut(ref, ":")
			if !ok || kind != spec.PrimConnectorOp {
				continue
			}
			op, ok := byOp[id]
			if !ok {
				continue
			}
			ax := op.EffectiveAxes()
			classes[ax.ExecutionClass] = true
			places[ax.Placement] = true
		}
		if len(classes) == 0 {
			continue
		}
		var cs, ps []string
		for c := range classes {
			cs = append(cs, c)
		}
		for p := range places {
			ps = append(ps, p)
		}
		sort.Strings(cs)
		sort.Strings(ps)
		var phrases []string
		for _, c := range cs {
			phrases = append(phrases, classPhrase(c))
		}
		lines = append(lines, fmt.Sprintf("%s: runs %s on %s",
			spec.SanitizeLine(c.Title), strings.Join(phrases, " + "), strings.Join(ps, "/")))
	}
	return lines
}

// effectiveCapTrust is the strictest trust mode across a capability's
// connector operations: confirm beats dry-run beats autonomous.
// Unresolvable refs are skipped (validation enforces).
func effectiveCapTrust(uses []string, byOp map[string]spec.CapabilityOp) string {
	trust := spec.TrustAutonomous
	for _, ref := range uses {
		kind, id, ok := strings.Cut(ref, ":")
		if !ok || kind != spec.PrimConnectorOp {
			continue
		}
		op, ok := byOp[id]
		if !ok {
			continue
		}
		switch op.EffectiveAxes().TrustMode {
		case spec.TrustConfirm:
			return spec.TrustConfirm
		case spec.TrustDryRun:
			trust = spec.TrustDryRun
		}
	}
	return trust
}

// sanitizeAll applies line sanitizing element-wise (defense in depth:
// titles are validated, but rendering must stay safe regardless).
func sanitizeAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = spec.SanitizeLine(s)
	}
	return out
}

func orUnknown(v string) string {
	if v == "" {
		return "unknown"
	}
	return v
}
