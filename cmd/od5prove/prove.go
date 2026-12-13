// Command od5prove is the OD-5 live contract probe
// (owner terminal only): it executes the pinned Fly
// Machines contract against an isolated, uniquely-named,
// self-cleaning throwaway app and — on total success ONLY —
// writes the LiveProof attestation that opens the W15 live
// create path. Any divergence yields a TYPED FINDING (which
// contract item, expected vs observed, transcript ref) and
// NO proof: the gate stays closed. It never logs the token
// or secret values; the transcript carries the canary's
// DIGEST, never the canary.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

// finding is a typed contract divergence: the probe stops at
// the first one, writes the failure transcript, and returns
// this WITHOUT writing a proof (gate stays closed).
type finding struct {
	Observation string `json:"observation"`
	Step        string `json:"step"`
	Expected    string `json:"expected"`
	Observed    string `json:"observed"`
}

func (f *finding) Error() string {
	return fmt.Sprintf("od5 TYPED FINDING [%s/%s]: expected %s, observed %s",
		f.Observation, f.Step, f.Expected, f.Observed)
}

type transcriptStep struct {
	Step   string            `json:"step"`
	OK     bool              `json:"ok"`
	Detail map[string]string `json:"detail,omitempty"`
}

type transcript struct {
	Contract       string           `json:"contract"`
	App            string           `json:"app"`
	At             string           `json:"at"`
	Image          string           `json:"image"`
	IndexDigest    string           `json:"index_digest"`
	Amd64Digest    string           `json:"platform_amd64_digest"`
	ObservedDigest string           `json:"observed_digest"`
	DigestMatch    string           `json:"digest_match"`
	NameBehavior   string           `json:"name_behavior"`
	CanaryDigest   string           `json:"canary_digest"`
	SecretsVersion int              `json:"secrets_version"`
	AllocatedIP    string           `json:"allocated_ip"`
	Steps          []transcriptStep `json:"steps"`
	Notes          []string         `json:"notes"`
	FailedFinding  *finding         `json:"failed_finding,omitempty"`
}

func (t *transcript) hasStep(name string) bool {
	for _, s := range t.Steps {
		if s.Step == name && s.OK {
			return true
		}
	}
	return false
}

func (t *transcript) record(step string, ok bool, detail map[string]string) {
	t.Steps = append(t.Steps, transcriptStep{Step: step, OK: ok, Detail: detail})
}

type proveConfig struct {
	Org       string
	AppPrefix string
	Image     string
	OutDir    string
	// ResolveDigest resolves (index, amd64) digests; stubbed
	// in hermetic tests, live Docker Hub in production.
	ResolveDigest func(ctx context.Context, image string) (index, amd64 string, err error)
}

func randHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// prove runs the OD-5 sequence. Success (nil) means the
// proof was written; *finding means divergence (transcript
// written, NO proof); other errors are operational.
func prove(ctx context.Context, api machines.MachinesAPI, cfg proveConfig, stdout io.Writer) error {
	say := func(f string, a ...any) { fmt.Fprintf(stdout, f+"\n", a...) }
	tr := &transcript{Contract: machines.PinnedContractVersion, Image: cfg.Image, At: time.Now().UTC().Format(time.RFC3339)}

	indexDigest, amd64Digest, err := cfg.ResolveDigest(ctx, cfg.Image)
	if err != nil {
		return fmt.Errorf("od5: resolve image digests: %w", err)
	}
	tr.IndexDigest, tr.Amd64Digest = indexDigest, amd64Digest
	tr.record("resolve-digest", true, map[string]string{"index": indexDigest, "amd64": amd64Digest})
	say("od5: image %s index=%s amd64=%s", cfg.Image, short(indexDigest), short(amd64Digest))

	suffix, err := randHex(4)
	if err != nil {
		return err
	}
	app := cfg.AppPrefix + "-" + suffix
	tr.App = app

	var createdMachines []string
	cleanupOK := true
	// Cleanup sequence (Bug6): force-delete ONLY probe-owned
	// machines -> verify destruction via wait-for-destroyed ->
	// delete canary + verify ABSENCE via SecretsList -> delete
	// app ONLY after both verifications -> verify app absence.
	// Any failure retains the app for inspection and withholds
	// proof (fail() path already wrote transcript; success path
	// checks cleanupOK before emitting live-proof.json).
	cleanup := func() {
		machineOK := true
		for _, id := range createdMachines {
			if derr := api.DeleteMachine(ctx, app, id, true); derr != nil {
				machineOK = false
				say("od5: cleanup machine %s FAILED: %v (manual: fly machine destroy %s -a %s --force)", id, derr, id, app)
				continue
			}
			wr, werr := api.WaitMachine(ctx, app, id, "destroyed", 60*time.Second)
			if werr != nil || wr.State != "destroyed" {
				machineOK = false
				say("od5: cleanup machine %s destruction NOT verified (wait err=%v state=%q)", id, werr, wr.State)
			}
		}
		secretOK := true
		if derr := api.SecretsDelete(ctx, app, "OD5_CANARY"); derr != nil {
			secretOK = false
			say("od5: cleanup secret OD5_CANARY FAILED: %v", derr)
		} else if refs, lerr := api.SecretsList(ctx, app); lerr != nil {
			secretOK = false
			say("od5: cleanup secret list-after-delete FAILED: %v", lerr)
		} else {
			for _, r := range refs {
				if r.Name == "OD5_CANARY" {
					secretOK = false
					say("od5: cleanup secret OD5_CANARY still present after delete")
					break
				}
			}
		}
		appOK := true
		if machineOK && secretOK {
			if derr := api.DeleteApp(ctx, app); derr != nil {
				appOK = false
				say("od5: cleanup app %s FAILED: %v (manual: fly apps destroy %s)", app, derr, app)
			} else if _, lerr := api.ListMachines(ctx, app, machines.MetadataSelector{}); lerr == nil {
				appOK = false
				say("od5: cleanup app %s still reachable after delete (absence not verified)", app)
			} else {
				// F-7: ONLY a typed NotFound establishes absence.
				// Any other error (network/timeout/decode) means
				// absence is NOT verified — cleanup fails closed.
				var nf *machines.NotFoundError
				if !errors.As(lerr, &nf) {
					appOK = false
					say("od5: cleanup app %s absence NOT verified (list error is not NotFound: %v)", app, lerr)
				}
			}
		} else {
			appOK = false
			say("od5: cleanup retaining app %s for inspection (machine/secret verification incomplete)", app)
		}
		cleanupOK = machineOK && secretOK && appOK
		tr.record("cleanup", cleanupOK, map[string]string{
			"machines_destroyed_verified": fmt.Sprint(machineOK),
			"secret_absent_verified":      fmt.Sprint(secretOK),
			"app_deleted_verified":        fmt.Sprint(appOK),
		})
	}

	fail := func(f *finding) error {
		tr.FailedFinding = f
		tr.record(f.Step, false, map[string]string{"expected": f.Expected, "observed": f.Observed})
		cleanup()
		if _, werr := writeTranscript(cfg.OutDir, tr); werr != nil {
			say("od5: transcript write failed: %v", werr)
		}
		return f
	}

	if err := api.CreateApp(ctx, app, cfg.Org); err != nil {
		return fail(&finding{Observation: "app-isolation", Step: "create-app",
			Expected: "throwaway app created", Observed: err.Error()})
	}
	tr.record("create-app", true, map[string]string{"app": app})
	say("od5: throwaway app %s created", app)

	canary, err := randHex(16)
	if err != nil {
		cleanup()
		return err
	}
	csum := sha256.Sum256([]byte(canary))
	tr.CanaryDigest = hex.EncodeToString(csum[:])
	setRes, err := api.SecretsSet(ctx, app, map[string]string{"OD5_CANARY": canary})
	if err != nil {
		return fail(&finding{Observation: "secrets-wire", Step: "secrets-set",
			Expected: "secret set, version >= 1", Observed: err.Error()})
	}
	if setRes.Version < 1 {
		return fail(&finding{Observation: "secrets-version", Step: "secrets-set",
			Expected: "version >= 1", Observed: fmt.Sprintf("version %d", setRes.Version)})
	}
	tr.SecretsVersion = setRes.Version
	tr.record("secrets-set", true, map[string]string{"version": fmt.Sprint(setRes.Version)})
	say("od5: canary set (version %d, digest %s)", setRes.Version, shortDigest(setRes.Secrets))

	refs, err := api.SecretsList(ctx, app)
	if err != nil {
		return fail(&finding{Observation: "secrets-wire", Step: "secrets-list",
			Expected: "names+digests listed", Observed: err.Error()})
	}
	seen := false
	for _, r := range refs {
		if r.Name == "OD5_CANARY" && r.Digest != "" {
			seen = true
		}
	}
	if !seen {
		return fail(&finding{Observation: "secrets-wire", Step: "secrets-list",
			Expected: "OD5_CANARY with digest", Observed: fmt.Sprintf("%d refs", len(refs))})
	}
	tr.record("secrets-list", true, map[string]string{"refs": fmt.Sprint(len(refs))})

	deployID := "od5-" + suffix
	req := machines.CreateRequest{
		DeployID: deployID,
		Name:     machines.NameForDeploy(deployID),
		ImageURI: "registry-1.docker.io/" + cfg.Image + "@" + indexDigest,
		Metadata: map[string]string{
			"deployment-id": deployID,
			"merge-sha":     "od5-probe",
			"image-digest":  indexDigest,
		},
		MinSecretsVersion: setRes.Version,
		SkipLaunch:        true,
	}
	m, adopted, err := machines.NewReconcilerWithResolver(api,
		func(_ context.Context, _ string, intent string) []string {
			if intent == indexDigest {
				return []string{indexDigest, amd64Digest}
			}
			return []string{intent}
		}).Create(ctx, app, req)
	if err != nil {
		return fail(&finding{Observation: "metadata-on-create", Step: "create-machine",
			Expected: "fresh create accepted", Observed: err.Error()})
	}
	if adopted {
		return fail(&finding{Observation: "metadata-on-create", Step: "create-machine",
			Expected: "fresh create (nothing pre-exists)", Observed: "adopted " + m.ID})
	}
	createdMachines = append(createdMachines, m.ID)
	tr.record("create-machine", true, map[string]string{"id": m.ID, "name": m.Name, "state": m.State})
	say("od5: machine %s created (name %s)", m.ID, m.Name)

	got, err := api.GetMachine(ctx, app, m.ID)
	if err != nil {
		return fail(&finding{Observation: "metadata-on-create", Step: "get-verify",
			Expected: "machine readable back", Observed: err.Error()})
	}
	switch got.Image.Digest {
	case indexDigest:
		tr.DigestMatch = "index"
	case amd64Digest:
		// Live semantic recorded (not assumed): read-back
		// resolves to the platform manifest digest.
		tr.DigestMatch = "platform-amd64"
		tr.Notes = append(tr.Notes, "image_ref.digest resolves to the linux/amd64 platform manifest digest, not the index digest")
	default:
		return fail(&finding{Observation: "digest-image", Step: "get-verify",
			Expected: "image_ref.digest in {" + short(indexDigest) + ", " + short(amd64Digest) + "}",
			Observed: got.Image.Digest})
	}
	tr.ObservedDigest = got.Image.Digest
	if got.Metadata["deployment-id"] != deployID || got.Metadata["image-digest"] != indexDigest {
		return fail(&finding{Observation: "metadata-on-create", Step: "get-verify",
			Expected: "metadata echo (deployment-id + image-digest)", Observed: fmt.Sprintf("%v", got.Metadata)})
	}
	tr.record("get-verify", true, map[string]string{"digest_match": tr.DigestMatch})

	listed, err := api.ListMachines(ctx, app, machines.MetadataSelector{"deployment-id": deployID})
	if err != nil {
		return fail(&finding{Observation: "metadata-filter", Step: "list-filter",
			Expected: "filtered list succeeds", Observed: err.Error()})
	}
	if len(listed) != 1 || listed[0].ID != m.ID {
		return fail(&finding{Observation: "metadata-filter", Step: "list-filter",
			Expected: "exactly the created machine", Observed: fmt.Sprintf("%d machines", len(listed))})
	}
	tr.record("list-filter", true, map[string]string{"matched": listed[0].ID})

	// Duplicate-name behavior: record accept OR typed reject
	// (the plan relies on neither — deployment-id rules).
	dupReq := req
	dupReq.DeployID = deployID + "-dup"
	dupReq.Metadata = map[string]string{"deployment-id": dupReq.DeployID, "merge-sha": "od5-probe", "image-digest": indexDigest}
	dup, derr := api.CreateMachine(ctx, app, dupReq)
	if derr != nil {
		tr.NameBehavior = "rejected: " + derr.Error()
		tr.Notes = append(tr.Notes, "duplicate machine name rejected live: "+derr.Error())
	} else {
		tr.NameBehavior = "accepted-duplicate"
		createdMachines = append(createdMachines, dup.ID)
	}
	tr.record("name-behavior", true, map[string]string{"behavior": tr.NameBehavior})
	say("od5: duplicate-name behavior: %s", tr.NameBehavior)

	ip, err := api.EnsurePublicNetworking(ctx, app, "shared_v4")
	if err != nil {
		return fail(&finding{Observation: "ip-allocate", Step: "ensure-networking",
			Expected: "shared_v4 allocated", Observed: err.Error()})
	}
	if ip.IP == "" {
		return fail(&finding{Observation: "ip-allocate", Step: "ensure-networking",
			Expected: "non-empty IP", Observed: "empty"})
	}
	// Sanitized shape evidence only: classification fields, no
	// raw address in the retained transcript (Bug6 §2B).
	if ip.IP != "" {
		tr.AllocatedIP = "<allocated>"
	}
	tr.record("ensure-networking", true, map[string]string{
		"type": ip.Type, "shared": fmt.Sprint(ip.Shared), "egress": fmt.Sprint(ip.Egress),
		"pair": fmt.Sprint(ip.Type == "egress_pair"),
	})
	say("od5: allocated %s (shared=%v egress=%v)", ip.Type, ip.Shared, ip.Egress)

	cleanup()
	if !cleanupOK {
		// Retain the failure transcript BEFORE withholding proof:
		// a cleanup-failed attempt must stay diagnosable from
		// artifacts alone (F-7 evidence honesty).
		if _, werr := writeTranscript(cfg.OutDir, tr); werr != nil {
			say("od5: transcript write failed: %v", werr)
		}
		return fmt.Errorf("od5: cleanup incomplete (orphans logged above); proof withheld")
	}
	tr.Notes = append(tr.Notes, "end-to-end public HTTP reachability proven later by the W10 live deploy (OD-5 scope is allocation path)")

	tpath, err := writeTranscript(cfg.OutDir, tr)
	if err != nil {
		return err
	}
	tsum := sha256.Sum256(mustRead(tpath))
	proof := machines.LiveProof{
		ContractVersion: machines.PinnedContractVersion,
		ObservedAt:      time.Now().UTC(),
		App:             app,
		Observations: map[string]bool{
			"metadata-on-create": true, "metadata-filter": true, "digest-image": true,
			"secrets-wire": true, "secrets-version": true,
			"ip-allocate": true, "name-behavior": true,
		},
		EvidenceDigest: "sha256:" + hex.EncodeToString(tsum[:]),
	}
	if err := proof.Validate(); err != nil {
		return fmt.Errorf("od5: emitted proof invalid (refusing to write): %w", err)
	}
	prow, err := json.MarshalIndent(proof, "", "  ")
	if err != nil {
		return err
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	if err := os.WriteFile(filepath.Join(cfg.OutDir, "od5-proof-"+stamp+".json"), prow, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cfg.OutDir, "live-proof.json"), prow, 0o644); err != nil {
		return err
	}
	say("od5: PROOF WRITTEN (%s); live create path may now open", filepath.Join(cfg.OutDir, "live-proof.json"))
	return nil
}

func writeTranscript(outDir string, tr *transcript) (string, error) {
	raw, err := json.MarshalIndent(tr, "", "  ")
	if err != nil {
		return "", err
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	p := filepath.Join(outDir, "od5-transcript-"+stamp+".json")
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		return "", err
	}
	return p, nil
}

func mustRead(p string) []byte {
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	return raw
}

func short(s string) string {
	if len(s) > 19 {
		return s[:19] + "…"
	}
	return s
}

func shortDigest(refs []machines.SecretRef) string {
	for _, r := range refs {
		if r.Name == "OD5_CANARY" {
			return short(r.Digest)
		}
	}
	return "?"
}
