package river

// Migration helper tests (RT2). RED-first: version introspection must work
// against a lazy (undialed) pool; real migration runs need Neon (RT5).

import (
	"testing"
)

func TestMigrationVersions_NonEmpty(t *testing.T) {
	versions, err := MigrationVersions(lazyPool(t))
	if err != nil {
		t.Fatalf("version introspection must not dial: %v", err)
	}
	if len(versions) == 0 {
		t.Fatal("expected non-empty embedded migration set")
	}
	if versions[0].Version != 1 {
		t.Errorf("first migration must be v1, got %+v", versions[0])
	}
	for i := 1; i < len(versions); i++ {
		if versions[i].Version <= versions[i-1].Version {
			t.Fatalf("versions must ascend: %+v", versions)
		}
	}
}
