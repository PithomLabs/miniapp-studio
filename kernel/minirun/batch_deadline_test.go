package minirun

import (
	"testing"
	"time"
)

// TestCallerBindingDeadline pins the §2b precedence table's binding
// rule: caller deadline present and not after start+MaxDuration
// (binding-or-tie wins for the caller) -> caller semantics at the
// loop-top arm; policy bound strictly earliest -> BatchTimeoutError.
func TestCallerBindingDeadline(t *testing.T) {
	start := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	maxDur := time.Minute
	cases := []struct {
		name       string
		parent     time.Time
		hasParent  bool
		maxDur     time.Duration
		wantCaller bool
	}{
		{"no parent deadline", time.Time{}, false, maxDur, false},
		{"parent strictly before policy bound", start.Add(30 * time.Second), true, maxDur, true},
		{"parent tied with policy bound", start.Add(maxDur), true, maxDur, true},
		{"parent after policy bound", start.Add(2 * maxDur), true, maxDur, false},
		{"parent at start, tiny policy bound", start, true, time.Second, true},
		{"parent just after policy bound", start.Add(maxDur + time.Nanosecond), true, maxDur, false},
	}
	for _, c := range cases {
		if got := callerBindingDeadline(c.parent, c.hasParent, start, c.maxDur); got != c.wantCaller {
			t.Errorf("%s: callerBindingDeadline=%v, want %v", c.name, got, c.wantCaller)
		}
	}
}
