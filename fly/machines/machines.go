// Package machines is the Fly Machines adapter (W15): the ONLY
// package that speaks the Machines API. W7 calls its secrets
// surface ONLY; W10 calls provision/deploy/health/networking
// ONLY — enforced by the policy machines-fence gate
// (default-deny: no production importer outside the recorded
// allowlist). It never logs tokens, secret values, or
// response bodies; secrets decode into structs WITHOUT
// value fields (structural redaction, not string scrubbing).
//
// Wire contract: pinned from docs.machines.dev/openapi.json
// (R2a, see plans/evidence/w15-od5/fly-contract-v1.md).
// Doc-verified is not live-proven: the live HTTP client
// constructs ONLY with a valid OD-5 LiveProof. Until the
// owner-terminal OD-5 run passes, production code paths can
// use the fake or fail — never an unproven live client.
package machines

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ImageRef is the owned subset of a Machine's image_ref: the
// registry/repository/tag the image was referenced by plus
// the observed content digest (the field W10 verifies).
type ImageRef struct {
	Registry   string
	Repository string
	Tag        string
	Digest     string
}

// Machine is the owned subset of Machines API machine state.
type Machine struct {
	ID       string
	Name     string
	State    string
	Image    ImageRef
	Metadata map[string]string
}

// Service is one public service entry (ports/handlers) for
// machine config. Opaque to the adapter beyond passthrough.
type Service struct {
	Protocol string
	Port     int
	Handlers []string
}

// CreateRequest is one machine-create intent. DeployID is
// the deterministic deployment identity (metadata
// deployment-id); Name is the deterministic operability
// name (the spec does NOT guarantee name uniqueness —
// never an identity anchor). ImageURI SHOULD be digest
// form (W10 enforces); the adapter passes it through and
// reports what the API observed.
type CreateRequest struct {
	DeployID          string
	Name              string
	ImageURI          string
	Metadata          map[string]string
	MinSecretsVersion int
	Region            string
	Env               map[string]string
	Services          []Service
	// SkipLaunch creates without booting (OD-5 probe:
	// identity/digest proofs need no running process).
	SkipLaunch bool
}

// Validate rejects malformed intents before any wire call.
func (r CreateRequest) Validate() error {
	if r.DeployID == "" || r.ImageURI == "" {
		return &DeniedError{Op: "create", Detail: "deploy-id and image-uri required"}
	}
	if r.Metadata["deployment-id"] != r.DeployID {
		return &DeniedError{Op: "create", Detail: "metadata deployment-id must equal deploy-id"}
	}
	return nil
}

// MetadataSelector is an exact-match metadata filter (all
// pairs must match). Rendered as ?metadata.k=v&... — the
// exact server-side filter syntax.
type MetadataSelector map[string]string

// SecretRef names one app secret WITHOUT its value
// (structural redaction: no Value field exists).
type SecretRef struct {
	Name   string
	Digest string
}

// SetSecretsResult is the redacted outcome of a secrets set:
// the new generation + names/digests, never values.
type SetSecretsResult struct {
	Version int
	Secrets []SecretRef
}

// IPAssignment records one allocated app IP. Type is derived
// from the documented assignment fields (shared/egress/address
// family) — the live API has no "type" field on assignments;
// legacy/fake shapes may carry one and are honored verbatim.
type IPAssignment struct {
	IP     string
	Type   string
	Shared bool
	Egress bool
	// PairV4/PairV6 carry egress_pair allocations (ip is null
	// on the wire for pairs; never silently collapsed to one IP).
	PairV4 string
	PairV6 string
}

// StartMachineResponse is the documented start result (NOT a
// Machine object — callers needing state re-read via GetMachine).
type StartMachineResponse struct {
	Migrated      bool   `json:"migrated"`
	NewHost       string `json:"new_host"`
	PreviousState string `json:"previous_state"`
}

// OkResponse is the documented stop/restart success body.
type OkResponse struct {
	OK bool `json:"ok"`
}

// WaitMachineResponse is the documented wait result (NOT a
// Machine object).
type WaitMachineResponse struct {
	EventID string `json:"event_id"`
	OK      bool   `json:"ok"`
	State   string `json:"state"`
	Version string `json:"version"`
}

