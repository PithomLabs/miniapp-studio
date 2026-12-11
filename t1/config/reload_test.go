package config

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func reloadSpec() Spec {
	return Spec{
		Prefix:  "R_",
		Version: "1.0.0",
		Fields: []Field{
			{Name: "LEVEL", Default: "info", Reloadable: true},
			{Name: "PORT", Default: "8080"},
		},
	}
}

func TestReload_AcceptsReloadable(t *testing.T) {
	env := map[string]string{}
	snap, err := LoadSpec(reloadSpec(), mapLookup(env), mapKeys(env), Source{Env: "dev", Name: "test"})
	if err != nil {
		t.Fatal(err)
	}
	env["R_LEVEL"] = "debug"
	next, err := snap.Reload(mapLookup(env))
	if err != nil {
		t.Fatalf("reloadable change refused: %v", err)
	}
	if got := next.Get("LEVEL"); got != "debug" {
		t.Fatalf("LEVEL = %q", got)
	}
	// Receiver untouched (the old snapshot is the rollback).
	if got := snap.Get("LEVEL"); got != "info" {
		t.Fatalf("receiver mutated: %q", got)
	}
	// Provenance carried, digest refreshed.
	if next.Provenance().Env != "dev" {
		t.Fatalf("provenance = %+v", next.Provenance())
	}
	if next.Provenance().Digest == snap.Provenance().Digest {
		t.Fatal("digest unchanged after reloadable change")
	}
}

func TestReload_RefusesFrozen(t *testing.T) {
	env := map[string]string{}
	snap, err := LoadSpec(reloadSpec(), mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatal(err)
	}
	env["R_PORT"] = "9090"
	_, err = snap.Reload(mapLookup(env))
	if err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("err = %v, must refuse non-reloadable change", err)
	}
}

func TestReload_RefusesVersionChange(t *testing.T) {
	env := map[string]string{"R_SCHEMA_VERSION": "1.0.0"}
	snap, err := LoadSpec(reloadSpec(), mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatal(err)
	}
	env["R_SCHEMA_VERSION"] = "1.0.1"
	_, err = snap.Reload(mapLookup(env))
	if err == nil || !strings.Contains(err.Error(), "SCHEMA_VERSION") {
		t.Fatalf("err = %v, must refuse version change", err)
	}
}

func TestReload_ReRunsChecks(t *testing.T) {
	s := reloadSpec()
	s.Checks = []CheckFunc{func(snap Snapshot) error {
		if snap.Get("LEVEL") == "bogus" {
			return fmt.Errorf("test: bogus level")
		}
		return nil
	}}
	snap, err := LoadSpec(s, mapLookup(nil), []string{}, Source{}) // N-06: strict load requires non-nil keys
	if err != nil {
		t.Fatal(err)
	}
	_, err = snap.Reload(mapLookup(map[string]string{"R_LEVEL": "bogus"}))
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Fatalf("err = %v, must re-run checks on the candidate", err)
	}
}

func TestReload_ConcurrentSafe(t *testing.T) {
	// Rotation-race analog at the config layer: concurrent
	// Reloads over a changing lookup must each return a
	// coherent snapshot (or a clean refusal), never a torn one.
	// Run under -race in the t1 suite.
	env := map[string]string{}
	snap, err := LoadSpec(reloadSpec(), mapLookup(env), mapKeys(env), Source{})
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	lookup := func(k string) (string, bool) {
		mu.Lock()
		defer mu.Unlock()
		v, ok := env[k]
		return v, ok
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mu.Lock()
			env["R_LEVEL"] = fmt.Sprintf("level-%d", i)
			mu.Unlock()
			next, err := snap.Reload(lookup)
			if err != nil {
				return // clean refusal acceptable under churn
			}
			got := next.Get("LEVEL")
			if !strings.HasPrefix(got, "level-") && got != "info" {
				t.Errorf("torn snapshot: LEVEL = %q", got)
			}
			// Original never mutates under concurrency.
			if snap.Get("LEVEL") != "info" {
				t.Errorf("receiver mutated: %q", snap.Get("LEVEL"))
			}
		}(i)
	}
	wg.Wait()
}
