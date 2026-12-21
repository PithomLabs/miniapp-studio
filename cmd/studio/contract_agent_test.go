package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

func emitJSON(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := runContractTo(append([]string{"emit", "--format", "json"}, args...), &out); err != nil {
		t.Fatalf("emit %v: %v", args, err)
	}
	return out.String()
}

func TestContractEmitDeterministic(t *testing.T) {
	a := emitJSON(t, "--skills", "../../skills/catalog")
	b := emitJSON(t, "--skills", "../../skills/catalog")
	if a != b {
		t.Fatal("contract emit is not deterministic")
	}
	if !strings.Contains(a, "mcp.framework_get") {
		t.Error("framework tools missing from the contract")
	}
	if !strings.Contains(a, `"validators"`) {
		t.Error("validator section missing")
	}
}

func TestContractEmitMiniappAndProviderDeclarations(t *testing.T) {
	dir := writeDeclFixture(t, `package demo

import "github.com/PithomLabs/miniapp-studio/sdk"

func bind(d sdk.CapabilityDeclaration) {}

func demo() {
	bind(sdk.CapabilityDeclaration{
		Name:        "cap.demo",
		Kind:        sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}},
	})
}
`)
	got := emitJSON(t, dir, "--skills", "")
	if !strings.Contains(got, "provider.cap.demo") {
		t.Fatalf("provider declaration missing from contract:\n%s", got)
	}
}

func TestContractEmitOutFileMatchesStdout(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "capabilities.json")
	stdout := emitJSON(t, "--skills", "", "--out", outPath)
	saved, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != stdout {
		t.Fatal("--out file does not match stdout")
	}
}

func TestContractEmitUsage(t *testing.T) {
	var out bytes.Buffer
	if err := runContractTo([]string{"emit", "a", "b"}, &out); err == nil {
		t.Fatal("two positional dirs accepted")
	}
	if err := runContractTo([]string{"emit", "--format", "yaml"}, &out); err == nil {
		t.Fatal("bad format accepted")
	}
}

// writeDeclFixture creates a real module so type-aware extraction runs.
func writeDeclFixture(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	sdkDir, err := filepath.Abs("../../sdk")
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/declfixture\n\ngo 1.27\n\nrequire github.com/PithomLabs/miniapp-studio/sdk v0.0.0\n\nreplace github.com/PithomLabs/miniapp-studio/sdk => " + sdkDir + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func decodeContract(t *testing.T, raw string) admit.AgentContract {
	t.Helper()
	var c admit.AgentContract
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatalf("contract json: %v\n%s", err, raw)
	}
	return c
}

