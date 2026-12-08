package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/deploy"
	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/testrun"
)

// setupWorkspace copies the golden spec into a workspace with a live
// owner record, returning the root.
func setupWorkspace(t *testing.T, appID string) string {
	t.Helper()
	raw, err := os.ReadFile("../../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, appID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if appID == "invoice-review" {
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	} else {
		// Rewrite the app id so identity checks stay meaningful.
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		doc["app"].(map[string]any)["id"] = appID
		doc["app"].(map[string]any)["slug"] = appID
		out, _ := json.Marshal(doc)
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := approve.RecordOwner(dir); err != nil {
		t.Fatal(err)
	}
	return root
}

func decodeEnvelope(t *testing.T, buf *bytes.Buffer) AppEnvelope {
	t.Helper()
	var env AppEnvelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("not an envelope: %v\n%s", err, buf.String())
	}
	return env
}

func TestAppValidatePass(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "valid" || env.SpecDigest == "" || env.SpecVersion != 1 ||
		env.Validation != "passed" || env.NextAction != NextRequestReview {
		t.Fatalf("envelope = %+v", env)
	}
}

// TestAppValidateAdmission wires WU-ADM end to end: a workspace with
// a clean miniapp.json reports admission passed; one with a denied
// import is rejected with the finding named.
func TestAppValidateAdmission(t *testing.T) {
	writeGoWorkspace := func(t *testing.T, appID, manifest, main string) string {
		t.Helper()
		root := setupWorkspace(t, appID)
		dir := filepath.Join(root, appID)
		if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/"+appID+"\n\ngo 1.24\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return root
	}
	clean := `{"id":"cleanapp","owner":"acme-workspace","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","files":["*.go"]}]}`
	root := writeGoWorkspace(t, "cleanapp", clean, "package main\n\nfunc main() {}\n")
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "cleanapp", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	if env := decodeEnvelope(t, &buf); env.Admission != "passed" {
		t.Fatalf("admission = %q, want passed", env.Admission)
	}

	dirty := `{"id":"dirtyapp","owner":"acme-workspace","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","files":["*.go"]}]}`
	badMain := "package main\n\nimport _ \"github.com/PithomLabs/miniapp-studio/store\"\n\nfunc main() {}\n"
	root2 := writeGoWorkspace(t, "dirtyapp", dirty, badMain)
	var buf2 bytes.Buffer
	err = runAppTo([]string{"validate", "--app-id", "dirtyapp", "--owner", "acme-workspace",
		"--dir", root2, "--format", "json"}, &buf2)
	if exitCodeOf(err) == AppExitOK {
		t.Fatalf("dirty workspace admitted: %s", buf2.String())
	}
	if !strings.Contains(buf2.String(), "imports/denied") {
		t.Fatalf("rejection names no rule: %s", buf2.String())
	}
}

