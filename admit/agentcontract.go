package admit

// Agent-ready capability contract (ARD-2): a DESCRIPTIVE projection
// of declarations that already exist elsewhere (API v3 registrations,
// MCP framework tools, provider capabilities, skills, validators).
//
// This file deliberately imports no other Studio package: callers
// (cmd/studio) extract descriptors from each authority and hand them
// in. The contract is never consulted for authorization; a structural
// test in the CLI layer enforces that no authz/decide path reads it.
//
// Determinism: every slice is sorted before rendering, and schemas are
// held as decoded Go values so encoding/json emits map keys in sorted
// order. The digest is therefore stable across input ordering.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// AgentContractVersion is the contract schema version. It tracks the
// admission contract version so an agent can match the contract to the
// validator set that produced it.
const AgentContractVersion = AdmitVersion

// Capability kinds.
const (
	CapKindFrameworkTool      = "framework_tool"
	CapKindMiniappOperation   = "miniapp_operation"
	CapKindProviderCapability = "provider_capability"
)

// Operation classes (API v3 A/B/C/D).
const (
	AgentClassA = "A"
	AgentClassB = "B"
	AgentClassC = "C"
	AgentClassD = "D"
)

// Effect classes. "consequential" is the irreversible/high-risk class;
// reversible ordinary writes stay "write".
const (
	EffectRead          = "read"
	EffectWrite         = "write"
	EffectConsequential = "consequential"
)

// Approval requirements.
const (
	ApprovalNone     = "none"
	ApprovalRequired = "required"
	ApprovalFlow     = "flow"
)

// Idempotency expectations.
const (
	IdempotencyNone       = "none"
	IdempotencyKeyed      = "keyed"
	IdempotencyLogicalKey = "logical_key"
)

// Revision/fencing expectations.
const (
	RevisionNone     = "none"
	RevisionExpected = "expected"
	RevisionFenced   = "fenced"
)

// Readback expectations.
const (
	ReadbackNone     = "none"
	ReadbackRecorded = "recorded"
)

// AgentCapability describes one callable capability. Fields mirror the
// contract elements required by the standard; empty optional fields are
// omitted from JSON.
type AgentCapability struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Version     string   `json:"version"`
	APIVersion  string   `json:"api_version"`
	Class       string   `json:"class,omitempty"`
	Effect      string   `json:"effect"`
	Approval    string   `json:"approval"`
	AuthScope   string   `json:"auth_scope,omitempty"`
	Idempotency string   `json:"idempotency"`
	Revision    string   `json:"revision"`
	Readback    string   `json:"readback"`
	Budget      string   `json:"budget,omitempty"`
	Projection  []string `json:"projection,omitempty"`
	// Sharing lists the operation IDs allowed to receive this capability's
	// data (derived from Uses). It is descriptive; runtime enforcement is
	// fx's Uses allowlist plus tenant isolation.
	Sharing      []string `json:"sharing,omitempty"`
	InputSchema  any      `json:"input_schema,omitempty"`
	OutputSchema any      `json:"output_schema,omitempty"`
	Source       string   `json:"source"`
}

