package machines

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Reconciler is the retry-safe deployment primitive (W15):
// list-first idempotency, per-deploy-id serialization,
// bounded retry (exactly one), and adopt-only-on-exact-
// triple. It works over ANY MachinesAPI (live or fake) so
// the battery proves the algorithm once for both.
type Reconciler struct {
	api     MachinesAPI
	resolve DigestSetResolver
	mu      sync.Mutex
	keys    map[string]*sync.Mutex
}

// NewReconciler binds the algorithm to one API backend with
// strict intent-digest equality (legacy/fake behavior).
func NewReconciler(api MachinesAPI) *Reconciler {
	return &Reconciler{api: api, keys: map[string]*sync.Mutex{}}
}

// NewReconcilerWithResolver binds the algorithm plus a digest-set
// resolver: live create may echo the platform manifest digest
// for an index intent (OD-5 verified), so adoption accepts any
// digest in the resolver's set (which must include intent).
func NewReconcilerWithResolver(api MachinesAPI, resolve DigestSetResolver) *Reconciler {
	return &Reconciler{api: api, resolve: resolve, keys: map[string]*sync.Mutex{}}
}

// acceptableDigests computes the intent's acceptable digest set:
// {intent} plus resolver additions (deduplicated, intent first).
func (r *Reconciler) acceptableDigests(ctx context.Context, req CreateRequest) []string {
	intent := intentDigestOf(req)
	if intent == "" || r.resolve == nil {
		return []string{intent}
	}
	set := []string{intent}
	for _, d := range r.resolve(ctx, req.ImageURI, intent) {
		if d != "" && d != intent {
			set = append(set, d)
		}
	}
	return set
}

func intentDigestOf(req CreateRequest) string {
	if want := req.Metadata["image-digest"]; want != "" {
		return want
	}
	if i := strings.LastIndex(req.ImageURI, "@"); i >= 0 {
		return req.ImageURI[i+1:]
	}
	return ""
}

func (r *Reconciler) lockFor(app, deployID string) *sync.Mutex {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := app + "\x00" + deployID
	m, ok := r.keys[k]
	if !ok {
		m = &sync.Mutex{}
		r.keys[k] = m
	}
	return m
}

// Create delivers exactly-one-machine semantics for the
// intent: adopted=false means this call created it;
// adopted=true means it found + verified a pre-existing
// one. Failures are typed: Conflict (identity unsafe),
// Denied/Auth/NotFound (definitive, no retry happened
// past them), Ambiguous (bounded retries exhausted).
func (r *Reconciler) Create(ctx context.Context, app string, req CreateRequest) (Machine, bool, error) {
	var zero Machine
	if err := req.Validate(); err != nil {
		return zero, false, err
	}
	unlock := r.lockFor(app, req.DeployID)
	unlock.Lock()
	defer unlock.Unlock()
	acceptable := r.acceptableDigests(ctx, req)

	// Fast path: an earlier attempt already delivered.
	found, err := r.api.ListMachines(ctx, app, MetadataSelector{"deployment-id": req.DeployID})
	if err != nil {
		return zero, false, err
	}
	if len(found) > 1 {
		return zero, false, &ConflictError{Op: "reconcile", Detail: fmt.Sprintf("%d machines share deployment-id %s", len(found), req.DeployID)}
	}
	if len(found) == 1 {
		if err := checkTriple(found[0], req, acceptable); err != nil {
			return zero, false, err
		}
		return found[0], true, nil
	}

	m, err := r.api.CreateMachine(ctx, app, req)
	if err == nil {
		// Trust-but-verify the create echo too.
		if terr := checkTriple(m, req, acceptable); terr != nil {
			return zero, false, terr
		}
		return m, false, nil
	}
	if !IsAmbiguous(err) {
		return zero, false, err // definitive: no list, no retry
	}
	return r.reconcile(ctx, app, req)
}

// reconcile runs after ONE ambiguous create: discover via
// the metadata filter, adopt on exact triple, else exactly
// one retry + final discovery. It never creates blindly and
// never adopts on partial identity.
func (r *Reconciler) reconcile(ctx context.Context, app string, req CreateRequest) (Machine, bool, error) {
	acceptable := r.acceptableDigests(ctx, req)
	var zero Machine
	sel := MetadataSelector{"deployment-id": req.DeployID}
	found, err := r.api.ListMachines(ctx, app, sel)
	if err != nil {
		return zero, false, err
	}
	switch len(found) {
	case 1:
		if err := checkTriple(found[0], req, acceptable); err != nil {
			return zero, false, err
		}
		return found[0], true, nil
	case 0:
		// Possibly lost before server-side effect: the ONE retry.
	default:
		return zero, false, &ConflictError{Op: "reconcile", Detail: fmt.Sprintf("%d machines share deployment-id %s", len(found), req.DeployID)}
	}
	m, err := r.api.CreateMachine(ctx, app, req)
	if err == nil {
		if terr := checkTriple(m, req, acceptable); terr != nil {
			return zero, false, terr
		}
		return m, false, nil
	}
	if !IsAmbiguous(err) {
		return zero, false, err
	}
	// Retry also ambiguous: final discovery, then stop.
	found, lerr := r.api.ListMachines(ctx, app, sel)
	if lerr != nil {
		return zero, false, lerr
	}
	if len(found) == 1 {
		if terr := checkTriple(found[0], req, acceptable); terr != nil {
			return zero, false, terr
		}
		return found[0], true, nil
	}
	if len(found) > 1 {
		return zero, false, &ConflictError{Op: "reconcile", Detail: fmt.Sprintf("%d machines share deployment-id %s", len(found), req.DeployID)}
	}
	return zero, false, &AmbiguousError{Op: "reconcile", Err: fmt.Errorf("retry stayed ambiguous, nothing discovered")}
}

// checkTriple verifies the adopt triple: metadata
// deployment-id + name + image digest must ALL match the
// intent. Uniqueness comes from deployment-id (server-
// filtered); name + digest are intent-echo match signals.
// Adopting without an expected digest is refused (fail
// closed): identity unverifiable means identity unsafe.
func checkTriple(m Machine, req CreateRequest, acceptable []string) error {
	if m.Metadata["deployment-id"] != req.DeployID {
		return &ConflictError{Op: "adopt", Detail: "deployment-id mismatch"}
	}
	if m.Name != req.Name {
		return &ConflictError{Op: "adopt", Detail: fmt.Sprintf("name %q != intent %q", m.Name, req.Name)}
	}
	if len(acceptable) == 0 {
		return &ConflictError{Op: "adopt", Detail: "no expected image digest (cannot verify identity)"}
	}
	for _, d := range acceptable {
		if m.Image.Digest == d {
			return nil
		}
	}
	return &ConflictError{Op: "adopt", Detail: fmt.Sprintf("image digest %q != intent %q (acceptable %v)", m.Image.Digest, acceptable[0], acceptable)}
}