func TestAppValidateRejects(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "broken")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), []byte(`{"app":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "broken", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v", err)
	}
	env := decodeEnvelope(t, &buf)
	if env.Error.Code != AppErrValidation || env.NextAction != NextFixSpec {
		t.Fatalf("envelope = %+v", env)
	}
}

// TestOwnerErrorQuoted proves tenant-mismatch errors escape owner
// strings (%q): even a hostile value cannot emit raw controls.
func TestOwnerErrorQuoted(t *testing.T) {
	err := (&appOwnerError{want: "a\x1b[31m\nb", got: "c\rd"}).Error()
	if strings.ContainsAny(err, "\x1b\r\n") {
		t.Fatalf("owner error leaks controls: %q", err)
	}
	if !strings.Contains(err, "a\\x1b") {
		t.Fatalf("owner error not quoted: %q", err)
	}
}

func TestAppValidateRefusesOversize(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "big")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	blob := make([]byte, spec.MaxSpecBytes+1)
	for i := range blob {
		blob[i] = 'x'
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), blob, 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "big", "--owner", "t",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "exceeds") {
		t.Fatalf("exit = %v, out = %.200q", err, buf.String())
	}
}

func TestAppValidateTenantMismatch(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "invoice-review", "--owner", "other-tenant",
		"--dir", root, "--format", "json"}, &buf)
	env := decodeEnvelope(t, &buf)
	if exitCodeOf(err) != AppExitError || env.Error.Code != AppErrUnauthorized {
		t.Fatalf("exit = %v, envelope = %+v", err, env)
	}
}

func TestAppReviewCard(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v\n%s", err, buf.String())
	}
	for _, want := range []string{"Invoice Review Desk", "Can read:", "Tenant: acme-workspace", "validation: passed"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("card missing %q:\n%s", want, buf.String())
		}
	}
}

// TestAppReviewSummarySection proves the WU-DRY wiring: a workspace
// with miniapp.json gains the Go review section; the spec-only card
// keeps its shape (covered by TestAppReviewCard, unchanged).
func TestAppReviewSummarySection(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	dir := filepath.Join(root, "invoice-review")
	manifest := `{"id":"invoice-review","owner":"acme-workspace","workflows":[{"id":"nightly","class":"C","substrate":"go","database":"neon","files":["*.go"]}]}`
	if err := os.WriteFile(filepath.Join(dir, "miniapp.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/review\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v\n%s", err, buf.String())
	}
	for _, want := range []string{"Go Miniapp: invoice-review", "Class C", "bounded batch nightly", "Dependencies: stdlib only"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("card missing %q:\n%s", want, buf.String())
		}
	}
}

func TestAppReviewJSON(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v", err)
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "review_ready" || env.NextAction != NextRequestApproval || env.SpecDigest == "" {
		t.Fatalf("envelope = %+v", env)
	}
}

func swapApproveTerminal(t *testing.T, term bool, stdin string) {
	t.Helper()
	oldT, oldS := approveTerminal, newApproveStdin
	approveTerminal = func() bool { return term }
	newApproveStdin = func() io.Reader { return strings.NewReader(stdin) }
	t.Cleanup(func() { approveTerminal, newApproveStdin = oldT, oldS })
}

func approvalFingerprint(t *testing.T, root string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "invoice-review", "miniappspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	admitted, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := admitted.Spec()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := deploy.Build(filepath.Join(root, "invoice-review"))
	if err != nil {
		t.Fatal(err)
	}
	b := approve.Binding{AppID: "invoice-review", SpecDigest: admitted.Hash(),
		Target: "sprite", Operation: "deploy", Permissions: approve.PermissionsOf(parsed),
		BundleDigest: bundle.Digest}
	return b.Short()
}

func TestAppApproveCeremony(t *testing.T) {
	root := setupWorkspace(t, "invoice-review")
	fp := approvalFingerprint(t, root)
	swapApproveTerminal(t, true, "approve "+fp+"\n")
	var buf bytes.Buffer
	err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
		"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "approved" || env.NextAction != NextRunDeploy {
		t.Fatalf("envelope = %+v", env)
	}
	rec, err := approve.ReadFile(filepath.Join(root, "invoice-review", ".studio", "approvals", "deploy-"+fp+".json"))
	if err != nil {
		t.Fatalf("record missing: %v", err)
	}
	// The stored record verifies against live inputs.
	raw, _ := os.ReadFile(filepath.Join(root, "invoice-review", "miniappspec.json"))
	admitted, _ := runner.Admit(raw, "acme-workspace")
	parsed, _ := admitted.Spec()
	bundle, err := deploy.Build(filepath.Join(root, "invoice-review"))
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBinding(parsed, "sprite", "deploy", bundle.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if err := approve.Verify(rec, live); err != nil {
		t.Fatalf("record does not verify: %v", err)
	}
}

func TestAppApproveRefusals(t *testing.T) {
	t.Run("non-terminal", func(t *testing.T) {
		root := setupWorkspace(t, "invoice-review")
		fp := approvalFingerprint(t, root)
		swapApproveTerminal(t, false, "approve "+fp+"\n")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "interactive terminal") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("wrong text", func(t *testing.T) {
		root := setupWorkspace(t, "invoice-review")
		swapApproveTerminal(t, true, "approve 000000000000\n")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "mismatch") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("no owner record", func(t *testing.T) {
		raw, err := os.ReadFile("../../spec/testdata/valid_invoice_review.json")
		if err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		dir := filepath.Join(root, "invoice-review")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
		// Deliberately no owner record.
		swapApproveTerminal(t, true, "approve 000000000000\n")
		var buf bytes.Buffer
		err = runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitError || !strings.Contains(buf.String(), "no owner record") {
			t.Fatalf("exit = %v, out = %q", err, buf.String())
		}
	})
	t.Run("invalid spec, no ceremony", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "broken")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), []byte(`{"app":{}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := approve.RecordOwner(dir); err != nil {
			t.Fatal(err)
		}
		swapApproveTerminal(t, true, "approve 000000000000\n")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "broken", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &buf)
		env := decodeEnvelope(t, &buf)
		if exitCodeOf(err) != AppExitError || env.Error.Code != AppErrValidation {
			t.Fatalf("exit = %v, envelope = %+v", err, env)
		}
		if _, serr := os.Stat(filepath.Join(dir, ".studio", "approvals")); !os.IsNotExist(serr) {
			t.Fatal("approval record written for invalid spec")
		}
	})
	t.Run("bad target", func(t *testing.T) {
		root := setupWorkspace(t, "invoice-review")
		var buf bytes.Buffer
		err := runAppTo([]string{"approve", "--app-id", "invoice-review", "--owner", "acme-workspace",
			"--operation", "deploy", "--target", "mars", "--dir", root}, &buf)
		if exitCodeOf(err) != AppExitUsage {
			t.Fatalf("exit = %v", err)
		}
	})
}

