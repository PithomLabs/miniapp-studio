// Package w1pilot is the bounded W1 DBOS pilot (owner PILOT decision
// 2026-11-28, one Miniapp family): three durable waits (owner
// approval, customer acceptance, payment status) on the existing
// framework dbosexec path. It proves wait/resume, restart
// recovery, idempotency, version draining, and tenant isolation.
// It is not a general workflow engine and must not grow into one:
// no business logic beyond wait mechanics, no credentials in
// workflow state, no live-money effects.
package w1pilot

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/tools"
	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/executor"
	"github.com/PithomLabs/miniapp/executor/dbos"
	"github.com/PithomLabs/miniapp/registry"
)

// Manifest builds the pilot family manifest: three Class D
// wait tools on the DBOS substrate, machine placement.
func Manifest() *contract.MiniappManifest { return manifestFor(CompatVersion) }

func manifestFor(version string) *contract.MiniappManifest {
	sum := sha256.Sum256([]byte(`{"name":"default","placement":"machine","substrate":"dbos"}`))
	profile := contract.Digest("sha256:" + hex.EncodeToString(sum[:]))
	schema := json.RawMessage(`{"type":"object"}`)
	tool := func(name, desc string) contract.ToolManifest {
		return contract.ToolManifest{
			Name: contract.ToolName(name), Description: desc,
			Class: contract.ClassD, Substrate: contract.SubstrateDBOS,
			InputSchema: schema, OutputSchema: schema,
			NoEntityWhy: "Pilot: tenant+entity carried in workflow input, re-derived in steps.",
		}
	}
	dep := contract.ToolDeployment{Placement: contract.PlacementMachine,
		Profile: contract.ProfileRef{Name: "default", Digest: profile}}
	return &contract.MiniappManifest{
		ID: contract.Name(FamilyID), Version: contract.Version(version),
		Description: "W1 DBOS pilot: three durable waits, no business semantics.",
		Tools: []contract.ToolManifest{
			tool(ToolApproval, "Wait for owner approval."),
			tool(ToolAcceptance, "Wait for customer acceptance."),
			tool(ToolPayment, "Wait for payment status."),
		},
		Deployment: contract.DeploymentSection{Tools: map[string]contract.ToolDeployment{
			ToolApproval: dep, ToolAcceptance: dep, ToolPayment: dep,
		}},
	}
}

// registeredCtxs dedupes workflow registration per executor
// context. The framework invokes Register once per tool
// definition, but all three pilot tools share one workflow
// function — and DBOS panics on duplicate registration within a
// context (live ConflictingRegistration). Each distinct executor
// context still registers exactly once, so multi-executor
// processes (version drain, bootstrap-then-test) keep working.
var registeredCtxs sync.Map // dbos.Context -> struct{}

// register wires the wait workflow into a family context and
// captures its DataSource for transactional outcome writes. The
// registered function MUST stay the package-level waitWorkflow:
// RunWorkflow resolves by function name, so a per-executor
// closure would break submission lookup. The DataSource global
// therefore aliases steps to the last-registered executor —
// correct wherever executors share one database (all current
// topologies), since the app datasource is pre-migrated (see
// BootstrapSystemDB) and grants are in place; revisit for any
// multi-database executor topology.
func register(env registry.WorkflowEnv) error {
	pilotDS = env.Data
	if _, dup := registeredCtxs.LoadOrStore(env.Context, struct{}{}); dup {
		return nil
	}
	dbos.RegisterWorkflow(env.Context, waitWorkflow)
	return nil
}

// start translates a validated request into workflow input and
// starts (or idempotently attaches to) the deterministic run.
// All three waits share one workflow function; the wait kind
// travels in the input and selects the topic.
func start() func(ctx dbos.Context, req registry.WorkflowRequest, runID string) error {
	return func(ctx dbos.Context, req registry.WorkflowRequest, runID string) error {
		var in wireInput
		if err := json.Unmarshal(req.Input, &in); err != nil {
			return err
		}
		in.RunID = runID
		_, err := dbos.RunWorkflow(ctx, waitWorkflow, in, dbos.WithWorkflowID(runID))
		return err
	}
}

