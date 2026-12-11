package admit

// G3-05 tightening semantics (V3 §18): classify what a policy
// registry change means for existing admissions. Five classes —
// warn, block-new, rebuild-required, bounded-grandfather (explicit
// expiry required), revoke-stop (critical). Silent grandfathering
// is rejected: a grandfather entry without a future expiry is an
// error, never a pass. Pure function over registry snapshots;
// callers (release tooling, G3-09 framework:check composition)
// supply old/new registries and any grandfather grants.

import (
	"fmt"
	"sort"
	"strings"
	"time"

	stpolicy "github.com/PithomLabs/miniapp-studio/policy"
)

// TighteningClass is one of the five V3 tightening classes.
type TighteningClass string

const (
	TightenWarn               TighteningClass = "warn"
	TightenBlockNew           TighteningClass = "block-new"
	TightenRebuildRequired    TighteningClass = "rebuild-required"
	TightenBoundedGrandfather TighteningClass = "bounded-grandfather"
	TightenRevokeStop         TighteningClass = "revoke-stop"
)

// GrandfatherEntry permits one policy's tightening to remain
// bounded-grandfathered until Expires (exclusive). Zero Expires is
// silent grandfathering and is rejected.
type GrandfatherEntry struct {
	PolicyID string
	Expires  time.Time
}

// TighteningDecision records the class + reason for one changed
// policy.
type TighteningDecision struct {
	PolicyID string
	Class    TighteningClass
	Reason   string
}

func guaranteeRank(g string) int {
	switch g {
	case "typed":
		return 3
	case "detected":
		return 2
	case "bounded":
		return 1
	}
	return 0
}

func sameRecord(a, b stpolicy.EXRecord) bool {
	return a.Version == b.Version && a.Invariant == b.Invariant &&
		a.Severity == b.Severity && a.Guarantee == b.Guarantee &&
		a.Enforced == b.Enforced &&
		a.Enforcement.Mechanism == b.Enforcement.Mechanism &&
		a.Enforcement.Symbol == b.Enforcement.Symbol &&
		strings.Join(a.NegativeTests, ",") == strings.Join(b.NegativeTests, ",") &&
		strings.Join(a.LCStages, ",") == strings.Join(b.LCStages, ",") &&
		strings.Join(a.Roles, ",") == strings.Join(b.Roles, ",") &&
		strings.Join(a.Targets, ",") == strings.Join(b.Targets, ",")
}

func severityRank(s string) int {
	switch s {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	}
	return 0
}

// ClassifyTightening diffs old -> new registry and classifies each
// changed policy. Errors (returned alongside decisions) cover
// malformed grandfather entries: missing policy reference, zero or
// past expiry. Classification table (first matching row wins):
//
//	removed policy                              -> revoke-stop
//	added, rollout=warn                         -> warn
//	added, otherwise                            -> block-new
//	changed + grandfather entry (unexpired)     -> bounded-grandfather
//	changed + grandfather entry (expired/zero)  -> block-new + error
//	changed, critical + (enforced flip or
//	  guarantee downgrade)                      -> revoke-stop
//	changed, binding or negative tests changed -> rebuild-required
//	changed, severity increased                 -> block-new
//	changed, anything else (incl. loosening)    -> warn
//
// Grandfathering never waives revoke-stop.
func ClassifyTightening(oldReg, newReg stpolicy.EXRegistry, grandfather []GrandfatherEntry, now time.Time) ([]TighteningDecision, []string) {
	var errs []string
	gf := map[string]GrandfatherEntry{}
	for _, g := range grandfather {
		if strings.TrimSpace(g.PolicyID) == "" {
			errs = append(errs, "tightening: grandfather entry without policy ID (silent grandfathering rejected)")
			continue
		}
		if g.Expires.IsZero() {
			errs = append(errs, fmt.Sprintf("tightening: grandfather for %s has no expiry (silent grandfathering rejected)", g.PolicyID))
			continue
		}
		gf[g.PolicyID] = g
	}
	oldByID := map[string]stpolicy.EXRecord{}
	for _, p := range oldReg.Policies {
		oldByID[p.ID] = p
	}
	newByID := map[string]stpolicy.EXRecord{}
	for _, p := range newReg.Policies {
		newByID[p.ID] = p
	}
	var decisions []TighteningDecision
	ids := map[string]bool{}
	for id := range oldByID {
		ids[id] = true
	}
	for id := range newByID {
		ids[id] = true
	}
	sortedIDs := make([]string, 0, len(ids))
	for id := range ids {
		sortedIDs = append(sortedIDs, id)
	}
	sort.Strings(sortedIDs)
	for _, id := range sortedIDs {
		oldRec, hadOld := oldByID[id]
		newRec, hasNew := newByID[id]
		switch {
		case hadOld && !hasNew:
			decisions = append(decisions, TighteningDecision{id, TightenRevokeStop,
				"policy removed — enforcement dropped; running workloads must stop and be re-admitted"})
		case !hadOld && hasNew:
			if newRec.Rollout == string(TightenWarn) {
				decisions = append(decisions, TighteningDecision{id, TightenWarn, "new policy is advisory (rollout=warn)"})
			} else {
				decisions = append(decisions, TighteningDecision{id, TightenBlockNew, "new policy blocks new admissions until compliant"})
			}
		case hadOld && hasNew && !sameRecord(oldRec, newRec):
			decisions = append(decisions, classifyChanged(id, oldRec, newRec, gf, now, &errs))
		}
	}
	sort.Strings(errs)
	return decisions, errs
}

func classifyChanged(id string, oldRec, newRec stpolicy.EXRecord, gf map[string]GrandfatherEntry, now time.Time, errs *[]string) TighteningDecision {
	enforcedFlip := !oldRec.Enforced && newRec.Enforced
	guaranteeDowngrade := guaranteeRank(newRec.Guarantee) < guaranteeRank(oldRec.Guarantee)
	bindingChanged := oldRec.Enforcement.Mechanism != newRec.Enforcement.Mechanism ||
		oldRec.Enforcement.Symbol != newRec.Enforcement.Symbol ||
		strings.Join(oldRec.NegativeTests, ",") != strings.Join(newRec.NegativeTests, ",")
	revokeStop := newRec.Severity == "critical" && (enforcedFlip || guaranteeDowngrade)
	if entry, ok := gf[id]; ok {
		if revokeStop {
			return TighteningDecision{id, TightenRevokeStop,
				"critical tightening (enforced flip or guarantee downgrade); grandfathering cannot waive revoke-stop"}
		}
		if !entry.Expires.After(now) {
			*errs = append(*errs, fmt.Sprintf("tightening: grandfather for %s expired at %s", id, entry.Expires.Format(time.RFC3339)))
			return TighteningDecision{id, TightenBlockNew, "grandfather expired — new admissions blocked until compliant"}
		}
		return TighteningDecision{id, TightenBoundedGrandfather,
			fmt.Sprintf("grandfathered until %s (explicit expiry, no silent extension)", entry.Expires.Format(time.RFC3339))}
	}
	switch {
	case revokeStop:
		return TighteningDecision{id, TightenRevokeStop, "critical tightening (enforced flip or guarantee downgrade)"}
	case bindingChanged:
		return TighteningDecision{id, TightenRebuildRequired, "enforcement binding or negative proof changed — rebuild/re-admit required"}
	case severityRank(newRec.Severity) > severityRank(oldRec.Severity):
		return TighteningDecision{id, TightenBlockNew, "severity increased — new admissions blocked until compliant"}
	default:
		return TighteningDecision{id, TightenWarn, "non-tightening or loosening change"}
	}
}
