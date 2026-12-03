// Package geninput is the model-facing generation input contract:
// the application semantics an LLM must supply for Studio to build a
// MiniappSpec deterministically. It is deliberately much smaller than
// MiniappSpec — structure, versions, defaults, and assembly belong to
// the Go builder (genbuild), never to the model.
//
// Decode is strict (unknown fields rejected); requiredness comes from
// the explicit RequiredJSONFields table (never omitempty inference),
// enforced both-directions by removal cross-check tests mirroring the
// spec package pattern.
package geninput

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// ContractVersion versions the GenerationInput contract itself
// (distinct from MiniappSpec's schemaVersion).
const ContractVersion = "geninput/v1"

// MaxInputBytes bounds one GenerationInput document.
const MaxInputBytes = 256 << 10

// GenerationInput is everything the model decides: capabilities,
// workflows, data mappings, UI composition, and logical connections.
// Identifiers, versions, nesting, defaults, and cross-reference
// indexes are builder-owned.
type GenerationInput struct {
	Capabilities []InputCapability `json:"capabilities"`
	Workflows    []InputWorkflow   `json:"workflows"`
	Data         []InputEntity     `json:"data,omitempty"`
	UI           []InputPage       `json:"ui,omitempty"`
	Connections  []InputConnection `json:"connections,omitempty"`
}

// InputCapability is one business outcome in plain language plus the
// primitive refs implementing it (shape-checked here; resolved by
// the builder against the constructed spec).
type InputCapability struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Uses  []string `json:"uses"`
}

// InputWorkflow is one behavior: ordered steps over declared kinds,
// plus run-value declarations (name→kind) its connector-read path
// templates may reference as ${input.<name>}. Declared inputs do
// NOT feed step args: args resolve only against prior step outputs
// (the builder rejects anything else with an actionable error).
type InputWorkflow struct {
	ID     string            `json:"id"`
	Steps  []InputStep       `json:"steps"`
	Inputs map[string]string `json:"inputs,omitempty"`
}

// InputStep is one model-chosen unit of work. Kind selects the
// closed step vocabulary; only the fields below exist — no method,
// effect, connection, or trigger keys (builder-owned placement).
// Args maps argument names to ${...} references (transform/loop
// data flow); run-value declarations live at workflow level.
type InputStep struct {
	Kind      string            `json:"kind"`
	ID        string            `json:"id,omitempty"`
	Ref       string            `json:"ref,omitempty"`
	Path      string            `json:"path,omitempty"`
	Message   string            `json:"message,omitempty"`
	Condition string            `json:"condition,omitempty"`
	Args      map[string]string `json:"args,omitempty"`
	Output    string            `json:"output,omitempty"`
}

// InputEntity maps one logical collection to its connector source.
// Entities are connector-backed by definition: SourceCapability must
// match a connector-read step's ref or the builder refuses it.
// Miniapps without connectors declare no entities.
type InputEntity struct {
	Name             string       `json:"name"`
	Fields           []InputField `json:"fields"`
	SourceCapability string       `json:"sourceCapability"`
	SourceEntity     string       `json:"sourceEntity"`
}

// InputField is one named, typed attribute.
type InputField struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// InputPage composes one screen from reusable components.
type InputPage struct {
	Title      string           `json:"title"`
	Path       string           `json:"path"`
	Components []InputComponent `json:"components"`
}

// InputComponent instantiates one UI primitive. Per-kind field
// requirements mirror spec's component matrix (table needs
// binding+columns, actions need action targets, etc.).
type InputComponent struct {
	Kind    string   `json:"kind"`
	Title   string   `json:"title,omitempty"`
	Binding string   `json:"binding,omitempty"`
	Columns []string `json:"columns,omitempty"`
	Fields  []string `json:"fields,omitempty"`
	Action  string   `json:"action,omitempty"`
	Target  string   `json:"target,omitempty"`
}

