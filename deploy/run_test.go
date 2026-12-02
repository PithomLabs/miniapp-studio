package deploy

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// deployFixture/release runs a full broker deploy on the double and
// returns workspace + receipt.
func deployFixture(t *testing.T) (string, *Receipt, *SpriteDouble) {
	t.Helper()
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	s := admitWorkspace(t, dir)
	bundle, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBinding(s, "sprite", "deploy", bundle.Digest)
	if err != nil {
		t.Fatal(err)
	}
	rec := approveRecord(t, dir, live)
	got, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	return dir, got, dbl
}

func TestRunReleaseExecutes(t *testing.T) {
	ctx := context.Background()
	_, dep, dbl := deployFixture(t)
	rec, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", dep.RelID, "one-pending-invoice", "prepare_review")
	if err != nil {
		t.Fatalf("RunRelease: %v", err)
	}
	if rec.RelID != dep.RelID || rec.SpecDigest != dep.SpecDigest || !rec.Completed {
		t.Fatalf("record = %+v", rec)
	}
	if len(rec.Outputs) == 0 || len(rec.Messages) == 0 {
		t.Fatalf("empty result: %+v", rec)
	}
	// Listed and readable back.
	all, err := ListRuns(ctx, dbl, "invoice-review")
	if err != nil || len(all) != 1 || all[0].RunID != rec.RunID {
		t.Fatalf("runs = %+v %v", all, err)
	}
	back, err := ReadRun(ctx, dbl, "invoice-review", rec.RunID[:6])
	if err != nil || back.RunID != rec.RunID {
		t.Fatalf("read = %+v %v", back, err)
	}
}

func TestRunReleaseRefusesTamper(t *testing.T) {
	ctx := context.Background()
	_, dep, dbl := deployFixture(t)
	// Tamper with the released spec bytes.
	p := dbl.Base() + "/releases/" + dep.RelID + "/miniappspec.json"
	raw, err := dbl.ReadFile(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(raw), "Acme", "AcmeX", 1)
	if tampered == string(raw) {
		t.Fatal("tamper anchor missing")
	}
	if err := dbl.WriteFile(ctx, p, []byte(tampered)); err != nil {
		t.Fatal(err)
	}
	if _, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", dep.RelID, "one-pending-invoice", "prepare_review"); err == nil ||
		!strings.Contains(err.Error(), "does not match released identity") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunReleaseRefusesV4(t *testing.T) {
	ctx := context.Background()
	_, dep, dbl := deployFixture(t)
	v4 := `{"schemaVersion":"miniappspec/v4","messages":[{"messageId":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","conversationId":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","speaker":"human","actorId":"user_7","createdAt":"2026-12-01T09:00:00Z","content":"x"}]}`
	p := dbl.Base() + "/releases/" + dep.RelID + "/miniappspec.json"
	if err := dbl.WriteFile(ctx, p, []byte(v4)); err != nil {
		t.Fatal(err)
	}
	if _, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", dep.RelID, "one-pending-invoice", "prepare_review"); err == nil ||
		!strings.Contains(err.Error(), "not a v1 application spec") {
		t.Fatalf("err = %v", err)
	}
}

func TestBackendReadFileBounded(t *testing.T) {
	ctx := context.Background()
	big := make([]byte, spec.MaxSpecBytes+1)
	for i := range big {
		big[i] = 'x'
	}
	local := NewLocalBackend(t.TempDir())
	if err := local.WriteFile(ctx, local.Base()+"/big.json", big); err != nil {
		t.Fatal(err)
	}
	if _, err := local.ReadFile(ctx, local.Base()+"/big.json"); err == nil {
		t.Fatal("local backend read unbounded")
	} else {
		var tl *spec.TooLargeError
		if !errors.As(err, &tl) {
			t.Fatalf("err = %T %v", err, err)
		}
	}
	dbl := NewSpriteDouble()
	dbl.Files[dbl.Base()+"/big.json"] = big
	if _, err := dbl.ReadFile(ctx, dbl.Base()+"/big.json"); err == nil {
		t.Fatal("double read unbounded")
	}
}

func TestRunReleaseUnknowns(t *testing.T) {
	ctx := context.Background()
	_, dep, dbl := deployFixture(t)
	if _, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", "nogit-deadbeefcafe", "one-pending-invoice", "prepare_review"); err == nil {
		t.Fatal("unknown release ran")
	}
	if _, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", dep.RelID, "nope", "prepare_review"); err == nil {
		t.Fatal("unknown fixture ran")
	}
	if _, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", dep.RelID, "one-pending-invoice", "nope"); err == nil {
		t.Fatal("unknown workflow ran")
	}
	if _, err := ReadRun(ctx, dbl, "invoice-review", "deadbeef"); err == nil {
		t.Fatal("unknown run read")
	}
	if all, err := ListRuns(ctx, NewSpriteDouble(), "invoice-review"); err != nil || len(all) != 0 {
		t.Fatalf("empty runs = %+v %v", all, err)
	}
}

func TestRunReleaseLocalBackend(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	backend := NewLocalBackend(t.TempDir())
	s := admitWorkspace(t, dir)
	bundle, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBinding(s, "local", "deploy", bundle.Digest)
	if err != nil {
		t.Fatal(err)
	}
	rec := approveRecord(t, dir, live)
	dep, err := (&Broker{Backend: backend}).Deploy(ctx, dir, rec, s, "local")
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunRelease(ctx, backend, "invoice-review", "acme-workspace", dep.RelID, "escalation-watch", "escalate")
	if err != nil {
		t.Fatalf("RunRelease local: %v", err)
	}
	if !got.Completed {
		t.Fatalf("record = %+v", got)
	}
	// Real run file on disk, namespaced per app.
	matches, _ := filepath.Glob(filepath.Join(backend.Base(), "runs", "invoice-review", "*.json"))
	if len(matches) != 1 {
		t.Fatalf("run files = %v", matches)
	}
}