// h1Workspace builds a Go workspace: golden spec + owner record +
// manifest + module + sources (hermetic toolchain env).
func h1Workspace(t *testing.T, appID string, files map[string]string) string {
	t.Helper()
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("CGO_ENABLED", "1")
	root := setupWorkspace(t, appID)
	dir := filepath.Join(root, appID)
	if _, ok := files["miniapp.json"]; !ok {
		files["miniapp.json"] = `{"id":"` + appID + `","owner":"acme-workspace","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","files":["*.go"]}]}`
	}
	if _, ok := files["go.mod"]; !ok {
		files["go.mod"] = "module fixture.local/" + appID + "\n\ngo 1.24\n"
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func h1Validate(t *testing.T, root, appID string) AppEnvelope {
	t.Helper()
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", appID, "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("validate exit = %v, out = %s", err, buf.String())
	}
	return decodeEnvelope(t, &buf)
}

func h1ApproveExpect(t *testing.T, root, appID, want string) string {
	t.Helper()
	var buf bytes.Buffer
	err := runAppTo([]string{"approve", "--app-id", appID, "--owner", "acme-workspace",
		"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) == AppExitOK {
		t.Fatalf("approve succeeded, want refusal (%s)", want)
	}
	if !strings.Contains(buf.String(), want) {
		t.Fatalf("refusal missing %q: %s", want, buf.String())
	}
	return buf.String()
}

// TestH1ValidateRecordsSnapshot pins validate's recording: digests in
// the envelope plus a 0600 validation record, stable across runs.
func TestH1ValidateRecordsSnapshot(t *testing.T) {
	root := h1Workspace(t, "h1snap", map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	env := h1Validate(t, root, "h1snap")
	if env.Admission != "passed" || env.AdmissionDigest == "" || env.TestDigest == "" {
		t.Fatalf("envelope = %+v", env)
	}
	st, err := os.Stat(filepath.Join(root, "h1snap", ".studio", "validation.json"))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("record = %v, mode = %v", err, st)
	}
	env2 := h1Validate(t, root, "h1snap")
	if env2.AdmissionDigest != env.AdmissionDigest || env2.TestDigest != env.TestDigest {
		t.Fatal("digests unstable across validates")
	}
}

// TestH1ApproveMutationMatrix pins approve-time staleness: one CLI
// case EACH for go.mod, embed asset, CGo file, header, assembly,
// GOFLAGS change, and plain Go source — every post-validate mutation
// refuses before any ceremony.
func TestH1ApproveMutationMatrix(t *testing.T) {
	withCgo := func(extra map[string]string) map[string]string {
		m := map[string]string{"main.go": "package main\n\nfunc main() {}\n"}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	cases := []struct {
		name   string
		files  map[string]string
		mutate func(dir string) error
	}{
		{"gomod", withCgo(nil), func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/h1gomod\n\ngo 1.24\n\n// moved\n"), 0o600)
		}},
		{"gosource", withCgo(nil), func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { println(1) }\n"), 0o600)
		}},
		{"embed", withCgo(map[string]string{
			"embed.go":  "package main\n\nimport _ \"embed\"\n\n//go:embed asset.txt\nvar a string\n",
			"asset.txt": "v1\n",
		}), func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "asset.txt"), []byte("v2\n"), 0o600)
		}},
		{"assembly", withCgo(map[string]string{"asm.s": "TEXT ·Add(SB),$0-24\n\tRET\n"}), func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "asm.s"), []byte("TEXT ·Add(SB),$0-24\n\tNOP\n\tRET\n"), 0o600)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			appID := "h1" + tc.name
			root := h1Workspace(t, appID, tc.files)
			h1Validate(t, root, appID)
			if err := tc.mutate(filepath.Join(root, appID)); err != nil {
				t.Fatal(err)
			}
			h1ApproveExpect(t, root, appID, "changed since validate")
		})
	}
	t.Run("cgo", func(t *testing.T) {
		if _, err := os.Stat("/usr/bin/gcc"); err != nil {
			if _, err2 := os.Stat("/usr/bin/cc"); err2 != nil {
				t.Skip("no C compiler: cgo CLI case pending")
			}
		}
		appID := "h1cgo"
		root := h1Workspace(t, appID, withCgo(map[string]string{
			"cgo.go":   "package main\n\nimport \"C\"\n\nfunc cfn() {}\n",
			"bridge.c": "int bv = 1;\n",
			"bridge.h": "int bv;\n",
		}))
		h1Validate(t, root, appID)
		if err := os.WriteFile(filepath.Join(root, appID, "bridge.c"), []byte("int bv = 2;\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		h1ApproveExpect(t, root, appID, "changed since validate")
	})
	t.Run("header", func(t *testing.T) {
		if _, err := os.Stat("/usr/bin/gcc"); err != nil {
			if _, err2 := os.Stat("/usr/bin/cc"); err2 != nil {
				t.Skip("no C compiler: header CLI case pending")
			}
		}
		appID := "h1header"
		root := h1Workspace(t, appID, withCgo(map[string]string{
			"cgo.go":   "package main\n\nimport \"C\"\n\nfunc cfn() {}\n",
			"bridge.c": "int bv = 1;\n",
			"bridge.h": "int bv;\n",
		}))
		h1Validate(t, root, appID)
		if err := os.WriteFile(filepath.Join(root, appID, "bridge.h"), []byte("int bv;\nint x;\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		h1ApproveExpect(t, root, appID, "changed since validate")
	})
	t.Run("goflags", func(t *testing.T) {
		appID := "h1goflags"
		root := h1Workspace(t, appID, withCgo(nil))
		h1Validate(t, root, appID)
		flags := "-mod=mod"
		if os.Getenv("GOFLAGS") == flags {
			flags = "-mod=readonly"
		}
		t.Setenv("GOFLAGS", flags)
		h1ApproveExpect(t, root, appID, "changed since validate")
	})
	t.Run("manifest", func(t *testing.T) {
		appID := "h1manifest"
		root := h1Workspace(t, appID, withCgo(nil))
		h1Validate(t, root, appID)
		raw, err := os.ReadFile(filepath.Join(root, appID, "miniapp.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, appID, "miniapp.json"), append(raw, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		h1ApproveExpect(t, root, appID, "changed since validate")
	})
}

// TestH1NoManifestRefuses pins H1(iii): Go sources without a manifest
// refuse at validate AND approve (never silent spec-only passage).
func TestH1NoManifestRefuses(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	root := setupWorkspace(t, "h1noman")
	dir := filepath.Join(root, "h1noman")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fixture.local/h1noman\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "h1noman", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) == AppExitOK || !strings.Contains(buf.String(), "without miniapp.json") {
		t.Fatalf("validate exit = %v, out = %s", err, buf.String())
	}
	h1ApproveExpect(t, root, "h1noman", "without miniapp.json")
}

// TestH1OutsideReplaceRefuses pins H1(iv): local replaces escaping
// the workspace refuse at validate.
func TestH1OutsideReplaceRefuses(t *testing.T) {
	root := h1Workspace(t, "h1replace", map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
		"go.mod":  "module fixture.local/h1replace\n\ngo 1.24\n\nreplace example.com/dep => ../outside\n",
	})
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "h1replace", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) == AppExitOK || !strings.Contains(buf.String(), "outside the workspace") {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
}

// TestH1ApproveHappyPath pins the full H1 loop: validate, approve
// with the bound fingerprint, ceremony showing PASS + prefixes, and
// the stored record verifying against live inputs.
func TestH1ApproveHappyPath(t *testing.T) {
	appID := "h1happy"
	root := h1Workspace(t, appID, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	dir := filepath.Join(root, appID)
	h1Validate(t, root, appID)
	raw, err := os.ReadFile(filepath.Join(dir, "miniappspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	admitted, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := admitted.Spec()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := deploy.Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := admit.ReadValidation(dir)
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBindingGo(parsed, "sprite", "deploy", bundle.Digest, rec.BuildDigest, rec.TestDigest)
	if err != nil {
		t.Fatal(err)
	}
	swapApproveTerminal(t, true, "approve "+live.Short()+"\n")
	var buf bytes.Buffer
	err = runAppTo([]string{"approve", "--app-id", appID, "--owner", "acme-workspace",
		"--operation", "deploy", "--target", "sprite", "--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "admission:  PASS "+rec.BuildDigest[:12]) {
		t.Fatalf("ceremony lacks admission PASS line:\n%s", buf.String())
	}
	stored, err := approve.ReadFile(filepath.Join(dir, ".studio", "approvals", "deploy-"+live.Short()+".json"))
	if err != nil {
		t.Fatalf("record missing: %v", err)
	}
	bundle2, err := deploy.Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	live2, err := approve.LiveBindingGo(parsed, "sprite", "deploy", bundle2.Digest, rec.BuildDigest, rec.TestDigest)
	if err != nil {
		t.Fatal(err)
	}
	if err := approve.Verify(stored, live2); err != nil {
		t.Fatalf("record does not verify: %v", err)
	}
}

// dWorkspace builds a Class D workspace with a clean deterministic
// flow and a crash suite (pass body per case).
func dWorkspace(t *testing.T, appID, crashBody string) string {
	t.Helper()
	manifest := `{"id":"` + appID + `","owner":"acme-workspace","workflows":[{"id":"flow","class":"D","substrate":"pgnative","database":"neon","files":["flow.go"],"crash_tests":["crash_test.go"]}],"allow_modules":["github.com/PithomLabs/miniapp-studio/t1"]}`
	return h1Workspace(t, appID, map[string]string{
		"miniapp.json": manifest,
		"go.mod":       "module fixture.local/" + appID + "\n\ngo 1.24\n\nrequire github.com/PithomLabs/miniapp-studio/t1 v0.0.0\n\nreplace github.com/PithomLabs/miniapp-studio/t1 => ./stubs/t1\n",
		// Durable marker import (blank): D+pgnative requires a
		// studio-durable edge in a workflow file.
		"flow.go": "package main\n\nimport _ \"github.com/PithomLabs/miniapp-studio/t1/durable\"\n\nfunc Stable(x int) int { return x * 2 }\n",
		"crash_test.go": "package main\n\nimport \"testing\"\n\nfunc TestCrashRestart(t *testing.T) {\n" +
			crashBody + "\n}\n",
		"stubs/t1/go.mod":         "module github.com/PithomLabs/miniapp-studio/t1\n\ngo 1.24\n",
		"stubs/t1/durable/doc.go": "package durable\n",
	})
}

func runTestVerb(t *testing.T, root, appID string) AppEnvelope {
	t.Helper()
	var buf bytes.Buffer
	err := runAppTo([]string{"test", "--app-id", appID, "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("test exit = %v, out = %s", err, buf.String())
	}
	return decodeEnvelope(t, &buf)
}

// TestM14ValidateCrashMissing pins dev-iteration gating: a Class D
// workspace with no crash evidence refuses validate (run the tests
// first).
func TestM14ValidateCrashMissing(t *testing.T) {
	root := dWorkspace(t, "m14missing", "\tif Stable(21) != 42 {\n\t\tt.Fatal(\"unstable\")\n\t}")
	var buf bytes.Buffer
	err := runAppTo([]string{"validate", "--app-id", "m14missing", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) == AppExitOK || !strings.Contains(buf.String(), "crash-evidence/missing") {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
}

// TestM14DevIterationGreen pins the local-dev loop: studio-produced
// crash evidence (local-dev grade) PASSES validate — dev iteration
// works without a trusted runner.
func TestM14DevIterationGreen(t *testing.T) {
	root := dWorkspace(t, "m14dev", "\tif Stable(21) != 42 {\n\t\tt.Fatal(\"unstable\")\n\t}")
	runTestVerb(t, root, "m14dev")
	env := h1Validate(t, root, "m14dev")
	if env.Admission != "passed" {
		t.Fatalf("envelope = %+v", env)
	}
}

// TestM14ApproveGradeRefused pins the H1 grade gate: local-dev crash
// evidence that passes validate FAILS approve (never the H1 gate).
func TestM14ApproveGradeRefused(t *testing.T) {
	root := dWorkspace(t, "m14grade", "\tif Stable(21) != 42 {\n\t\tt.Fatal(\"unstable\")\n\t}")
	runTestVerb(t, root, "m14grade")
	h1Validate(t, root, "m14grade")
	h1ApproveExpect(t, root, "m14grade", "crash-evidence/grade")
}

// TestM14ApproveSecurityGreen pins the full qualifying path: a
// security-grade Studio-produced report passes the H1 gate to an
// approved ceremony. (v0 mints no security-grade locally — the test
// promotes a runner-produced report through the real writer; the
// gate logic is what's proven.)
func TestM14ApproveSecurityGreen(t *testing.T) {
	appID := "m14sec"
	root := dWorkspace(t, appID, "\tif Stable(21) != 42 {\n\t\tt.Fatal(\"unstable\")\n\t}")
	dir := filepath.Join(root, appID)
	runTestVerb(t, root, appID)
	h1Validate(t, root, appID)
	rep, err := testrun.ReadCrashReport(root, appID)
	if err != nil {
		t.Fatal(err)
	}
	rep.Grade = admit.GradeSecurity
	if err := testrun.WriteCrashReport(root, appID, *rep); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "miniappspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	admitted, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := admitted.Spec()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := deploy.Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := admit.ReadValidation(dir)
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBindingGo(parsed, "sprite", "deploy", bundle.Digest, rec.BuildDigest, rec.TestDigest)
	if err != nil {
		t.Fatal(err)
	}
	swapApproveTerminal(t, true, "approve "+live.Short()+"\n")
	var buf bytes.Buffer
	err = runAppTo([]string{"approve", "--app-id", appID, "--owner", "acme-workspace",
		"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, buf.String())
	}
	env := decodeEnvelope(t, &buf)
	if env.State != "approved" || env.Admission != "passed" || env.AdmissionDigest == "" {
		t.Fatalf("envelope = %+v", env)
	}
}

// TestM12ReviewFlagsAdmission pins in-card flagging: review renders
// (exit OK) with invalid declarations flagged in the card — text and
// JSON alike — instead of refusing.
func TestM12ReviewFlagsAdmission(t *testing.T) {
	root := h1Workspace(t, "m12flag", map[string]string{
		"main.go": "package main\n\nimport _ \"github.com/PithomLabs/miniapp-studio/store\"\n\nfunc main() {}\n",
	})
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", "m12flag", "--owner", "acme-workspace",
		"--dir", root}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "Admission: rejected") || !strings.Contains(buf.String(), "imports/denied") {
		t.Fatalf("card lacks admission flagging:\n%s", buf.String())
	}
	var buf2 bytes.Buffer
	err = runAppTo([]string{"review", "--app-id", "m12flag", "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf2)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v", err)
	}
	env := decodeEnvelope(t, &buf2)
	if env.Admission != "rejected" || len(env.AdmissionFindings) == 0 {
		t.Fatalf("envelope = %+v", env)
	}
}

// TestM12EnvelopeParity pins that validate, review, and approve ALL
// carry admission (+ digests on the Go path).
func TestM12EnvelopeParity(t *testing.T) {
	appID := "m12parity"
	root := h1Workspace(t, appID, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	dir := filepath.Join(root, appID)
	venv := h1Validate(t, root, appID)
	if venv.Admission != "passed" || venv.AdmissionDigest == "" || venv.TestDigest == "" {
		t.Fatalf("validate envelope = %+v", venv)
	}
	var rbuf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", appID, "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &rbuf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v", err)
	}
	renv := decodeEnvelope(t, &rbuf)
	if renv.Admission != "passed" || renv.AdmissionDigest != venv.AdmissionDigest || renv.TestDigest != venv.TestDigest {
		t.Fatalf("review envelope = %+v", renv)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "miniappspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	admitted, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := admitted.Spec()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := deploy.Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := admit.ReadValidation(dir)
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBindingGo(parsed, "sprite", "deploy", bundle.Digest, rec.BuildDigest, rec.TestDigest)
	if err != nil {
		t.Fatal(err)
	}
	swapApproveTerminal(t, true, "approve "+live.Short()+"\n")
	var abuf bytes.Buffer
	err = runAppTo([]string{"approve", "--app-id", appID, "--owner", "acme-workspace",
		"--operation", "deploy", "--target", "sprite", "--dir", root, "--format", "json"}, &abuf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, out = %s", err, abuf.String())
	}
	aenv := decodeEnvelope(t, &abuf)
	if aenv.Admission != "passed" || aenv.AdmissionDigest != venv.AdmissionDigest || aenv.TestDigest != venv.TestDigest {
		t.Fatalf("approve envelope = %+v", aenv)
	}
}

// TestH1ValidateManifestStrict pins M11 at the CLI: trailing data
// and identity mismatch refuse validate.
func TestH1ValidateManifestStrict(t *testing.T) {
	t.Run("trailing-data", func(t *testing.T) {
		root := h1Workspace(t, "m11trail", map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
		raw, err := os.ReadFile(filepath.Join(root, "m11trail", "miniapp.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "m11trail", "miniapp.json"),
			append(raw, []byte(`{"id":"x","owner":"y"}`)...), 0o600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		err = runAppTo([]string{"validate", "--app-id", "m11trail", "--owner", "acme-workspace",
			"--dir", root, "--format", "json"}, &buf)
		if exitCodeOf(err) == AppExitOK || !strings.Contains(buf.String(), "trailing data") {
			t.Fatalf("exit = %v, out = %s", err, buf.String())
		}
	})
	t.Run("identity", func(t *testing.T) {
		root := h1Workspace(t, "m11ident", map[string]string{
			"miniapp.json": `{"id":"someone-else","owner":"acme-workspace","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","files":["*.go"]}]}`,
			"main.go":      "package main\n\nfunc main() {}\n",
		})
		var buf bytes.Buffer
		err := runAppTo([]string{"validate", "--app-id", "m11ident", "--owner", "acme-workspace",
			"--dir", root, "--format", "json"}, &buf)
		if exitCodeOf(err) == AppExitOK || !strings.Contains(buf.String(), "manifest/identity") {
			t.Fatalf("exit = %v, out = %s", err, buf.String())
		}
	})
	t.Run("read-error", func(t *testing.T) {
		root := setupWorkspace(t, "m11read")
		dir := filepath.Join(root, "m11read")
		if err := os.Mkdir(filepath.Join(dir, "miniapp.json"), 0o755); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		err := runAppTo([]string{"validate", "--app-id", "m11read", "--owner", "acme-workspace",
			"--dir", root, "--format", "json"}, &buf)
		if exitCodeOf(err) == AppExitOK || !strings.Contains(buf.String(), "miniapp.json") {
			t.Fatalf("exit = %v, out = %s", err, buf.String())
		}
		if strings.Contains(buf.String(), "no_manifest") {
			t.Fatalf("read error mistaken for absent manifest: %s", buf.String())
		}
	})
}

// TestH1ReviewStaleRefuses pins review-time staleness: a recorded
// snapshot followed by drift refuses review instead of rendering a
// stale clean card; undrifted review renders.
func TestH1ReviewStaleRefuses(t *testing.T) {
	appID := "h1rev"
	root := h1Workspace(t, appID, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	dir := filepath.Join(root, appID)
	h1Validate(t, root, appID)
	var buf bytes.Buffer
	err := runAppTo([]string{"review", "--app-id", appID, "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("fresh review exit = %v, out = %s", err, buf.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { println(1) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf2 bytes.Buffer
	err = runAppTo([]string{"review", "--app-id", appID, "--owner", "acme-workspace",
		"--dir", root, "--format", "json"}, &buf2)
	if exitCodeOf(err) == AppExitOK || !strings.Contains(buf2.String(), "changed since validate") {
		t.Fatalf("stale review exit = %v, out = %s", err, buf2.String())
	}
}
