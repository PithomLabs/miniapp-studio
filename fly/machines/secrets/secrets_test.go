package secrets

import (
	"context"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

func TestBindForwardsSecretsSurface(t *testing.T) {
	fake := machines.NewFakeMachines()
	ctx := context.Background()
	if err := fake.CreateApp(ctx, "app1", "org"); err != nil {
		t.Fatal(err)
	}
	api := Bind(fake)
	res, err := api.SecretsSet(ctx, "app1", map[string]string{"DB": "v"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != 1 || len(res.Secrets) != 1 {
		t.Fatalf("res = %+v", res)
	}
	refs, err := api.SecretsList(ctx, "app1")
	if err != nil || len(refs) != 1 || refs[0].Name != "DB" {
		t.Fatalf("refs = %+v %v", refs, err)
	}
	if err := api.SecretsDelete(ctx, "app1", "DB"); err != nil {
		t.Fatal(err)
	}
	if refs, _ := api.SecretsList(ctx, "app1"); len(refs) != 0 {
		t.Fatalf("refs after delete = %+v", refs)
	}
}
