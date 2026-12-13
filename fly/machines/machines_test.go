package machines

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// testProof returns a LiveProof satisfying the gate (all
// required observations true). The gate's refusals are
// covered by TestProofGate; every other live-client test
// uses this to prove the client speaks the contract.
func testProof() LiveProof {
	obs := map[string]bool{}
	for _, k := range RequiredObservations {
		obs[k] = true
	}
	return LiveProof{
		ContractVersion: PinnedContractVersion,
		ObservedAt:      time.Now().UTC(),
		App:             "test",
		Observations:    obs,
		EvidenceDigest:  "sha256:test",
	}
}

// fakeWithApp returns a fake with app1 registered (machine
// ops refuse unknown apps — no cross-app leakage).
func fakeWithApp(t *testing.T) *FakeMachines {
	t.Helper()
	fake := NewFakeMachines()
	if err := fake.CreateApp(context.Background(), "app1", "org"); err != nil {
		t.Fatal(err)
	}
	return fake
}

func testReq() CreateRequest {
	return CreateRequest{
		DeployID:          "dep-test-1",
		Name:              NameForDeploy("dep-test-1"),
		ImageURI:          "registry.fly.io/app@sha256:" + strings.Repeat("a", 64),
		Metadata:          map[string]string{"deployment-id": "dep-test-1", "merge-sha": "abc", "image-digest": "sha256:" + strings.Repeat("a", 64)},
		MinSecretsVersion: 7,
		Region:            "ord",
	}
}

func TestReconcileAdoptsAfterAmbiguousCreate(t *testing.T) {
	fake := fakeWithApp(t)
	fake.DropCreateResponseOnce = true // server-side success, client sees transport loss
	r := NewReconciler(fake)
	m, adopted, err := r.Create(context.Background(), "app1", testReq())
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if !adopted {
		t.Fatal("want adopted=true after ambiguous create")
	}
	if got := len(fake.Machines()); got != 1 {
		t.Fatalf("machines = %d, want exactly 1 (adopt, never duplicate)", got)
	}
	if m.Metadata["deployment-id"] != "dep-test-1" {
		t.Fatalf("adopted wrong machine: %+v", m)
	}
}

func TestReconcileRetriesWhenTrulyAbsent(t *testing.T) {
	fake := fakeWithApp(t)
	// Drop the response AND roll back the machine: the create
	// truly failed. Retry must create fresh (not adopt).
	fake.DropCreateResponseOnce = true
	fake.RollbackDroppedCreate = true
	r := NewReconciler(fake)
	m, adopted, err := r.Create(context.Background(), "app1", testReq())
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if adopted {
		t.Fatal("nothing existed to adopt (want fresh create)")
	}
	if fake.CreateCalls() != 2 {
		t.Fatalf("create calls = %d, want 2 (initial + one retry)", fake.CreateCalls())
	}
	if got := len(fake.Machines()); got != 1 || fake.Machines()[0].ID != m.ID {
		t.Fatalf("machines = %v (want the single fresh one)", fake.Machines())
	}
}

func TestReconcileFailsWhenRetryStillAmbiguous(t *testing.T) {
	fake := fakeWithApp(t)
	fake.DropCreateResponse = true // every create response lost
	fake.RollbackDroppedCreate = true
	r := NewReconciler(fake)
	_, _, err := r.Create(context.Background(), "app1", testReq())
	if err == nil {
		t.Fatal("want typed failure when retry stays ambiguous")
	}
	var amb *AmbiguousError
	if !errors.As(err, &amb) {
		t.Fatalf("err = %T (%v), want *AmbiguousError", err, err)
	}
	if fake.CreateCalls() != 2 {
		t.Fatalf("create calls = %d, want exactly 2 (bounded retry)", fake.CreateCalls())
	}
}

func TestReconcileRefusesTripleMismatch(t *testing.T) {
	fake := fakeWithApp(t)
	wrong := Machine{
		ID: "m-seed", Name: NameForDeploy("dep-test-1"),
		Metadata: map[string]string{"deployment-id": "dep-test-1"},
		Image:    ImageRef{Digest: "sha256:" + strings.Repeat("b", 64)},
	}
	fake.SeedMachine("app1", wrong)
	r := NewReconciler(fake)
	_, _, err := r.Create(context.Background(), "app1", testReq())
	var conf *ConflictError
	if !errors.As(err, &conf) {
		t.Fatalf("err = %v, want *ConflictError (digest mismatch)", err)
	}
	// Refused on the fast path: no create attempted, seed kept.
	if fake.CreateCalls() != 0 || len(fake.Machines()) != 1 {
		t.Fatalf("creates=%d machines=%d (want 0/1)", fake.CreateCalls(), len(fake.Machines()))
	}
}