// Implementation builds the pilot registry implementation.
func Implementation() *registry.Implementation { return implementationFor(CompatVersion) }

func implementationFor(version string) *registry.Implementation {
	return &registry.Implementation{Build: "w1pilot", Workflows: map[string]registry.WorkflowDef{
		ToolApproval:   {Name: ToolApproval, Version: version, Register: register, Start: start()},
		ToolAcceptance: {Name: ToolAcceptance, Version: version, Register: register, Start: start()},
		ToolPayment:    {Name: ToolPayment, Version: version, Register: register, Start: start()},
	}}
}

// Service is the pilot control surface: wait registration,
// tenant-scoped signaling, status, and cancellation over one
// DBOS executor family.
type Service struct {
	pool    *pgxpool.Pool
	ex      *dbosexec.Executor
	version string
}

// New builds the registry, registers the pilot family, and
// constructs its executor. The pool stays caller-owned.
func New(pool *pgxpool.Pool, logger *slog.Logger) (*Service, error) {
	return NewVersion(pool, logger, CompatVersion)
}

// NewVersion constructs the service at an explicit family
// version. Production uses CompatVersion; the version-drain
// test stands up a second version to prove non-interference.
func NewVersion(pool *pgxpool.Pool, logger *slog.Logger, version string) (*Service, error) {
	if pool == nil {
		return nil, fmt.Errorf("w1pilot: pool is required")
	}
	mf := manifestFor(version)
	impl := implementationFor(version)
	digest, err := contract.ProfileDigest(mf)
	if err != nil {
		return nil, fmt.Errorf("w1pilot: digest: %w", err)
	}
	reg := registry.New()
	env := contract.ReleaseEnvelope{Manifest: digest, Implementation: impl.Build, Build: impl.Build}
	if err := reg.Register(mf, impl, env); err != nil {
		return nil, fmt.Errorf("w1pilot: register: %w", err)
	}
	ex, err := dbosexec.New(dbosexec.Config{Pool: pool, Registry: reg, Logger: logger})
	if err != nil {
		return nil, fmt.Errorf("w1pilot: executor: %w", err)
	}
	return &Service{pool: pool, ex: ex, version: version}, nil
}

// Shutdown drains the executor within timeout.
func (s *Service) Shutdown(timeout time.Duration) error { return s.ex.Shutdown(timeout) }

