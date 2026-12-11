package admit

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// adrRecordMarkers are the required §9A–G section headers of a DBOS
// evaluation record (TB2 §6 shape; the §7 backfill is the format precedent).
// Presence is mechanical; the verdicts' content is human-judged at review
// and never auto-approved. Approver identity rides the approval flow, not
// the record (a future ADR amendment may add an explicit Approver field).
var adrRecordMarkers = []string{
	"A. Business requirement", "B. Execution characteristics",
	"C. Failure analysis", "D. Existing alternatives", "E. DBOS benefits",
	"F. Accidental complexity", "G. Decision",
}

// adrDecisionValues is the closed decision set a record must name one of.
var adrDecisionValues = []string{"REJECT", "DEFER", "PILOT", "ADOPT", "RETIRE"}

// maxADRRecordBytes caps ADR record reads (records are kilobytes; the
// cap fails hostile oversized submissions before allocation).
const maxADRRecordBytes = 1 << 20

// checkSubstrate enforces the Technology Boundary §4 matrix on manifest
// workflows, unconditionally (manifest-only; needs no spec):
//
//   - substrate + database presence (fail-closed when missing)
//   - matrix membership per class (every matrix leg has an implemented
//     runtime: RT4 flipped River, RTD4 flipped PG-native D; no pending
//     legs remain)
//   - DBOS ADR-reference requirement with record-completeness verification
//   - unknown-substrate fail-closed
//
// Invalid classes are skipped (manifest/class owns them). Per-class
// operational attestations (idempotency/retry/recovery/progress declarations)
// are deferred to follow-up schema work (TB6 evidence; not silently dropped).
func checkSubstrate(m Manifest, srcDir string) []Finding {
	var out []Finding
	for i := range m.Workflows {
		w := &m.Workflows[i]
		switch w.Class {
		case "A", "B", "C", "D":
		default:
			continue
		}
		if w.Substrate == "" {
			out = append(out, Finding{File: "miniapp.json", Rule: "substrate/missing",
				Message: fmt.Sprintf("workflow %q declares class %s but no substrate", w.ID, w.Class),
				Fix:     "declare substrate go|river|dbos|pgnative matching the approved matrix"})
		}
		if w.Database == "" && w.Role != Role2a && w.Role != RoleUIEdge {
			// EX-13: 2a/ui-edge workflows hold no DB authority and
			// must NOT declare one (checkRoleTarget rejects it);
			// every other classified workflow requires neon.
			out = append(out, Finding{File: "miniapp.json", Rule: "substrate/database",
				Message: fmt.Sprintf("workflow %q declares no database substrate", w.ID),
				Fix:     `declare "database": "neon" (the only supported value)`})
		} else if w.Database != "" && w.Database != "neon" {
			msg := fmt.Sprintf("workflow %q declares database %q; only neon is supported", w.ID, w.Database)
			switch w.Database {
			case "mpg", "fly-managed-postgres", "managed-postgres", "fly-postgres":
				msg = fmt.Sprintf("workflow %q declares database %q; Fly Managed Postgres is prohibited by name (Neon only, ADR-004)", w.ID, w.Database)
			}
			out = append(out, Finding{File: "miniapp.json", Rule: "substrate/database",
				Message: msg,
				Fix:     "use Neon PostgreSQL or request an Owner policy amendment"})
		}
		switch w.Substrate {
		case "", "go", "river", "dbos", "pgnative":
		default:
			out = append(out, Finding{File: "miniapp.json", Rule: "substrate/unknown",
				Message: fmt.Sprintf("workflow %q declares unknown substrate %q", w.ID, w.Substrate),
				Fix:     "declare go|river|dbos|pgnative; new substrates need Owner approval"})
			continue
		}
		out = append(out, checkMatrixPair(w, srcDir)...)
	}
	return out
}

// checkMatrixPair enforces class×substrate membership. Callers guarantee a
// valid class and a known-or-empty substrate.
func checkMatrixPair(w *WorkflowDecl, srcDir string) []Finding {
	ok := func() []Finding { return nil }
	mismatch := func() []Finding {
		return []Finding{{File: "miniapp.json", Rule: "substrate/mismatch",
			Message: fmt.Sprintf("workflow %q: class %s with substrate %q violates the approved matrix",
				w.ID, w.Class, w.Substrate),
			Fix: "align (class, substrate) with Technology Boundary Policy §3: " +
				"A+go, B+river, C+river|dbos-with-ADR, D+pgnative|dbos-with-ADR"}}
	}
	switch w.Class + "+" + w.Substrate {
	case "A+go":
		return ok()
	case "B+river", "C+river":
		return ok() // RT4: adapter implemented; code leg enforces markers

	case "C+dbos", "D+dbos":
		return checkADRRef(w, srcDir)
	case "D+pgnative":
		return ok() // RTD4: runtime implemented; code leg enforces markers
	case "A+":
		return ok() // presence already reported substrate/missing
	case "B+", "C+", "D+":
		return ok() // presence already reported substrate/missing
	default:
		return mismatch()
	}
}