func TestReconcileRefusesMultiMatch(t *testing.T) {
	fake := fakeWithApp(t)
	for _, id := range []string{"m-a", "m-b"} {
		fake.SeedMachine("app1", Machine{
			ID: id, Name: NameForDeploy("dep-test-1"),
			Metadata: map[string]string{"deployment-id": "dep-test-1"},
			Image:    ImageRef{Digest: "sha256:" + strings.Repeat("a", 64)},
		})
	}
	fake.DropCreateResponseOnce = true
	r := NewReconciler(fake)
	_, _, err := r.Create(context.Background(), "app1", testReq())
	var conf *ConflictError
	if !errors.As(err, &conf) {
		t.Fatalf("err = %v, want *ConflictError (never auto-pick)", err)
	}
}

func TestReconcileRefusesCreateEchoMismatch(t *testing.T) {
	fake := fakeWithApp(t)
	// Intent claims digest BBBB but the image URI carries
	// AAAA: the created machine echoes AAAA → the create
	// echo must fail the triple check (trust-but-verify).
	req := testReq()
	req.Metadata["image-digest"] = "sha256:" + strings.Repeat("b", 64)
	r := NewReconciler(fake)
	_, _, err := r.Create(context.Background(), "app1", req)
	var conf *ConflictError
	if !errors.As(err, &conf) {
		t.Fatalf("err = %v, want *ConflictError (echo mismatch)", err)
	}
}

func TestReconcileNoRetryOnDefinitiveFailure(t *testing.T) {
	fake := fakeWithApp(t)
	denied := &DeniedError{Op: "create", Detail: "bad image"}
	fake.FailCreateWith = denied
	r := NewReconciler(fake)
	_, _, err := r.Create(context.Background(), "app1", testReq())
	if !errors.Is(err, denied) && !errors.As(err, new(*DeniedError)) {
		t.Fatalf("err = %v, want the definitive denial", err)
	}
	// One list (the idempotency fast path BEFORE the
	// create) + one create; nothing past the denial.
	if fake.CreateCalls() != 1 || fake.ListCalls() != 1 {
		t.Fatalf("definitive failure must not reconcile past denial (creates=%d lists=%d)",
			fake.CreateCalls(), fake.ListCalls())
	}
}

func TestReconcileIdempotent(t *testing.T) {
	fake := fakeWithApp(t)
	r := NewReconciler(fake)
	ctx := context.Background()
	first, adopted1, err := r.Create(ctx, "app1", testReq())
	if err != nil || adopted1 {
		t.Fatalf("first = %+v %v %v (want fresh)", first, adopted1, err)
	}
	second, adopted2, err := r.Create(ctx, "app1", testReq())
	if err != nil {
		t.Fatal(err)
	}
	if !adopted2 || second.ID != first.ID {
		t.Fatalf("second = %+v adopted=%v (want adopt of %s)", second, adopted2, first.ID)
	}
	if fake.CreateCalls() != 1 {
		t.Fatalf("create calls = %d, want 1", fake.CreateCalls())
	}
}

func TestReconcileSerializesPerDeployID(t *testing.T) {
	fake := fakeWithApp(t)
	r := NewReconciler(fake)
	const n = 8
	var wg sync.WaitGroup
	ids := make([]string, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m, _, err := r.Create(context.Background(), "app1", testReq())
			if err == nil {
				ids[i] = m.ID
			}
			errs[i] = err
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d: %v", i, err)
		}
		if ids[i] != ids[0] {
			t.Fatalf("ids diverge: %v", ids)
		}
	}
	if got := len(fake.Machines()); got != 1 {
		t.Fatalf("machines = %d, want 1 (serialized)", got)
	}
}

func TestDeterministicName(t *testing.T) {
	if NameForDeploy("dep-1") != NameForDeploy("dep-1") {
		t.Fatal("name not deterministic")
	}
	if NameForDeploy("dep-1") == NameForDeploy("dep-2") {
		t.Fatal("deploy ids collide")
	}
}

