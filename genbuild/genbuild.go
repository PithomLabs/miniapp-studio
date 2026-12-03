// Package genbuild deterministically constructs MiniappSpec from a
// validated GenerationInput. It is a pure function of (input,
// context): structure, versions, identifiers, defaults, and assembly
// are Go-owned; the model supplies only application semantics.
//
// The builder NEVER repairs, coerces, substitutes, or invents:
//   - Unresolvable model-chosen references (business uses,
//     conditions, messages, bindings, actions, op refs) return
//     ResolveError — input-attributed, retryable correction.
//   - Anything else unexpected is a builder defect (programmer
//     error), surfaced distinctly and never retried.
package genbuild

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/geninput"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// BuilderVersion versions the construction rules (recorded in
// provenance; bump when assembly semantics change).
const BuilderVersion = "genbuild/v1"

// MaxLoopIterationsDefault is the platform safety bound stamped on
// every bounded loop. The model never chooses iteration bounds.
const MaxLoopIterationsDefault = 100

// DefaultAppVersion stamps new apps absent an explicit version.
const DefaultAppVersion = "1.0.0"

// BuildContext carries application context: values owned by the
// caller (CLI request), never by the model, never guessed.
type BuildContext struct {
	AppID      string
	Owner      string
	AppVersion string // "" selects DefaultAppVersion
	Now        time.Time
}

// ResolveError attributes an unresolvable model-chosen reference.
// Retryable as input correction — NOT a builder defect.
type ResolveError struct {
	Path   string // input JSON path of the offending reference
	Ref    string
	Reason string
}

func (e *ResolveError) Error() string {
	return fmt.Sprintf("unresolvable reference %s %q: %s", e.Path, e.Ref, e.Reason)
}

// BuildError marks a builder defect: valid input the builder failed
// to construct. Never retried against the model — investigate.
type BuildError struct{ Msg string }

func (e *BuildError) Error() string { return "genbuild: " + e.Msg }

// Build constructs a complete MiniappSpec. Deterministic: identical
// inputs + context yield byte-identical specs (map iteration sorted,
// clock/salt explicit).
//
// Expressiveness boundaries (WU-SPEC, all by design — the builder
// fails with actionable ResolveErrors outside them, never silently):
//   - Triggers: every workflow is stamped trigger:manual; uses-refs
//     must name trigger:manual (v1 admits no other trigger).
//   - Entities describe connector-backed collections only: every
//     SourceCapability must match a connector-read step's ref.
//     Connector-less Miniapps declare no entities; their domain
//     tables are harness implementation detail, not spec entities.
//   - Workflow inputs feed connector-read path templates
//     (${input.<name>}); step args resolve ONLY against prior step
//     outputs. A transform-led workflow must therefore start from a
//     connector-read (or carry no args, like finish).
func Build(in *geninput.GenerationInput, ctx BuildContext) (*spec.MiniappSpec, error) {
	b := &builder{in: in, ctx: ctx}
	return b.build()
}

type builder struct {
	in  *geninput.GenerationInput
	ctx BuildContext
	// Indexes built before resolution.
	ops       map[string]*spec.CapabilityOp // op id → op
	workflows map[string]int                // workflow id → index (dup-checked by input validation)
	entities  map[string]*spec.Entity
	stepIDs   map[string]map[string]string // workflow id → output-or-id → step id
}

func (b *builder) build() (*spec.MiniappSpec, error) {
	if b.ctx.AppID == "" || b.ctx.Owner == "" {
		return nil, &BuildError{Msg: "app id and owner are required context"}
	}
	// Pass 1: capabilities from connector-read refs (sorted for determinism).
	caps, err := b.buildCapabilities()
	if err != nil {
		return nil, err
	}
	// Pass 2: data entities (source capability must exist).
	data, err := b.buildData()
	if err != nil {
		return nil, err
	}
	// Pass 3: workflows (steps, inputs, refs resolved against outputs).
	workflows, err := b.buildWorkflows()
	if err != nil {
		return nil, err
	}
	// Pass 4: business capabilities (uses resolved via spec.ResolvePrimitive).
	business, err := b.buildBusiness(workflows, caps)
	if err != nil {
		return nil, err
	}
	// Pass 5: UI (bindings/actions resolved against data/workflows).
	ui, err := b.buildUI()
	if err != nil {
		return nil, err
	}
	appVersion := b.ctx.AppVersion
	if appVersion == "" {
		appVersion = DefaultAppVersion
	}
	doc := &spec.MiniappSpec{
		App: spec.AppSection{
			ID: b.ctx.AppID, Slug: slugify(b.ctx.AppID), Name: b.ctx.AppID,
			AppVersion: appVersion, Owner: b.ctx.Owner,
		},
		Data:         data,
		UI:           ui,
		Workflows:    workflows,
		Capabilities: spec.CapabilitiesSection{Operations: caps},
		Business:     business,
		Policies:     spec.PoliciesSection{Confirmation: spec.ConfirmPolicy{ExternalWrites: spec.ExternalWritesOff}},
		Fixtures:     b.buildFixtures(workflows),
		Presentation: spec.PresentationSection{Theme: "light"},
		Metadata:     spec.MetadataSection{SchemaVersion: spec.SchemaVersion},
	}
	return doc, nil
}