// checkADRRef requires a submission-relative evaluation record for DBOS
// substrates and verifies its completeness markers. Content verdicts stay
// human-judged; this check proves the record exists and is shaped.
func checkADRRef(w *WorkflowDecl, srcDir string) []Finding {
	if w.ADRRef == "" {
		return []Finding{{File: "miniapp.json", Rule: "substrate/adr-missing",
			Message: fmt.Sprintf("workflow %q uses dbos substrate without an ADR evaluation reference", w.ID),
			Fix:     "complete an ADR-001 evaluation (docs/adr/0003-*) and reference its record via adr_ref"}}
	}
	// Parent traversal and absolute paths are rejected outright (I2): a
	// ".." ref must fail even when its anchored target would resolve.
	for _, seg := range strings.Split(filepath.ToSlash(w.ADRRef), "/") {
		if seg == ".." {
			return adrUnreadable(w, "parent traversal in reference")
		}
	}
	if filepath.IsAbs(w.ADRRef) {
		return adrUnreadable(w, "absolute path")
	}
	// Anchoring at "/" before Clean keeps the final path inside srcDir.
	// Symlink escapes are rejected below by the regular-file requirement.
	clean := filepath.Clean("/" + w.ADRRef)
	if clean == "/" {
		return adrUnreadable(w, "empty path")
	}
	rel, err := filepath.Rel("/", clean)
	if err != nil {
		return adrUnreadable(w, "unresolvable path")
	}
	full := filepath.Join(srcDir, rel)
	if !strings.HasPrefix(full, filepath.Clean(srcDir)+string(filepath.Separator)) && full != filepath.Clean(srcDir) {
		return adrUnreadable(w, "path escapes the submission")
	}
	fi, err := os.Lstat(full)
	if err != nil || !fi.Mode().IsRegular() {
		return adrUnreadable(w, "record is missing or not a regular file")
	}
	// Lstat above sees only the final component, but the read below
	// would follow an escaping intermediate symlink: resolve and
	// confine every component. Both sides resolve (srcDir itself may
	// sit under a symlink, e.g. TMPDIR on macOS).
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return adrUnreadable(w, "record path unresolvable")
	}
	root, err := filepath.EvalSymlinks(srcDir)
	if err != nil {
		return adrUnreadable(w, "submission root unresolvable")
	}
	if resolved != root && !strings.HasPrefix(resolved, root+string(filepath.Separator)) {
		return adrUnreadable(w, "path escapes the submission")
	}
	// Bounded read: records are kilobytes; cap before allocating so a
	// hostile submission cannot exhaust memory via a giant record.
	// (Residual TOCTOU — swap between Lstat and read — matches the
	// pre-existing posture; full confinement needs openat2.)
	f, err := os.Open(resolved)
	if err != nil {
		return adrUnreadable(w, "record unreadable")
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxADRRecordBytes+1))
	if err != nil {
		return adrUnreadable(w, "record unreadable")
	}
	if len(raw) > maxADRRecordBytes {
		return adrUnreadable(w, "record exceeds size limit")
	}
	var missing []string
	for _, marker := range adrRecordMarkers {
		if !strings.Contains(string(raw), marker) {
			missing = append(missing, marker)
		}
	}
	decided := false
	for _, v := range adrDecisionValues {
		if strings.Contains(string(raw), v) {
			decided = true
			break
		}
	}
	if !decided {
		missing = append(missing, "decision value (REJECT|DEFER|PILOT|ADOPT|RETIRE)")
	}
	if len(missing) != 0 {
		return []Finding{{File: "miniapp.json", Rule: "substrate/adr-incomplete",
			Message: fmt.Sprintf("workflow %q ADR record %q lacks: %s",
				w.ID, w.ADRRef, strings.Join(missing, ", ")),
			Fix: "complete §9A–G sections and a closed-set decision per docs/adr/0003-* §6"}}
	}
	return nil
}

func adrUnreadable(w *WorkflowDecl, why string) []Finding {
	return []Finding{{File: "miniapp.json", Rule: "substrate/adr-unreadable",
		Message: fmt.Sprintf("workflow %q ADR reference %q rejected: %s", w.ID, w.ADRRef, why),
		Fix:     "reference a submission-relative regular record file"}}
}
