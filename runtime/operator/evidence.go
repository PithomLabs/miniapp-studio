package operator

// PH4-01 execution-evidence record (ARD-12).
//
// Evidence is a READ MODEL: it joins facts that already exist in the
// execution stores (intake / command results, durable workflow rows, River
// jobs, kernel journal + attempts + receipts + audit, fx attempt
// authorization, Flow/Class A approvals). It introduces no table, no
// writer and no second ledger; the operator holds the only handle it uses.
//
// Correlation is explicit, never inferred from "same tenant":
//   - operation: exact (tenant, operation, logical key).
//   - flow / durable steps / signals / approvals: exact workflow id, which
//     IS the logical key.
//   - River jobs: exact tenant+operation+key in the job args.
//   - kernel effects / decisions / audit: the effect id is a one-way hash
//     of (tenant, operation, key, site, record). Without the deployed
//     definition source the logical-key link cannot be recomputed, so rows
//     are listed under the operation namespace and labelled
//     "namespace-only" in Correlation. They are never presented as exact.
//
// Disclosure: payload-bearing evidence is never emitted. Readback is
// presence + byte length + digest + (for framed responses) capability id and
// response-schema fingerprint. Free text passes through safeLine/safeText
// (secret-span redaction then terminal sanitization).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/kernel/idempotency"

	"github.com/PithomLabs/miniapp-studio/runtime/fx"
	"github.com/PithomLabs/miniapp-studio/secretspan"
)

// Evidence verdict vocabulary: the record states which of these it can
// prove, never collapsing them.
const (
	EvidenceCompleted  = "completed"
	EvidenceFailed     = "failed"
	EvidenceDenied     = "denied"
	EvidenceUnknown    = "unknown"
	EvidenceIncomplete = "incomplete"
	EvidenceAbsent     = "absent"
)

// Correlation labels for rows whose logical-key link is not recomputable.
const (
	CorrelationExact         = "exact"
	CorrelationNamespaceOnly = "namespace-only"
)

// Evidence is the documented ARD-12 record for one execution.
type Evidence struct {
	Operation  OperationEvidence  `json:"operation"`
	Verdict    string             `json:"verdict"`
	Flow       *FlowEvidence      `json:"flow,omitempty"`
	Events     []EventEvidence    `json:"events"`
	Decisions  []DecisionEvidence `json:"decisions"`
	Approvals  ApprovalEvidence   `json:"approvals"`
	Deliveries []DeliveryEvidence `json:"deliveries"`
	Effects    []EffectEvidence   `json:"effects"`
	Revision   RevisionEvidence   `json:"revision"`
	Retries    RetryEvidence      `json:"retries"`
	Readback   []ReadbackEvidence `json:"readback"`
	Gaps       []string           `json:"gaps"`
}

// OperationEvidence is the execution identity from the intake or Class A
// command record.
type OperationEvidence struct {
	Tenant           string     `json:"tenant"`
	Operation        string     `json:"operation"`
	LogicalKey       string     `json:"logical_key"`
	ExecRef          string     `json:"exec_ref,omitempty"`
	Class            string     `json:"class"`
	Status           string     `json:"status,omitempty"`
	InitiatedBy      string     `json:"initiated_by,omitempty"`
	InputFingerprint string     `json:"input_fingerprint,omitempty"`
	PinnedVersion    int        `json:"pinned_version,omitempty"`
	DefinitionFP     string     `json:"definition_fingerprint,omitempty"`
	CreatedAt        *time.Time `json:"created_at,omitempty"`
}

// FlowEvidence is the durable workflow state (Class D).
type FlowEvidence struct {
	WorkflowID    string         `json:"workflow_id"`
	Kind          string         `json:"kind"`
	Version       string         `json:"version"`
	Status        string         `json:"status"`
	NextStep      int            `json:"next_step"`
	Attempts      int            `json:"attempts"`
	Fence         int64          `json:"fence"`
	WaitChannel   string         `json:"wait_channel,omitempty"`
	WaitTimer     *time.Time     `json:"wait_timer,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	Steps         []StepEvidence `json:"steps"`
	Signals       map[string]int `json:"unconsumed_signals"`
	Expiries      []string       `json:"expiry_signals"`
	Adoptions     []string       `json:"adoptions"`
	CorrelationID string         `json:"correlation_id"`
}

// StepEvidence is one durable step shape (never its result bytes).
type StepEvidence struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Attempts int    `json:"attempts"`
	Bytes    int    `json:"result_bytes"`
	Error    string `json:"error,omitempty"`
}

// EventEvidence is one K4 (kernel) or framework audit row. Details are
// allowlisted keys with sanitized values; unlisted values never appear.
type EventEvidence struct {
	Source      string            `json:"source"`
	ID          string            `json:"id"`
	At          time.Time         `json:"at"`
	Actor       string            `json:"actor"`
	Action      string            `json:"action"`
	Outcome     string            `json:"outcome"`
	Object      string            `json:"object,omitempty"`
	Correlation string            `json:"correlation_id,omitempty"`
	Provenance  string            `json:"provenance,omitempty"`
	Digest      string            `json:"digest,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
}

