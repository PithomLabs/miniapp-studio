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
	api  MachinesAPI
	mu   sync.Mutex
	keys map[string]*sync.Mutex
}

// NewReconciler binds the algorithm to one API backend.
func NewReconciler(api MachinesAPI) *Reconciler {
	return &Reconciler{api: api, keys: map[string]*sync.Mutex{}}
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

	// Fast path: an earlier attempt already delivered.
	found, err := r.api.ListMachines(ctx, app, MetadataSelector{"deployment-id": req.DeployID})
	if err != nil {
		return zero, false, err
	}
	if len(found) > 1 {
		return zero, false, &ConflictError{Op: "reconcile", Detail: fmt.Sprintf("%d machines share deployment-id %s", len(found), req.DeployID)}
	}
	if len(found) == 1 {
		if err := checkTriple(found[0], req); err != nil {
			return zero, false, err
		}
		return found[0], true, nil
	}

	m, err := r.api.CreateMachine(ctx, app, req)
	if err == nil {
		// Trust-but-verify the create echo too.
		if terr := checkTriple(m, req); terr != nil {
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
	var zero Machine
	sel := MetadataSelector{"deployment-id": req.DeployID}
	found, err := r.api.ListMachines(ctx, app, sel)
	if err != nil {
		return zero, false, err
	}
	switch len(found) {
	case 1:
		if err := checkTriple(found[0], req); err != nil {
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
		if terr := checkTriple(m, req); terr != nil {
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
		if terr := checkTriple(found[0], req); terr != nil {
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
func checkTriple(m Machine, req CreateRequest) error {
	if m.Metadata["deployment-id"] != req.DeployID {
		return &ConflictError{Op: "adopt", Detail: "deployment-id mismatch"}
	}
	if m.Name != req.Name {
		return &ConflictError{Op: "adopt", Detail: fmt.Sprintf("name %q != intent %q", m.Name, req.Name)}
	}
	want := req.Metadata["image-digest"]
	if want == "" {
		if i := strings.LastIndex(req.ImageURI, "@"); i >= 0 {
			want = req.ImageURI[i+1:]
		}
	}
	if want == "" {
		return &ConflictError{Op: "adopt", Detail: "no expected image digest (cannot verify identity)"}
	}
	if m.Image.Digest != want {
		return &ConflictError{Op: "adopt", Detail: fmt.Sprintf("image digest %q != intent %q", m.Image.Digest, want)}
	}
	return nil
}
