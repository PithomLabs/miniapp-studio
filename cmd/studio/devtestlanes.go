package main

// Test lanes (P7-4, review §G): Normal (routine gate), Extended
// (expensive, required pre-release), Quarantined-investigation
// (temporarily excluded ONLY with owner + reason + issue +
// evidence + expiry). A quarantine is never a pass; critical
// security/tenancy/fencing/idempotency/recovery/migration proofs
// can never sit here indefinitely — expiry is mechanically
// enforced (an expired entry fails the gate until renewed or the
// test is fixed). T2: declared-hosted skips are orthogonal (they
// run in the narrow Neon suite, not in any local lane).

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Lane is a test's execution lane.
type Lane int

const (
	LaneNormal Lane = iota
	LaneExtended
	LaneQuarantined
)

// LaneEntry assigns one test-name pattern to a non-normal lane.
// Quarantined entries MUST carry owner/reason/issue/evidence/expiry
// (enforced by TestLaneRegistryValid).
type LaneEntry struct {
	Pattern  string // regexp matched against "package TestName"
	Lane     Lane
	Owner    string
	Reason   string
	Issue    string
	Evidence string
	Expiry   string // YYYY-MM-DD; past expiry fails the gate
}

// laneRegistry is the complete non-normal set. EMPTY unless a test
// has proven it needs a lane with written justification — the
// default state after P7-4 triage (no test currently qualifies:
// all local failures were fixed at root cause, and hosted-only
// tests use the T2: mechanism instead).
var laneRegistry = []LaneEntry{}

// LanesFor partitions test names for a --lane flag value.
func lanesSkipPattern(lane string, now time.Time) (string, error) {
	var pats []string
	for _, e := range laneRegistry {
		if e.Lane == LaneQuarantined {
			exp, err := time.Parse("2006-01-02", e.Expiry)
			if err != nil {
				return "", fmt.Errorf("lane registry: %q has bad expiry %q", e.Pattern, e.Expiry)
			}
			if !now.Before(exp.Add(24 * time.Hour)) {
				return "", fmt.Errorf("lane registry: quarantine %q expired %s (renew with justification or fix the test — expired quarantine fails closed)", e.Pattern, e.Expiry)
			}
		}
		switch lane {
		case "normal":
			if e.Lane != LaneNormal {
				pats = append(pats, e.Pattern)
			}
		case "extended":
			if e.Lane == LaneQuarantined {
				pats = append(pats, e.Pattern)
			}
		case "all":
		default:
			return "", fmt.Errorf("unknown --lane %q (want normal|extended|all)", lane)
		}
	}
	if len(pats) == 0 {
		return "", nil
	}
	sort.Strings(pats)
	return "(" + strings.Join(pats, ")|(") + ")", nil
}

// validateLaneRegistry enforces entry hygiene (called by tests and
// at runner startup for early failure).
func validateLaneRegistry(now time.Time) error {
	for _, e := range laneRegistry {
		if e.Lane == LaneNormal {
			return fmt.Errorf("lane registry: %q listed as Normal (normal is the default; list only exceptions)", e.Pattern)
		}
		if _, err := regexp.Compile(e.Pattern); err != nil {
			return fmt.Errorf("lane registry: bad pattern %q: %w", e.Pattern, err)
		}
		if e.Lane == LaneQuarantined {
			for field, v := range map[string]string{"owner": e.Owner, "reason": e.Reason, "issue": e.Issue, "evidence": e.Evidence, "expiry": e.Expiry} {
				if strings.TrimSpace(v) == "" {
					return fmt.Errorf("lane registry: quarantine %q missing %s", e.Pattern, field)
				}
			}
			exp, err := time.Parse("2006-01-02", e.Expiry)
			if err != nil {
				return fmt.Errorf("lane registry: %q bad expiry: %w", e.Pattern, err)
			}
			if !now.Before(exp.Add(24 * time.Hour)) {
				return fmt.Errorf("lane registry: quarantine %q expired %s", e.Pattern, e.Expiry)
			}
		}
	}
	return nil
}