// DecisionEvidence is one committed attempt authorization.
type DecisionEvidence struct {
	EffectID      string    `json:"effect_id"`
	Attempt       int       `json:"attempt"`
	Principal     string    `json:"principal"`
	GrantVersion  int       `json:"grant_version"`
	RequestDigest string    `json:"request_digest"`
	CreatedAt     time.Time `json:"created_at"`
}

// ApprovalEvidence keeps the three approval representations separate.
type ApprovalEvidence struct {
	Flow    []FlowApprovalEvidence   `json:"flow"`
	ClassA  []ClassAApprovalEvidence `json:"class_a"`
	Studio  []StudioApprovalEvidence `json:"studio"`
	Reached bool                     `json:"studio_reachable"`
}

// FlowApprovalEvidence is one Execb Flow approval binding + accept.
type FlowApprovalEvidence struct {
	Signal           string     `json:"signal"`
	SubjectID        string     `json:"subject_id"`
	SubjectRevision  int64      `json:"subject_revision"`
	Digest           string     `json:"digest"`
	RequestedBy      string     `json:"requested_by"`
	BoundAt          time.Time  `json:"bound_at"`
	AcceptedAt       *time.Time `json:"accepted_at,omitempty"`
	AcceptedRevision *int64     `json:"accepted_revision,omitempty"`
	AcceptedDigest   string     `json:"accepted_digest,omitempty"`
}

// ClassAApprovalEvidence is one reference Class A approval record.
type ClassAApprovalEvidence struct {
	ApprovalID string     `json:"approval_id"`
	Principal  string     `json:"principal"`
	SubjectID  string     `json:"subject_id"`
	Revision   int64      `json:"revision"`
	Digest     string     `json:"digest"`
	Permission string     `json:"permission"`
	ConsumedAt *time.Time `json:"consumed_at,omitempty"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// StudioApprovalEvidence is one Studio control-plane approval request
// (only when that database is reachable).
type StudioApprovalEvidence struct {
	ID        string     `json:"id"`
	SubjectID string     `json:"subject_id"`
	Digest    string     `json:"subject_digest"`
	State     string     `json:"state"`
	Approver  string     `json:"approver,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	DecidedAt *time.Time `json:"decided_at,omitempty"`
}

// DeliveryEvidence is one recorded signal-delivery identity.
type DeliveryEvidence struct {
	Signal    string    `json:"signal"`
	EventID   string    `json:"event_id"`
	ValueFP   string    `json:"value_fingerprint"`
	Decision  string    `json:"decision"`
	DecidedAt time.Time `json:"decided_at"`
}

// EffectEvidence is one kernel journal effect with its attempts, receipts and
// authorization decisions.
type EffectEvidence struct {
	Correlation string            `json:"correlation"`
	Namespace   string            `json:"namespace"`
	EffectID    string            `json:"effect_id"`
	State       string            `json:"state"`
	Version     int64             `json:"version"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Attempts    []AttemptEvidence `json:"attempts"`
	Receipts    []ReceiptEvidence `json:"receipts"`
}

// AttemptEvidence is one K5 attempt record, evidence summarized.
type AttemptEvidence struct {
	Attempt            int       `json:"attempt"`
	State              string    `json:"state"`
	OpenEvidenceBytes  int       `json:"open_evidence_bytes"`
	CloseEvidenceBytes int       `json:"close_evidence_bytes"`
	CloseEvidenceSHA   string    `json:"close_evidence_sha256,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// ReceiptEvidence is one K8 receipt, evidence summarized.
type ReceiptEvidence struct {
	Attempt       int       `json:"attempt"`
	Outcome       string    `json:"outcome"`
	Actor         string    `json:"actor"`
	Digest        string    `json:"digest"`
	At            time.Time `json:"at"`
	EvidenceBytes int       `json:"evidence_bytes"`
	EvidenceSHA   string    `json:"evidence_sha256"`
	Enveloped     bool      `json:"enveloped"`
	Capability    string    `json:"capability,omitempty"`
	SchemaFP      string    `json:"response_schema_fingerprint,omitempty"`
}

// RevisionEvidence keeps every revision meaning separate.
type RevisionEvidence struct {
	OperationVersion  int                `json:"operation_pinned_version"`
	EffectVersions    []EffectRevision   `json:"effect_versions"`
	ApprovalRevisions []ApprovalRevision `json:"approval_revisions"`
	DurablePointer    int                `json:"durable_pointer"`
	DurableAttempts   int                `json:"durable_attempts"`
}

// EffectRevision is one effect's fencing version.
type EffectRevision struct {
	EffectID string `json:"effect_id"`
	Version  int64  `json:"version"`
	State    string `json:"state"`
}

// ApprovalRevision is one approval's subject revision and consumption.
type ApprovalRevision struct {
	Kind      string `json:"kind"`
	Reference string `json:"reference"`
	Revision  int64  `json:"revision"`
	Consumed  bool   `json:"consumed"`
}

// RetryEvidence counts the independent retry authorities.
type RetryEvidence struct {
	KernelAttempts  int            `json:"kernel_attempts"`
	RiverAttempts   []RiverAttempt `json:"river_attempts"`
	DurableAttempts int            `json:"durable_attempts"`
}

// RiverAttempt is one River job's shape (never its args).
type RiverAttempt struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"`
	Queue    string `json:"queue"`
	State    string `json:"state"`
	Attempts int    `json:"attempts"`
	Error    string `json:"error,omitempty"`
}

