package automation

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/attest"
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/r0"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func testService(t *testing.T) (*Service, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	app, err := store.NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(app.Close)
	att, err := attest.New(app)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := New(app, *att)
	if err != nil {
		t.Fatal(err)
	}
	return svc, owner
}

const autoDef = `{"steps":[
	{"id":"intake","op":"sequence","capability":"party.contact.upsert"},
	{"id":"wait-accept","op":"wait","timeout_seconds":3600},
	{"id":"done","op":"terminal"}]}`

var autoPins = []Pin{
	{Capability: "party.contact.upsert", Version: "1.0.0", Provider: "hubspot", Ref: "conn-1", Contract: "hubspot/3.1.0"},
}

func mustAttest(t *testing.T, svc *Service, tenant string) {
	t.Helper()
	if _, err := svc.attest.(*attest.Service).Record(context.Background(), tenant, attest.SubjectConnection, "hubspot", "conn-1", "op-a", "fixture attested", 0); err != nil {
		t.Fatalf("Record attestation: %v", err)
	}
}

func TestAutomationLifecycle(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	mustAttest(t, svc, "tenant-auto-1")
	a, err := svc.Create(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0", []byte(autoDef), autoPins, "op-a")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if a.State != r0.AutomationDraft {
		t.Fatalf("state = %s", a.State)
	}
	if _, err := svc.Activate(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); !errors.Is(err, ErrAutomationState) {
		t.Fatalf("draft->activate = %v, want state error", err)
	}
	if _, err := svc.Validate(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if _, err := svc.Activate(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if _, err := svc.Suspend(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); err != nil {
		t.Fatalf("Suspend: %v", err)
	}
	if _, err := svc.Resume(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	if _, err := svc.Deprecate(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); err != nil {
		t.Fatalf("Deprecate: %v", err)
	}
	got, err := svc.Retire(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0")
	if err != nil || got.State != r0.AutomationRetired {
		t.Fatalf("Retire = %+v, %v", got, err)
	}
	if _, err := svc.Resume(ctx, "tenant-auto-1", "lead-to-payment", "1.0.0"); !errors.Is(err, ErrAutomationState) {
		t.Fatalf("retired->resume = %v, want state error", err)
	}
}

func TestAutomationImmutable(t *testing.T) {
	svc, owner := testService(t)
	ctx := context.Background()
	mustAttest(t, svc, "tenant-auto-2")
	if _, err := svc.Create(ctx, "tenant-auto-2", "frozen", "1.0.0", []byte(autoDef), autoPins, "op-a"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := owner.Exec(ctx, `UPDATE studio.automations SET definition = '{}' WHERE tenant_id = 'tenant-auto-2'`); err == nil {
		t.Fatal("definition UPDATE accepted, want trigger refusal")
	}
	if _, err := owner.Exec(ctx, `UPDATE studio.automations SET state = 'retired' WHERE tenant_id = 'tenant-auto-2'`); err != nil {
		t.Fatalf("state UPDATE refused: %v", err)
	}
}

func TestAutomationRevalidateAtActivation(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	att := svc.attest.(*attest.Service)
	id, err := att.Record(ctx, "tenant-auto-3", attest.SubjectConnection, "hubspot", "conn-1", "op-a", "fixture", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, "tenant-auto-3", "lapse", "1.0.0", []byte(autoDef), autoPins, "op-a"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Validate(ctx, "tenant-auto-3", "lapse", "1.0.0"); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := att.Revoke(ctx, "tenant-auto-3", id); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, err := svc.Activate(ctx, "tenant-auto-3", "lapse", "1.0.0"); !errors.Is(err, ErrAutomationInvalid) {
		t.Fatalf("activate after revoke = %v, want invalid", err)
	}
	got, err := svc.Get(ctx, "tenant-auto-3", "lapse", "1.0.0")
	if err != nil || got.State != r0.AutomationValidated {
		t.Fatalf("state after refused activation = %+v, %v", got, err)
	}
}

func TestAutomationConcurrentActivate(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	mustAttest(t, svc, "tenant-auto-6")
	if _, err := svc.Create(ctx, "tenant-auto-6", "race", "1.0.0", []byte(autoDef), autoPins, "op-a"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Validate(ctx, "tenant-auto-6", "race", "1.0.0"); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	const n = 8
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.Activate(ctx, "tenant-auto-6", "race", "1.0.0")
		}(i)
	}
	wg.Wait()
	wins := 0
	for _, err := range errs {
		if err == nil {
			wins++
		} else if !errors.Is(err, ErrAutomationState) {
			t.Fatalf("concurrent activate error = %v, want state error", err)
		}
	}
	if wins != 1 {
		t.Fatalf("concurrent activate wins = %d, want exactly 1", wins)
	}
	got, err := svc.Get(ctx, "tenant-auto-6", "race", "1.0.0")
	if err != nil || got.State != r0.AutomationActive {
		t.Fatalf("final state = %+v, %v", got, err)
	}
}

func TestAutomationConcurrentActivateRevoke(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	att := svc.attest.(*attest.Service)
	const rounds = 10
	for r := 0; r < rounds; r++ {
		tenant := "tenant-auto-race"
		id, err := att.Record(ctx, tenant, attest.SubjectConnection, "hubspot", "conn-1", "op-a", "fixture", 0)
		if err != nil {
			t.Fatalf("round %d Record: %v", r, err)
		}
		name := "hammer"
		ver := "1.0." + strconv.Itoa(r)
		if _, err := svc.Create(ctx, tenant, name, ver, []byte(autoDef), autoPins, "op-a"); err != nil {
			t.Fatalf("round %d Create: %v", r, err)
		}
		if _, err := svc.Validate(ctx, tenant, name, ver); err != nil {
			t.Fatalf("round %d Validate: %v", r, err)
		}
		var wg sync.WaitGroup
		errs := make([]error, 4)
		for i := 0; i < 3; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				_, errs[i] = svc.Activate(ctx, tenant, name, ver)
			}(i)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[3] = att.Revoke(ctx, tenant, id)
		}()
		wg.Wait()
		for _, err := range errs[:3] {
			if err != nil && !errors.Is(err, ErrAutomationInvalid) && !errors.Is(err, ErrAutomationState) {
				t.Fatalf("round %d activate = %v, want legal outcome", r, err)
			}
			if err != nil && strings.Contains(err.Error(), "deadlock") {
				t.Fatalf("round %d deadlock: %v", r, err)
			}
		}
		if errs[3] != nil {
			t.Fatalf("round %d revoke = %v", r, errs[3])
		}
		// Final state must be coherent: active only if the grant
		// won its race; validated means every attempt lost.
		got, err := svc.Get(ctx, tenant, name, ver)
		if err != nil {
			t.Fatalf("round %d Get: %v", r, err)
		}
		if got.State != r0.AutomationActive && got.State != r0.AutomationValidated {
			t.Fatalf("round %d final state = %s", r, got.State)
		}
	}
}

func TestAutomationTenantIsolatedRevocation(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	att := svc.attest.(*attest.Service)
	for _, tenant := range []string{"tenant-auto-7", "tenant-auto-8"} {
		if _, err := att.Record(ctx, tenant, attest.SubjectConnection, "hubspot", "conn-1", "op-a", "fixture", 0); err != nil {
			t.Fatalf("Record %s: %v", tenant, err)
		}
		if _, err := svc.Create(ctx, tenant, "iso", "1.0.0", []byte(autoDef), autoPins, "op-a"); err != nil {
			t.Fatalf("Create %s: %v", tenant, err)
		}
		if _, err := svc.Validate(ctx, tenant, "iso", "1.0.0"); err != nil {
			t.Fatalf("Validate %s: %v", tenant, err)
		}
	}
	// Revoke only tenant-8's attestation; tenant-7 must be unaffected.
	live, err := att.Live(ctx, "tenant-auto-8")
	if err != nil || len(live) != 1 {
		t.Fatalf("Live tenant-8 = %+v, %v", live, err)
	}
	if err := att.Revoke(ctx, "tenant-auto-8", live[0].ID); err != nil {
		t.Fatalf("Revoke tenant-8: %v", err)
	}
	if _, err := svc.Activate(ctx, "tenant-auto-7", "iso", "1.0.0"); err != nil {
		t.Fatalf("Activate tenant-7 after tenant-8 revoke: %v", err)
	}
	if _, err := svc.Activate(ctx, "tenant-auto-8", "iso", "1.0.0"); !errors.Is(err, ErrAutomationInvalid) {
		t.Fatalf("Activate tenant-8 after own revoke = %v, want invalid", err)
	}
}

func TestAutomationIsolation(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()
	mustAttest(t, svc, "tenant-auto-4")
	if _, err := svc.Create(ctx, "tenant-auto-4", "private", "1.0.0", []byte(autoDef), autoPins, "op-a"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Get(ctx, "tenant-auto-5", "private", "1.0.0"); !errors.Is(err, ErrAutomationNotFound) {
		t.Fatalf("cross-tenant Get = %v, want not found", err)
	}
	list, err := svc.List(ctx, "tenant-auto-5")
	if err != nil || len(list) != 0 {
		t.Fatalf("cross-tenant List = %v, %v", list, err)
	}
	if _, err := svc.Create(ctx, "tenant-auto-4", "private", "1.0.0", []byte(autoDef), autoPins, "op-a"); err == nil {
		t.Fatal("duplicate version accepted")
	} else if !strings.Contains(err.Error(), "automation: create") {
		t.Fatalf("duplicate error = %v", err)
	}
}