// InputConnection declares one logical connection id. Values are
// opaque registry references only — never secrets, URLs, or
// credentials (secret-scanned like MiniappSpec).
type InputConnection struct {
	ID string `json:"id"`
}

// Closed step-kind vocabulary (mirrors spec step types; the builder
// maps kind→type 1:1 and rejects anything else at input validation).
const (
	KindConnectorRead = "connector-read"
	KindTransform     = "transform"
	KindBranch        = "branch"
	KindBoundedLoop   = "bounded-loop"
	KindNotify        = "notify"
	KindFinish        = "finish"
	KindConfirm       = "confirm"
)

// Closed field-type and component-kind vocabularies (mirror spec).
var (
	FieldTypes     = []string{"string", "integer", "number", "boolean", "date", "object", "array"}
	ComponentKinds = []string{"dashboard", "metric-card", "table", "record-detail", "form",
		"action-button", "chart", "permissions-card", "run-result", "status-panel"}
	StepKinds = []string{KindConnectorRead, KindTransform, KindBranch, KindBoundedLoop,
		KindNotify, KindFinish, KindConfirm}
	InputKinds = []string{"segment", "scoped-name", "integer-id"}
)

// RequiredJSONFields is the canonical requiredness table (see spec
// package pattern): Go type name → required JSON keys. Enforced
// both-directions by TestRequiredTableMatchesValidator.
func RequiredJSONFields() map[string][]string {
	return map[string][]string{
		"GenerationInput": {"capabilities", "workflows"},
		"InputCapability": {"id", "title", "uses"},
		"InputWorkflow":   {"id", "steps"},
		"InputStep":       {"kind"},
		"InputEntity":     {"name", "fields", "sourceCapability", "sourceEntity"},
		"InputField":      {"name", "type"},
		"InputPage":       {"title", "path", "components"},
		"InputComponent":  {"kind"},
		"InputConnection": {"id"},
	}
}

// Error is one input validation diagnostic (code + JSON path +
// message), shaped for correction feedback like spec.Error.
type Error struct {
	Code    string
	Path    string
	Message string
}

func (e Error) Error() string { return e.Code + ": " + e.Path + ": " + e.Message }

var (
	// rxIdent: same charset as spec.rxIdent, stricter length cap
	// (input-lane hygiene): the admission boundary rejects
	// hyphens, so the input lane must fail fast with an actionable
	// path instead of producing specs that die later at
	// spec.Validate. Length cap (64 total) is input-lane DoS
	// hygiene on top of the shared charset (spec itself is
	// unbounded).
	rxIdent   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)
	rxSlug    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,99}$`)
	rxRef     = regexp.MustCompile(`^[A-Za-z0-9_.-]+:[A-Za-z0-9_./-]+$`)
	rxAbsPath = regexp.MustCompile(`^/[^ \t\n]*$`)
	rxOpRef   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*\.[A-Za-z][A-Za-z0-9_.-]*$`)
	rxOutRef  = regexp.MustCompile(`^\$\{[A-Za-z][A-Za-z0-9_-]*(\.[A-Za-z][A-Za-z0-9_-]*)*\}$`)
)