// ReadbackEvidence describes one recorded result without its bytes.
type ReadbackEvidence struct {
	Source      string `json:"source"`
	Reference   string `json:"reference"`
	Bytes       int    `json:"bytes"`
	SHA256      string `json:"sha256"`
	Enveloped   bool   `json:"enveloped"`
	Capability  string `json:"capability,omitempty"`
	SchemaFP    string `json:"response_schema_fingerprint,omitempty"`
	Correlation string `json:"correlation"`
}

// reportFields is the disclosure allowlist: every exported Evidence-graph
// field must appear here (pinned by a reflection test).
var reportFields = map[string][]string{
	"Evidence":               {"Operation", "Verdict", "Flow", "Events", "Decisions", "Approvals", "Deliveries", "Effects", "Revision", "Retries", "Readback", "Gaps"},
	"OperationEvidence":      {"Tenant", "Operation", "LogicalKey", "ExecRef", "Class", "Status", "InitiatedBy", "InputFingerprint", "PinnedVersion", "DefinitionFP", "CreatedAt"},
	"FlowEvidence":           {"WorkflowID", "Kind", "Version", "Status", "NextStep", "Attempts", "Fence", "WaitChannel", "WaitTimer", "CreatedAt", "UpdatedAt", "Steps", "Signals", "Expiries", "Adoptions", "CorrelationID"},
	"StepEvidence":           {"Name", "Status", "Attempts", "Bytes", "Error"},
	"EventEvidence":          {"Source", "ID", "At", "Actor", "Action", "Outcome", "Object", "Correlation", "Provenance", "Digest", "Details"},
	"DecisionEvidence":       {"EffectID", "Attempt", "Principal", "GrantVersion", "RequestDigest", "CreatedAt"},
	"ApprovalEvidence":       {"Flow", "ClassA", "Studio", "Reached"},
	"FlowApprovalEvidence":   {"Signal", "SubjectID", "SubjectRevision", "Digest", "RequestedBy", "BoundAt", "AcceptedAt", "AcceptedRevision", "AcceptedDigest"},
	"ClassAApprovalEvidence": {"ApprovalID", "Principal", "SubjectID", "Revision", "Digest", "Permission", "ConsumedAt", "ExpiresAt", "CreatedAt"},
	"StudioApprovalEvidence": {"ID", "SubjectID", "Digest", "State", "Approver", "ExpiresAt", "DecidedAt"},
	"DeliveryEvidence":       {"Signal", "EventID", "ValueFP", "Decision", "DecidedAt"},
	"EffectEvidence":         {"Correlation", "Namespace", "EffectID", "State", "Version", "UpdatedAt", "Attempts", "Receipts"},
	"AttemptEvidence":        {"Attempt", "State", "OpenEvidenceBytes", "CloseEvidenceBytes", "CloseEvidenceSHA", "CreatedAt"},
	"ReceiptEvidence":        {"Attempt", "Outcome", "Actor", "Digest", "At", "EvidenceBytes", "EvidenceSHA", "Enveloped", "Capability", "SchemaFP"},
	"RevisionEvidence":       {"OperationVersion", "EffectVersions", "ApprovalRevisions", "DurablePointer", "DurableAttempts"},
	"EffectRevision":         {"EffectID", "Version", "State"},
	"ApprovalRevision":       {"Kind", "Reference", "Revision", "Consumed"},
	"RetryEvidence":          {"KernelAttempts", "RiverAttempts", "DurableAttempts"},
	"RiverAttempt":           {"ID", "Kind", "Queue", "State", "Attempts", "Error"},
	"ReadbackEvidence":       {"Source", "Reference", "Bytes", "SHA256", "Enveloped", "Capability", "SchemaFP", "Correlation"},
}

// detailAllow is the audit-detail allowlist rendered into EventEvidence.
// Everything else stays withheld.
var detailAllow = map[string]bool{"op": true, "outcome": true, "http_calls": true, "class": true}

func safeLine(s string) string { return safeRunes(s, false) }
func safeText(s string) string { return safeRunes(s, true) }

// safeRunes redacts credential spans and replaces non-printable runes
// (C0/C1, DEL, bidi/format controls) with U+FFFD. It uses the stdlib
// printability definition instead of importing the root spec display package:
// spec is a governed MiniappSpec import surface (see the v4 importer guard),
// and the runtime module's existing output discipline is secret-span
// redaction plus JSON encoding.
func safeRunes(s string, allowNewline bool) string {
	s = secretspan.RedactSpans(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n' && allowNewline, r == '\t' && allowNewline:
			b.WriteRune(r)
		case unicode.IsPrint(r):
			b.WriteRune(r)
		default:
			b.WriteRune(unicode.ReplacementChar)
		}
	}
	return b.String()
}

func digestBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Evidence assembles the ARD-12 record for one execution locator.
func (o *Operator) Evidence(ctx context.Context, actor, tenant, locator string) (*Evidence, error) {
	if err := o.authorize(ctx, actor, "evidence"); err != nil {
		return nil, err
	}
	tx, err := o.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Arm the tenant in the snapshot: several evidence tables carry FORCE
	// ROW LEVEL SECURITY, so an unarmed read under the application role
	// would silently return zero rows. Transaction-local; read-only safe.
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		return nil, err
	}
	ev, err := o.collectEvidence(ctx, tx, tenant, locator)
	if err != nil {
		return nil, err
	}
	o.audit(ctx, tenant, actor, "evidence", "ok", locator,
		map[string]string{"verdict": ev.Verdict, "gaps": fmt.Sprint(len(ev.Gaps))})
	return ev, nil
}

func (o *Operator) collectEvidence(ctx context.Context, tx pgx.Tx, tenant, locator string) (*Evidence, error) {
	op, key, err := evidenceTarget(ctx, tx, tenant, locator)
	if err != nil {
		return nil, err
	}
	ev := &Evidence{
		Operation: OperationEvidence{Tenant: tenant, Operation: op, LogicalKey: key},
		Approvals: ApprovalEvidence{Flow: []FlowApprovalEvidence{}, ClassA: []ClassAApprovalEvidence{},
			Studio: []StudioApprovalEvidence{}},
		Events: []EventEvidence{}, Decisions: []DecisionEvidence{}, Deliveries: []DeliveryEvidence{},
		Effects: []EffectEvidence{}, Readback: []ReadbackEvidence{}, Gaps: []string{},
	}
	if err := o.collectOperation(ctx, tx, ev); err != nil {
		return nil, err
	}
	if err := o.collectFlow(ctx, tx, ev); err != nil {
		return nil, err
	}
	if err := o.collectRiver(ctx, tx, ev); err != nil {
		return nil, err
	}
	if err := o.collectApprovals(ctx, tx, ev); err != nil {
		return nil, err
	}
	if err := o.collectEffects(ctx, tx, ev); err != nil {
		return nil, err
	}
	if err := o.collectEvents(ctx, tx, ev); err != nil {
		return nil, err
	}
	ev.Revision = collectRevisions(ev)
	ev.Verdict = evidenceVerdict(ev)
	return ev, nil
}

// collectRevisions keeps each revision meaning in its own field.
func collectRevisions(ev *Evidence) RevisionEvidence {
	rev := RevisionEvidence{OperationVersion: ev.Operation.PinnedVersion}
	for _, e := range ev.Effects {
		rev.EffectVersions = append(rev.EffectVersions, EffectRevision{
			EffectID: e.EffectID, Version: e.Version, State: e.State})
	}
	for _, a := range ev.Approvals.Flow {
		rev.ApprovalRevisions = append(rev.ApprovalRevisions, ApprovalRevision{
			Kind: "flow", Reference: a.Signal, Revision: a.SubjectRevision, Consumed: a.AcceptedAt != nil})
	}
	for _, a := range ev.Approvals.ClassA {
		rev.ApprovalRevisions = append(rev.ApprovalRevisions, ApprovalRevision{
			Kind: "class_a", Reference: a.ApprovalID, Revision: a.Revision, Consumed: a.ConsumedAt != nil})
	}
	for _, a := range ev.Approvals.Studio {
		rev.ApprovalRevisions = append(rev.ApprovalRevisions, ApprovalRevision{
			Kind: "studio", Reference: a.ID, Consumed: a.DecidedAt != nil})
	}
	if ev.Flow != nil {
		rev.DurablePointer = ev.Flow.NextStep
		rev.DurableAttempts = ev.Flow.Attempts
	}
	return rev
}

