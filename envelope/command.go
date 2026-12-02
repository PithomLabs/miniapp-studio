package envelope

import "fmt"

// Approval command verbs. Closed set; anything else refuses.
var approvalCommands = map[string]bool{
	"APPROVE_PLAN": true, "REJECT_PLAN": true, "REQUEST_REVISION": true,
	"CANCEL_TASK": true, "PAUSE_TASK": true, "RESUME_TASK": true,
	"ANSWER_QUESTION": true, "ADD_CONTEXT": true,
}

// planTargeted commands bind a plan revision + digest.
var planTargeted = map[string]bool{
	"APPROVE_PLAN": true, "REJECT_PLAN": true, "REQUEST_REVISION": true,
}

var approvalChannels = map[string]bool{"box": true, "slack": true}

// ApprovalRepo identifies the bound repository. COMPLETION: table lists
// "repo" beside "base SHA", so repo is org+name without branch/sha.
type ApprovalRepo struct {
	Org  string `json:"org"`
	Name string `json:"name"`
}

// ApprovalSkill pins one approved skill version. COMPLETION: digest is
// optional (hex when present); id+version always required.
type ApprovalSkill struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest,omitempty"`
}

// ApprovalBudget carries integer ceilings. Expiry binds separately (see
// Expiry): per the table, approval binds "budget" AND "expiry".
type ApprovalBudget struct {
	Bytes        *int64 `json:"bytes,omitempty"`
	Tokens       *int64 `json:"tokens,omitempty"`
	Milliseconds *int64 `json:"milliseconds,omitempty"`
	Counts       *int64 `json:"counts,omitempty"`
}

// ApprovalCommand is one normalized approval-channel command.
type ApprovalCommand struct {
	Command        string          `json:"command"`
	Actor          string          `json:"actor"`
	Channel        string          `json:"channel"`
	Source         string          `json:"source"`
	TaskID         string          `json:"taskId"`
	TargetRevision string          `json:"targetRevision"`
	TargetDigest   string          `json:"targetDigest"`
	Timestamp      string          `json:"timestamp"`
	Evidence       string          `json:"evidence"`
	PromptDigest   string          `json:"promptDigest"`
	Repo           ApprovalRepo    `json:"repo"`
	BaseSHA        string          `json:"baseSha"`
	ActionSet      []string        `json:"actionSet"`
	SkillVersions  []ApprovalSkill `json:"skillVersions"`
	Permissions    []string        `json:"permissions"`
	Budget         ApprovalBudget  `json:"budget"`
	Expiry         string          `json:"expiry"`
}

// bindingPresent reports whether any approval-only binding field is set.
func (c ApprovalCommand) bindingPresent() bool {
	return c.PromptDigest != "" || c.Repo.Org != "" || c.Repo.Name != "" ||
		c.BaseSHA != "" || len(c.ActionSet) > 0 || len(c.SkillVersions) > 0 ||
		len(c.Permissions) > 0 || c.Budget.Bytes != nil || c.Budget.Tokens != nil ||
		c.Budget.Milliseconds != nil || c.Budget.Counts != nil || c.Expiry != ""
}

func validateCommandValue(c ApprovalCommand, base string, fail failFunc) {
	p := func(elem string) string { return base + "." + elem }
	if !approvalCommands[c.Command] {
		fail(ESchema, p("command"), "unknown approval command %q", c.Command)
		return
	}
	requireString(fail, p("actor"), c.Actor)
	if !approvalChannels[c.Channel] {
		fail(ESchema, p("channel"), "want box or slack")
	}
	requireString(fail, p("source"), c.Source)
	if !isUUID7(c.TaskID) {
		fail(ESchema, p("taskId"), "want uuid7")
	}
	// Targets bind plan commands; elsewhere they validate when present.
	// (Command-to-task+revision resolution is runtime behavior, out of
	// schema scope per the frozen table's applicability note.)
	if planTargeted[c.Command] {
		requireString(fail, p("targetRevision"), c.TargetRevision)
		if !isHex64(c.TargetDigest) {
			fail(ESchema, p("targetDigest"), "want lowercase hex sha256")
		}
	} else {
		if c.TargetRevision == "" && c.TargetDigest != "" {
			fail(ESchema, p("targetDigest"), "revision required with digest")
		}
		if c.TargetDigest != "" && !isHex64(c.TargetDigest) {
			fail(ESchema, p("targetDigest"), "want lowercase hex sha256")
		}
	}
	if !isRFC3339UTC(c.Timestamp) {
		fail(ESchema, p("timestamp"), "want RFC 3339 UTC")
	}
	requireString(fail, p("evidence"), c.Evidence)
	if c.Command != "APPROVE_PLAN" {
		if c.bindingPresent() {
			fail(ESchema, base, "approval binding only on APPROVE_PLAN")
		}
		return
	}
	if !isHex64(c.PromptDigest) {
		fail(ESchema, p("promptDigest"), "want lowercase hex sha256")
	}
	requireString(fail, p("repo.org"), c.Repo.Org)
	requireString(fail, p("repo.name"), c.Repo.Name)
	if !isSHA(c.BaseSHA) {
		fail(ESchema, p("baseSha"), "want lowercase hex sha")
	}
	checkStringArray(fail, p("actionSet"), c.ActionSet)
	for i, s := range c.SkillVersions {
		sp := fmt.Sprintf("%s.skillVersions[%d]", base, i)
		requireString(fail, sp+".id", s.ID)
		requireString(fail, sp+".version", s.Version)
		if s.Digest != "" && !isHex64(s.Digest) {
			fail(ESchema, sp+".digest", "want lowercase hex sha256")
		}
	}
	checkStringArray(fail, p("permissions"), c.Permissions)
	checkBudgetUnit(fail, p("budget.bytes"), c.Budget.Bytes)
	checkBudgetUnit(fail, p("budget.tokens"), c.Budget.Tokens)
	checkBudgetUnit(fail, p("budget.milliseconds"), c.Budget.Milliseconds)
	checkBudgetUnit(fail, p("budget.counts"), c.Budget.Counts)
	if !isRFC3339UTC(c.Expiry) {
		fail(ESchema, p("expiry"), "want RFC 3339 UTC")
	}
}

// ValidateCommand strict-validates one approval command document.
func ValidateCommand(raw []byte) (*ApprovalCommand, []Error) {
	var c ApprovalCommand
	if err := decodeStrict(raw, &c); err != nil {
		return nil, []Error{{Code: ESchema, Path: "$", Message: err.Error()}}
	}
	var errs []Error
	fail := func(code Code, path, format string, args ...any) {
		errs = append(errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	validateCommandValue(c, "$", fail)
	if len(errs) > 0 {
		return nil, errs
	}
	return &c, nil
}
