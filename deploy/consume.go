package deploy

import (
	"fmt"
	"os"
)

// ErrLiveDisabled refuses live Sprite mutations while P1-4
// (independent owner authorization) is unresolved. A PTY-driven
// agent can complete the terminal ceremony, so no terminal-based
// check can authorize live mutations. There is deliberately no
// flag, env var, or config value that overrides this: re-enabling
// live paths requires resolving P1-4 with a genuine out-of-band
// channel, not setting a value. Local-backend rehearsal is
// unaffected (no live resources involved).
var ErrLiveDisabled = errLiveDisabled{}

type errLiveDisabled struct{}

func (errLiveDisabled) Error() string {
	return "deploy: live Sprite mutations disabled pending P1-4 independent owner authorization (see remediation evidence; local target unaffected)"
}

// Consume atomically claims an approval record for one mutation. Under
// the workspace deploy lock it refuses when the consumed marker
// exists, runs verify against live inputs, then creates the marker
// (O_EXCL). Exactly one concurrent consumer wins; a crash between
// claim and mutation burns the approval (re-approval required) rather
// than risking replay. verify failures also burn the claim: inputs
// that fail verification must never authorize a later attempt.
func Consume(workspace, recordPath string, verify func() error) error {
	unlock, err := Lock(workspace)
	if err != nil {
		return err
	}
	defer unlock()
	return ConsumeLocked(recordPath, verify)
}

// ConsumeLocked is Consume without lock management, for callers that
// already hold the workspace lock. Broker mutations claim, select,
// and mutate inside one critical section (P2-7): verify-then-act
// across two separately-locked sections lets a concurrent deploy slip
// a newer release under a stale stop approval. Callers must hold
// Lock(workspace); flock is not reentrant, so never call Consume
// while holding it.
func ConsumeLocked(recordPath string, verify func() error) error {
	marker := recordPath + ".consumed"
	if _, err := os.Lstat(marker); err == nil {
		return fmt.Errorf("deploy: approval already consumed")
	}
	if err := verify(); err != nil {
		// Burn the claim: do not leave a failed verification reusable.
		_ = markConsumed(marker)
		return err
	}
	if err := markConsumed(marker); err != nil {
		return fmt.Errorf("deploy: approval already consumed")
	}
	return nil
}

func markConsumed(marker string) error {
	f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}
