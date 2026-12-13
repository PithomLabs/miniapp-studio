package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"golang.org/x/term"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// runDevSecretsValidate parses a dotenv file against the registry and
// audits secret-file permissions. Names and statuses print; values
// never do.
func runDevSecretsValidate(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev secrets-validate", flag.ContinueOnError)
	envFile := fs.String("env-file", "", "dotenv file to validate (required)")
	checkFiles := fs.String("check-files", "", "comma-separated extra secret files to permission-audit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *envFile == "" {
		return fmt.Errorf("usage: studio dev secrets-validate --env-file PATH [--check-files a,b]")
	}
	reg := secrets.StudioRegistry()
	parsed, err := secrets.LoadDotEnvFile(*envFile, reg)
	if err != nil {
		return err
	}
	problems := 0
	for _, name := range reg.Names() {
		v, _ := reg.Lookup(name)
		status, err := reg.Provenance(name, secrets.LoadOpts{DotEnv: parsed})
		if err != nil {
			status = "conflict"
			problems++
		} else if status == "" {
			status = "unset"
		}
		fmt.Fprintf(stdout, "%s scope=%s sensitivity=%s rotation=%s status=%s\n", name, v.Scope, v.Sensitivity, v.Rotation, status)
	}
	if *checkFiles != "" {
		for _, p := range strings.Split(*checkFiles, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if err := secrets.CheckFileMode(p); err != nil {
				fmt.Fprintf(stdout, "%s FAIL: %v\n", p, err)
				problems++
			} else {
				fmt.Fprintf(stdout, "%s ok (owner-only)\n", p)
			}
		}
	}
	if problems > 0 {
		return fmt.Errorf("secrets-validate: %d problem(s)", problems)
	}
	return nil
}

// runDevSecretsPlan shows which registered keys a named environment
// needs and where each value would come from. Local planning only:
// it performs no Fly/network operations.
func runDevSecretsPlan(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev secrets-plan", flag.ContinueOnError)
	envFile := fs.String("env-file", "", "dotenv file to plan from (required)")
	envName := fs.String("env", "", "target environment: dev|preview|staging|production (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch *envName {
	case "dev", "preview", "staging", "production":
	default:
		return fmt.Errorf("usage: studio dev secrets-plan --env-file PATH --env dev|preview|staging|production")
	}
	reg := secrets.StudioRegistry()
	parsed, err := secrets.LoadDotEnvFile(*envFile, reg)
	if err != nil {
		return err
	}
	inScope := 0
	for _, name := range reg.Names() {
		v, _ := reg.Lookup(name)
		scoped := false
		for _, e := range v.Environments {
			if e == *envName {
				scoped = true
				break
			}
		}
		if !scoped {
			continue
		}
		inScope++
		source := "needs value at deploy"
		if _, present := parsed[name]; present {
			source = "dotenv"
		}
		fmt.Fprintf(stdout, "%s sensitivity=%s rotation=%s source=%s\n", name, v.Sensitivity, v.Rotation, source)
	}
	fmt.Fprintf(stdout, "plan: %d keys in scope for %s (values never shown)\n", inScope, *envName)
	return nil
}

// flyctlBin names the Fly CLI. A variable (not a constant) so tests
// can point it at a stub; production always resolves the real flyctl.
var flyctlBin = "fly"

// flyTimeout bounds every flyctl invocation. Stuck deploys fail here,
// not in an unbounded owner-terminal wait. A var (not const) so tests
// can shrink it; production value below.
var flyTimeout = 120 * time.Second

// flyOutputCap bounds combined subprocess output (F6). Exceeding it
// kills the child; the bound is a constant, not a flag, so no
// invocation can opt out of it.
const flyOutputCap = 1 << 20

// activationManifest is the WU-FS1B file-secret activation artifact.
// FS1A defines and validates the schema (needed for the *_FILE
// cross-check below); FS1B generates it. Names and paths only.
type activationManifest struct {
	Version int `json:"version"`
	Mounts  []struct {
		Var       string `json:"var"`
		GuestPath string `json:"guest_path"`
		Secret    string `json:"secret"`
	} `json:"mounts"`
}

// runDevSecretsSync syncs registry-managed secrets to one Fly app:
// plan (always) → drift check → staged stdin import (only with
// --apply). Activation is the separate `dev secrets-activate`
// resolveSecretsApp: --app flag wins; else STUDIO_SECRETS_APP env
// (the Taskfile env channel — values never transit shell text);
// else empty (callers' rxAppName validation then refuses).
func resolveSecretsApp(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	return os.Getenv("STUDIO_SECRETS_APP")
}

