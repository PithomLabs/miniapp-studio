package envelope

import "fmt"

// PlanSchemaVersion is the only accepted studio-plan version.
const PlanSchemaVersion = "studio-plan/v1"

// PlanGenerator identifies the plan author. Identity, not authority.
type PlanGenerator struct {
	Harness string `json:"harness"`
	Version string `json:"version"`
	Sprite  string `json:"sprite"`
}

// PlanTarget is the planned build target. COMPLETION: table gives repo
// as a scalar, so repo stays a non-empty string (no format enforced).
type PlanTarget struct {
	Repo       string `json:"repo"`
	BaseBranch string `json:"baseBranch"`
	BaseSHA    string `json:"baseSha"`
}

// PlanSkill selects one skill with provenance. COMPLETION: trust is a
// required non-empty label; the label vocabulary is undefined in-tree.
type PlanSkill struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
	Trust   string `json:"trust"`
}

// PlanTools is the allowlist-form tool contract. No deploy permission is
// expressible: the closed field set has no deploy key by construction.
type PlanTools struct {
	Allowed  []string `json:"allowed"`
	Network  []string `json:"network"`
	Packages []string `json:"packages"`
}

// PlanTaskDag carries dependency structure. COMPLETION: node/edge element
// schemas are unspecified; elements must be non-empty objects.
type PlanTaskDag struct {
	Nodes []any `json:"nodes"`
	Edges []any `json:"edges"`
}

// PlanBudget carries integer ceilings. Per the frozen table it has no
// expiry (unlike task budgets).
type PlanBudget struct {
	Bytes        *int64 `json:"bytes,omitempty"`
	Tokens       *int64 `json:"tokens,omitempty"`
	Milliseconds *int64 `json:"milliseconds,omitempty"`
	Counts       *int64 `json:"counts,omitempty"`
}

// PlanRetryPolicy bounds retries. COMPLETION: "bounded + named" reads as
// a required name plus a non-negative maximum (0 = no retries).
type PlanRetryPolicy struct {
	Name       string `json:"name"`
	MaxRetries int64  `json:"maxRetries"`
}

// Plan is one studio-plan/v1 generator artifact.
type Plan struct {
	SchemaVersion      string          `json:"schemaVersion"`
	PlanID             string          `json:"planId"`
	Revision           string          `json:"revision"`
	ParentRevision     string          `json:"parentRevision"`
	TaskID             string          `json:"taskId"`
	PromptBundleDigest string          `json:"promptBundleDigest"`
	Generator          PlanGenerator   `json:"generator"`
	Objective          string          `json:"objective"`
	InScope            []string        `json:"inScope"`
	OutOfScope         []string        `json:"outOfScope"`
	Assumptions        []string        `json:"assumptions"`
	Unknowns           []string        `json:"unknowns"`
	Questions          []string        `json:"questions"`
	Acceptance         []string        `json:"acceptance"`
	Target             PlanTarget      `json:"target"`
	Design             []any           `json:"design"`
	TaskDag            PlanTaskDag     `json:"taskDag"`
	Skills             []PlanSkill     `json:"skills"`
	Tools              PlanTools       `json:"tools"`
	Budgets            PlanBudget      `json:"budgets"`
	RetryPolicy        PlanRetryPolicy `json:"retryPolicy"`
	TestStrategy       any             `json:"testStrategy"`
	Risks              []string        `json:"risks"`
	Rollback           any             `json:"rollback"`
	Authorizes         string          `json:"authorizes"`
	DoesNotAuthorize   string          `json:"doesNotAuthorize"`
}

// checkEvidenceValue enforces the "mixed" rule: a non-empty string or a
// non-empty object. COMPLETION: emptiness refused per "evidence expected".
func checkEvidenceValue(fail failFunc, path string, v any) {
	switch t := v.(type) {
	case string:
		if t == "" {
			fail(ESchema, path, "want non-empty string or object")
		}
	case map[string]any:
		if len(t) == 0 {
			fail(ESchema, path, "want non-empty string or object")
		}
	default:
		fail(ESchema, path, "want non-empty string or object")
	}
}