func TestContractProviderMapping(t *testing.T) {
	dir := writeDeclFixture(t, `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func bind(d sdk.CapabilityDeclaration) {}

func decls() {
	bind(sdk.CapabilityDeclaration{Name: "cap.read", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
	bind(sdk.CapabilityDeclaration{Name: "cap.no", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
	bind(sdk.CapabilityDeclaration{Name: "cap.eff", Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.ProviderHonorsEffectID, Scope: "mailer",
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNeverExpires}},
		Limits: sdk.Limits{Scope: "tenant", MaxConcurrency: sdk.CountLimit{State: sdk.LimitFinite, Value: 3}}})
}

type In struct{ ID string }

var app = sdk.New("demo")
var capEff = sdk.CapabilityRef{ID: "cap.eff"}

var _ = sdk.Job[In](app, "job.use",
	sdk.Spec[In]{Permission: "job.use", LogicalKey: func(in In) string { return in.ID },
		Uses: []sdk.CapabilityRef{capEff}, Version: 1},
	func(ctx sdk.Task, in In) error { return nil })

type ProjResp struct {
	Sent bool
	Note string
}

type projCap struct{}

func (projCap) Ref() sdk.CapabilityRef { return sdk.CapabilityRef{ID: "cap.proj"} }
func (projCap) Call(ctx any, conn sdk.Connection, req In, id sdk.EffectID) (ProjResp, error) {
	return ProjResp{}, nil
}
func (projCap) Reconcile(ctx any, conn sdk.Connection, req In, id sdk.EffectID) (ProjResp, sdk.Outcome, error) {
	return ProjResp{}, sdk.OutcomeUnknown, nil
}
func (projCap) Classify(error) sdk.Outcome { return sdk.OutcomeUnknown }

func bindProj[Req, Resp any](c sdk.Capability[Req, Resp], d sdk.CapabilityDeclaration) {}

func useProj() {
	bindProj[In, ProjResp](&projCap{}, sdk.CapabilityDeclaration{Name: "cap.proj",
		Kind: sdk.CapabilityMutatingEffect,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.NoProviderIdempotency,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
}
`)
	c := decodeContract(t, emitJSON(t, dir, "--skills", ""))
	byID := map[string]admit.AgentCapability{}
	for _, cap := range c.Capabilities {
		byID[cap.ID] = cap
	}
	read := byID["provider.cap.read"]
	if read.Effect != admit.EffectRead || read.Idempotency != admit.IdempotencyNone ||
		read.Revision != admit.RevisionNone || read.Readback != admit.ReadbackNone ||
		read.Approval != admit.ApprovalNone || read.Class != "" {
		t.Errorf("read-only provider metadata ungrounded: %+v", read)
	}
	no := byID["provider.cap.no"]
	if no.Effect != admit.EffectWrite || no.Idempotency != admit.IdempotencyNone {
		t.Errorf("no-idempotency provider metadata wrong: %+v", no)
	}
	eff := byID["provider.cap.eff"]
	if eff.Effect != admit.EffectWrite || eff.Idempotency != admit.IdempotencyKeyed {
		t.Errorf("effect-idempotent provider metadata wrong: %+v", eff)
	}
	if !strings.Contains(eff.Budget, "scope=tenant") || !strings.Contains(eff.Budget, "concurrency=finite/3") {
		t.Errorf("declared limits not carried into budget: %q", eff.Budget)
	}
	// PH3-04: the operation that declares the capability in Uses is the only
	// recorded destination; an unused capability shares with nobody.
	if len(eff.Sharing) != 1 || eff.Sharing[0] != "miniapp.job.use" {
		t.Errorf("sharing = %v, want [miniapp.job.use]", eff.Sharing)
	}
	if len(no.Sharing) != 0 {
		t.Errorf("unused capability shares data: %v", no.Sharing)
	}
	proj := byID["provider.cap.proj"]
	wantProj := []string{"Note", "Sent"}
	if len(proj.Projection) != len(wantProj) || proj.Projection[0] != wantProj[0] || proj.Projection[1] != wantProj[1] {
		t.Errorf("projection = %v, want %v (sorted top-level wire names)", proj.Projection, wantProj)
	}
	again := decodeContract(t, emitJSON(t, dir, "--skills", ""))
	for _, cap := range again.Capabilities {
		if cap.ID == "provider.cap.proj" && (len(cap.Projection) != 2 || cap.Projection[0] != "Note") {
			t.Errorf("projection is not deterministic: %v", cap.Projection)
		}
	}
}

func TestContractFrameworkProtectedTool(t *testing.T) {
	c := decodeContract(t, emitJSON(t, "--skills", ""))
	for _, cap := range c.Capabilities {
		if cap.ID == "mcp.pr_prepare" {
			if cap.Effect != admit.EffectConsequential || cap.Approval != admit.ApprovalRequired {
				t.Fatalf("protected tool not consequential: %+v", cap)
			}
			return
		}
	}
	t.Fatal("mcp.pr_prepare missing")
}

func TestContractOperationMappingByClass(t *testing.T) {
	// Real fixture: pass-v3 has one Command and one unkeyed Query.
	c := decodeContract(t, emitJSON(t, "../../admit/testdata/pass-v3", "--skills", ""))
	byID := map[string]admit.AgentCapability{}
	for _, cap := range c.Capabilities {
		byID[cap.ID] = cap
	}
	cmd := byID["miniapp.estimate.create"]
	if cmd.Effect != admit.EffectWrite || cmd.Idempotency != admit.IdempotencyLogicalKey ||
		cmd.Revision != admit.RevisionExpected || cmd.Readback != admit.ReadbackRecorded ||
		cmd.Approval != admit.ApprovalNone {
		t.Errorf("Command mapping wrong: %+v", cmd)
	}
	q := byID["miniapp.lead.get"]
	if q.Effect != admit.EffectRead || q.Idempotency != admit.IdempotencyNone ||
		q.Revision != admit.RevisionNone || q.Readback != admit.ReadbackNone {
		t.Errorf("Query mapping wrong: %+v", q)
	}
}