// command, never reachable from here. Default is dry-run: planning
// reads plus a names-only remote listing, zero vault writes. Values
// travel stdin only, never argv/logs/evidence.
func runDevSecretsSync(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev secrets-sync", flag.ContinueOnError)
	envFile := fs.String("env-file", "", "dotenv file carrying values (required)")
	envName := fs.String("env", "", "target environment: dev|preview|staging|production (required)")
	app := fs.String("app", "", "Fly app name (required; --app or STUDIO_SECRETS_APP env)")
	manifestFile := fs.String("manifest-file", "", "WU-FS1B activation manifest (required when dotenv carries *_FILE vars)")
	receiptFile := fs.String("receipt-file", "", "receipt path (required unless dry-run)")
	apply := fs.Bool("apply", false, "write staged secrets to the vault (owner terminal; never activates)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch *envName {
	case "dev", "preview", "staging", "production":
	default:
		return fmt.Errorf("usage: studio dev secrets-sync --env-file PATH --env dev|preview|staging|production --app APP [--manifest-file PATH] [--receipt-file PATH] [--apply]")
	}
	*app = resolveSecretsApp(*app)
	if !rxAppName.MatchString(*app) {
		return fmt.Errorf("secrets-sync: invalid app name %q", *app)
	}
	mode := "dry-run"
	if *apply {
		mode = "staged"
	}
	if mode != "dry-run" && *receiptFile == "" {
		return fmt.Errorf("secrets-sync: --receipt-file is required for apply paths")
	}
	reg := secrets.StudioRegistry()
	parsed, err := secrets.LoadDotEnvFile(*envFile, reg)
	if err != nil {
		return err
	}
	sel, err := selectManaged(reg, *envName, parsed)
	if err != nil {
		return err
	}
	for _, s := range sel.skipped {
		fmt.Fprintf(stdout, "skip: %s (%s)\n", s.Name, s.Reason)
	}
	if err := checkFileVars(parsed, *manifestFile); err != nil {
		return err
	}
	for _, name := range sel.managed {
		v, _ := reg.Lookup(name)
		fmt.Fprintf(stdout, "sync: %s rotation=%s consumers=%s (fans out to every Machine in app %s)\n",
			name, v.Rotation, strings.Join(v.Consumers, ","), *app)
	}
	if len(sel.envSet) > 0 {
		fmt.Fprintf(stdout, "envset: %s (non-secret config for [env]; values in dotenv, never shown)\n",
			strings.Join(sel.envSet, ","))
	}
	remote, err := flyListNames(*app)
	if err != nil {
		return err
	}
	missing, unmanaged := driftNames(sel.managed, remote)
	if len(missing) > 0 {
		fmt.Fprintf(stdout, "drift: managed-not-remote=%s\n", strings.Join(missing, ","))
	}
	if len(unmanaged) > 0 {
		fmt.Fprintf(stdout, "drift: unmanaged-remote=%s (reported, never deleted)\n", strings.Join(unmanaged, ","))
	}
	if mode == "dry-run" {
		fmt.Fprintf(stdout, "plan: %d managed, %d skipped, %d unmanaged-remote (no writes performed)\n",
			len(sel.managed), len(sel.skipped), len(unmanaged))
		if *receiptFile != "" {
			return finalizeReceipt(*receiptFile, syncReceipt{App: *app, Env: *envName, Mode: mode,
				Status: "planned", Managed: sel.managed, Skipped: sel.skipped, EnvSet: sel.envSet,
				Missing: missing, Unmanaged: unmanaged})
		}
		return nil
	}
	payload, values, err := buildImportPayload(parsed, sel.managed)
	if err != nil {
		return err
	}
	manifestDigest := "none"
	if *manifestFile != "" {
		manifestDigest, err = loadManifestDigest(*manifestFile)
		if err != nil {
			return fmt.Errorf("secrets-sync: %v", err)
		}
	}
	opID, err := newOpID()
	if err != nil {
		return err
	}
	final := syncReceipt{App: *app, Env: *envName, Mode: mode, OpID: opID,
		Managed: sel.managed, Skipped: sel.skipped, EnvSet: sel.envSet,
		Missing: missing, Unmanaged: unmanaged, Manifest: *manifestFile,
		ManifestDigest: manifestDigest, FlyVersion: flyVersionString(), Deployed: false}
	if err := publishIntent(*receiptFile, activationIntent{OpID: opID, App: *app, Op: "import",
		Env: *envName, Managed: sel.managed, ManifestDigest: manifestDigest}); err != nil {
		return err
	}
	if out, err := flyImport(*app, payload); err != nil {
		final.Status = "failed"
		if isAmbiguous(err) {
			final.Status = "outcome_unknown"
		}
		note := flyFailureNote("import", out, err, values)
		final.Note = note
		if ferr := finalizeReceipt(*receiptFile, final); ferr != nil {
			return fmt.Errorf("secrets-sync: %s; receipt finalize also failed: %v", note, ferr)
		}
		return fmt.Errorf("secrets-sync: %s", note)
	}
	after, err := flyListNames(*app)
	if err != nil {
		final.Status = "outcome_unknown"
		final.Note = "post-import verification listing unreadable"
		if ferr := finalizeReceipt(*receiptFile, final); ferr != nil {
			return fmt.Errorf("secrets-sync: post-import verify unreadable; receipt finalize also failed: %v", ferr)
		}
		return fmt.Errorf("secrets-sync: post-import verify unreadable (outcome unknown; see receipt)")
	}
	for _, name := range sel.managed {
		if !after[name] {
			final.Status = "outcome_unknown"
			final.Note = fmt.Sprintf("%s missing after import", name)
			if ferr := finalizeReceipt(*receiptFile, final); ferr != nil {
				return fmt.Errorf("secrets-sync: %s missing after import; receipt finalize also failed: %v", name, ferr)
			}
			return fmt.Errorf("secrets-sync: %s missing after import (aborting before any activation)", name)
		}
	}
	final.Status = "succeeded"
	if err := finalizeReceipt(*receiptFile, final); err != nil {
		return fmt.Errorf("secrets-sync: import succeeded but receipt finalize failed: %v (see intent)", err)
	}
	return nil
}