// Start registers a wait and submits its workflow. Retries with
// identical input return the existing run (idempotent); a
// conflicting registration for the same entity+wait is refused.
// An advisory lock serializes concurrent starts per wait key.
func (s *Service) Start(ctx context.Context, in Input) (string, error) {
	if err := in.validate(); err != nil {
		return "", err
	}
	runID := RunIDFor(in)
	wire, err := json.Marshal(wireInput{Tenant: in.Tenant, Entity: in.Entity, Wait: string(in.Wait), TimeoutSecs: in.TimeoutSecs})
	if err != nil {
		return "", fmt.Errorf("w1pilot: input: %w", err)
	}
	var out string
	err = store.InTenantTx(ctx, s.pool, in.Tenant, func(tx pgx.Tx) error {
		// The lock key is derived entirely in Go: PostgreSQL text
		// cannot carry NUL bytes, so a separator-joined composite
		// must never cross into hashtext() (live 22021). FNV-64
		// also beats hashtext's 32-bit collision resistance.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryKey(in.Tenant, in.Entity, string(in.Wait))); err != nil {
			return fmt.Errorf("w1pilot: lock: %w", err)
		}
		var existing string
		qerr := tx.QueryRow(ctx, `SELECT run_id FROM studio.pilot_waits
			WHERE tenant_id = $1 AND entity = $2 AND wait_kind = $3`,
			in.Tenant, in.Entity, string(in.Wait)).Scan(&existing)
		if qerr == nil {
			// A committed row implies its submit succeeded
			// (submit precedes insert below), so returning
			// it is safe without resubmitting.
			if existing != runID {
				return fmt.Errorf("%w: conflicting wait registered", ErrWaitState)
			}
			out = existing
			return nil
		}
		if qerr != nil && !errors.Is(qerr, pgx.ErrNoRows) {
			return fmt.Errorf("w1pilot: lookup: %w", qerr)
		}
		if _, err := s.ex.Submit(ctx, executor.Request{
			MiniappID: FamilyID, Version: s.version, Tool: in.Wait.tool(),
			RunID: runID, TenantID: in.Tenant, Input: wire, IdempotencyKey: in.IdemKey,
		}); err != nil {
			return fmt.Errorf("w1pilot: submit: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO studio.pilot_waits(tenant_id, entity, wait_kind, run_id, state)
			VALUES ($1, $2, $3, $4, 'registered')`, in.Tenant, in.Entity, string(in.Wait), runID); err != nil {
			return fmt.Errorf("w1pilot: register: %w", err)
		}
		out = runID
		return nil
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

// Signal delivers an event payload to a registered wait. The run
// is resolved through the tenant-scoped waits table: a sender
// can only reach runs of their own tenant, and only while the
// wait is still registered.
func (s *Service) Signal(ctx context.Context, tenant, entity string, wait WaitKind, payload string) error {
	if err := validatePayload(payload); err != nil {
		return err
	}
	if tenant == "" || !rxEntity.MatchString(entity) || !wait.valid() {
		return fmt.Errorf("%w: bad signal address", ErrWaitInvalid)
	}
	var runID string
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `SELECT run_id FROM studio.pilot_waits
			WHERE tenant_id = $1 AND entity = $2 AND wait_kind = $3 AND state = 'registered'`,
			tenant, entity, string(wait)).Scan(&runID)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return ErrWaitNotFound
			}
			return fmt.Errorf("w1pilot: resolve: %w", qerr)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.ex.Signal(ctx, runID, contract.Signal{Type: wait.topic(), Payload: json.RawMessage(payload)}); err != nil {
		return fmt.Errorf("w1pilot: signal: %w", err)
	}
	return nil
}

// WaitStatus is the app-level wait state plus any recorded outcome.
type WaitStatus struct {
	State   string
	Outcome string
	Payload string
	Decided bool
}

// Status reads one wait and its outcome marker, tenant-scoped.
func (s *Service) Status(ctx context.Context, tenant, entity string, wait WaitKind) (WaitStatus, error) {
	var st WaitStatus
	if tenant == "" || !rxEntity.MatchString(entity) || !wait.valid() {
		return st, fmt.Errorf("%w: bad wait address", ErrWaitInvalid)
	}
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		var runID string
		if err := tx.QueryRow(ctx, `SELECT run_id, state FROM studio.pilot_waits
			WHERE tenant_id = $1 AND entity = $2 AND wait_kind = $3`,
			tenant, entity, string(wait)).Scan(&runID, &st.State); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrWaitNotFound
			}
			return fmt.Errorf("w1pilot: status: %w", err)
		}
		qerr := tx.QueryRow(ctx, `SELECT outcome, payload FROM studio.pilot_markers WHERE run_id = $1`, runID).Scan(&st.Outcome, &st.Payload)
		if qerr != nil && !errors.Is(qerr, pgx.ErrNoRows) {
			return fmt.Errorf("w1pilot: status: %w", qerr)
		}
		st.Decided = st.State == "decided" || st.State == "timeout" || st.State == "cancelled" || st.State == "error"
		return nil
	})
	if err != nil {
		return st, err
	}
	return st, nil
}

// Cancel stops a registered wait. Terminal waits report their
// state instead of erroring; only registered waits transition.
func (s *Service) Cancel(ctx context.Context, tenant, entity string, wait WaitKind) (WaitStatus, error) {
	var st WaitStatus
	if tenant == "" || !rxEntity.MatchString(entity) || !wait.valid() {
		return st, fmt.Errorf("%w: bad wait address", ErrWaitInvalid)
	}
	var runID string
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `SELECT run_id, state FROM studio.pilot_waits
			WHERE tenant_id = $1 AND entity = $2 AND wait_kind = $3`,
			tenant, entity, string(wait)).Scan(&runID, &st.State)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return ErrWaitNotFound
			}
			return fmt.Errorf("w1pilot: cancel lookup: %w", qerr)
		}
		return nil
	})
	if err != nil {
		return st, err
	}
	if st.State != "registered" {
		return s.Status(ctx, tenant, entity, wait)
	}
	if err := s.ex.Cancel(ctx, runID, "operator cancel"); err != nil {
		return st, fmt.Errorf("w1pilot: cancel: %w", err)
	}
	err = store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		_, qerr := tx.Exec(ctx, `UPDATE studio.pilot_waits SET state = 'cancelled', decided_at = now()
			WHERE tenant_id = $1 AND entity = $2 AND wait_kind = $3 AND state = 'registered'`,
			tenant, entity, string(wait))
		// Zero matched rows means a concurrent decide/timeout
		// step won the flip; fall through to Status and report
		// the terminal state like every already-decided path.
		return qerr
	})
	if err != nil {
		return st, err
	}
	return s.Status(ctx, tenant, entity, wait)
}

// Pilot family identity. One family, one compatibility version;
// a second family or version is outside the pilot authorization.
const (
	FamilyID       = "studio.w1pilot"
	CompatVersion  = "1.0.0"
	ToolApproval   = "w1.wait.approval"
	ToolAcceptance = "w1.wait.acceptance"
	ToolPayment    = "w1.wait.payment"
)

// WaitKind names the three pilot waits.
type WaitKind string

const (
	WaitApproval   WaitKind = "approval"
	WaitAcceptance WaitKind = "acceptance"
	WaitPayment    WaitKind = "payment"
)

// MaxPayloadBytes bounds signal payloads (identifiers + small
// JSON only; §7 payload discipline).
const MaxPayloadBytes = 1024

// MaxTimeoutSecs bounds one durable wait (31 days), matching the
// automation bound. Longer horizons need an explicit decision.
const MaxTimeoutSecs = 31 * 24 * 3600

var (
	ErrWaitNotFound = errors.New("w1pilot: wait not found")
	ErrWaitInvalid  = errors.New("w1pilot: invalid wait")
	ErrWaitState    = errors.New("w1pilot: wait already decided")
)

var rxEntity = regexp.MustCompile(`^[A-Za-z0-9-_]{1,128}$`)

// Input is one wait registration. Tenant and Entity scope the
// wait; IdemKey disambiguates repeat registrations.
type Input struct {
	Tenant      string
	Entity      string
	Wait        WaitKind
	TimeoutSecs int64
	IdemKey     string
}

func (w WaitKind) tool() string {
	switch w {
	case WaitApproval:
		return ToolApproval
	case WaitAcceptance:
		return ToolAcceptance
	case WaitPayment:
		return ToolPayment
	}
	return ""
}

func (w WaitKind) topic() string { return "w1." + string(w) }

func (w WaitKind) valid() bool { return w.tool() != "" }

// validate checks bounds, charsets, and timeout before anything
// is persisted or submitted.
func (in Input) validate() error {
	if in.Tenant == "" || len(in.Tenant) > 128 || strings.ContainsRune(in.Tenant, 0) {
		return fmt.Errorf("%w: bad tenant", ErrWaitInvalid)
	}
	if !rxEntity.MatchString(in.Entity) {
		return fmt.Errorf("%w: bad entity", ErrWaitInvalid)
	}
	if !in.Wait.valid() {
		return fmt.Errorf("%w: bad wait kind", ErrWaitInvalid)
	}
	if in.TimeoutSecs <= 0 || in.TimeoutSecs > MaxTimeoutSecs {
		return fmt.Errorf("%w: timeout out of range", ErrWaitInvalid)
	}
	if in.IdemKey == "" || len(in.IdemKey) > 128 || strings.ContainsRune(in.IdemKey, 0) {
		return fmt.Errorf("%w: bad idempotency key", ErrWaitInvalid)
	}
	return nil
}

// advisoryKey derives the per-wait advisory-lock identity in Go.
// Fields are length-prefixed (never separator-joined), so distinct
// field tuples cannot collide no matter what the fields contain —
// and the int64 result means no separator bytes can ever reach
// PostgreSQL (live 22021: NUL-joined text sent to hashtext()).
func advisoryKey(tenant, entity, wait string) int64 {
	h := fnv.New64a()
	var ln [8]byte
	for _, f := range []string{tenant, entity, wait} {
		binary.LittleEndian.PutUint64(ln[:], uint64(len(f)))
		h.Write(ln[:])
		h.Write([]byte(f))
	}
	return int64(h.Sum64())
}

// RunIDFor derives the deterministic workflow ID. Identical
// logical waits resubmit the identical ID, so retries attach
// instead of duplicating.
func RunIDFor(in Input) string {
	sum := sha256.Sum256([]byte(in.Tenant + "\x00" + in.Entity + "\x00" + string(in.Wait) + "\x00" + in.IdemKey))
	return "w1-" + hex.EncodeToString(sum[:])[:32]
}

// validatePayload enforces small structured signals with no
// secret-shaped or connection-string content.
func validatePayload(raw string) error {
	if len(raw) == 0 || len(raw) > MaxPayloadBytes {
		return fmt.Errorf("%w: payload must be 1..%d bytes", ErrWaitInvalid, MaxPayloadBytes)
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return fmt.Errorf("%w: payload must be JSON", ErrWaitInvalid)
	}
	if tools.RedactSecretSpans(raw) != raw {
		return fmt.Errorf("%w: payload contains credential-shaped spans", ErrWaitInvalid)
	}
	if strings.Contains(strings.ToLower(raw), "postgres://") {
		return fmt.Errorf("%w: payload must not embed connection strings", ErrWaitInvalid)
	}
	return nil
}

// wireInput is the workflow input. Identifiers only — never
// credentials, tokens, or customer records (§7.6).
type wireInput struct {
	Tenant      string `json:"tenant"`
	Entity      string `json:"entity"`
	Wait        string `json:"wait"`
	TimeoutSecs int64  `json:"timeoutSecs"`
	RunID       string `json:"runId"`
}

// pilotDS is captured at Register (single family, fixture
// pattern): workflow steps need the family DataSource for
// transactional outcome writes. See register for the aliasing
// contract and its limits.
var pilotDS *dbos.DataSource

// waitWorkflow waits for its topic then records the outcome
// atomically with the wait-state flip. Deterministic control
// flow: Recv, then exactly one transaction step. No time reads,
// no randomness, no I/O outside the step (§7.1).
func waitWorkflow(ctx dbos.Context, in wireInput) (string, error) {
	payload, err := dbos.Recv[string](ctx, "w1."+in.Wait, time.Duration(in.TimeoutSecs)*time.Second)
	outcome, body := "decided", payload
	if err != nil {
		if !errors.Is(err, context.DeadlineExceeded) {
			// Unexpected failure: record it visibly and
			// complete with the error outcome. A
			// stuck-registered row would lie.
			outcome, body = "error", ""
		} else {
			outcome, body = "timeout", ""
		}
	}
	return dbos.RunAsTransaction(ctx, pilotDS, func(ctx context.Context, tx dbos.Tx) (string, error) {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, in.Tenant); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, decideStepSQL, outcome, in.Tenant, in.Entity, in.Wait,
			in.RunID, in.Tenant, in.Wait, outcome, body); err != nil {
			return "", err
		}
		return outcome, nil
	})
}

// decideStepSQL flips a registered wait and records its outcome
// marker atomically: the marker inserts ONLY when this statement
// won the flip (prompt40 adversarial: the previous unconditional
// marker insert could strand a decided-marker beside a cancelled
// wait when Cancel won the race). $1=outcome, $2=tenant,
// $3=entity, $4=wait, $5=run_id, $6=tenant, $7=wait, $8=outcome,
// $9=payload. Shared with tests so the shape cannot drift.
const decideStepSQL = `
WITH flip AS (
	UPDATE studio.pilot_waits SET state = $1, decided_at = now()
	WHERE tenant_id = $2 AND entity = $3 AND wait_kind = $4 AND state = 'registered'
	RETURNING tenant_id
)
INSERT INTO studio.pilot_markers(run_id, tenant_id, wait_kind, outcome, payload)
SELECT $5, $6, $7, $8, $9 FROM flip
ON CONFLICT (run_id) DO NOTHING`