// evidenceTarget resolves the locator under the trusted tenant. Unlike
// target(), it also addresses Class A command results (which write no
// intake row).
func evidenceTarget(ctx context.Context, tx pgx.Tx, tenant, locator string) (op, key string, err error) {
	if strings.HasPrefix(locator, "v1:") {
		var rowTenant string
		err := tx.QueryRow(ctx, `SELECT tenant_id, operation, logical_key
FROM miniapp_exec_refs WHERE exec_ref = $1`, locator).Scan(&rowTenant, &op, &key)
		if err != nil {
			return "", "", fmt.Errorf("operator: unknown execution ref")
		}
		if rowTenant != tenant {
			return "", "", fmt.Errorf("operator: denied (reference belongs to another tenant)")
		}
		return op, key, nil
	}
	parts := strings.SplitN(locator, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("operator: locator %q (want v1:<ref> or op/key)", locator)
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT
 EXISTS(SELECT 1 FROM miniapp_job_intake WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3)
 OR EXISTS(SELECT 1 FROM miniapp_command_results WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3)`,
		tenant, parts[0], parts[1]).Scan(&exists); err != nil {
		return "", "", err
	}
	if !exists {
		return "", "", fmt.Errorf("operator: unknown execution %q", locator)
	}
	return parts[0], parts[1], nil
}

func (o *Operator) collectOperation(ctx context.Context, tx pgx.Tx, ev *Evidence) error {
	opr := &ev.Operation
	var created time.Time
	err := tx.QueryRow(ctx, `SELECT fingerprint, initiated_by, callee_version, callee_def_fp, created_at
FROM miniapp_job_intake WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3`,
		opr.Tenant, opr.Operation, opr.LogicalKey).
		Scan(&opr.InputFingerprint, &opr.InitiatedBy, &opr.PinnedVersion, &opr.DefinitionFP, &created)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		opr.Class = "async(job/flow)"
		opr.InitiatedBy = safeLine(opr.InitiatedBy)
		opr.CreatedAt = &created
	} else {
		err = tx.QueryRow(ctx, `SELECT input_fingerprint, created_at FROM miniapp_command_results
WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3`,
			opr.Tenant, opr.Operation, opr.LogicalKey).Scan(&opr.InputFingerprint, &created)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil {
			opr.Class, opr.Status = "A(command)", "recorded"
			opr.CreatedAt = &created
		}
	}
	var ref string
	if err := tx.QueryRow(ctx, `SELECT exec_ref FROM miniapp_exec_refs
WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3 ORDER BY created_at LIMIT 1`,
		opr.Tenant, opr.Operation, opr.LogicalKey).Scan(&ref); err == nil {
		opr.ExecRef = ref
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if opr.Class == "" {
		opr.Class = "pending-unknown"
		ev.Gaps = append(ev.Gaps, "operation: no intake or command row at the snapshot")
	}
	return nil
}

func (o *Operator) collectFlow(ctx context.Context, tx pgx.Tx, ev *Evidence) error {
	op, key := ev.Operation.Operation, ev.Operation.LogicalKey
	var f FlowEvidence
	var wait *time.Time
	err := tx.QueryRow(ctx, `SELECT id, kind, version, status, next_step, attempts, fence_generation,
 COALESCE(wait_chan,''), wait_timer, created_at, updated_at
FROM durable_workflows WHERE tenant_id = $1 AND id = $2`, ev.Operation.Tenant, key).
		Scan(&f.WorkflowID, &f.Kind, &f.Version, &f.Status, &f.NextStep, &f.Attempts, &f.Fence,
			&f.WaitChannel, &wait, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	f.WaitTimer = wait
	f.WaitChannel = safeLine(f.WaitChannel)
	f.CorrelationID = ev.Operation.Tenant + "/" + op + "/" + key
	f.Signals = map[string]int{}
	rows, err := tx.Query(ctx, `SELECT channel, count(*) FROM durable_signals
WHERE tenant_id = $1 AND workflow_id = $2 AND NOT consumed GROUP BY channel ORDER BY channel`,
		ev.Operation.Tenant, key)
	if err != nil {
		return err
	}
	for rows.Next() {
		var ch string
		var n int
		if err := rows.Scan(&ch, &n); err != nil {
			rows.Close()
			return err
		}
		f.Signals[safeLine(ch)] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	srows, err := tx.Query(ctx, `SELECT name, status, attempts, result, error
FROM durable_steps WHERE tenant_id = $1 AND workflow_id = $2 ORDER BY name`, ev.Operation.Tenant, key)
	if err != nil {
		return err
	}
	for srows.Next() {
		var s StepEvidence
		var result []byte
		if err := srows.Scan(&s.Name, &s.Status, &s.Attempts, &result, &s.Error); err != nil {
			srows.Close()
			return err
		}
		s.Name, s.Error = safeLine(s.Name), safeText(s.Error)
		s.Bytes = len(result)
		if s.Bytes > 0 {
			ev.Readback = append(ev.Readback, ReadbackEvidence{
				Source: "durable_step", Reference: key + "/" + s.Name, Bytes: s.Bytes,
				SHA256: digestBytes(result), Correlation: CorrelationExact})
		}
		f.Steps = append(f.Steps, s)
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		return err
	}
	erows, err := tx.Query(ctx, `SELECT signal FROM miniapp_wait_expiries
WHERE tenant_id = $1 AND operation = $2 AND flow_key = $3 ORDER BY signal`,
		ev.Operation.Tenant, op, key)
	if err != nil {
		return err
	}
	for erows.Next() {
		var sig string
		if err := erows.Scan(&sig); err != nil {
			erows.Close()
			return err
		}
		f.Expiries = append(f.Expiries, safeLine(sig))
	}
	erows.Close()
	if err := erows.Err(); err != nil {
		return err
	}
	arows, err := tx.Query(ctx, `SELECT from_version, to_version, actor, adopted_at
FROM miniapp_version_adoptions WHERE tenant_id = $1 AND operation = $2 AND logical_key = $3 ORDER BY id`,
		ev.Operation.Tenant, op, key)
	if err != nil {
		return err
	}
	for arows.Next() {
		var fv, tv int
		var actor string
		var at time.Time
		if err := arows.Scan(&fv, &tv, &actor, &at); err != nil {
			arows.Close()
			return err
		}
		f.Adoptions = append(f.Adoptions, fmt.Sprintf("v%d→v%d by %s at %s",
			fv, tv, safeLine(actor), at.UTC().Format(time.RFC3339)))
	}
	arows.Close()
	if err := arows.Err(); err != nil {
		return err
	}
	ev.Flow = &f
	return nil
}

func (o *Operator) collectRiver(ctx context.Context, tx pgx.Tx, ev *Evidence) error {
	rows, err := tx.Query(ctx, `SELECT id, kind, queue, state, attempt, COALESCE(errors::text, '')
FROM river_job WHERE args->>'tenant' = $1 AND args->>'operation' = $2 AND args->>'key' = $3
ORDER BY id`, ev.Operation.Tenant, ev.Operation.Operation, ev.Operation.LogicalKey)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var j RiverAttempt
		if err := rows.Scan(&j.ID, &j.Kind, &j.Queue, &j.State, &j.Attempts, &j.Error); err != nil {
			return err
		}
		j.Kind, j.Queue, j.State, j.Error = safeLine(j.Kind), safeLine(j.Queue), safeLine(j.State), safeText(j.Error)
		ev.Retries.RiverAttempts = append(ev.Retries.RiverAttempts, j)
	}
	return rows.Err()
}

func (o *Operator) collectApprovals(ctx context.Context, tx pgx.Tx, ev *Evidence) error {
	tenant, op, key := ev.Operation.Tenant, ev.Operation.Operation, ev.Operation.LogicalKey
	brows, err := tx.Query(ctx, `SELECT signal, subject_id, subject_revision, digest, requested_by, bound_at
FROM miniapp_approval_bindings WHERE tenant_id = $1 AND flow_key = $2 ORDER BY signal`, tenant, key)
	if err != nil {
		return err
	}
	bySignal := map[string]*FlowApprovalEvidence{}
	for brows.Next() {
		var a FlowApprovalEvidence
		if err := brows.Scan(&a.Signal, &a.SubjectID, &a.SubjectRevision, &a.Digest, &a.RequestedBy, &a.BoundAt); err != nil {
			brows.Close()
			return err
		}
		a.Signal, a.SubjectID, a.RequestedBy = safeLine(a.Signal), safeLine(a.SubjectID), safeLine(a.RequestedBy)
		ev.Approvals.Flow = append(ev.Approvals.Flow, a)
		bySignal[a.Signal] = &ev.Approvals.Flow[len(ev.Approvals.Flow)-1]
	}
	brows.Close()
	if err := brows.Err(); err != nil {
		return err
	}
	arows, err := tx.Query(ctx, `SELECT signal, subject_revision, digest, accepted_at
FROM miniapp_approval_accepts WHERE tenant_id = $1 AND flow_key = $2 ORDER BY signal`, tenant, key)
	if err != nil {
		return err
	}
	for arows.Next() {
		var sig, dig string
		var rev int64
		var at time.Time
		if err := arows.Scan(&sig, &rev, &dig, &at); err != nil {
			arows.Close()
			return err
		}
		if a := bySignal[safeLine(sig)]; a != nil {
			acceptedAt, acceptedRev := at, rev
			a.AcceptedAt, a.AcceptedRevision, a.AcceptedDigest = &acceptedAt, &acceptedRev, dig
		}
	}
	arows.Close()
	if err := arows.Err(); err != nil {
		return err
	}
	crows, err := tx.Query(ctx, `SELECT approval_id, principal, subject_id, revision, digest, permission,
 consumed_at, expires_at, created_at FROM miniapp_approval_records
WHERE tenant_id = $1 AND subject_id = $2 ORDER BY approval_id`, tenant, op+":"+key)
	if err != nil {
		return err
	}
	for crows.Next() {
		var a ClassAApprovalEvidence
		if err := crows.Scan(&a.ApprovalID, &a.Principal, &a.SubjectID, &a.Revision, &a.Digest,
			&a.Permission, &a.ConsumedAt, &a.ExpiresAt, &a.CreatedAt); err != nil {
			crows.Close()
			return err
		}
		a.ApprovalID, a.Principal, a.SubjectID = safeLine(a.ApprovalID), safeLine(a.Principal), safeLine(a.SubjectID)
		a.Permission = safeLine(a.Permission)
		ev.Approvals.ClassA = append(ev.Approvals.ClassA, a)
	}
	crows.Close()
	if err := crows.Err(); err != nil {
		return err
	}
	// Studio control-plane approvals are a separate database concern; they
	// are correlated only if that table is reachable from this handle.
	reachable, err := tableExists(ctx, tx, "studio.approval_requests")
	if err != nil {
		return err
	}
	ev.Approvals.Reached = reachable
	if !reachable {
		ev.Gaps = append(ev.Gaps,
			"approvals.studio: studio.approval_requests not reachable from this database handle")
	} else {
		ev.Gaps = append(ev.Gaps,
			"approvals.studio: reachable but not correlated (approval subjects are intent/plan ids, not execution keys)")
	}
	drows, err := tx.Query(ctx, `SELECT signal, event_id, value_fp, decision, decided_at
FROM miniapp_delivery_identities WHERE tenant_id = $1 AND flow_key = $2 ORDER BY signal, event_id`, tenant, key)
	if err != nil {
		return err
	}
	for drows.Next() {
		var d DeliveryEvidence
		if err := drows.Scan(&d.Signal, &d.EventID, &d.ValueFP, &d.Decision, &d.DecidedAt); err != nil {
			drows.Close()
			return err
		}
		d.Signal, d.Decision = safeLine(d.Signal), safeLine(d.Decision)
		ev.Deliveries = append(ev.Deliveries, d)
	}
	drows.Close()
	return drows.Err()
}

// collectDecisions records committed attempt authorizations through the
// authorization owner's read API (no table reference in this package).
func collectDecisions(ctx context.Context, tx pgx.Tx, tenant string, e *EffectEvidence, out *[]DecisionEvidence) error {
	ds, err := fx.AttemptDecisions(ctx, tx, tenant, e.Namespace, e.EffectID)
	if err != nil {
		return err
	}
	for _, d := range ds {
		*out = append(*out, DecisionEvidence{
			EffectID: d.EffectID, Attempt: d.Attempt, Principal: safeLine(d.Principal),
			GrantVersion: d.GrantVersion, RequestDigest: d.RequestDigest, CreatedAt: d.CreatedAt})
	}
	return nil
}

func tableExists(ctx context.Context, tx pgx.Tx, name string) (bool, error) {
	var reg *string
	if err := tx.QueryRow(ctx, `SELECT to_regclass($1)::text`, name).Scan(&reg); err != nil {
		return false, err
	}
	return reg != nil, nil
}

func (o *Operator) collectEffects(ctx context.Context, tx pgx.Tx, ev *Evidence) error {
	tenant, op := ev.Operation.Tenant, ev.Operation.Operation
	rows, err := tx.Query(ctx, `SELECT op, state, version, updated_at
FROM kernel_effects WHERE tenant = $1 AND namespace = $2 ORDER BY op`, tenant, op)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var e EffectEvidence
		if err := rows.Scan(&e.EffectID, &e.State, &e.Version, &e.UpdatedAt); err != nil {
			rows.Close()
			return err
		}
		e.Namespace = op
		e.Correlation = CorrelationNamespaceOnly
		ev.Effects = append(ev.Effects, e)
		ids = append(ids, e.EffectID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(ids) > 0 {
		ev.Gaps = append(ev.Gaps,
			"effects: correlated by (tenant, operation namespace); effect ids are one-way hashes, so the logical-key link requires the deployed definition source")
	}
	for i := range ev.Effects {
		e := &ev.Effects[i]
		if err := collectJournalEvidence(ctx, tx, ev.Operation.Tenant, e, &ev.Readback); err != nil {
			return err
		}
		if err := collectDecisions(ctx, tx, ev.Operation.Tenant, e, &ev.Decisions); err != nil {
			return err
		}
		ev.Retries.KernelAttempts += len(e.Attempts)
	}
	if ev.Flow != nil {
		ev.Retries.DurableAttempts = ev.Flow.Attempts
	}
	return nil
}

func collectJournalEvidence(ctx context.Context, tx pgx.Tx, tenant string, e *EffectEvidence, readback *[]ReadbackEvidence) error {
	arows, err := tx.Query(ctx, `SELECT attempt, state, length(open_evidence), length(close_evidence), close_evidence, created_at
FROM kernel_attempts WHERE tenant = $1 AND namespace = $2 AND op = $3 ORDER BY attempt`, tenant, e.Namespace, e.EffectID)
	if err != nil {
		return err
	}
	for arows.Next() {
		var a AttemptEvidence
		var closeEv string
		if err := arows.Scan(&a.Attempt, &a.State, &a.OpenEvidenceBytes, &a.CloseEvidenceBytes, &closeEv, &a.CreatedAt); err != nil {
			arows.Close()
			return err
		}
		if closeEv != "" {
			a.CloseEvidenceSHA = digestBytes([]byte(closeEv))
			*readback = append(*readback, ReadbackEvidence{
				Source: "kernel_attempt", Reference: fmt.Sprintf("%s/%s/attempt-%d", e.Namespace, e.EffectID, a.Attempt),
				Bytes: len(closeEv), SHA256: a.CloseEvidenceSHA, Correlation: CorrelationNamespaceOnly})
		}
		e.Attempts = append(e.Attempts, a)
	}
	arows.Close()
	if err := arows.Err(); err != nil {
		return err
	}
	rrows, err := tx.Query(ctx, `SELECT attempt, outcome, actor, digest, at, evidence::text
FROM kernel_receipts WHERE tenant = $1 AND namespace = $2 AND op = $3 ORDER BY attempt`, tenant, e.Namespace, e.EffectID)
	if err != nil {
		return err
	}
	for rrows.Next() {
		var r ReceiptEvidence
		var evidence string
		if err := rrows.Scan(&r.Attempt, &r.Outcome, &r.Actor, &r.Digest, &r.At, &evidence); err != nil {
			rrows.Close()
			return err
		}
		r.Actor = safeLine(r.Actor)
		r.EvidenceBytes = len(evidence)
		r.EvidenceSHA = digestBytes([]byte(evidence))
		r.Enveloped, r.Capability, r.SchemaFP = summarizeEvidenceJSON(evidence)
		e.Receipts = append(e.Receipts, r)
		*readback = append(*readback, ReadbackEvidence{
			Source: "kernel_receipt", Reference: fmt.Sprintf("%s/%s/attempt-%d", e.Namespace, e.EffectID, r.Attempt),
			Bytes: r.EvidenceBytes, SHA256: r.EvidenceSHA, Enveloped: r.Enveloped,
			Capability: r.Capability, SchemaFP: r.SchemaFP, Correlation: CorrelationNamespaceOnly})
	}
	rrows.Close()
	return rrows.Err()
}

// summarizeEvidenceJSON finds framed response evidence inside a receipt's
// evidence map and returns only its framing facts.
func summarizeEvidenceJSON(raw string) (enveloped bool, capID, schemaFP string) {
	var details map[string]string
	if err := json.Unmarshal([]byte(raw), &details); err != nil {
		return false, "", ""
	}
	keys := make([]string, 0, len(details))
	for k := range details {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		sum := fx.SummarizeRecordedResponse(details[k])
		if sum.Enveloped {
			return true, sum.Capability, sum.SchemaFingerprint
		}
	}
	return false, "", ""
}

func (o *Operator) collectEvents(ctx context.Context, tx pgx.Tx, ev *Evidence) error {
	ids := make([]string, 0, len(ev.Effects))
	for _, e := range ev.Effects {
		ids = append(ids, e.EffectID)
	}
	sort.Strings(ids)
	tenant, op, key := ev.Operation.Tenant, ev.Operation.Operation, ev.Operation.LogicalKey
	prefix := idempotency.Join(tenant, op) + "/"
	// Always query, even without effect rows: entry denials and resolved
	// events can be correlated by the operation prefix or the logical key.
	// left(...) instead of LIKE: identifiers may contain % or _.
	rows, err := tx.Query(ctx, `SELECT id::text, at, actor, action, outcome, details::text,
 COALESCE(object,''), COALESCE(correlation_id,''), COALESCE(provenance,''), COALESCE(digest,'')
FROM kernel_audit_events
WHERE tenant = $1 AND (
  details->>'op' = ANY($2::text[])
  OR left(correlation_id, length($3)) = $3
  OR left(object, length($3)) = $3
  OR details->>'op' = $4
)
ORDER BY id`, tenant, ids, prefix, key)
	if err != nil {
		return err
	}
	for rows.Next() {
		var e EventEvidence
		var details string
		if err := rows.Scan(&e.ID, &e.At, &e.Actor, &e.Action, &e.Outcome, &details,
			&e.Object, &e.Correlation, &e.Provenance, &e.Digest); err != nil {
			rows.Close()
			return err
		}
		e.Source = "kernel"
		e.Actor, e.Action, e.Outcome = safeLine(e.Actor), safeLine(e.Action), safeLine(e.Outcome)
		e.Object, e.Correlation = safeLine(e.Object), safeLine(e.Correlation)
		e.Provenance, e.Digest = safeLine(e.Provenance), safeLine(e.Digest)
		e.Details = allowDetails(details)
		ev.Events = append(ev.Events, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	ev.Gaps = append(ev.Gaps,
		"events: denials before effect creation carry no operation correlation (effect.denied names only the effect id)")
	// Framework invocation audit: one database handle cannot join it to the
	// execution key, so its absence from the record is always explicit.
	reachable, err := tableExists(ctx, tx, "app.audit_events")
	if err != nil {
		return err
	}
	if !reachable {
		ev.Gaps = append(ev.Gaps, "events.studio: app.audit_events not reachable from this database handle")
	} else {
		ev.Gaps = append(ev.Gaps,
			"events.studio: app.audit_events reachable but not correlated (no execution-key column; subjects are intent/plan/request ids)")
	}
	return nil
}

// allowDetails renders only allowlisted detail keys with sanitized values.
func allowDetails(raw string) map[string]string {
	var all map[string]any
	if err := json.Unmarshal([]byte(raw), &all); err != nil {
		return nil
	}
	out := map[string]string{}
	for k, v := range all {
		if !detailAllow[k] {
			continue
		}
		out[k] = safeLine(fmt.Sprint(v))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// evidenceVerdict states what is provable, keeping absent / denied /
// incomplete / unknown distinct.
func evidenceVerdict(ev *Evidence) string {
	unknown := false
	for _, e := range ev.Effects {
		if e.State == "UNKNOWN" {
			unknown = true
		}
		for _, a := range e.Attempts {
			if a.State == "UNKNOWN" {
				unknown = true
			}
		}
	}
	if unknown {
		return EvidenceUnknown
	}
	denied := false
	for _, e := range ev.Events {
		if e.Outcome == "denied" {
			denied = true
		}
	}
	if ev.Flow != nil {
		switch ev.Flow.Status {
		case "completed":
			return EvidenceCompleted
		case "failed", "canceled":
			return EvidenceFailed
		case "held":
			return EvidenceIncomplete
		case "waiting", "running", "pending":
			return EvidenceIncomplete
		}
	}
	if ev.Operation.Class == "A(command)" {
		if denied {
			return EvidenceDenied
		}
		return EvidenceCompleted
	}
	if ev.Operation.Class == "pending-unknown" {
		return EvidenceAbsent
	}
	if denied {
		return EvidenceDenied
	}
	return EvidenceIncomplete
}