// runDevSecretsActivate is the separate Owner activation action: it
// deploys previously staged secrets via fly secrets deploy (which
// restarts machines) and writes its own independent receipt. Staging
// (secrets-sync --apply) never invokes this path; activation never
// writes vault values.
func runDevSecretsActivate(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("dev secrets-activate", flag.ContinueOnError)
	app := fs.String("app", "", "Fly app name (required; --app or STUDIO_SECRETS_APP env)")
	receiptFile := fs.String("receipt-file", "", "receipt path (required)")
	manifestFile := fs.String("manifest-file", "", "activation manifest (optional; digest recorded when given)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	*app = resolveSecretsApp(*app)
	if !rxAppName.MatchString(*app) {
		return fmt.Errorf("usage: studio dev secrets-activate --app APP --receipt-file PATH [--manifest-file PATH]")
	}
	if *receiptFile == "" {
		return fmt.Errorf("usage: studio dev secrets-activate --app APP --receipt-file PATH [--manifest-file PATH]")
	}
	manifestDigest := "none"
	if *manifestFile != "" {
		digest, err := loadManifestDigest(*manifestFile)
		if err != nil {
			return fmt.Errorf("secrets-activate: %v", err)
		}
		manifestDigest = digest
	}
	pre, err := flyMachineInventory(*app)
	if err != nil {
		return err
	}
	remote, err := flyListNames(*app)
	if err != nil {
		return err
	}
	var remoteNames []string
	for name := range remote {
		remoteNames = append(remoteNames, name)
	}
	sort.Strings(remoteNames)
	fmt.Fprintf(stdout, "activate: app %s has %d remote secrets, %d machines (names only; activation restarts machines)\n",
		*app, len(remoteNames), len(pre))
	rec, err := confirmActivate(stdout, activateStdin(), activateTerminal(), *app, remoteNames, manifestDigest)
	if err != nil {
		return err
	}
	if rec.App != *app {
		return fmt.Errorf("secrets-activate: confirmed app %q does not match requested %q; refusing", rec.App, *app)
	}
	opID, err := newOpID()
	if err != nil {
		return err
	}
	intent := activationIntent{OpID: opID, App: *app, Op: "activate", RemoteNames: remoteNames,
		MachinesPre: pre, ManifestDigest: manifestDigest, ConfirmUTC: rec.UTC,
		StagedDigest: rec.StagedDigest}
	if err := publishIntent(*receiptFile, intent); err != nil {
		return err
	}
	final := syncReceipt{App: *app, Mode: "activated", OpID: opID, Remote: remoteNames,
		Manifest: *manifestFile, ManifestDigest: manifestDigest,
		FlyVersion: flyVersionString(), Deployed: true}
	if out, err := flyDeploy(*app); err != nil {
		final.Status = "failed"
		if isAmbiguous(err) {
			final.Status = "outcome_unknown"
		}
		note := flyFailureNote("deploy", out, err, nil)
		final.Note = note
		if ferr := finalizeReceipt(*receiptFile, final); ferr != nil {
			return fmt.Errorf("secrets-activate: %s; receipt finalize also failed: %v", note, ferr)
		}
		return fmt.Errorf("secrets-activate: %s", note)
	}
	post, err := flyMachineInventory(*app)
	if err != nil {
		final.Status = "outcome_unknown"
		final.Note = "post-deploy inventory unreadable"
		if ferr := finalizeReceipt(*receiptFile, final); ferr != nil {
			return fmt.Errorf("secrets-activate: post-deploy inventory unreadable; receipt finalize also failed: %v", ferr)
		}
		return fmt.Errorf("secrets-activate: post-deploy inventory unreadable (outcome unknown; see receipt)")
	}
	verdict, details := classifyRollout(pre, post)
	final.Status = "succeeded"
	final.Rollout = verdict
	final.Machines = details
	final.Note = fmt.Sprintf("rollout coverage: %s (%d machines, %s)",
		detailsSummary(details), len(details), verdict)
	if ferr := finalizeReceipt(*receiptFile, final); ferr != nil {
		return fmt.Errorf("secrets-activate: rollout %s but receipt finalize failed: %v (remote state uncertain; see intent)", verdict, ferr)
	}
	if verdict != "rollout_complete" {
		return fmt.Errorf("secrets-activate: %s (%s)", verdict, detailsSummary(details))
	}
	return nil
}

// activateStdin and activateTerminal are seams for tests, mirroring
// appreivew.go. Production reads the real stdin TTY state; there is
// no env/flag bypass by construction.
var activateStdin = func() io.Reader { return os.Stdin }

var activateTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// activationConfirm binds one completed confirmation: the exact app
// the operator typed, the staged-set digest shown, and when.
type activationConfirm struct {
	App          string
	StagedDigest string
	UTC          string
}

// confirmActivate runs the interactive confirmation. It mirrors the
// approve.Ceremony mechanism (TTY gate, exact-line match, refusal
// taxonomy) with the required ACTIVATE <app> challenge. The app name
// is regex-validated before this runs, so it cannot smuggle newlines
// into the prompt or the comparison.
func confirmActivate(w io.Writer, stdin io.Reader, isTTY bool, app string, remoteNames []string, manifestDigest string) (*activationConfirm, error) {
	if !isTTY {
		return nil, fmt.Errorf("secrets-activate: requires an interactive terminal (scripted input cannot authorize)")
	}
	staged := digestNames(remoteNames)
	fmt.Fprintln(w, "You are activating staged secrets.")
	fmt.Fprintf(w, "  app:        %s\n", app)
	fmt.Fprintln(w, "  operation:  secrets-activate (restarts Machines)")
	fmt.Fprintf(w, "  remote:     %d secret names listed, staged digest %.12s\n", len(remoteNames), staged)
	if manifestDigest != "" && manifestDigest != "none" {
		fmt.Fprintf(w, "  manifest:   %.12s\n", manifestDigest)
	}
	fmt.Fprintln(w, "Any change to the target app voids this confirmation.")
	fmt.Fprintf(w, "Type 'ACTIVATE %s' to authorize: ", app)
	rd := bufio.NewReader(stdin)
	line, err := rd.ReadString('\n')
	if err != nil && len(line) == 0 {
		return nil, fmt.Errorf("secrets-activate: input ended; refusing")
	}
	if strings.TrimRight(line, "\r\n") != "ACTIVATE "+app {
		return nil, fmt.Errorf("secrets-activate: confirmation mismatch; refusing")
	}
	return &activationConfirm{App: app, StagedDigest: staged, UTC: time.Now().UTC().Format(time.RFC3339)}, nil
}

// digestNames binds a name set independent of ordering.
func digestNames(names []string) string {
	cp := append([]string(nil), names...)
	sort.Strings(cp)
	sum := sha256.Sum256([]byte(strings.Join(cp, "\x00")))
	return hex.EncodeToString(sum[:])
}

// machineState is one row of the App machine inventory. State "" means
// the row carried no recognizable state: it falls into the unknown
// bucket, never into verified.
type machineState struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

// machineVerdict records one machine's rollout classification.
type machineVerdict struct {
	ID     string `json:"id"`
	Pre    string `json:"pre"`
	Post   string `json:"post"`
	Result string `json:"result"` // verified|missing|uncorrelated|unexpected-stop|unknown
}

// flyMachineInventory returns the COMPLETE App machine inventory from
// `fly machine list --json`. There is no out-of-scope subset: every
// row counts toward rollout coverage. A row without a string id makes
// the whole inventory unreadable (fail closed); a row without a
// recognizable state is kept with State "" for the unknown bucket.
func flyMachineInventory(app string) ([]machineState, error) {
	out, err := runFly(nil, "machine", "list", "--json", "-a", app)
	if err != nil {
		return nil, fmt.Errorf("machine inventory: %v: %v", err, firstLine(string(out)))
	}
	var rows []map[string]any
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, fmt.Errorf("machine inventory: unparseable: %v", err)
	}
	inv := make([]machineState, 0, len(rows))
	for i, row := range rows {
		id, _ := row["id"].(string)
		if id == "" {
			id, _ = row["ID"].(string)
		}
		if id == "" {
			return nil, fmt.Errorf("machine inventory: row %d has no machine id", i)
		}
		state, _ := row["state"].(string)
		if state == "" {
			state, _ = row["State"].(string)
		}
		inv = append(inv, machineState{ID: id, State: state})
	}
	sort.Slice(inv, func(i, j int) bool { return inv[i].ID < inv[j].ID })
	return inv, nil
}

