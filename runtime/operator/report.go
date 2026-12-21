package operator

// PH4-03 operator explanation report.
//
// Renders one Evidence record in a fixed section order:
// Operation → Decision → Approval → Effect → Revision → Readback → Gaps.
// It states observed facts only; unavailable or inferred information is
// listed under Gaps, and an execution that did not run is never rendered as
// success. Every free-text value passes through safeLine again at the output
// boundary (defense in depth over the collector's sanitization).

import (
	"fmt"
	"strings"
)

// ReportText is the rendered report. String lets the CLI print it as text
// instead of JSON.
type ReportText string

func (r ReportText) String() string { return string(r) }

// Report renders the explanation for one Evidence record deterministically.
func Report(ev *Evidence) ReportText {
	if ev == nil {
		return ReportText("evidence: absent (no record)\n")
	}
	var b strings.Builder
	line := func(format string, args ...any) {
		b.WriteString(safeLine(fmt.Sprintf(format, args...)))
		b.WriteByte('\n')
	}
	op := ev.Operation
	line("operation %s/%s/%s class=%s verdict=%s", op.Tenant, op.Operation, op.LogicalKey, op.Class, ev.Verdict)
	if op.ExecRef != "" {
		line("  exec-ref %s pinned-version=%d initiated-by=%s", op.ExecRef, op.PinnedVersion, op.InitiatedBy)
	}
	if op.InputFingerprint != "" {
		line("  input-fingerprint %s definition-fingerprint %s", op.InputFingerprint, op.DefinitionFP)
	}
	if ev.Flow != nil {
		f := ev.Flow
		wait := f.WaitChannel
		if f.WaitTimer != nil {
			wait = f.WaitTimer.UTC().Format("2006-01-02T15:04:05Z")
		}
		line("flow %s status=%s pointer=%d attempts=%d fence=%d wait=%s correlation=%s",
			f.WorkflowID, f.Status, f.NextStep, f.Attempts, f.Fence, wait, f.CorrelationID)
		for _, s := range f.Steps {
			line("  step %s status=%s attempts=%d result-bytes=%d", s.Name, s.Status, s.Attempts, s.Bytes)
			if s.Error != "" {
				line("    step-error %s", s.Error)
			}
		}
		for _, sig := range sortedSignalKeys(f.Signals) {
			line("  signal %s unconsumed=%d", sig, f.Signals[sig])
		}
		for _, e := range f.Expiries {
			line("  expiry %s", e)
		}
		for _, a := range f.Adoptions {
			line("  adoption %s", a)
		}
	} else {
		line("flow absent (Class A command or no durable execution at the snapshot)")
	}
	line("decisions %d", len(ev.Decisions))
	for _, d := range ev.Decisions {
		line("  decision effect=%s attempt=%d principal=%s grant-version=%d request-digest=%s",
			d.EffectID, d.Attempt, d.Principal, d.GrantVersion, d.RequestDigest)
	}
	line("approvals flow=%d class-a=%d studio=%d (studio-reachable=%v)",
		len(ev.Approvals.Flow), len(ev.Approvals.ClassA), len(ev.Approvals.Studio), ev.Approvals.Reached)
	for _, a := range ev.Approvals.Flow {
		accepted := "no"
		if a.AcceptedAt != nil {
			accepted = a.AcceptedAt.UTC().Format("2006-01-02T15:04:05Z")
		}
		line("  approval.flow signal=%s subject=%s@%d digest=%s requested-by=%s accepted=%s",
			a.Signal, a.SubjectID, a.SubjectRevision, a.Digest, a.RequestedBy, accepted)
	}
	for _, a := range ev.Approvals.ClassA {
		consumed := "no"
		if a.ConsumedAt != nil {
			consumed = a.ConsumedAt.UTC().Format("2006-01-02T15:04:05Z")
		}
		line("  approval.class-a id=%s principal=%s subject=%s@%d permission=%s consumed=%s expires=%s",
			a.ApprovalID, a.Principal, a.SubjectID, a.Revision, a.Permission, consumed,
			a.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z"))
	}
	for _, a := range ev.Approvals.Studio {
		line("  approval.studio id=%s subject=%s state=%s approver=%s", a.ID, a.SubjectID, a.State, a.Approver)
	}
	for _, d := range ev.Deliveries {
		line("  delivery signal=%s event=%s decision=%s", d.Signal, d.EventID, d.Decision)
	}
	line("effects %d", len(ev.Effects))
	for _, e := range ev.Effects {
		line("  effect %s state=%s version=%d correlation=%s", e.EffectID, e.State, e.Version, e.Correlation)
		for _, a := range e.Attempts {
			line("    attempt %d state=%s close-evidence-bytes=%d sha=%s",
				a.Attempt, a.State, a.CloseEvidenceBytes, a.CloseEvidenceSHA)
		}
		for _, r := range e.Receipts {
			line("    receipt %d outcome=%s actor=%s evidence-bytes=%d sha=%s capability=%s",
				r.Attempt, r.Outcome, r.Actor, r.EvidenceBytes, r.EvidenceSHA, r.Capability)
		}
	}
	rev := ev.Revision
	line("revision operation=%d durable-pointer=%d durable-attempts=%d",
		rev.OperationVersion, rev.DurablePointer, rev.DurableAttempts)
	for _, e := range rev.EffectVersions {
		line("  revision.effect %s version=%d state=%s", e.EffectID, e.Version, e.State)
	}
	for _, a := range rev.ApprovalRevisions {
		line("  revision.approval %s %s revision=%d consumed=%v", a.Kind, a.Reference, a.Revision, a.Consumed)
	}
	line("retries kernel-attempts=%d durable-attempts=%d river-jobs=%d",
		ev.Retries.KernelAttempts, ev.Retries.DurableAttempts, len(ev.Retries.RiverAttempts))
	for _, j := range ev.Retries.RiverAttempts {
		line("  river job=%d kind=%s state=%s attempts=%d", j.ID, j.Kind, j.State, j.Attempts)
		if j.Error != "" {
			line("    river-error %s", j.Error)
		}
	}
	line("readback %d (payloads never rendered)", len(ev.Readback))
	for _, r := range ev.Readback {
		line("  readback %s %s bytes=%d sha=%s capability=%s correlation=%s",
			r.Source, r.Reference, r.Bytes, r.SHA256, r.Capability, r.Correlation)
	}
	line("gaps %d", len(ev.Gaps))
	for _, g := range ev.Gaps {
		line("  gap %s", g)
	}
	return ReportText(b.String())
}

func sortedSignalKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