func slugify(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_' || r == ' ' || r == '.':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	if out == "" {
		out = "app"
	}
	return out
}

// buildCapabilities groups connector-read refs (<connection>.<op>)
// into capability operations. The connection must be declared;
// paths derive as static prefixes of member templates.
func (b *builder) buildCapabilities() ([]spec.CapabilityOp, error) {
	b.ops = map[string]*spec.CapabilityOp{}
	declared := map[string]bool{}
	for _, c := range b.in.Connections {
		declared[c.ID] = true
	}
	type member struct {
		path string
		at   string
	}
	byRef := map[string][]member{}
	var order []string
	for _, w := range b.in.Workflows {
		for j := range w.Steps {
			s := &w.Steps[j]
			if s.Kind != geninput.KindConnectorRead {
				continue
			}
			at := fmt.Sprintf("workflows[%s].steps[%d].ref", w.ID, j)
			conn, _, ok := strings.Cut(s.Ref, ".")
			if !ok || conn == "" {
				return nil, &ResolveError{Path: at, Ref: s.Ref, Reason: "must look like <connection>.<operation>"}
			}
			if !declared[conn] {
				return nil, &ResolveError{Path: at, Ref: s.Ref, Reason: fmt.Sprintf("connection %q not declared", conn)}
			}
			if _, seen := byRef[s.Ref]; !seen {
				order = append(order, s.Ref)
			}
			byRef[s.Ref] = append(byRef[s.Ref], member{path: s.Path, at: at})
		}
	}
	sort.Strings(order)
	ops := []spec.CapabilityOp{}
	for _, ref := range order {
		conn, _, _ := strings.Cut(ref, ".")
		prefixes := map[string]bool{}
		for _, m := range byRef[ref] {
			p := staticPrefix(m.path)
			if p == "" {
				return nil, &ResolveError{Path: m.at, Ref: m.path, Reason: "path template has no static prefix (must anchor before the first placeholder)"}
			}
			// Exact-match semantics: a bare prefix only allows
			// itself, so templates extending beyond it need the
			// /* suffix (validator-admitted form).
			if m.path != p {
				p += "/*"
			}
			prefixes[p] = true
		}
		var paths []string
		for p := range prefixes {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		ops = append(ops, spec.CapabilityOp{
			ID: ref, Connection: conn, Method: spec.MethodGet,
			Paths: paths, Effect: spec.EffectRead,
		})
	}
	for i := range ops {
		b.ops[ops[i].ID] = &ops[i]
	}
	return ops, nil
}

// staticPrefix returns the template portion before the first segment
// containing a placeholder, or "" when unusable. A bare "/" prefix
// would never match (exact-match semantics), so unanchored templates
// fail with ResolveError instead of producing a dead allowlist.
func staticPrefix(template string) string {
	var kept []string
	for _, s := range strings.Split(template, "/") {
		if strings.Contains(s, "${") {
			break
		}
		kept = append(kept, s)
	}
	out := strings.Join(kept, "/")
	if !strings.HasPrefix(out, "/") || out == "/" {
		return ""
	}
	return out
}

func (b *builder) buildData() (spec.DataSection, error) {
	out := spec.DataSection{Entities: []spec.Entity{}}
	b.entities = map[string]*spec.Entity{}
	for i := range b.in.Data {
		e := &b.in.Data[i]
		at := fmt.Sprintf("data[%d].sourceCapability", i)
		if _, ok := b.ops[e.SourceCapability]; !ok {
			return out, &ResolveError{Path: at, Ref: e.SourceCapability, Reason: "unknown connector operation (must match a connector-read ref)"}
		}
		fields := make([]spec.Field, 0, len(e.Fields))
		for _, f := range e.Fields {
			fields = append(fields, spec.Field{Name: f.Name, Type: f.Type})
		}
		out.Entities = append(out.Entities, spec.Entity{
			Name: e.Name, Fields: fields,
			Source: spec.DataSource{Capability: e.SourceCapability, Entity: e.SourceEntity},
		})
	}
	for i := range out.Entities {
		b.entities[out.Entities[i].Name] = &out.Entities[i]
	}
	return out, nil
}

func (b *builder) buildWorkflows() ([]spec.Workflow, error) {
	b.stepIDs = map[string]map[string]string{}
	var out []spec.Workflow
	for _, w := range b.in.Workflows {
		inputs := make([]spec.WorkflowInput, 0, len(w.Inputs))
		names := make([]string, 0, len(w.Inputs))
		for name := range w.Inputs {
			names = append(names, name)
		}
		sort.Strings(names)
		declaredInputs := map[string]bool{}
		for _, name := range names {
			inputs = append(inputs, spec.WorkflowInput{Name: name, Kind: w.Inputs[name]})
			declaredInputs[name] = true
		}
		seenOutputs := map[string]bool{}
		var steps []spec.Step
		for j := range w.Steps {
			s := &w.Steps[j]
			at := fmt.Sprintf("workflows[%s].steps[%d]", w.ID, j)
			id := s.ID
			if id == "" {
				id = fmt.Sprintf("s%d", j+1)
			}
			st := spec.Step{ID: id, Output: s.Output}
			// Arguments resolve against prior outputs for EVERY kind
			// (transform/loop require them; others may carry them).
			if len(s.Args) > 0 {
				st.Input = map[string]string{}
			}
			argNames := make([]string, 0, len(s.Args))
			for name := range s.Args {
				argNames = append(argNames, name)
			}
			sort.Strings(argNames)
			for _, name := range argNames {
				head := refHead(s.Args[name])
				if !seenOutputs[head] {
					return nil, &ResolveError{Path: at + ".args", Ref: s.Args[name], Reason: "argument references unknown prior output"}
				}
				st.Input[name] = s.Args[name]
			}
			switch s.Kind {
			case geninput.KindConnectorRead:
				st.Type = spec.StepConnectorRead
				st.Operation = s.Ref
				st.Path = s.Path
				// Declared-input refs in the template must resolve.
				refs, err := spec.ParseInputRefs(s.Path)
				if err != nil {
					return nil, &ResolveError{Path: at + ".path", Ref: s.Path, Reason: err.Error()}
				}
				for _, r := range refs {
					if !declaredInputs[r.Name] {
						return nil, &ResolveError{Path: at + ".path", Ref: r.Token, Reason: "path references undeclared run input"}
					}
				}
			case geninput.KindTransform:
				st.Type = spec.StepTransform
			case geninput.KindBranch:
				st.Type = spec.StepBranch
				st.Condition = s.Condition
				if head := refHead(s.Condition); !seenOutputs[head] {
					return nil, &ResolveError{Path: at + ".condition", Ref: s.Condition, Reason: "condition references unknown prior output"}
				}
			case geninput.KindBoundedLoop:
				st.Type = spec.StepBoundedLoop
				st.MaxIterations = MaxLoopIterationsDefault
			case geninput.KindNotify:
				st.Type = spec.StepNotify
				st.Message = s.Message
			case geninput.KindFinish:
				st.Type = spec.StepFinish
				st.Message = s.Message
			case geninput.KindConfirm:
				st.Type = spec.StepConfirm
				st.Message = s.Message
			default:
				return nil, &BuildError{Msg: fmt.Sprintf("unknown step kind %q passed input validation", s.Kind)}
			}
			// Message refs resolve against prior outputs (same rule as spec).
			for _, tok := range messageRefs(s.Message) {
				if !seenOutputs[tok] {
					return nil, &ResolveError{Path: at + ".message", Ref: tok, Reason: "message references unknown prior output"}
				}
			}
			steps = append(steps, st)
			if s.Output != "" {
				if seenOutputs[s.Output] {
					return nil, &ResolveError{Path: at + ".output", Ref: s.Output, Reason: "duplicate output name"}
				}
				seenOutputs[s.Output] = true
			}
		}
		out = append(out, spec.Workflow{ID: w.ID, Trigger: spec.Trigger{Type: spec.TriggerManual}, Inputs: wfInputs(inputs), Steps: steps})
	}
	return out, nil
}

// wfInputs converts nil to nil (omitempty parity): workflows without
// run inputs carry no inputs key at all.
func wfInputs(in []spec.WorkflowInput) []spec.WorkflowInput {
	if len(in) == 0 {
		return nil
	}
	return in
}

// refHead extracts the head identifier from a ${...} reference
// ("${rows}" → "rows", "${rows.id}" → "rows").
func refHead(ref string) string {
	inner := strings.TrimPrefix(strings.TrimSuffix(ref, "}"), "${")
	if i := strings.Index(inner, "."); i >= 0 {
		inner = inner[:i]
	}
	return inner
}

// messageRefs extracts ${name} heads from free text using the shared
// spec extractor (single syntax implementation).
func messageRefs(text string) []string {
	var out []string
	for _, tok := range spec.ExtractRefs(text) {
		out = append(out, refHead(tok))
	}
	return out
}

func (b *builder) buildBusiness(workflows []spec.Workflow, caps []spec.CapabilityOp) (spec.BusinessSection, error) {
	var out spec.BusinessSection
	// Partial doc for spec.ResolvePrimitive (business refs resolve
	// against workflows + capabilities).
	partial := &spec.MiniappSpec{Workflows: workflows, Capabilities: spec.CapabilitiesSection{Operations: caps}}
	var list []spec.BusinessCapability
	for _, c := range b.in.Capabilities {
		for _, u := range c.Uses {
			if err := spec.ResolvePrimitive(u, partial); err != nil {
				return out, &ResolveError{Path: "capabilities[" + c.ID + "].uses", Ref: u, Reason: err.Error()}
			}
		}
		list = append(list, spec.BusinessCapability{ID: c.ID, Title: c.Title, Uses: append([]string{}, c.Uses...)})
	}
	out.Capabilities = list
	return out, nil
}

func (b *builder) buildUI() (spec.UISection, error) {
	var out spec.UISection
	if len(b.in.UI) == 0 {
		// Platform default page: the contract requires ≥1 page, so a
		// model that designs no UI still yields a valid shell. No
		// content is invented (empty components, app-derived title).
		return spec.UISection{Pages: []spec.Page{{
			ID: "p1", Title: b.ctx.AppID, Path: "/",
			Components: []spec.Component{},
		}}}, nil
	}
	for i := range b.in.UI {
		pg := &b.in.UI[i]
		at := fmt.Sprintf("ui[%d]", i)
		page := spec.Page{ID: fmt.Sprintf("p%d", i+1), Title: pg.Title, Path: pg.Path}
		for j := range pg.Components {
			c := &pg.Components[j]
			cat := fmt.Sprintf("%s.components[%d]", at, j)
			comp := spec.Component{Type: c.Kind, Title: c.Title, Binding: c.Binding, Action: c.Action, Target: c.Target}
			comp.Columns = append([]string{}, c.Columns...)
			comp.Fields = append([]string{}, c.Fields...)
			// Binding resolution: head must name an entity (queries
			// are not expressible in v1 inputs — see plan).
			if c.Binding != "" {
				head := c.Binding
				if k := strings.Index(head, "."); k >= 0 {
					head = head[:k]
				}
				ent, ok := b.entities[head]
				if !ok {
					return out, &ResolveError{Path: cat + ".binding", Ref: c.Binding, Reason: "unknown entity"}
				}
				fields := map[string]bool{}
				for _, f := range ent.Fields {
					fields[f.Name] = true
				}
				for _, col := range comp.Columns {
					if !fields[col] {
						return out, &ResolveError{Path: cat + ".columns", Ref: col, Reason: fmt.Sprintf("not a field of entity %q", head)}
					}
				}
				for _, f := range comp.Fields {
					if !fields[f] {
						return out, &ResolveError{Path: cat + ".fields", Ref: f, Reason: fmt.Sprintf("not a field of entity %q", head)}
					}
				}
			}
			// Action resolution: must name a workflow.
			if c.Action != "" {
				found := false
				for _, w := range b.in.Workflows {
					if w.ID == c.Action {
						found = true
						break
					}
				}
				if !found {
					return out, &ResolveError{Path: cat + ".action", Ref: c.Action, Reason: "unknown workflow"}
				}
			}
			page.Components = append(page.Components, comp)
		}
		out.Pages = append(out.Pages, page)
	}
	return out, nil
}

// buildFixtures emits one smoke fixture exercising every workflow.
// No model decisions: fixed name, full workflow list, empty inputs.
func (b *builder) buildFixtures(workflows []spec.Workflow) []spec.Fixture {
	var ids []string
	for _, w := range workflows {
		ids = append(ids, w.ID)
	}
	return []spec.Fixture{{Name: "smoke", Workflows: ids}}
}