// classifyRollout compares pre/post inventories over the union of IDs.
// Overall: any incomplete signal -> rollout_incomplete; else any
// unknown signal -> rollout_unknown; else rollout_complete. A new ID
// seen only post-deploy is uncorrelated (replacement is never
// assumed); a post state of "" or anything besides started/stopped is
// unknown. Verified means: present in both, and post is started, or
// post is stopped while pre was also stopped.
func classifyRollout(pre, post []machineState) (string, []machineVerdict) {
	preByID := map[string]string{}
	for _, m := range pre {
		preByID[m.ID] = m.State
	}
	postByID := map[string]string{}
	for _, m := range post {
		postByID[m.ID] = m.State
	}
	var ids []string
	for id := range preByID {
		ids = append(ids, id)
	}
	for id := range postByID {
		if _, ok := preByID[id]; !ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	details := make([]machineVerdict, 0, len(ids))
	verdict := "rollout_complete"
	for _, id := range ids {
		p, inPre := preByID[id]
		q, inPost := postByID[id]
		var res string
		switch {
		case !inPost:
			res = "missing"
			verdict = "rollout_incomplete"
		case !inPre:
			res = "uncorrelated"
			if verdict == "rollout_complete" {
				verdict = "rollout_unknown"
			}
		case q == "started":
			res = "verified"
		case q == "stopped" && p == "stopped":
			res = "verified"
		case q == "stopped":
			res = "unexpected-stop"
			verdict = "rollout_incomplete"
		default:
			res = "unknown"
			if verdict == "rollout_complete" {
				verdict = "rollout_unknown"
			}
		}
		details = append(details, machineVerdict{ID: id, Pre: p, Post: q, Result: res})
	}
	return verdict, details
}

// detailsSummary renders a one-line human summary of per-machine results.
func detailsSummary(details []machineVerdict) string {
	counts := map[string]int{}
	for _, d := range details {
		counts[d.Result]++
	}
	if len(details) == 0 {
		return "no machines in inventory"
	}
	var parts []string
	for _, r := range []string{"verified", "missing", "uncorrelated", "unexpected-stop", "unknown"} {
		if counts[r] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[r], r))
		}
	}
	return strings.Join(parts, ", ")
}

// loadManifestDigest parses and validates a manifest with the shared
// loader, then returns the canonical sha256 digest (F7). The manifest
// stays optional at the CLI; when given, its digest is recorded
// independently of any drift/default bookkeeping.
func loadManifestDigest(path string) (string, error) {
	m, err := loadManifest(path)
	if err != nil {
		return "", err
	}
	return canonicalDigest(m), nil
}