// Validate strictly decodes and checks one GenerationInput document.
// Unknown fields, missing required fields, bad enums, malformed
// identifiers, and empty mandatory lists all fail with path-cited
// diagnostics. Reference RESOLUTION (uses[] → primitives, ref →
// capabilities) happens in the builder, which reports failures as
// input-attributed ResolveErrors (retryable correction), never as
// builder defects.
func Validate(raw []byte) (*GenerationInput, []Error) {
	var errs []Error
	add := func(path, format string, args ...any) {
		errs = append(errs, Error{Code: "E_INPUT", Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if len(raw) == 0 || len(raw) > MaxInputBytes {
		add("$", "input must be 1-%d bytes", MaxInputBytes)
		return nil, errs
	}
	var in GenerationInput
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		add("$", "strict decode: %v", err)
		return nil, errs
	}
	if dec.More() {
		add("$", "trailing data after JSON document")
		return nil, errs
	}
	inSet := func(list []string, v string) bool {
		for _, s := range list {
			if s == v {
				return true
			}
		}
		return false
	}
	if len(in.Capabilities) == 0 {
		add("capabilities", "must declare at least one capability")
	}
	seenCap := map[string]bool{}
	for i := range in.Capabilities {
		c := &in.Capabilities[i]
		p := fmt.Sprintf("capabilities[%d]", i)
		if !rxSlug.MatchString(c.ID) {
			add(p+".id", "must be a lowercase slug")
		} else if seenCap[c.ID] {
			add(p+".id", "duplicate capability %q", c.ID)
		}
		seenCap[c.ID] = true
		if strings.TrimSpace(c.Title) == "" {
			add(p+".title", "must be non-empty")
		}
		if len(c.Uses) == 0 {
			add(p+".uses", "must map to at least one primitive ref")
		}
		for j, u := range c.Uses {
			if !rxRef.MatchString(u) {
				add(fmt.Sprintf("%s.uses[%d]", p, j), "must look like kind:target")
			}
		}
	}
	if len(in.Workflows) == 0 {
		add("workflows", "must declare at least one workflow")
	}
	seenWf := map[string]bool{}
	for i := range in.Workflows {
		w := &in.Workflows[i]
		p := fmt.Sprintf("workflows[%d]", i)
		if !rxIdent.MatchString(w.ID) {
			add(p+".id", "must be an identifier")
		} else if seenWf[w.ID] {
			add(p+".id", "duplicate workflow %q", w.ID)
		}
		seenWf[w.ID] = true
		if len(w.Steps) == 0 {
			add(p+".steps", "must declare at least one step")
		}
		for name, kind := range w.Inputs {
			if !rxIdent.MatchString(name) {
				add(p+".inputs", "input name %q must be an identifier", name)
			}
			if !inSet(InputKinds, kind) {
				add(p+".inputs", "input %q kind %q must be segment|scoped-name|integer-id", name, kind)
			}
		}
		seenStep := map[string]bool{}
		for j := range w.Steps {
			checkInputStep(p, j, &w.Steps[j], seenStep, add, inSet)
		}
	}
	for i := range in.Data {
		e := &in.Data[i]
		p := fmt.Sprintf("data[%d]", i)
		if !rxIdent.MatchString(e.Name) {
			add(p+".name", "must be an identifier")
		}
		if len(e.Fields) == 0 {
			add(p+".fields", "must declare at least one field")
		}
		for j := range e.Fields {
			fp := fmt.Sprintf("%s.fields[%d]", p, j)
			if !rxIdent.MatchString(e.Fields[j].Name) {
				add(fp+".name", "must be an identifier")
			}
			if !inSet(FieldTypes, e.Fields[j].Type) {
				add(fp+".type", "unknown field type %q", e.Fields[j].Type)
			}
		}
		if !rxOpRef.MatchString(e.SourceCapability) {
			add(p+".sourceCapability", "must name a connector operation like <connection>.<operation>")
		}
		if !rxIdent.MatchString(e.SourceEntity) {
			add(p+".sourceEntity", "must be an identifier")
		}
	}
	for i := range in.UI {
		pg := &in.UI[i]
		p := fmt.Sprintf("ui[%d]", i)
		if strings.TrimSpace(pg.Title) == "" {
			add(p+".title", "must be non-empty")
		}
		if !rxAbsPath.MatchString(pg.Path) {
			add(p+".path", "must be an absolute path")
		}
		if len(pg.Components) == 0 {
			add(p+".components", "must declare at least one component")
		}
		for j := range pg.Components {
			cp := fmt.Sprintf("%s.components[%d]", p, j)
			if !inSet(ComponentKinds, pg.Components[j].Kind) {
				add(cp+".kind", "unknown component kind %q", pg.Components[j].Kind)
			}
		}
	}
	seenConn := map[string]bool{}
	for i := range in.Connections {
		cp := fmt.Sprintf("connections[%d]", i)
		if !rxIdent.MatchString(in.Connections[i].ID) {
			add(cp+".id", "must be an identifier")
		} else if seenConn[in.Connections[i].ID] {
			add(cp+".id", "duplicate connection %q", in.Connections[i].ID)
		}
		seenConn[in.Connections[i].ID] = true
	}
	for i := range in.UI {
		checkInputComponent(fmt.Sprintf("ui[%d]", i), &in.UI[i], add)
	}
	return &in, errs
}

// checkInputStep enforces kind + per-kind presence and SHAPE.
// Reference RESOLUTION (ref→capability, condition/output→prior
// steps) happens in the builder, which reports misses as
// input-attributed ResolveErrors (retryable correction), never
// builder defects.
func checkInputStep(p string, j int, s *InputStep, seen map[string]bool, add func(string, string, ...any), inSet func([]string, string) bool) {
	sp := fmt.Sprintf("%s.steps[%d]", p, j)
	if !inSet(StepKinds, s.Kind) {
		add(sp+".kind", "unknown step kind %q", s.Kind)
		return
	}
	// Optional explicit id: stable handle for business-uses
	// cross-references (transform:<id>, condition:<id>). Unnamed
	// steps get positional s1/s2/... from the builder.
	if s.ID != "" {
		if !rxIdent.MatchString(s.ID) {
			add(sp+".id", "must be an identifier")
		} else if seen[s.ID] {
			add(sp+".id", "duplicate step id %q", s.ID)
		}
		seen[s.ID] = true
	}
	for name, arg := range s.Args {
		if !rxIdent.MatchString(name) {
			add(sp+".args", "argument name %q must be an identifier", name)
		}
		if !rxOutRef.MatchString(arg) {
			add(sp+".args", "argument %q must look like ${name} or ${name.field}", name)
		}
	}
	if s.Output != "" && !rxIdent.MatchString(s.Output) {
		add(sp+".output", "must be an identifier")
	}
	switch s.Kind {
	case KindConnectorRead:
		if !rxOpRef.MatchString(s.Ref) {
			add(sp+".ref", "connector-read requires a ref like <connection>.<operation>")
		}
		if !rxAbsPath.MatchString(s.Path) {
			add(sp+".path", "connector-read requires an absolute path template")
		}
	case KindTransform:
		if len(s.Args) == 0 {
			add(sp+".args", "transform requires at least one argument")
		}
		if s.Output == "" {
			add(sp+".output", "transform requires an output name")
		}
	case KindBranch:
		if !rxOutRef.MatchString(s.Condition) {
			add(sp+".condition", "branch requires a condition reference like ${output}")
		}
	case KindBoundedLoop:
		if len(s.Args) == 0 {
			add(sp+".args", "bounded loop requires a collection argument")
		}
		if s.Output == "" {
			add(sp+".output", "bounded loop requires an output name")
		}
	case KindNotify, KindFinish, KindConfirm:
		if strings.TrimSpace(s.Message) == "" {
			add(sp+".message", "%s requires a message", s.Kind)
		}
	}
}

// checkInputComponent enforces the per-kind component matrix,
// mirroring spec's matrix (binding/columns/fields/action by kind).
func checkInputComponent(p string, pg *InputPage, add func(string, string, ...any)) {
	for j := range pg.Components {
		c := &pg.Components[j]
		cp := fmt.Sprintf("%s.components[%d]", p, j)
		switch c.Kind {
		case "table", "record-detail", "metric-card", "chart", "permissions-card":
			if c.Binding == "" {
				add(cp+".binding", "%s requires a binding", c.Kind)
			}
		}
		if c.Kind == "table" && len(c.Columns) == 0 {
			add(cp+".columns", "table requires at least one column")
		}
		if (c.Kind == "form" || c.Kind == "action-button") && c.Action == "" {
			add(cp+".action", "%s requires an action workflow", c.Kind)
		}
		if c.Target != "" && !rxAbsPath.MatchString(c.Target) {
			add(cp+".target", "must be an absolute path")
		}
	}
}