func TestProofGate(t *testing.T) {
	if _, err := NewLiveClient("tok", LiveProof{}); !isUnproven(err) {
		t.Fatalf("zero proof err = %v (want Unproven)", err)
	}
	bad := testProof()
	bad.ContractVersion = "ancient"
	if _, err := NewLiveClient("tok", bad); !isUnproven(err) {
		t.Fatalf("stale version err = %v (want Unproven)", err)
	}
	missing := testProof()
	delete(missing.Observations, RequiredObservations[0])
	_, err := NewLiveClient("tok", missing)
	if !isUnproven(err) || !strings.Contains(err.Error(), RequiredObservations[0]) {
		t.Fatalf("missing obs err = %v (want Unproven naming %q)", err, RequiredObservations[0])
	}
	if _, err := NewLiveClient("", testProof()); !isUnproven(err) {
		t.Fatalf("empty token err = %v (want Unproven/refusal)", err)
	}
	if _, err := NewLiveClient("tok", testProof()); err != nil {
		t.Fatalf("valid proof rejected: %v", err)
	}
}

func isUnproven(err error) bool {
	var u *UnprovenError
	return errors.As(err, &u)
}

// liveTestClient builds a LiveClient against an httptest
// server (hermetic wire-shape proofs, no Fly needed).
func liveTestClient(t *testing.T, h http.HandlerFunc) (*LiveClient, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	c, err := NewLiveClient("test-token", testProof(), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return c, srv
}

func TestLiveClientListFilterSyntax(t *testing.T) {
	var gotQuery string
	c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Write([]byte(`[]`))
	})
	_, err := c.ListMachines(context.Background(), "app1", MetadataSelector{"deployment-id": "dep-9"})
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery != "metadata.deployment-id=dep-9" {
		t.Fatalf("query = %q (want exact server-side filter syntax)", gotQuery)
	}
}

func TestLiveClientSecretsListFenced(t *testing.T) {
	var gotQuery string
	const secretValue = "s3cr3t-value-never-leaves"
	c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		// Hostile server: answers WITH values (as if
		// show_secrets were honored). Structural decode
		// must drop them — SecretRef has no Value field.
		fmt.Fprintf(w, `{"secrets":[{"name":"DB","digest":"ab12","value":%q}]}`, secretValue)
	})
	refs, err := c.SecretsList(context.Background(), "app1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gotQuery, "show_secrets") {
		t.Fatalf("list sent show_secrets (fence breached): %q", gotQuery)
	}
	if len(refs) != 1 || refs[0].Name != "DB" || refs[0].Digest != "ab12" {
		t.Fatalf("refs = %+v", refs)
	}
	if strings.Contains(fmt.Sprintf("%+v", refs), secretValue) {
		t.Fatal("secret value survived into the decoded result")
	}
}

func TestLiveClientCreateCarriesSecretsVersion(t *testing.T) {
	var body map[string]any
	c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"id":"m-1","name":"n","state":"created","image_ref":{"digest":"sha256:` + strings.Repeat("a", 64) + `"},"config":{"metadata":{"deployment-id":"dep-test-1"}}}`))
	})
	_, err := c.CreateMachine(context.Background(), "app1", testReq())
	if err != nil {
		t.Fatal(err)
	}
	if body["min_secrets_version"] != float64(7) {
		t.Fatalf("create body = %v (want min_secrets_version 7)", body)
	}
	cfg, _ := body["config"].(map[string]any)
	if cfg["image"] != testReq().ImageURI {
		t.Fatalf("config.image = %v", cfg["image"])
	}
	md, _ := cfg["metadata"].(map[string]any)
	if md["deployment-id"] != "dep-test-1" {
		t.Fatalf("config.metadata = %v", md)
	}
}

func TestLiveClientAuthTyping(t *testing.T) {
	c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"bad token"}`))
	})
	_, err := c.GetMachine(context.Background(), "app1", "m-1")
	var ae *AuthError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v (want *AuthError)", err)
	}
	if strings.Contains(err.Error(), "test-token") || strings.Contains(err.Error(), "bad token") {
		t.Fatalf("auth error echoes secrets/body: %v", err)
	}
}