// MachinesAPI is the adapter surface. Implementations:
// LiveClient (OD-5-gated HTTP) and FakeMachines (hermetic).
type MachinesAPI interface {
	CreateApp(ctx context.Context, name, orgSlug string) error
	DeleteApp(ctx context.Context, name string) error
	CreateMachine(ctx context.Context, app string, req CreateRequest) (Machine, error)
	GetMachine(ctx context.Context, app, id string) (Machine, error)
	// DeleteMachine destroys one machine. force=true maps to the
	// API's ?force=true (kill-then-delete for states outside the
	// ordinary-deletion set, which otherwise return 412); the
	// default (no force) is the lifecycle-aware contract.
	DeleteMachine(ctx context.Context, app, id string, force ...bool) error
	// G4-01 lifecycle verbs (2b Machine contract): start/stop/restart
	// one machine, each bounded by timeout. Response shapes are the
	// documented non-Machine results (OD-5 live-verified).
	StartMachine(ctx context.Context, app, id string, timeout time.Duration) (StartMachineResponse, error)
	StopMachine(ctx context.Context, app, id string, timeout time.Duration) (OkResponse, error)
	RestartMachine(ctx context.Context, app, id string, timeout time.Duration) (OkResponse, error)
	WaitMachine(ctx context.Context, app, id, state string, timeout time.Duration) (WaitMachineResponse, error)
	// HealthCheck waits for started (the adapter's single
	// definition of machine-healthy; HTTP smoke is W10's).
	HealthCheck(ctx context.Context, app, id string, timeout time.Duration) (Machine, error)
	ListMachines(ctx context.Context, app string, sel MetadataSelector) ([]Machine, error)
	SecretsSet(ctx context.Context, app string, values map[string]string) (SetSecretsResult, error)
	SecretsList(ctx context.Context, app string) ([]SecretRef, error)
	SecretsDelete(ctx context.Context, app, name string) error
	EnsurePublicNetworking(ctx context.Context, app, ipType string) (IPAssignment, error)
}

// ConflictError reports an identity conflict: multi-match,
// triple mismatch, or any state where adopting would be a
// guess. Callers must surface it, never retry past it.
type ConflictError struct {
	Op     string
	Detail string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("machines: %s conflict: %s", e.Op, e.Detail)
}

// DeniedError reports a definitive refusal (bad intent,
// rejected create, unknown app). Never ambiguous: the
// reconciler must NOT list/retry past it.
type DeniedError struct {
	Op     string
	Detail string
}

func (e *DeniedError) Error() string {
	return fmt.Sprintf("machines: %s denied: %s", e.Op, e.Detail)
}

// AuthError reports authentication failure. It carries no
// token, no status body — the credential is never echoed.
type AuthError struct {
	Op string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("machines: %s: authentication failed", e.Op)
}

// AmbiguousError reports an outcome the client cannot
// classify: the server may or may not have applied the
// effect (transport loss, timeout, 5xx, 429, 409-on-
// create). The reconciler's ONLY retry trigger.
type AmbiguousError struct {
	Op  string
	Err error
}

func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("machines: %s ambiguous: %v", e.Op, e.Err)
}

func (e *AmbiguousError) Unwrap() error { return e.Err }

// IsAmbiguous reports whether err warrants reconcile (retry
// + adopt). Definitive outcomes (denied, conflict, auth,
// not-found) return false.
func IsAmbiguous(err error) bool {
	var amb *AmbiguousError
	return errors.As(err, &amb)
}

// UnprovenError reports a use of the live client without a
// valid OD-5 proof (the mandatory live-contract gate).
type UnprovenError struct {
	Detail string
}

func (e *UnprovenError) Error() string {
	return fmt.Sprintf("machines: unproven live contract: %s", e.Detail)
}

// NotFoundError reports a missing app/machine/secret,
// distinguished from ambiguity so callers reconcile
// accurately instead of retrying blindly.
type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("machines: %s not found", e.Resource)
}

// PinnedContractVersion is the Fly wire contract this
// client speaks. A LiveProof must name exactly this
// version: doc-verified is not live-proven, and a proof
// for any other contract version enables nothing.
const PinnedContractVersion = "fly-machines-r2a-2026-12-07"

// RequiredObservations is the OD-5 checklist: every item
// must be live-observed true before the create path opens.
var RequiredObservations = []string{
	"metadata-on-create",
	"metadata-filter",
	"digest-image",
	"secrets-wire",
	"secrets-version",
	"ip-allocate",
	"name-behavior",
}

// LiveProof is the OD-5 attestation: the owner-terminal
// live run observed each required behavior against an
// isolated throwaway app and recorded the (redacted)
// transcript under EvidenceDigest. Produced ONLY by the
// OD-5 probe; consumed ONLY by NewLiveClient.
type LiveProof struct {
	ContractVersion string
	ObservedAt      time.Time
	App             string
	Observations    map[string]bool
	EvidenceDigest  string
}

// Validate fails closed: wrong version, missing app,
// missing digest, or any unobserved requirement refuses.
func (p LiveProof) Validate() error {
	if p.ContractVersion != PinnedContractVersion {
		return &UnprovenError{Detail: fmt.Sprintf("contract %q != pinned %q", p.ContractVersion, PinnedContractVersion)}
	}
	if p.App == "" || p.EvidenceDigest == "" {
		return &UnprovenError{Detail: "proof needs app + evidence digest"}
	}
	for _, k := range RequiredObservations {
		if !p.Observations[k] {
			return &UnprovenError{Detail: fmt.Sprintf("observation %q not proven", k)}
		}
	}
	return nil
}

// NameForDeploy derives the deterministic operability name
// for a deploy id. STABILITY is the guarantee (same id →
// same name); UNIQUENESS is NOT (the spec disclaims it).
func NameForDeploy(deployID string) string {
	sum := sha256.Sum256([]byte("studio-deploy:" + deployID))
	return "studio-" + hex.EncodeToString(sum[:])[:16]
}