// checkObjectArray requires non-empty objects per element.
func checkObjectArray(fail failFunc, path string, vs []any) {
	for i, v := range vs {
		m, ok := v.(map[string]any)
		if !ok || len(m) == 0 {
			fail(ESchema, fmt.Sprintf("%s[%d]", path, i), "want non-empty object")
		}
	}
}

// ValidatePlan strict-validates one studio-plan/v1 document.
func ValidatePlan(raw []byte) (*Plan, []Error) {
	var p Plan
	if err := decodeStrict(raw, &p); err != nil {
		return nil, []Error{{Code: ESchema, Path: "$", Message: err.Error()}}
	}
	var errs []Error
	fail := func(code Code, path, format string, args ...any) {
		errs = append(errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if p.SchemaVersion != PlanSchemaVersion {
		fail(ESchemaVersion, "$.schemaVersion", "want exactly %q", PlanSchemaVersion)
	}
	requireString(fail, "$.planId", p.PlanID)
	requireString(fail, "$.revision", p.Revision)
	// ParentRevision stays optional: revision 1 has no parent by construction.
	if !isUUID7(p.TaskID) {
		fail(ESchema, "$.taskId", "want uuid7")
	}
	if !isHex64(p.PromptBundleDigest) {
		fail(ESchema, "$.promptBundleDigest", "want lowercase hex sha256")
	}
	requireString(fail, "$.generator.harness", p.Generator.Harness)
	requireString(fail, "$.generator.version", p.Generator.Version)
	requireString(fail, "$.generator.sprite", p.Generator.Sprite)
	requireString(fail, "$.objective", p.Objective)
	checkStringArray(fail, "$.inScope", p.InScope)
	checkStringArray(fail, "$.outOfScope", p.OutOfScope)
	checkStringArray(fail, "$.assumptions", p.Assumptions)
	checkStringArray(fail, "$.unknowns", p.Unknowns)
	checkStringArray(fail, "$.questions", p.Questions)
	checkStringArray(fail, "$.acceptance", p.Acceptance)
	requireString(fail, "$.target.repo", p.Target.Repo)
	requireString(fail, "$.target.baseBranch", p.Target.BaseBranch)
	if !isSHA(p.Target.BaseSHA) {
		fail(ESchema, "$.target.baseSha", "want lowercase hex sha")
	}
	checkObjectArray(fail, "$.design", p.Design)
	checkObjectArray(fail, "$.taskDag.nodes", p.TaskDag.Nodes)
	checkObjectArray(fail, "$.taskDag.edges", p.TaskDag.Edges)
	for i, s := range p.Skills {
		base := fmt.Sprintf("$.skills[%d]", i)
		requireString(fail, base+".id", s.ID)
		requireString(fail, base+".version", s.Version)
		if !isHex64(s.Digest) {
			fail(ESchema, base+".digest", "want lowercase hex sha256")
		}
		requireString(fail, base+".trust", s.Trust)
	}
	checkStringArray(fail, "$.tools.allowed", p.Tools.Allowed)
	checkStringArray(fail, "$.tools.network", p.Tools.Network)
	checkStringArray(fail, "$.tools.packages", p.Tools.Packages)
	checkBudgetUnit(fail, "$.budgets.bytes", p.Budgets.Bytes)
	checkBudgetUnit(fail, "$.budgets.tokens", p.Budgets.Tokens)
	checkBudgetUnit(fail, "$.budgets.milliseconds", p.Budgets.Milliseconds)
	checkBudgetUnit(fail, "$.budgets.counts", p.Budgets.Counts)
	requireString(fail, "$.retryPolicy.name", p.RetryPolicy.Name)
	if p.RetryPolicy.MaxRetries < 0 {
		fail(ESchema, "$.retryPolicy.maxRetries", "must be >= 0")
	}
	checkEvidenceValue(fail, "$.testStrategy", p.TestStrategy)
	checkStringArray(fail, "$.risks", p.Risks)
	checkEvidenceValue(fail, "$.rollback", p.Rollback)
	requireString(fail, "$.authorizes", p.Authorizes)
	requireString(fail, "$.doesNotAuthorize", p.DoesNotAuthorize)
	if len(errs) > 0 {
		return nil, errs
	}
	return &p, nil
}