// AgentSkill is the agent-facing view of one catalog skill.
type AgentSkill struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	APIV3        bool     `json:"api_v3"`
	Classes      []string `json:"classes,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	Validators   []string `json:"validators,omitempty"`
	Placement    string   `json:"placement,omitempty"`
	Trust        string   `json:"trust,omitempty"`
}

// AgentValidator pins one validator identity available to agents.
type AgentValidator struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// AgentContract is the canonical agent-facing document.
type AgentContract struct {
	Version       string            `json:"version"`
	Serialization string            `json:"serialization"`
	Capabilities  []AgentCapability `json:"capabilities"`
	Skills        []AgentSkill      `json:"skills"`
	Validators    []AgentValidator  `json:"validators"`
}

// BuildAgentContract validates and canonically orders the sections.
func BuildAgentContract(caps []AgentCapability, skills []AgentSkill, validators []AgentValidator) (AgentContract, error) {
	c := AgentContract{
		Version:       AgentContractVersion,
		Serialization: SerializationVersion,
		Capabilities:  append([]AgentCapability{}, caps...),
		Skills:        append([]AgentSkill{}, skills...),
		Validators:    append([]AgentValidator{}, validators...),
	}
	c.normalize()
	if err := c.Validate(); err != nil {
		return AgentContract{}, err
	}
	return c, nil
}

func (c *AgentContract) normalize() {
	for i := range c.Capabilities {
		sort.Strings(c.Capabilities[i].Sharing)
	}
	sort.Slice(c.Capabilities, func(i, j int) bool { return c.Capabilities[i].ID < c.Capabilities[j].ID })
	sort.Slice(c.Skills, func(i, j int) bool { return c.Skills[i].Name < c.Skills[j].Name })
	sort.Slice(c.Validators, func(i, j int) bool { return c.Validators[i].Name < c.Validators[j].Name })
	for i := range c.Skills {
		sort.Strings(c.Skills[i].Classes)
		sort.Strings(c.Skills[i].Capabilities)
		sort.Strings(c.Skills[i].Validators)
	}
}

func oneOf(v string, allowed ...string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

// Validate rejects a contract that an agent could misread: unknown
// enum values, duplicate identities, or missing required metadata.
func (c AgentContract) Validate() error {
	if c.Version == "" {
		return fmt.Errorf("agent contract: version is required")
	}
	if c.Version != AgentContractVersion {
		return fmt.Errorf("agent contract: version %q, want %q", c.Version, AgentContractVersion)
	}
	if c.Serialization != SerializationVersion {
		return fmt.Errorf("agent contract: serialization %q, want %q", c.Serialization, SerializationVersion)
	}
	seen := map[string]bool{}
	opIDs := map[string]bool{}
	for _, cap := range c.Capabilities {
		if cap.Kind == CapKindMiniappOperation {
			opIDs[cap.ID] = true
		}
	}
	for i, cap := range c.Capabilities {
		where := fmt.Sprintf("agent contract: capability[%d] %q", i, cap.ID)
		if cap.ID == "" {
			return fmt.Errorf("%s: id is required", where)
		}
		if seen[cap.ID] {
			return fmt.Errorf("%s: duplicate id", where)
		}
		seen[cap.ID] = true
		if !oneOf(cap.Kind, CapKindFrameworkTool, CapKindMiniappOperation, CapKindProviderCapability) {
			return fmt.Errorf("%s: unknown kind %q", where, cap.Kind)
		}
		if cap.Version == "" {
			return fmt.Errorf("%s: version is required", where)
		}
		if cap.APIVersion == "" {
			return fmt.Errorf("%s: api_version is required", where)
		}
		if cap.APIVersion != "v3" {
			return fmt.Errorf("%s: api_version %q is not the v3 line", where, cap.APIVersion)
		}
		if cap.Class == "" && cap.Kind != CapKindProviderCapability {
			return fmt.Errorf("%s: class is required for %s", where, cap.Kind)
		}
		if cap.Class != "" && !oneOf(cap.Class, AgentClassA, AgentClassB, AgentClassC, AgentClassD) {
			return fmt.Errorf("%s: unknown class %q", where, cap.Class)
		}
		if !oneOf(cap.Effect, EffectRead, EffectWrite, EffectConsequential) {
			return fmt.Errorf("%s: unknown effect %q", where, cap.Effect)
		}
		if !oneOf(cap.Approval, ApprovalNone, ApprovalRequired, ApprovalFlow) {
			return fmt.Errorf("%s: unknown approval %q", where, cap.Approval)
		}
		if !oneOf(cap.Idempotency, IdempotencyNone, IdempotencyKeyed, IdempotencyLogicalKey) {
			return fmt.Errorf("%s: unknown idempotency %q", where, cap.Idempotency)
		}
		if !oneOf(cap.Revision, RevisionNone, RevisionExpected, RevisionFenced) {
			return fmt.Errorf("%s: unknown revision %q", where, cap.Revision)
		}
		if !oneOf(cap.Readback, ReadbackNone, ReadbackRecorded) {
			return fmt.Errorf("%s: unknown readback %q", where, cap.Readback)
		}
		if cap.Source == "" {
			return fmt.Errorf("%s: source is required (no anonymous capabilities)", where)
		}
		shareSeen := map[string]bool{}
		for _, dst := range cap.Sharing {
			if dst == "" || shareSeen[dst] {
				return fmt.Errorf("%s: sharing entry %q is empty or duplicated", where, dst)
			}
			// Sharing names OPERATION IDs (the destinations allowed to
			// receive the data), never capability IDs. An unresolved
			// destination fails closed.
			if !opIDs[dst] {
				return fmt.Errorf("%s: sharing destination %q is not an emitted operation", where, dst)
			}
			shareSeen[dst] = true
		}
		if cap.Effect == EffectRead && (cap.Approval == ApprovalRequired || cap.Approval == ApprovalFlow) {
			return fmt.Errorf("%s: a read capability must not require approval", where)
		}
		// ARD-7: an approval must bind a business revision, and a
		// consequential effect must be revision-checked; metadata that
		// claims consequence without a revision expectation would mislead.
		if cap.Approval != ApprovalNone && cap.Revision == RevisionNone {
			return fmt.Errorf("%s: approval requires a revision/fencing expectation", where)
		}
		if cap.Effect == EffectConsequential && cap.Revision == RevisionNone {
			return fmt.Errorf("%s: consequential effect requires a revision/fencing expectation", where)
		}
	}
	skillNames := map[string]bool{}
	for i, s := range c.Skills {
		if s.Name == "" || s.Version == "" {
			return fmt.Errorf("agent contract: skill[%d]: name and version are required", i)
		}
		if skillNames[s.Name] {
			return fmt.Errorf("agent contract: duplicate skill %q", s.Name)
		}
		skillNames[s.Name] = true
	}
	validatorNames := map[string]bool{}
	for i, v := range c.Validators {
		if v.Name == "" || v.Version == "" {
			return fmt.Errorf("agent contract: validator[%d]: name and version are required", i)
		}
		if validatorNames[v.Name] {
			return fmt.Errorf("agent contract: duplicate validator %q", v.Name)
		}
		validatorNames[v.Name] = true
	}
	// Skill references must resolve against this contract's own
	// authoritative lists: metadata that names a ghost capability or
	// validator would mislead an agent. Both the full namespaced ID
	// (mcp.project_state) and the bare authority name (project_state)
	// are accepted; the alias map is built from real IDs only.
	capAliases := map[string]bool{}
	for id := range seen {
		capAliases[id] = true
		if i := strings.IndexByte(id, '.'); i >= 0 {
			capAliases[id[i+1:]] = true
		}
	}
	for _, s := range c.Skills {
		for _, ref := range s.Capabilities {
			if !capAliases[ref] {
				return fmt.Errorf("agent contract: skill %q references unknown capability %q", s.Name, ref)
			}
		}
		for _, ref := range s.Validators {
			if !validatorNames[ref] {
				return fmt.Errorf("agent contract: skill %q references unknown validator %q", s.Name, ref)
			}
		}
	}
	return nil
}

// MarshalCanonical renders the normalized contract as indented JSON.
func (c AgentContract) MarshalCanonical() ([]byte, error) {
	c.normalize()
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// Digest is the canonical sha256 of the contract (sorted, no whitespace
// sensitivity). It is the value recorded in the toolkit manifest.
func (c AgentContract) Digest() string {
	c.normalize()
	raw, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ContractChange is one compatibility finding between two contracts.
type ContractChange struct {
	Capability string `json:"capability,omitempty"`
	Field      string `json:"field,omitempty"`
	Severity   string `json:"severity"` // breaking | additive
	Message    string `json:"message"`
}

// CompareAgentContracts reports how new differs from old. Additions are
// additive; removals, identity changes, effect/approval/idempotency/
// revision/readback downgrades, schema changes and class/api changes
// are breaking. Callers decide whether breaking changes are allowed.
func CompareAgentContracts(old, new AgentContract) []ContractChange {
	var out []ContractChange
	emit := func(cap, field, severity, msg string) {
		out = append(out, ContractChange{Capability: cap, Field: field, Severity: severity, Message: msg})
	}
	oldCaps := map[string]AgentCapability{}
	for _, c := range old.Capabilities {
		oldCaps[c.ID] = c
	}
	newCaps := map[string]AgentCapability{}
	for _, c := range new.Capabilities {
		newCaps[c.ID] = c
	}
	for id, o := range oldCaps {
		n, ok := newCaps[id]
		if !ok {
			emit(id, "id", "breaking", "capability removed")
			continue
		}
		if n.Version != o.Version {
			emit(id, "version", "breaking", fmt.Sprintf("version changed %q -> %q (agents pin contracts)", o.Version, n.Version))
		}
		if n.APIVersion != o.APIVersion {
			emit(id, "api_version", "breaking", fmt.Sprintf("api version changed %q -> %q", o.APIVersion, n.APIVersion))
		}
		if n.Kind != o.Kind {
			emit(id, "kind", "breaking", fmt.Sprintf("kind changed %q -> %q", o.Kind, n.Kind))
		}
		if n.Class != o.Class {
			emit(id, "class", "breaking", fmt.Sprintf("class changed %q -> %q", o.Class, n.Class))
		}
		if n.Effect != o.Effect {
			emit(id, "effect", "breaking", fmt.Sprintf("effect changed %q -> %q", o.Effect, n.Effect))
		}
		if n.Approval != o.Approval {
			sev := "breaking"
			if rankApproval(n.Approval) < rankApproval(o.Approval) {
				sev = "breaking"
				emit(id, "approval", sev, fmt.Sprintf("SECURITY: approval relaxed %q -> %q", o.Approval, n.Approval))
			} else {
				emit(id, "approval", sev, fmt.Sprintf("approval tightened %q -> %q (callers must adapt)", o.Approval, n.Approval))
			}
		}
		if n.Idempotency != o.Idempotency {
			if rankIdempotency(n.Idempotency) < rankIdempotency(o.Idempotency) {
				emit(id, "idempotency", "breaking", fmt.Sprintf("SECURITY: idempotency relaxed %q -> %q", o.Idempotency, n.Idempotency))
			} else {
				emit(id, "idempotency", "additive", fmt.Sprintf("idempotency strengthened %q -> %q", o.Idempotency, n.Idempotency))
			}
		}
		if n.Revision != o.Revision {
			if rankRevision(n.Revision) < rankRevision(o.Revision) {
				emit(id, "revision", "breaking", fmt.Sprintf("SECURITY: revision check relaxed %q -> %q", o.Revision, n.Revision))
			} else {
				emit(id, "revision", "additive", fmt.Sprintf("revision check strengthened %q -> %q", o.Revision, n.Revision))
			}
		}
		if n.Readback != o.Readback && o.Readback == ReadbackRecorded {
			emit(id, "readback", "breaking", "readback removed")
		}
		if n.AuthScope != o.AuthScope {
			emit(id, "auth_scope", "breaking", fmt.Sprintf("authorization scope changed %q -> %q", o.AuthScope, n.AuthScope))
		}
		if !equalSchema(o.InputSchema, n.InputSchema) {
			emit(id, "input_schema", "breaking", "input schema changed")
		}
		if !equalSchema(o.OutputSchema, n.OutputSchema) {
			emit(id, "output_schema", "breaking", "output schema changed")
		}
	}
	for id := range newCaps {
		if _, ok := oldCaps[id]; !ok {
			emit(id, "id", "additive", "capability added")
		}
	}
	oldSkills := map[string]string{}
	for _, s := range old.Skills {
		oldSkills[s.Name] = s.Version
	}
	newSkills := map[string]string{}
	for _, s := range new.Skills {
		newSkills[s.Name] = s.Version
	}
	for name, v := range oldSkills {
		nv, ok := newSkills[name]
		if !ok {
			emit("", "skill:"+name, "breaking", "skill removed")
		} else if nv != v {
			emit("", "skill:"+name, "breaking", fmt.Sprintf("skill version changed %q -> %q", v, nv))
		}
	}
	for name := range newSkills {
		if _, ok := oldSkills[name]; !ok {
			emit("", "skill:"+name, "additive", "skill added")
		}
	}
	oldVals := map[string]bool{}
	for _, v := range old.Validators {
		oldVals[v.Name] = true
	}
	newVals := map[string]bool{}
	for _, v := range new.Validators {
		newVals[v.Name] = true
	}
	for name := range oldVals {
		if !newVals[name] {
			emit("", "validator:"+name, "breaking", "validator removed")
		}
	}
	for name := range newVals {
		if !oldVals[name] {
			emit("", "validator:"+name, "additive", "validator added")
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Capability != out[j].Capability {
			return out[i].Capability < out[j].Capability
		}
		if out[i].Field != out[j].Field {
			return out[i].Field < out[j].Field
		}
		return out[i].Message < out[j].Message
	})
	return out
}

func rankApproval(v string) int {
	switch v {
	case ApprovalFlow:
		return 2
	case ApprovalRequired:
		return 1
	}
	return 0
}

func rankIdempotency(v string) int {
	switch v {
	case IdempotencyLogicalKey:
		return 2
	case IdempotencyKeyed:
		return 1
	}
	return 0
}

func rankRevision(v string) int {
	switch v {
	case RevisionFenced:
		return 2
	case RevisionExpected:
		return 1
	}
	return 0
}

func equalSchema(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	ja, ea := json.Marshal(a)
	jb, eb := json.Marshal(b)
	if ea != nil || eb != nil {
		return false
	}
	return string(ja) == string(jb)
}
