package r0

// AutomationState is the lifecycle of an Automation definition.
// Terminal states (Retired) are immutable; versions never mutate.
type AutomationState string

const (
	AutomationDraft      AutomationState = "draft"
	AutomationValidated  AutomationState = "validated"
	AutomationActive     AutomationState = "active"
	AutomationSuspended  AutomationState = "suspended"
	AutomationDeprecated AutomationState = "deprecated"
	AutomationRetired    AutomationState = "retired"
)

// automationTransitions is the complete legal transition set.
var automationTransitions = map[AutomationState][]AutomationState{
	AutomationDraft:      {AutomationValidated, AutomationRetired},
	AutomationValidated:  {AutomationActive, AutomationDraft, AutomationRetired},
	AutomationActive:     {AutomationSuspended, AutomationDeprecated, AutomationRetired},
	AutomationSuspended:  {AutomationActive, AutomationDeprecated, AutomationRetired},
	AutomationDeprecated: {AutomationRetired},
	AutomationRetired:    {},
}

// CanTransition reports whether an Automation may move from one
// lifecycle state to another.
func (s AutomationState) CanTransition(to AutomationState) bool {
	for _, n := range automationTransitions[s] {
		if n == to {
			return true
		}
	}
	return false
}

// RunState is the lifecycle of one Automation Run. A Run pins its
// Automation version and resolved lock for its entire life.
type RunState string

const (
	RunCreated   RunState = "created"
	RunRunning   RunState = "running"
	RunSuspended RunState = "suspended"
	RunCompleted RunState = "completed"
	RunFailed    RunState = "failed"
	RunCancelled RunState = "cancelled"
	RunExpired   RunState = "expired"
)

var runTransitions = map[RunState][]RunState{
	RunCreated:   {RunRunning, RunCancelled, RunExpired},
	RunRunning:   {RunSuspended, RunCompleted, RunFailed, RunCancelled, RunExpired},
	RunSuspended: {RunRunning, RunCancelled, RunExpired},
	RunCompleted: {},
	RunFailed:    {},
	RunCancelled: {},
	RunExpired:   {},
}

// CanTransition reports whether a Run may move between states.
func (s RunState) CanTransition(to RunState) bool {
	for _, n := range runTransitions[s] {
		if n == to {
			return true
		}
	}
	return false
}

// IsTerminal reports whether no further transition is legal.
func (s RunState) IsTerminal() bool {
	switch s {
	case RunCompleted, RunFailed, RunCancelled, RunExpired:
		return true
	}
	return false
}

// StepState is the lifecycle of one step execution within a Run.
type StepState string

const (
	StepPending   StepState = "pending"
	StepRunning   StepState = "running"
	StepSucceeded StepState = "succeeded"
	StepFailed    StepState = "failed"
	StepSkipped   StepState = "skipped"
)

var stepTransitions = map[StepState][]StepState{
	StepPending:   {StepRunning, StepSkipped},
	StepRunning:   {StepSucceeded, StepFailed, StepSkipped},
	StepSucceeded: {},
	StepFailed:    {},
	StepSkipped:   {},
}

// CanTransition reports whether a step execution may move states.
func (s StepState) CanTransition(to StepState) bool {
	for _, n := range stepTransitions[s] {
		if n == to {
			return true
		}
	}
	return false
}