func TestLiveClientRedactsSetEcho(t *testing.T) {
	const secretValue = "v4lue-to-redact"
	c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"version":9,"secrets":[{"name":"DB","digest":"cd34","value":%q}]}`, secretValue)
	})
	res, err := c.SecretsSet(context.Background(), "app1", map[string]string{"DB": secretValue})
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != 9 || len(res.Secrets) != 1 || res.Secrets[0].Digest != "cd34" {
		t.Fatalf("res = %+v", res)
	}
	if strings.Contains(fmt.Sprintf("%+v", res), secretValue) {
		t.Fatal("set-response value echo survived redaction")
	}
}

func TestLiveClientClassifiesAmbiguous(t *testing.T) {
	for _, code := range []int{408, 409, 429, 500, 503} {
		c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		})
		_, err := c.CreateMachine(context.Background(), "app1", testReq())
		if !IsAmbiguous(err) {
			t.Fatalf("status %d: err = %v (want ambiguous)", code, err)
		}
	}
	c, _ := liveTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	_, err := c.CreateMachine(context.Background(), "app1", testReq())
	if IsAmbiguous(err) {
		t.Fatalf("400 err = %v (want definitive, not ambiguous)", err)
	}
}

func TestHealthCheckWaitsForStarted(t *testing.T) {
	fake := fakeWithApp(t)
	ctx := context.Background()
	fake.SeedMachine("app1", Machine{ID: "m-up", Name: "n", State: "started"})
	m, err := fake.HealthCheck(ctx, "app1", "m-up", time.Second)
	if err != nil || m.State != "started" {
		t.Fatalf("healthy = %+v %v", m, err)
	}
	fake.SeedMachine("app1", Machine{ID: "m-down", Name: "n", State: "created"})
	if _, err := fake.HealthCheck(ctx, "app1", "m-down", time.Second); !IsAmbiguous(err) {
		t.Fatalf("unstarted err = %v (want ambiguous timeout)", err)
	}
}

func TestFakeAppRoundtrip(t *testing.T) {
	fake := NewFakeMachines()
	if err := fake.CreateApp(context.Background(), "throwaway-1", "org"); err != nil {
		t.Fatal(err)
	}
	// Unknown app refuses machine ops (no cross-app leakage).
	if _, err := fake.CreateMachine(context.Background(), "nope", testReq()); err == nil {
		t.Fatal("create into unknown app succeeded (want refusal)")
	}
	if err := fake.DeleteApp(context.Background(), "throwaway-1"); err != nil {
		t.Fatal(err)
	}
}

func TestEnsurePublicNetworking(t *testing.T) {
	fake := NewFakeMachines()
	if err := fake.CreateApp(context.Background(), "app1", "org"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	got, err := fake.EnsurePublicNetworking(ctx, "app1", "shared_v4")
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != "shared_v4" || got.IP == "" {
		t.Fatalf("ip = %+v", got)
	}
	again, err := fake.EnsurePublicNetworking(ctx, "app1", "shared_v4")
	if err != nil || again.IP != got.IP {
		t.Fatalf("second ensure = %+v %v (want idempotent %s)", again, err, got.IP)
	}
}

// TestDeleteMachineForceContract pins the live 412 precondition
// mirror (Bug6 F-4): a started machine refuses ordinary delete
// (412-shaped) and survives; force delete destroys it and
// wait-for-destroyed succeeds via the tombstone.
func TestDeleteMachineForceContract(t *testing.T) {
	fake := fakeWithApp(t)
	fake.SeedMachine("app1", Machine{ID: "m-run", State: "started"})
	if err := fake.DeleteMachine(context.Background(), "app1", "m-run"); err == nil || !strings.Contains(err.Error(), "412") {
		t.Fatalf("non-force delete err = %v, want 412", err)
	}
	if _, err := fake.GetMachine(context.Background(), "app1", "m-run"); err != nil {
		t.Fatalf("machine gone after refused delete: %v", err)
	}
	if err := fake.DeleteMachine(context.Background(), "app1", "m-run", true); err != nil {
		t.Fatalf("force delete: %v", err)
	}
	wr, err := fake.WaitMachine(context.Background(), "app1", "m-run", "destroyed", time.Second)
	if err != nil || wr.State != "destroyed" {
		t.Fatalf("wait-for-destroyed = %+v err=%v", wr, err)
	}
	// Positive control: stopped machine deletes without force.
	fake.SeedMachine("app1", Machine{ID: "m-stop", State: "stopped"})
	if err := fake.DeleteMachine(context.Background(), "app1", "m-stop"); err != nil {
		t.Fatalf("stopped delete: %v", err)
	}
}
