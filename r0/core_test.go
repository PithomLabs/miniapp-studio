package r0

import "testing"

func TestAutomationLifecycle(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     bool
	}{
		{"draft", "validated", true},
		{"draft", "retired", true},
		{"draft", "active", false},
		{"validated", "active", true},
		{"validated", "draft", true},
		{"active", "suspended", true},
		{"active", "deprecated", true},
		{"active", "draft", false},
		{"suspended", "active", true},
		{"suspended", "retired", true},
		{"deprecated", "retired", true},
		{"deprecated", "active", false},
		{"retired", "draft", false},
		{"retired", "retired", false},
	} {
		if got := AutomationState(tc.from).CanTransition(AutomationState(tc.to)); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestRunLifecycle(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     bool
	}{
		{"created", "running", true},
		{"created", "cancelled", true},
		{"running", "suspended", true},
		{"running", "completed", true},
		{"running", "failed", true},
		{"running", "created", false},
		{"suspended", "running", true},
		{"suspended", "completed", false},
		{"completed", "running", false},
		{"failed", "running", false},
		{"cancelled", "running", false},
		{"expired", "running", false},
	} {
		if got := RunState(tc.from).CanTransition(RunState(tc.to)); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
	for _, s := range []RunState{RunCompleted, RunFailed, RunCancelled, RunExpired} {
		if !s.IsTerminal() {
			t.Errorf("%s should be terminal", s)
		}
	}
	for _, s := range []RunState{RunCreated, RunRunning, RunSuspended} {
		if s.IsTerminal() {
			t.Errorf("%s should not be terminal", s)
		}
	}
}

func TestStepLifecycle(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     bool
	}{
		{"pending", "running", true},
		{"pending", "skipped", true},
		{"pending", "succeeded", false},
		{"running", "succeeded", true},
		{"running", "failed", true},
		{"running", "pending", false},
		{"succeeded", "running", false},
		{"failed", "pending", false},
		{"skipped", "running", false},
	} {
		if got := StepState(tc.from).CanTransition(StepState(tc.to)); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}
