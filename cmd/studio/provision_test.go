package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func readOperatorsDoc(t *testing.T, path string) []operatorEntry {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Operators []operatorEntry `json:"operators"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Operators
}

func TestUpsertOperatorsSymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim.json")
	if err := os.WriteFile(victim, []byte(`{"operators":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "ops.json")
	if err := os.Symlink(victim, link); err != nil {
		t.Fatal(err)
	}
	entry := operatorEntry{Tenant: "t", Binding: "b", LoginTokenSHA256: "h", FrameworkCredential: "c"}
	if err := upsertOperatorsFile(link, entry); err == nil {
		t.Error("symlinked operators file accepted, want refusal")
	}
	raw, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"operators":[]}` {
		t.Errorf("victim content changed to %q", raw)
	}
}

func TestUpsertOperatorsSequential(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ops.json")
	mk := func(tenant, cred string) operatorEntry {
		return operatorEntry{Tenant: tenant, Binding: "b", LoginTokenSHA256: "h-" + cred, FrameworkCredential: cred}
	}
	if err := upsertOperatorsFile(path, mk("t1", "c1")); err != nil {
		t.Fatal(err)
	}
	if err := upsertOperatorsFile(path, mk("t2", "c2")); err != nil {
		t.Fatal(err)
	}
	if err := upsertOperatorsFile(path, mk("t1", "c1b")); err != nil {
		t.Fatal(err)
	}
	got := readOperatorsDoc(t, path)
	if len(got) != 2 {
		t.Fatalf("entries = %d, want 2 (append + replace)", len(got))
	}
	for _, op := range got {
		if op.Tenant == "t1" && op.FrameworkCredential != "c1b" {
			t.Errorf("t1 not replaced: %+v", op)
		}
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", fi.Mode())
	}
}

func TestUpsertOperatorsConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ops.json")
	const n = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = upsertOperatorsFile(path, operatorEntry{
				Tenant: fmt.Sprintf("t-%d", i), Binding: "b",
				LoginTokenSHA256: "h", FrameworkCredential: "c",
			})
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("upsert %d: %v", i, err)
		}
	}
	if got := readOperatorsDoc(t, path); len(got) != n {
		t.Errorf("entries = %d, want %d (lost update)", len(got), n)
	}
}
