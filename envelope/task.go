package envelope

import "fmt"

// TaskSchemaVersion is the only accepted studio-task version.
const TaskSchemaVersion = "studio-task/v1"

// Task states pinned from roadmap8.md §10.1 (the section contracts.md
// cites). The source calls the list illustrative; additions take a
// contract version, never a quiet edit.
var taskStates = map[string]bool{
	"DISCOVERED": true, "SNAPSHOTTED": true, "UNDERSTANDING": true,
	"NEEDS_CLARIFICATION": true, "PLAN_READY": true,
	"AWAITING_PLAN_APPROVAL": true, "REJECTED": true,
	"REVISION_REQUESTED": true, "PLANNING": true, "CANCELLED": true,
	"APPROVED": true, "IMPLEMENTING": true, "TESTING": true,
	"PR_OPEN": true, "AWAITING_HUMAN_MERGE": true,
	"PR_CHANGES_REQUESTED": true, "PR_CLOSED": true, "MERGED": true,
	"BUILDING_RELEASE": true, "DEPLOYING": true, "DEPLOYED": true,
	"HANDED_OFF": true, "BLOCKED": true, "FAILED": true,
}

// TaskRepo identifies the trusted project repository.
type TaskRepo struct {
	Org        string `json:"org"`
	Name       string `json:"name"`
	BaseBranch string `json:"baseBranch"`
	BaseSHA    string `json:"baseSha"`
}

// TaskPromptBundle binds the exact frozen prompt input.
// COMPLETION: table says "Bundle ID + manifest digest"; keys id/digest.
type TaskPromptBundle struct {
	ID     string `json:"id"`
	Digest string `json:"digest"`
}

// TaskBudget carries integer ceilings plus a required expiry.
type TaskBudget struct {
	Expiry       string `json:"expiry"`
	Bytes        *int64 `json:"bytes,omitempty"`
	Tokens       *int64 `json:"tokens,omitempty"`
	Milliseconds *int64 `json:"milliseconds,omitempty"`
	Counts       *int64 `json:"counts,omitempty"`
}

// Task is one studio-task/v1 orchestrator record.
type Task struct {
	SchemaVersion string           `json:"schemaVersion"`
	TaskID        string           `json:"taskId"`
	Tenant        string           `json:"tenant"`
	Workspace     string           `json:"workspace"`
	Project       string           `json:"project"`
	PromptBundle  TaskPromptBundle `json:"promptBundle"`
	Repo          TaskRepo         `json:"repo"`
	State         string           `json:"state"`
	PlanRevisions []string         `json:"planRevisions"`
	Approvals     []string         `json:"approvals"`
	Budgets       TaskBudget       `json:"budgets"`
	CreatedAt     string           `json:"createdAt"`
	UpdatedAt     string           `json:"updatedAt"`
}

// ValidateTask strict-validates one studio-task/v1 document.
func ValidateTask(raw []byte) (*Task, []Error) {
	var t Task
	if err := decodeStrict(raw, &t); err != nil {
		return nil, []Error{{Code: ESchema, Path: "$", Message: err.Error()}}
	}
	var errs []Error
	fail := func(code Code, path, format string, args ...any) {
		errs = append(errs, Error{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	if t.SchemaVersion != TaskSchemaVersion {
		fail(ESchemaVersion, "$.schemaVersion", "want exactly %q", TaskSchemaVersion)
	}
	if !isUUID7(t.TaskID) {
		fail(ESchema, "$.taskId", "want uuid7")
	}
	requireString(fail, "$.tenant", t.Tenant)
	requireString(fail, "$.workspace", t.Workspace)
	requireString(fail, "$.project", t.Project)
	requireString(fail, "$.promptBundle.id", t.PromptBundle.ID)
	if !isHex64(t.PromptBundle.Digest) {
		fail(ESchema, "$.promptBundle.digest", "want lowercase hex sha256")
	}
	requireString(fail, "$.repo.org", t.Repo.Org)
	requireString(fail, "$.repo.name", t.Repo.Name)
	requireString(fail, "$.repo.baseBranch", t.Repo.BaseBranch)
	if !isSHA(t.Repo.BaseSHA) {
		fail(ESchema, "$.repo.baseSha", "want lowercase hex sha")
	}
	if !taskStates[t.State] {
		fail(ESchema, "$.state", "unknown task state %q", t.State)
	}
	checkStringArray(fail, "$.planRevisions", t.PlanRevisions)
	checkStringArray(fail, "$.approvals", t.Approvals)
	if !isRFC3339UTC(t.Budgets.Expiry) {
		fail(ESchema, "$.budgets.expiry", "want RFC 3339 UTC")
	}
	checkBudgetUnit(fail, "$.budgets.bytes", t.Budgets.Bytes)
	checkBudgetUnit(fail, "$.budgets.tokens", t.Budgets.Tokens)
	checkBudgetUnit(fail, "$.budgets.milliseconds", t.Budgets.Milliseconds)
	checkBudgetUnit(fail, "$.budgets.counts", t.Budgets.Counts)
	if !isRFC3339UTC(t.CreatedAt) {
		fail(ESchema, "$.createdAt", "want RFC 3339 UTC")
	}
	if !isRFC3339UTC(t.UpdatedAt) {
		fail(ESchema, "$.updatedAt", "want RFC 3339 UTC")
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return &t, nil
}