// canonicalDigest hashes the manifest over canonical JSON: mounts
// sorted by (guest_path, var, secret), keys in fixed field order, no
// whitespace. Order-only rewrites of the same mount set digest equal.
func canonicalDigest(m *activationManifest) string {
	type mount struct {
		GuestPath string `json:"guest_path"`
		Secret    string `json:"secret"`
		Var       string `json:"var"`
	}
	mounts := make([]mount, 0, len(m.Mounts))
	for _, e := range m.Mounts {
		mounts = append(mounts, mount{GuestPath: e.GuestPath, Secret: e.Secret, Var: e.Var})
	}
	sort.Slice(mounts, func(i, j int) bool {
		if mounts[i].GuestPath != mounts[j].GuestPath {
			return mounts[i].GuestPath < mounts[j].GuestPath
		}
		if mounts[i].Var != mounts[j].Var {
			return mounts[i].Var < mounts[j].Var
		}
		return mounts[i].Secret < mounts[j].Secret
	})
	canon := struct {
		Version int     `json:"version"`
		Mounts  []mount `json:"mounts"`
	}{Version: m.Version, Mounts: mounts}
	raw, _ := json.Marshal(canon) // encoding/json emits struct keys in field order
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

var rxAppName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// skippedVar records one explicitly skipped dotenv entry.
type skippedVar struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// managedSelection is the sync set plus explicit skips. No silent
// omissions: every dotenv entry is either managed or skipped-with-reason.
type managedSelection struct {
	managed []string
	envSet  []string
	skipped []skippedVar
}

// selectManaged applies the full predicate: Scope == deployment AND
// Sensitivity == secret AND env declared AND value present. Unknown
// dotenv keys already failed in LoadDotEnvFile. Tenant secrets and
// config entries are skipped with reasons; a registered managed
// secret missing from dotenv is a hard error (no silent partial
// vault state).
func selectManaged(reg *secrets.Registry, env string, parsed map[string]string) (*managedSelection, error) {
	sel := &managedSelection{}
	for _, name := range reg.Names() {
		v, _ := reg.Lookup(name)
		inEnv := false
		for _, e := range v.Environments {
			if e == env {
				inEnv = true
				break
			}
		}
		if !inEnv {
			continue
		}
		_, present := parsed[name]
		switch {
		case v.Scope == secrets.ScopeTenant && v.Sensitivity == secrets.SensitivitySecret:
			if present {
				sel.skipped = append(sel.skipped, skippedVar{name, "tenant-scoped: broker-routed, never ambient"})
			}
		case v.Scope == secrets.ScopeDeployment && v.Sensitivity == secrets.SensitivitySecret:
			if !present {
				return nil, fmt.Errorf("secrets-sync: managed secret %q has no value in dotenv", name)
			}
			sel.managed = append(sel.managed, name)
		case v.Scope == secrets.ScopeDeployment && v.Sensitivity == secrets.SensitivityConfig:
			if present {
				sel.envSet = append(sel.envSet, name)
			}
		default:
			if present {
				sel.skipped = append(sel.skipped, skippedVar{name, "not deployable via Fly env"})
			}
		}
	}
	return sel, nil
}

// maxManifestBytes bounds manifest reads (R2). A manifest carries
// names and guest paths; 1 MiB is ~3 orders of magnitude above any
// legitimate one and keeps allocation bounded.
const maxManifestBytes = 1 << 20

// loadManifest is the single manifest reader: size-bounded,
// strict single-document JSON (unknown fields rejected, trailing
// data rejected), version gate, per-mount completeness and
// absolute-path checks. The sync cross-check and both digest paths
// use it, so validation can never drift between callers.
func loadManifest(path string) (*activationManifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("manifest: %v", err)
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Size() > maxManifestBytes {
		return nil, fmt.Errorf("manifest: exceeds %d-byte limit", maxManifestBytes)
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxManifestBytes+1))
	if err != nil {
		return nil, fmt.Errorf("manifest: %v", err)
	}
	if len(raw) > maxManifestBytes {
		return nil, fmt.Errorf("manifest: exceeds %d-byte limit", maxManifestBytes)
	}
	var man activationManifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&man); err != nil {
		return nil, fmt.Errorf("manifest: invalid")
	}
	// Exactly one JSON document: a second value or trailing garbage
	// refuses; trailing whitespace decodes to EOF and is accepted.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("manifest: trailing data after JSON document")
		}
		return nil, fmt.Errorf("manifest: invalid")
	}
	if man.Version != 1 {
		return nil, fmt.Errorf("manifest: unsupported version")
	}
	for _, mnt := range man.Mounts {
		if mnt.Var == "" || mnt.GuestPath == "" || mnt.Secret == "" {
			return nil, fmt.Errorf("manifest: incomplete mount entry")
		}
		if !strings.HasPrefix(mnt.GuestPath, "/") {
			return nil, fmt.Errorf("manifest: guest path must be absolute")
		}
	}
	return &man, nil
}

// checkFileVars enforces the mount contract: any dotenv *_FILE value
// must equal the guest path in the activation manifest. Without a
// manifest, *_FILE values cannot be proven to point at mounts, so
// sync refuses them rather than shipping local paths to Fly.
func checkFileVars(parsed map[string]string, manifestFile string) error {
	var fileVars []string
	for name := range parsed {
		if strings.HasSuffix(name, "_FILE") {
			fileVars = append(fileVars, name)
		}
	}
	if len(fileVars) == 0 {
		return nil
	}
	if manifestFile == "" {
		sort.Strings(fileVars)
		return fmt.Errorf("secrets-sync: file-backed vars %s require --manifest-file (run the WU-FS1B manifest step first)", strings.Join(fileVars, ","))
	}
	man, err := loadManifest(manifestFile)
	if err != nil {
		return fmt.Errorf("secrets-sync: %v", err)
	}
	paths := map[string]string{}
	for _, mnt := range man.Mounts {
		paths[mnt.Var] = mnt.GuestPath
	}
	for _, name := range fileVars {
		want, ok := paths[name]
		if !ok {
			return fmt.Errorf("secrets-sync: %s has no mount in manifest", name)
		}
		if parsed[name] != want {
			return fmt.Errorf("secrets-sync: %s points at a non-mounted path (fix dotenv or manifest)", name)
		}
	}
	return nil
}

