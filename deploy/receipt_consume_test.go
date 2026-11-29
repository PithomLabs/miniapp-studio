package deploy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestReceipts(t *testing.T) {
	dir := t.TempDir()
	if _, err := LatestDeploy(dir, "sprite"); err == nil {
		t.Fatal("latest deploy on empty workspace")
	}
	if _, err := FindRelease(dir, "r1"); err == nil {
		t.Fatal("found release on empty workspace")
	}
	mk := func(op, rel, at string) {
		if _, err := WriteReceipt(dir, Receipt{AppID: "a", Operation: op,
			Target: "sprite", RelID: rel, At: at}); err != nil {
			t.Fatal(err)
		}
	}
	mk("deploy", "r1", "2026-01-01T00:00:00Z")
	mk("deploy", "r2", "2026-01-02T00:00:00Z")
	mk("stop", "r2", "2026-01-03T00:00:00Z")
	latest, err := LatestDeploy(dir, "sprite")
	if err != nil || latest.RelID != "r2" {
		t.Fatalf("latest = %+v %v", latest, err)
	}
	found, err := FindRelease(dir, "r1")
	if err != nil || found.RelID != "r1" {
		t.Fatalf("find = %+v %v", found, err)
	}
	all, err := ListReceipts(dir)
	if err != nil || len(all) != 3 || all[0].RelID != "r1" {
		t.Fatalf("list = %+v %v", all, err)
	}
	if _, err := LatestDeploy(dir, "machine"); err == nil {
		t.Fatal("latest deploy on unused target")
	}
}

func TestConsumeRaceExactlyOneWins(t *testing.T) {
	dir := t.TempDir()
	rec := filepath.Join(dir, "deploy-abc.json")
	if err := os.WriteFile(rec, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	const n = 16
	var wins atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			// Verify sleeps to force overlap inside the section.
			err := Consume(dir, rec, func() error { time.Sleep(5 * time.Millisecond); return nil })
			if err == nil {
				wins.Add(1)
			} else if !strings.Contains(err.Error(), "already consumed") {
				t.Errorf("unexpected consume error: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("wins = %d, want exactly 1", wins.Load())
	}
}

func TestConsumeBurnsFailedVerify(t *testing.T) {
	dir := t.TempDir()
	rec := filepath.Join(dir, "deploy-abc.json")
	if err := os.WriteFile(rec, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Consume(dir, rec, func() error { return fmt.Errorf("drift") }); err == nil {
		t.Fatal("failed verify accepted")
	}
	// Even a now-passing verify refuses: the claim is burned.
	if err := Consume(dir, rec, func() error { return nil }); err == nil ||
		!strings.Contains(err.Error(), "already consumed") {
		t.Fatalf("replay err = %v", err)
	}
}

func TestLockSerializes(t *testing.T) {
	dir := t.TempDir()
	unlock, err := Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	released := make(chan struct{})
	go func() {
		un2, err := Lock(dir)
		if err != nil {
			t.Errorf("second lock: %v", err)
			return
		}
		defer un2()
		close(released)
	}()
	select {
	case <-released:
		t.Fatal("lock did not serialize")
	case <-time.After(50 * time.Millisecond):
	}
	unlock()
	select {
	case <-released:
	case <-time.After(2 * time.Second):
		t.Fatal("lock did not release")
	}
}