func TestContractVerifyTamperAndStale(t *testing.T) {
	file := filepath.Join(t.TempDir(), "capabilities.json")
	emitJSON(t, "--skills", "", "--out", file)
	var out bytes.Buffer
	if err := runContractTo([]string{"verify", file, "--skills", ""}, &out); err != nil {
		t.Fatalf("fresh verify: %v", err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	tampered := bytes.Replace(raw, []byte(`"mcp.framework_get"`), []byte(`"mcp.framework_ge7"`), 1)
	if err := os.WriteFile(file, tampered, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runContractTo([]string{"verify", file}, &out); err == nil {
		t.Fatal("tampered artifact verified")
	}
	// Freshness: a clean artifact verified against different declarations.
	emitJSON(t, "--skills", "", "--out", file)
	dir := writeDeclFixture(t, `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

func bind(d sdk.CapabilityDeclaration) {}

func f() {
	bind(sdk.CapabilityDeclaration{Name: "cap.new", Kind: sdk.CapabilityReadOnly,
		Idempotency: sdk.ProviderIdempotency{Mode: sdk.IdempotencyNotApplicable,
			Retention: sdk.IdempotencyRetention{Kind: sdk.RetentionNotApplicable}}})
}
`)
	if err := runContractTo([]string{"verify", file, "--against", dir, "--skills", ""}, &out); err == nil {
		t.Fatal("stale artifact verified against changed declarations")
	}
}

func TestContractOperationMappingBCD(t *testing.T) {
	dir := writeDeclFixture(t, `package fixture

import "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{ ID string }

var app = sdk.New("demo")
var ack = sdk.Approval[In, string, string]("ack")

var _ = sdk.Job[In](app, "job.op",
	sdk.Spec[In]{Permission: "job.op", LogicalKey: func(in In) string { return in.ID }, Version: 1},
	func(ctx sdk.Task, in In) error { return nil })

var _ = sdk.Batch[In](app, "batch.op",
	sdk.Spec[In]{Permission: "batch.op", LogicalKey: func(in In) string { return in.ID }, Version: 1},
	func(ctx sdk.Task, in In) error { return nil })

var _ = sdk.Flow[In, string](app, "flow.noappr",
	sdk.Spec[In]{Permission: "flow.noappr", LogicalKey: func(in In) string { return in.ID }, Version: 1},
	func(ctx sdk.Run, in In) (string, error) { return in.ID, nil })

var _ = sdk.Flow[In, string](app, "flow.appr",
	sdk.Spec[In]{Permission: "flow.appr", LogicalKey: func(in In) string { return in.ID }, Version: 1},
	func(ctx sdk.Run, in In) (string, error) {
		_, _ = sdk.Wait(ctx, sdk.Site("wait-ack"), ack)
		return in.ID, nil
	})
`)
	c := decodeContract(t, emitJSON(t, dir, "--skills", ""))
	byID := map[string]admit.AgentCapability{}
	for _, cap := range c.Capabilities {
		byID[cap.ID] = cap
	}
	job := byID["miniapp.job.op"]
	if job.Effect != admit.EffectWrite || job.Idempotency != admit.IdempotencyLogicalKey ||
		job.Revision != admit.RevisionExpected || job.Readback != admit.ReadbackNone ||
		job.Approval != admit.ApprovalNone {
		t.Errorf("Job mapping ungrounded: %+v", job)
	}
	batch := byID["miniapp.batch.op"]
	if batch.Effect != admit.EffectWrite || batch.Revision != admit.RevisionExpected ||
		batch.Readback != admit.ReadbackRecorded || batch.Approval != admit.ApprovalNone {
		t.Errorf("Batch mapping ungrounded: %+v", batch)
	}
	noAppr := byID["miniapp.flow.noappr"]
	if noAppr.Class != admit.AgentClassD || noAppr.Revision != admit.RevisionFenced ||
		noAppr.Approval != admit.ApprovalNone {
		t.Errorf("Flow without approval must not advertise approval: %+v", noAppr)
	}
	appr := byID["miniapp.flow.appr"]
	if appr.Approval != admit.ApprovalFlow {
		t.Errorf("Flow with an Approval declaration must advertise flow approval: %+v", appr)
	}
}