// flyValueOK is the single predicate shared by the F2 validator and
// the encoder below, so the two can never disagree about what is
// representable. Accepted: non-empty, valid UTF-8, every rune
// printable, none of `"` or `\`. The quote/backslash exclusions are
// load-bearing (not belt-and-braces): `unicode.IsPrint` admits them
// and is also true for RuneError, hence the explicit conjuncts. The
// encoder emits `NAME="value"`, under which `#`, space, `=`, and
// unicode survive byte-exact per installed-flyctl quoting rules.
func flyValueOK(v string) bool {
	if v == "" || !utf8.ValidString(v) {
		return false
	}
	for _, r := range v {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return !strings.ContainsAny(v, "\"\\")
}

// buildImportPayload renders NAME="value" lines for fly secrets
// import. Anything outside flyValueOK is refused with a value-free
// error naming only the variable: a mis-encoded value would corrupt
// the vault silently. Returns the payload plus the raw values for
// scrubbing.
func buildImportPayload(parsed map[string]string, managed []string) ([]byte, []string, error) {
	var buf bytes.Buffer
	var values []string
	for _, name := range managed {
		v := parsed[name]
		if v == "" {
			return nil, nil, fmt.Errorf("secrets-sync: %s has an empty value (refusing to sync)", name)
		}
		if !flyValueOK(v) {
			return nil, nil, fmt.Errorf("secrets-sync: %s value uses unsupported characters (rotate to a compatible value)", name)
		}
		fmt.Fprintf(&buf, "%s=%q\n", name, v)
		values = append(values, v)
	}
	return buf.Bytes(), values, nil
}

// driftNames diffs managed names against remote names. Missing names
// need syncing; unmanaged remote names are reported and left alone.
func driftNames(managed []string, remote map[string]bool) (missing, unmanaged []string) {
	want := map[string]bool{}
	for _, name := range managed {
		want[name] = true
		if !remote[name] {
			missing = append(missing, name)
		}
	}
	for name := range remote {
		if !want[name] {
			unmanaged = append(unmanaged, name)
		}
	}
	sort.Strings(missing)
	sort.Strings(unmanaged)
	return missing, unmanaged
}

// syncReceipt is the names-only apply record. Values, payloads, and
// dotenv contents never appear here.
type syncReceipt struct {
	UTC            string           `json:"utc"`
	App            string           `json:"app"`
	Env            string           `json:"env"`
	Mode           string           `json:"mode"`
	OpID           string           `json:"op_id,omitempty"`
	Status         string           `json:"status"` // planned|succeeded|failed|outcome_unknown
	Rollout        string           `json:"rollout,omitempty"`
	Managed        []string         `json:"managed,omitempty"`
	Skipped        []skippedVar     `json:"skipped,omitempty"`
	EnvSet         []string         `json:"env_set"`
	Missing        []string         `json:"missing"`
	Unmanaged      []string         `json:"unmanaged"`
	Remote         []string         `json:"remote_names"`
	Manifest       string           `json:"manifest,omitempty"`
	ManifestDigest string           `json:"manifest_digest,omitempty"`
	Machines       []machineVerdict `json:"machines,omitempty"`
	Note           string           `json:"note,omitempty"`
	FlyVersion     string           `json:"fly_version"`
	Deployed       bool             `json:"deployed"`
	RedactedYes    bool             `json:"redaction_attested"`
}

// Receipt lifecycle (F3): intent-before-mutation, atomic no-replace
// publication, terminal statuses. The intent file (<receipt>.pending)
// records what is ABOUT to be mutated; the final file (<receipt>)
// records the terminal outcome. A pending file without a final file
// proves interruption: the remote outcome is UNKNOWN, never assumed.
type activationIntent struct {
	Status         string         `json:"status"` // always "pending"
	UTC            string         `json:"utc"`
	OpID           string         `json:"op_id"`
	App            string         `json:"app"`
	Op             string         `json:"op"` // "import" or "activate"
	Env            string         `json:"env,omitempty"`
	Managed        []string       `json:"managed_names,omitempty"`
	RemoteNames    []string       `json:"remote_names,omitempty"`
	MachinesPre    []machineState `json:"machines_pre,omitempty"`
	ManifestDigest string         `json:"manifest_digest"`
	ConfirmUTC     string         `json:"confirm_utc,omitempty"`
	StagedDigest   string         `json:"staged_digest,omitempty"`
}

// newOpID mints the per-invocation operation identity (R5A): 128
// bits of crypto randomness, hex-encoded. One ID is generated per
// mutating invocation and stamped into both intent and final so the
// pair correlates exactly.
func newOpID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("receipt: op id randomness unavailable: %v", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// intentPath derives the pre-mutation marker from the final path.
func intentPath(receiptFile string) string { return receiptFile + ".pending" }

// publishIntent records the intent before any mutation. It refuses
// when either the intent or the final receipt already exists.
func publishIntent(receiptFile string, in activationIntent) error {
	in.Status = "pending"
	in.UTC = time.Now().UTC().Format(time.RFC3339)
	if _, err := os.Lstat(receiptFile); err == nil {
		return fmt.Errorf("receipt: %s already exists; refusing to overwrite evidence", receiptFile)
	}
	data, err := json.MarshalIndent(in, "", "  ")
	if err != nil {
		return err
	}
	return publishFileNoReplace(intentPath(receiptFile), append(data, '\n'))
}

// finalizeReceipt publishes the terminal receipt. It never overwrites.
func finalizeReceipt(receiptFile string, r syncReceipt) error {
	if receiptFile == "" {
		return fmt.Errorf("receipt: empty receipt path")
	}
	r.UTC = time.Now().UTC().Format(time.RFC3339)
	r.RedactedYes = true
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return publishFileNoReplace(receiptFile, append(data, '\n'))
}

// publishFileNoReplace writes data to path atomically and refuses to
// replace an existing path (R5B). The parent directory must already
// exist — it is never created — and is acquired by a component-wise
// anchored walk that rejects symlinks at EVERY level (a single
// O_NOFOLLOW open would only guard the final component). All
// subsequent operations (temp create, link, unlink, sync, verify)
// are file-descriptor-anchored (*at), so there is no check/use
// window for path substitution. The link itself is the atomic
// no-replace guard (EEXIST = another writer won).
func publishFileNoReplace(path string, data []byte) error {
	dir, base := filepath.Split(path)
	if base == "" || base == "." || base == ".." || strings.Contains(base, "/") {
		return fmt.Errorf("receipt: %s: invalid destination name", path)
	}
	if dir == "" {
		dir = "."
	}
	dirfd, err := openParentFD(dir)
	if err != nil {
		return fmt.Errorf("receipt: %s: %v", path, parentErr(err))
	}
	defer unix.Close(dirfd)
	// Advisory preflight only; the link below is the atomic guard.
	var pre unix.Stat_t
	if err := unix.Fstatat(dirfd, base, &pre, unix.AT_SYMLINK_NOFOLLOW); err == nil {
		if pre.Mode&unix.S_IFMT == unix.S_IFLNK {
			return fmt.Errorf("receipt: %s is a symlink; refusing", path)
		}
		return fmt.Errorf("receipt: %s already exists; refusing to overwrite evidence", path)
	} else if !errors.Is(err, unix.ENOENT) {
		return fmt.Errorf("receipt: %s: %v", path, err)
	}
	tmpName, tmpfd, err := createTempAt(dirfd)
	if err != nil {
		return fmt.Errorf("receipt: %s: temp create: %v", path, err)
	}
	tmp := os.NewFile(uintptr(tmpfd), tmpName)
	fail := func(ferr error) error {
		tmp.Close()
		unix.Unlinkat(dirfd, tmpName, 0)
		return ferr
	}
	if err := unix.Fchmod(tmpfd, 0o600); err != nil {
		return fail(fmt.Errorf("receipt: %s: temp chmod: %v", path, err))
	}
	for rest := data; len(rest) > 0; {
		n, err := tmp.Write(rest)
		if err != nil {
			return fail(fmt.Errorf("receipt: %s: temp write: %v", path, err))
		}
		rest = rest[n:]
	}
	if err := tmp.Sync(); err != nil {
		return fail(fmt.Errorf("receipt: %s: temp sync: %v", path, err))
	}
	if err := tmp.Close(); err != nil {
		unix.Unlinkat(dirfd, tmpName, 0)
		return fmt.Errorf("receipt: %s: temp close: %v", path, err)
	}
	var tmpSt unix.Stat_t
	if err := unix.Fstatat(dirfd, tmpName, &tmpSt, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		unix.Unlinkat(dirfd, tmpName, 0)
		return fmt.Errorf("receipt: %s: temp stat: %v", path, err)
	}
	if err := unix.Linkat(dirfd, tmpName, dirfd, base, 0); err != nil {
		unix.Unlinkat(dirfd, tmpName, 0)
		return fmt.Errorf("receipt: %s: %v (another writer may have won)", path, err)
	}
	unix.Unlinkat(dirfd, tmpName, 0)
	if err := unix.Fsync(dirfd); err != nil {
		return fmt.Errorf("receipt: %s: dir sync: %v", path, err)
	}
	var dst unix.Stat_t
	if err := unix.Fstatat(dirfd, base, &dst, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return fmt.Errorf("receipt: %s: verify: %v", path, err)
	}
	// Inode identity: the destination must be the file we linked,
	// not a concurrent plant swapped in after our link won.
	if dst.Dev != tmpSt.Dev || dst.Ino != tmpSt.Ino {
		return fmt.Errorf("receipt: %s identity changed after publish; refusing to trust it", path)
	}
	if dst.Mode&0o777 != 0o600 {
		return fmt.Errorf("receipt: %s has mode %o, want 0600", path, dst.Mode&0o777)
	}
	return nil
}

// openParentFD pins the parent directory by component-wise walk from
// a single-component anchor ("/" or "."), opening each level with
// O_NOFOLLOW|O_DIRECTORY. Any symlink, missing, or non-directory
// component fails the whole acquisition. Returned fd owned by caller.
func openParentFD(dir string) (int, error) {
	clean := filepath.Clean(dir)
	var fd int
	var err error
	rest := clean
	if filepath.IsAbs(clean) {
		fd, err = unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
		rest = strings.TrimPrefix(clean, "/")
	} else {
		fd, err = unix.Open(".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	}
	if err != nil {
		return -1, err
	}
	if rest != "" && rest != "." {
		for _, comp := range strings.Split(rest, "/") {
			if comp == "" || comp == "." {
				continue
			}
			// Name symlinks precisely. This stat is advisory:
			// the openat below (O_NOFOLLOW|O_DIRECTORY) is the
			// atomic guard — a component swapped to a symlink
			// after this stat still fails the open.
			var cst unix.Stat_t
			if err := unix.Fstatat(fd, comp, &cst, unix.AT_SYMLINK_NOFOLLOW); err == nil {
				if cst.Mode&unix.S_IFMT == unix.S_IFLNK {
					unix.Close(fd)
					return -1, unix.ELOOP
				}
			}
			nfd, err := unix.Openat(fd, comp,
				unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
			unix.Close(fd)
			if err != nil {
				return -1, err
			}
			fd = nfd
		}
	}
	return fd, nil
}

// parentErr translates walk failures into operator diagnostics.
func parentErr(err error) error {
	switch {
	case errors.Is(err, unix.ELOOP):
		return fmt.Errorf("symlink in receipt path (refusing to follow)")
	case errors.Is(err, unix.ENOENT):
		return fmt.Errorf("receipt parent does not exist (create it first)")
	case errors.Is(err, unix.ENOTDIR):
		return fmt.Errorf("receipt parent is not a directory")
	default:
		return err
	}
}

// createTempAt creates a uniquely-named 0600 temp file anchored in
// dirfd. Returns the name and an owned fd.
func createTempAt(dirfd int) (string, int, error) {
	for range 10 {
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return "", -1, err
		}
		name := ".receipt-" + hex.EncodeToString(b[:])
		fd, err := unix.Openat(dirfd, name,
			unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0o600)
		if err == nil {
			return name, fd, nil
		}
		if !errors.Is(err, unix.EEXIST) {
			return "", -1, err
		}
	}
	return "", -1, fmt.Errorf("temp name collisions exhausted")
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	if len(s) > 200 {
		return s[:200]
	}
	return s
}

// scrubValues removes exact secret values from flyctl output before
// it reaches errors, receipts, or transcripts.
func scrubValues(s string, values []string) string {
	for _, v := range values {
		if v != "" {
			s = strings.ReplaceAll(s, v, "<redacted>")
		}
	}
	return s
}

// flyFailureNote renders the one-line diagnostic shared by the import
// and deploy failure branches (R1). Typed ambiguous errors (cap,
// timeout, cancel) carry no usable captured output, so they render
// from the safe typed error — naming the condition (and the bound
// for cap-trips) — instead of emitting an empty note. Only definite
// fast failures render subprocess output, scrubbed. Raw output is
// never rendered for ambiguous outcomes.
func flyFailureNote(verb string, out []byte, err error, values []string) string {
	var capErr *flyOutputCapError
	if errors.As(err, &capErr) {
		return fmt.Sprintf("%s: output exceeded %d-byte bound (outcome unknown; see intent)", verb, capErr.bound)
	}
	var toErr *flyTimeoutError
	if errors.As(err, &toErr) {
		return fmt.Sprintf("%s: timed out (outcome unknown; see intent)", verb)
	}
	var coErr *flyCanceledError
	if errors.As(err, &coErr) || errors.Is(err, context.Canceled) {
		return fmt.Sprintf("%s: canceled (outcome unknown; see intent)", verb)
	}
	return fmt.Sprintf("%s: %v", verb, scrubValues(firstLine(string(out)), values))
}

// flyParentCtx supplies the parent context for flyctl invocations.
// Production uses Background; tests override it to exercise
// end-to-end cancellation. Mirrors the activateStdin seam precedent.
var flyParentCtx = context.Background

func runFly(stdin []byte, args ...string) ([]byte, error) {
	return runFlyCtx(flyParentCtx(), stdin, args...)
}

// runFlyCtx runs one flyctl invocation with a bounded combined-output
// buffer (F6): a subprocess exceeding the cap is killed, never
// truncated-and-continued, and cancellation aborts the wait promptly.
func runFlyCtx(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, flyTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, flyctlBin, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out := &cappedBuffer{cap: flyOutputCap, exceeded: make(chan struct{})}
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return nil, ctxFlyError(ctx, args)
		}
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		// An expired context wins over the exit status: a command
		// that "finished" as the deadline fired has an unknowable
		// outcome, never a trusted one.
		if ctx.Err() != nil {
			return nil, ctxFlyError(ctx, args)
		}
		if out.tripped() {
			return nil, &flyOutputCapError{args: strings.Join(args, " "), bound: flyOutputCap}
		}
		return out.bytes(), err
	case <-out.exceeded:
		_ = cmd.Process.Kill()
		<-done
		// Expired context wins here too, so the normalization is
		// uniform across branches (status-neutral: both classes
		// are ambiguous, but the diagnostic stays deterministic).
		if ctx.Err() != nil {
			return nil, ctxFlyError(ctx, args)
		}
		return nil, &flyOutputCapError{args: strings.Join(args, " "), bound: flyOutputCap}
	case <-ctx.Done():
		<-done // CommandContext kills; wait reaps.
		return nil, ctxFlyError(ctx, args)
	}
}

// ctxFlyError maps an expired context to the typed fly error.
func ctxFlyError(ctx context.Context, args []string) error {
	if ctx.Err() == context.DeadlineExceeded {
		return &flyTimeoutError{args: strings.Join(args, " ")}
	}
	return &flyCanceledError{args: strings.Join(args, " ")}
}

// flyTimeoutError and flyCanceledError distinguish "command failed"
// from "outcome unknowable" without string matching. Messages match
// the pre-remediation wording.
type flyTimeoutError struct{ args string }

func (e *flyTimeoutError) Error() string { return "fly " + e.args + ": timed out" }

type flyCanceledError struct{ args string }

func (e *flyCanceledError) Error() string { return "fly " + e.args + ": canceled" }

// flyOutputCapError reports a killed-overgrown child (R1). Value-free
// by construction: argv only, never captured output bytes. The bound
// travels in the struct for the note builder; the message text stays
// identical to the pre-R1 wording. Distinct from timeout, cancel,
// and ordinary nonzero exit so each keeps its own diagnostic while
// sharing ambiguity.
type flyOutputCapError struct {
	args  string
	bound int
}

func (e *flyOutputCapError) Error() string {
	return "fly " + e.args + ": output exceeded bound"
}

// isAmbiguous reports whether err leaves the remote outcome unknown
// (timeout/cancel/cap-trip), as opposed to a definite command
// failure. It is consulted ONLY at mutation call sites (import,
// deploy); read-only call sites never ask it, so a cap-trip during
// a read-only preflight cannot be misclassified as post-mutation
// ambiguity. The errors.Is clauses catch raw context errors from
// any path that does not go through runFlyCtx's normalization.
func isAmbiguous(err error) bool {
	var to *flyTimeoutError
	var co *flyCanceledError
	var bo *flyOutputCapError
	return errors.As(err, &to) || errors.As(err, &co) || errors.As(err, &bo) ||
		errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// cappedBuffer is a mutex-guarded combined-output sink that closes
// exceeded exactly once when writes pass the cap.
type cappedBuffer struct {
	mu       sync.Mutex
	buf      bytes.Buffer
	cap      int
	exceeded chan struct{}
	once     sync.Once
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.exceeded:
		return 0, errOutputCap
	default:
	}
	if c.buf.Len()+len(p) > c.cap {
		c.buf.Write(p[:max(c.cap-c.buf.Len(), 0)])
		c.once.Do(func() { close(c.exceeded) })
		return len(p), errOutputCap
	}
	return c.buf.Write(p)
}

func (c *cappedBuffer) tripped() bool {
	select {
	case <-c.exceeded:
		return true
	default:
		return false
	}
}

func (c *cappedBuffer) bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]byte(nil), c.buf.Bytes()...)
}

var errOutputCap = fmt.Errorf("output bound exceeded")

func flyVersionString() string {
	out, err := runFly(nil, "version", "--json")
	if err != nil {
		return "unknown"
	}
	return firstLine(string(out))
}

func flyListNames(app string) (map[string]bool, error) {
	out, err := runFly(nil, "secrets", "list", "--json", "-a", app)
	if err != nil {
		return nil, fmt.Errorf("fly secrets list: %v", firstLine(string(out)))
	}
	var arr []map[string]any
	if err := json.Unmarshal(out, &arr); err != nil {
		return nil, fmt.Errorf("fly secrets list: unreadable output")
	}
	names := map[string]bool{}
	for _, e := range arr {
		if n, ok := e["Name"].(string); ok && n != "" {
			names[n] = true
		} else if n, ok := e["name"].(string); ok && n != "" {
			names[n] = true
		}
	}
	return names, nil
}

func flyImport(app string, payload []byte) ([]byte, error) {
	return runFly(payload, "secrets", "import", "--stage", "-a", app)
}

func flyDeploy(app string) ([]byte, error) {
	return runFly(nil, "secrets", "deploy", "-a", app)
}
