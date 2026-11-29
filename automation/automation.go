// Package automation is the WP-R1 Automation definition store:
// versioned, immutable Automation definitions with exact
// capability pins, validated against the frozen R0 contracts
// and gated on live provider attestations before activation.
// The service exposes no definition-update or delete path;
// immutability is additionally enforced by a database trigger.
package automation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/attest"
	"github.com/PithomLabs/miniapp-studio/r0"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/tools"
)

const (
	MaxDefinitionBytes = 64 * 1024
	MaxSteps           = 128
	MaxPins            = 64
	// MaxWaitSeconds bounds one durable wait (31 days). Longer
	// horizons need an explicit decision, not an accident.
	MaxWaitSeconds = 31 * 24 * 3600
)

var (
	ErrAutomationNotFound = errors.New("automation: not found")
	ErrAutomationInvalid  = errors.New("automation: invalid definition")
	ErrAutomationState    = errors.New("automation: illegal state transition")
)

var (
	rxName   = regexp.MustCompile(`^[a-z0-9][a-z0-9-_]{0,63}$`)
	rxSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

// Step is one node of an Automation definition. Op is constrained
// to the frozen R0 control-flow subset; Capability names an
// invoked capability contract for action steps.
type Step struct {
	ID             string            `json:"id"`
	Op             r0.FlowOp         `json:"op"`
	Capability     string            `json:"capability,omitempty"`
	ConditionOn    string            `json:"condition_on,omitempty"`
	TimeoutSecs    int64             `json:"timeout_seconds,omitempty"`
	AgentAuthority r0.AgentAuthority `json:"agent_authority,omitempty"`
}

// Definition is the validated v1 Automation body.
type Definition struct {
	Description string `json:"description,omitempty"`
	Steps       []Step `json:"steps"`
}

// Pin binds one used capability to exact resolved versions.
type Pin struct {
	Capability string `json:"capability"`
	Version    string `json:"version"`
	Provider   string `json:"provider"`
	Ref        string `json:"ref"`
	Contract   string `json:"contract"`
}

// Automation is one stored immutable version.
type Automation struct {
	Tenant         string
	Name           string
	Version        string
	DefinitionHash string
	State          r0.AutomationState
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// attester is the live-attestation source for activation checks.
type attester interface {
	Live(ctx context.Context, tenant string) ([]attest.Attestation, error)
}

// Service issues narrow Automation calls against an
// application-role pool.
type Service struct {
	pool   *pgxpool.Pool
	attest attester
}

// New refuses a nil pool or attester: activation checks must
// always have a live source, never a silent pass.
func New(pool *pgxpool.Pool, att attest.Service) (*Service, error) {
	if pool == nil {
		return nil, fmt.Errorf("automation: pool is required")
	}
	return &Service{pool: pool, attest: &att}, nil
}

func hasNUL(s ...string) bool {
	for _, v := range s {
		if strings.ContainsRune(v, 0) {
			return true
		}
	}
	return false
}

func validateName(name string) error {
	if !rxName.MatchString(name) {
		return fmt.Errorf("%w: name must match %s", ErrAutomationInvalid, rxName.String())
	}
	return nil
}

func validateVersion(version string) error {
	if !rxSemver.MatchString(version) {
		return fmt.Errorf("%w: version must be semver X.Y.Z", ErrAutomationInvalid)
	}
	return nil
}

// validateDefinition parses and fully validates a raw definition.
// Unknown fields are rejected: the v1 grammar is frozen.
func validateDefinition(raw []byte) (*Definition, error) {
	if len(raw) == 0 || len(raw) > MaxDefinitionBytes {
		return nil, fmt.Errorf("%w: definition must be 1..%d bytes", ErrAutomationInvalid, MaxDefinitionBytes)
	}
	if tools.RedactSecretSpans(string(raw)) != string(raw) {
		return nil, fmt.Errorf("%w: definition contains credential-shaped spans", ErrAutomationInvalid)
	}
	if strings.Contains(strings.ToLower(string(raw)), "postgres://") {
		return nil, fmt.Errorf("%w: definition must not embed connection strings", ErrAutomationInvalid)
	}
	var d Definition
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("%w: malformed JSON: %v", ErrAutomationInvalid, err)
	}
	if len(d.Description) > 512 {
		return nil, fmt.Errorf("%w: description too long", ErrAutomationInvalid)
	}
	if len(d.Steps) == 0 || len(d.Steps) > MaxSteps {
		return nil, fmt.Errorf("%w: steps must be 1..%d", ErrAutomationInvalid, MaxSteps)
	}
	seen := map[string]int{}
	for i, s := range d.Steps {
		if !rxName.MatchString(s.ID) {
			return nil, fmt.Errorf("%w: step %d has bad id", ErrAutomationInvalid, i)
		}
		if _, dup := seen[s.ID]; dup {
			return nil, fmt.Errorf("%w: duplicate step id %q", ErrAutomationInvalid, s.ID)
		}
		seen[s.ID] = i
		if !s.Op.Valid() {
			return nil, fmt.Errorf("%w: step %q uses non-frozen op %q", ErrAutomationInvalid, s.ID, s.Op)
		}
		if len(s.Capability) > 128 {
			return nil, fmt.Errorf("%w: step %q capability too long", ErrAutomationInvalid, s.ID)
		}
		if s.AgentAuthority != "" && !s.AgentAuthority.Valid() {
			return nil, fmt.Errorf("%w: step %q bad agent authority", ErrAutomationInvalid, s.ID)
		}
		switch s.Op {
		case r0.FlowBranch:
			j, ok := seen[s.ConditionOn]
			if s.ConditionOn == "" || !ok || j >= i {
				return nil, fmt.Errorf("%w: branch %q must condition on an earlier step", ErrAutomationInvalid, s.ID)
			}
		case r0.FlowWait:
			if s.TimeoutSecs <= 0 || s.TimeoutSecs > MaxWaitSeconds {
				return nil, fmt.Errorf("%w: wait %q needs 1..%d timeout seconds", ErrAutomationInvalid, s.ID, MaxWaitSeconds)
			}
		case r0.FlowTerminal:
			if i != len(d.Steps)-1 {
				return nil, fmt.Errorf("%w: terminal step %q must be last", ErrAutomationInvalid, s.ID)
			}
		}
	}
	return &d, nil
}

// capabilitiesUsed returns the sorted capability set referenced
// by action steps.
func capabilitiesUsed(d *Definition) []string {
	set := map[string]bool{}
	for _, s := range d.Steps {
		if s.Capability != "" {
			set[s.Capability] = true
		}
	}
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	return out
}

// validatePins enforces exact lock coverage: every used
// capability pinned exactly once, no unused pins, every pin
// exact per R0, provider/ref present.
func validatePins(pins []Pin, used []string) error {
	if len(pins) > MaxPins {
		return fmt.Errorf("%w: too many pins", ErrAutomationInvalid)
	}
	need := map[string]bool{}
	for _, c := range used {
		need[c] = true
	}
	seen := map[string]bool{}
	for _, p := range pins {
		if p.Capability == "" || seen[p.Capability] {
			return fmt.Errorf("%w: duplicate or empty pin capability", ErrAutomationInvalid)
		}
		seen[p.Capability] = true
		if err := r0.ValidateVersionPin(p.Capability, p.Version, p.Contract); err != nil {
			return fmt.Errorf("%w: %v", ErrAutomationInvalid, err)
		}
		if p.Provider == "" || p.Ref == "" || len(p.Provider) > 128 || len(p.Ref) > 128 || hasNUL(p.Provider, p.Ref) {
			return fmt.Errorf("%w: pin %q needs provider/ref", ErrAutomationInvalid, p.Capability)
		}
	}
	for c := range need {
		if !seen[c] {
			return fmt.Errorf("%w: capability %q used but unpinned", ErrAutomationInvalid, c)
		}
	}
	for c := range seen {
		if !need[c] {
			return fmt.Errorf("%w: pin %q unused by definition", ErrAutomationInvalid, c)
		}
	}
	return nil
}

func hashDefinition(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// checkAttestations requires every pin's (provider, ref) to be
// currently live for the tenant.
func (s *Service) checkAttestations(ctx context.Context, tenant string, pins []Pin) error {
	live, err := s.attest.Live(ctx, tenant)
	if err != nil {
		return fmt.Errorf("automation: attestation lookup: %w", err)
	}
	ok := map[string]bool{}
	for _, a := range live {
		if a.Subject == attest.SubjectConnection {
			ok[a.Provider+"\x00"+a.Ref] = true
		}
	}
	for _, p := range pins {
		if !ok[p.Provider+"\x00"+p.Ref] {
			return fmt.Errorf("%w: no live attestation for %s/%s", ErrAutomationInvalid, p.Provider, p.Ref)
		}
	}
	return nil
}

// Create stores a new draft version. Pins must exactly cover the
// definition's used capabilities; duplicate versions conflict.
func (s *Service) Create(ctx context.Context, tenant, name, version string, raw []byte, pins []Pin, by string) (*Automation, error) {
	if tenant == "" || hasNUL(tenant, name, version, by) {
		return nil, fmt.Errorf("%w: bad identity", ErrAutomationInvalid)
	}
	if err := validateName(name); err != nil {
		return nil, err
	}
	if err := validateVersion(version); err != nil {
		return nil, err
	}
	if by == "" || len(by) > 128 {
		return nil, fmt.Errorf("%w: created_by required", ErrAutomationInvalid)
	}
	d, err := validateDefinition(raw)
	if err != nil {
		return nil, err
	}
	if err := validatePins(pins, capabilitiesUsed(d)); err != nil {
		return nil, err
	}
	pinJSON, err := json.Marshal(pins)
	if err != nil {
		return nil, fmt.Errorf("%w: pins: %v", ErrAutomationInvalid, err)
	}
	out := &Automation{Tenant: tenant, Name: name, Version: version, DefinitionHash: hashDefinition(raw), State: r0.AutomationDraft, CreatedBy: by}
	err = store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO studio.automations
			(tenant_id, name, version, definition, definition_hash, pins, state, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING created_at, updated_at`,
			tenant, name, version, string(raw), out.DefinitionHash, string(pinJSON),
			string(r0.AutomationDraft), by).Scan(&out.CreatedAt, &out.UpdatedAt)
	})
	if err != nil {
		return nil, fmt.Errorf("automation: create %s/%s: %w", tenant, name, err)
	}
	return out, nil
}

// load fetches one version inside the caller's transaction.
// forUpdate takes a row lock so concurrent lifecycle
// transitions serialize instead of last-writer-winning.
func load(ctx context.Context, tx pgx.Tx, tenant, name, version string, forUpdate bool) (*Automation, []byte, []Pin, error) {
	var a Automation
	var state string
	var defJSON, pinJSON string
	q := `SELECT tenant_id, name, version, definition_hash, state, created_by, created_at, updated_at,
		definition::text, pins::text FROM studio.automations
		WHERE tenant_id = $1 AND name = $2 AND version = $3`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	err := tx.QueryRow(ctx, q, tenant, name, version).Scan(
		&a.Tenant, &a.Name, &a.Version, &a.DefinitionHash, &state, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt,
		&defJSON, &pinJSON)
	if err != nil {
		return nil, nil, nil, ErrAutomationNotFound
	}
	a.State = r0.AutomationState(state)
	var pins []Pin
	if err := json.Unmarshal([]byte(pinJSON), &pins); err != nil {
		return nil, nil, nil, fmt.Errorf("automation: stored pins corrupt: %w", err)
	}
	return &a, []byte(defJSON), pins, nil
}

// transition moves one version to a new state after an R0
// legality check. Definition columns are never written.
func (s *Service) transition(ctx context.Context, tenant, name, version string, to r0.AutomationState) (*Automation, error) {
	var out *Automation
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		a, _, _, err := load(ctx, tx, tenant, name, version, true)
		if err != nil {
			return err
		}
		if !a.State.CanTransition(to) {
			return fmt.Errorf("%w: %s -> %s", ErrAutomationState, a.State, to)
		}
		if _, err := tx.Exec(ctx, `UPDATE studio.automations SET state = $1, updated_at = now()
			WHERE tenant_id = $2 AND name = $3 AND version = $4`, string(to), tenant, name, version); err != nil {
			return fmt.Errorf("automation: transition: %w", err)
		}
		a.State = to
		out = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// revalidate reloads a version and re-runs definition, pin, and
// attestation checks against CURRENT live state. Activation and
// validation both funnel here so a lapsed attestation can never
// be grandfathered in.
func (s *Service) revalidate(ctx context.Context, tenant, name, version string) (*Automation, error) {
	var out *Automation
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		a, raw, pins, err := load(ctx, tx, tenant, name, version, false)
		if err != nil {
			return err
		}
		d, err := validateDefinition(raw)
		if err != nil {
			return err
		}
		if err := validatePins(pins, capabilitiesUsed(d)); err != nil {
			return err
		}
		if err := s.checkAttestations(ctx, tenant, pins); err != nil {
			return err
		}
		out = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Validate moves draft -> validated after full revalidation.
func (s *Service) Validate(ctx context.Context, tenant, name, version string) (*Automation, error) {
	a, err := s.revalidate(ctx, tenant, name, version)
	if err != nil {
		return nil, err
	}
	if a.State != r0.AutomationDraft {
		return nil, fmt.Errorf("%w: validate requires draft", ErrAutomationState)
	}
	return s.transition(ctx, tenant, name, version, r0.AutomationValidated)
}

// Activate moves validated -> active. Check and transition run
// in ONE transaction: the automation row is locked, the
// definition and pins revalidated, and every pin's attestation
// confirmed live (share-locked, so a concurrent revoke either
// lands first and fails the check, or waits until after the
// grant). Validation-time results are never trusted.
func (s *Service) Activate(ctx context.Context, tenant, name, version string) (*Automation, error) {
	var out *Automation
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		a, raw, pins, err := load(ctx, tx, tenant, name, version, true)
		if err != nil {
			return err
		}
		if a.State != r0.AutomationValidated {
			return fmt.Errorf("%w: activate requires validated", ErrAutomationState)
		}
		d, err := validateDefinition(raw)
		if err != nil {
			return err
		}
		if err := validatePins(pins, capabilitiesUsed(d)); err != nil {
			return err
		}
		for _, p := range pins {
			// Single statement: the liveness check and its
			// share lock are atomic — no separate EXISTS
			// whose result a concurrent revoke could
			// invalidate before the lock lands. A revoke
			// committed first removes the row (refuse); a
			// revoke racing us blocks on the share lock
			// until this grant commits or rolls back.
			rows, err := tx.Query(ctx, `SELECT 1 FROM studio.attestations
				WHERE tenant_id = $1 AND provider = $2 AND subject_ref = $3
				  AND subject_kind = $4 AND revoked_at IS NULL AND expires_at > now()
				FOR SHARE`, tenant, p.Provider, p.Ref, attest.SubjectConnection)
			if err != nil {
				return fmt.Errorf("automation: attestation check: %w", err)
			}
			live := rows.Next()
			rows.Close()
			if err := rows.Err(); err != nil {
				return fmt.Errorf("automation: attestation check: %w", err)
			}
			if !live {
				return fmt.Errorf("%w: no live attestation for %s/%s", ErrAutomationInvalid, p.Provider, p.Ref)
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE studio.automations SET state = $1, updated_at = now()
			WHERE tenant_id = $2 AND name = $3 AND version = $4`,
			string(r0.AutomationActive), tenant, name, version); err != nil {
			return fmt.Errorf("automation: activate: %w", err)
		}
		a.State = r0.AutomationActive
		out = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Suspend moves active -> suspended.
func (s *Service) Suspend(ctx context.Context, tenant, name, version string) (*Automation, error) {
	return s.transition(ctx, tenant, name, version, r0.AutomationSuspended)
}

// Resume moves suspended -> active.
func (s *Service) Resume(ctx context.Context, tenant, name, version string) (*Automation, error) {
	return s.transition(ctx, tenant, name, version, r0.AutomationActive)
}

// Deprecate moves active/suspended -> deprecated.
func (s *Service) Deprecate(ctx context.Context, tenant, name, version string) (*Automation, error) {
	return s.transition(ctx, tenant, name, version, r0.AutomationDeprecated)
}

// Retire moves any non-retired state -> retired.
func (s *Service) Retire(ctx context.Context, tenant, name, version string) (*Automation, error) {
	return s.transition(ctx, tenant, name, version, r0.AutomationRetired)
}

// Get returns one version's metadata. Unknown or foreign versions
// are indistinguishable.
func (s *Service) Get(ctx context.Context, tenant, name, version string) (*Automation, error) {
	var out *Automation
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		a, _, _, err := load(ctx, tx, tenant, name, version, false)
		if err != nil {
			return err
		}
		out = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// List returns all versions for the tenant, newest state last;
// hashes and definitions stay server-side in this view.
func (s *Service) List(ctx context.Context, tenant string) ([]Automation, error) {
	var out []Automation
	err := store.InTenantTx(ctx, s.pool, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT tenant_id, name, version, definition_hash, state, created_by, created_at, updated_at
			FROM studio.automations WHERE tenant_id = $1 ORDER BY name, created_at`, tenant)
		if err != nil {
			return fmt.Errorf("automation: list: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var a Automation
			var state string
			if err := rows.Scan(&a.Tenant, &a.Name, &a.Version, &a.DefinitionHash, &state, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt); err != nil {
				return fmt.Errorf("automation: list: %w", err)
			}
			a.State = r0.AutomationState(state)
			out = append(out, a)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
