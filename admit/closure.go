// H1 build-closure digests (RU-A1): the COMPLETE buildable snapshot
// bound into approval. Every input capable of changing the resulting
// executable is hashed — manifest, go.mod/go.sum, effective build
// configuration, and every source/asset file in the `go list`
// closure for the target platform — or the computation fails closed.
// Test-only inputs form a SEPARATE closure: test-source changes
// invalidate crash-test evidence (RU-A5's gate), never silently ride
// on a build approval.
package admit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
)

// ClosureFormat pins the digest encoding. Any format change bumps it
// so old digests never compare equal to new ones.
const ClosureFormat = "admit-closure/v1"

// BuildConfig is the effective build configuration bound into the
// digest. Values are the EFFECTIVE settings (probed via `go env`),
// not ambient wishes: what the toolchain actually used.
type BuildConfig struct {
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	CGOEnabled   string `json:"cgoEnabled"`
	GOAMD64      string `json:"goamd64"`
	GOARM        string `json:"goarm"`
	Tags         string `json:"tags"`
	GOFLAGS      string `json:"goflags"`
	Toolchain    string `json:"toolchain"`
	CgoToolchain string `json:"cgoToolchain"`
}

// ClosureFile is one hashed input: logical path + sha256 hex of its
// bytes. Main-module files use workspace-relative paths; external
// dependency files use "external:<importpath>@<version>/<rel>" so
// the two can never collide.
type ClosureFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Closure is one computed snapshot: build inputs, test inputs, and
// both digests.
type Closure struct {
	Format      string        `json:"format"`
	ManifestSHA string        `json:"manifestSha"`
	GoModSHA    string        `json:"goModSha"`
	GoSumSHA    string        `json:"goSumSha,omitempty"`
	Config      BuildConfig   `json:"config"`
	Files       []ClosureFile `json:"files"`
	TestFiles   []ClosureFile `json:"testFiles"`
	BuildDigest string        `json:"buildDigest"`
	TestDigest  string        `json:"testDigest"`
}

// HasGoFiles reports whether dir contains any .go source (the H1
// no-manifest tripwire: Go code without a manifest never validates
// silently).
func HasGoFiles(dir string) bool {
	ok, err := HasGoFilesErr(dir)
	return err == nil && ok
}

// HasGoFilesErr reports whether dir contains any .go source and
// PROPAGATES walk errors: an unreadable directory must never be
// indistinguishable from an empty one (a masked error would silently
// skip an execution plane). New callers use this form; HasGoFiles
// remains the deprecated error-masking compatibility form.
func HasGoFilesErr(dir string) (bool, error) {
	files, err := goFiles(dir)
	if err != nil {
		return false, err
	}
	return len(files) > 0, nil
}

// Digest computes the build + test closures for srcDir with the given
// build tags (v0 CLI passes "" — untagged builds; the value is
// recorded either way so a tag flip invalidates). Failures — missing
// module, rejected multi-module configuration, toolchain error,
// unreadable input — are errors (fail closed), never partial digests.
func Digest(srcDir, tags string) (*Closure, error) {
	abs, err := filepath.Abs(srcDir)
	if err != nil {
		return nil, fmt.Errorf("admit: digest: %w", err)
	}
	manifestBytes, err := os.ReadFile(filepath.Join(abs, "miniapp.json"))
	if err != nil {
		return nil, fmt.Errorf("admit: digest: manifest: %w", err)
	}
	gomodBytes, err := os.ReadFile(filepath.Join(abs, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("admit: digest: %w", err)
	}
	if err := rejectOutsideReplaces(abs, gomodBytes); err != nil {
		return nil, err
	}
	if err := rejectWorkspaceMode(abs); err != nil {
		return nil, err
	}
	gosumBytes, _ := os.ReadFile(filepath.Join(abs, "go.sum"))
	cfg, err := probeConfig(abs, tags)
	if err != nil {
		return nil, err
	}
	pkgs, err := listClosure(abs, tags, cfg.GOFLAGS)
	if err != nil {
		return nil, err
	}
	c := &Closure{
		Format:      ClosureFormat,
		ManifestSHA: hexOf(manifestBytes),
		GoModSHA:    hexOf(gomodBytes),
		Config:      cfg,
	}
	if gosumBytes != nil {
		c.GoSumSHA = hexOf(gosumBytes)
	}
	sawCgo := false
	for _, p := range pkgs {
		if p.Goroot {
			continue // stdlib pinned by the toolchain identity
		}
		if strings.Contains(p.ImportPath, "[") || strings.HasSuffix(p.ImportPath, ".test") {
			// Synthetic -test variants (recompiled p [p.test],
			// external p_test [p.test], generated p.test
			// testmain): listing artifacts, not build inputs.
			// Genuine test inputs arrive via the Test*/XTest*
			// lists of the real packages below.
			continue
		}
		buildLists := [][]string{p.GoFiles, p.CgoFiles, p.CFiles, p.CXXFiles,
			p.MFiles, p.HFiles, p.FFiles, p.SFiles, p.SwigFiles,
			p.SwigCXXFiles, p.SysoFiles, p.EmbedFiles}
		for _, list := range buildLists {
			for _, f := range list {
				entry, err := hashPackageFile(abs, p, f)
				if err != nil {
					return nil, err
				}
				c.Files = append(c.Files, entry)
			}
		}
		if len(p.CgoFiles)+len(p.CFiles)+len(p.CXXFiles) > 0 {
			sawCgo = true
		}
		testLists := [][]string{p.TestGoFiles, p.XTestGoFiles, p.TestEmbedFiles, p.XTestEmbedFiles}
		for _, list := range testLists {
			for _, f := range list {
				// Test closure covers the MAIN module only: `go
				// test ./...` runs workspace tests, never
				// dependency tests, so dep test files must not
				// invalidate crash evidence spuriously.
				if !isUnder(abs, pkgFileDisk(p, f)) {
					continue
				}
				entry, err := hashPackageFile(abs, p, f)
				if err != nil {
					return nil, err
				}
				c.TestFiles = append(c.TestFiles, entry)
			}
		}
		// IgnoredGoFiles explicitly excluded: non-build inputs.
	}
	// The C toolchain identity binds iff C sources participate in
	// the build; otherwise the marker records its irrelevance (no
	// compiler probe needed for pure-Go closures).
	if sawCgo {
		tool, err := probeCgoToolchain(abs)
		if err != nil {
			return nil, err
		}
		c.Config.CgoToolchain = tool
	} else {
		c.Config.CgoToolchain = "cgo-unused"
	}
	sort.Slice(c.Files, func(i, j int) bool { return c.Files[i].Path < c.Files[j].Path })
	sort.Slice(c.TestFiles, func(i, j int) bool { return c.TestFiles[i].Path < c.TestFiles[j].Path })
	c.BuildDigest = buildDigestOf(c)
	c.TestDigest = testDigestOf(c)
	return c, nil
}

// rejectOutsideReplaces refuses local replace directives pointing
// outside the workspace: an absolute outside path (or a relative one
// escaping it) would smuggle unhashed inputs into the build.
func rejectOutsideReplaces(abs string, gomodBytes []byte) error {
	f, err := modfile.Parse("go.mod", gomodBytes, nil)
	if err != nil {
		return fmt.Errorf("admit: digest: go.mod: %w", err)
	}
	for _, r := range f.Replace {
		if r.New.Version != "" {
			continue // version-pinned module replace: fine
		}
		target := r.New.Path
		if !filepath.IsAbs(target) {
			target = filepath.Join(abs, target)
		}
		rel, err := filepath.Rel(abs, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("admit: digest: replace %s points outside the workspace (single-module snapshot required)", r.Old.Path)
		}
	}
	return nil
}

// rejectWorkspaceMode refuses multi-module configurations the digest
// cannot honestly bind: a go.work file in the workspace, or
// -modfile/-overlay in the effective GOFLAGS. Owner requirement 1
// permits bind-or-reject; v0 rejects (explicit finding, never
// silent).
func rejectWorkspaceMode(abs string) error {
	for _, name := range []string{"go.work", "go.work.sum"} {
		if _, err := os.Lstat(filepath.Join(abs, name)); err == nil {
			return fmt.Errorf("admit: digest: %s present (workspace mode not admittable; submit a single-module snapshot)", name)
		}
	}
	if bad := explicitModfile(os.Getenv("GOFLAGS")); bad != "" {
		return fmt.Errorf("admit: digest: GOFLAGS carries %s (explicit module/overlay files not admittable)", bad)
	}
	return nil
}

// explicitModfile reports the -modfile/-overlay flag in a GOFLAGS
// value (both -flag=x and -flag x spellings), or "" when absent.
func explicitModfile(goflags string) string {
	for _, tok := range strings.Fields(goflags) {
		bare := tok
		if j := strings.IndexByte(tok, '='); j >= 0 {
			bare = tok[:j]
		}
		if bare == "-modfile" || bare == "-overlay" {
			return bare
		}
	}
	return ""
}

// probeConfig records the effective build configuration. GOFLAGS is
// the effective value (env + go env file); -modfile/-overlay in it
// is rejected here too (defense in depth behind rejectWorkspaceMode).
func probeConfig(abs, tags string) (BuildConfig, error) {
	keys := []string{"GOOS", "GOARCH", "CGO_ENABLED", "GOAMD64", "GOARM", "GOFLAGS", "CC", "CXX"}
	cmd := exec.Command("go", append([]string{"env"}, keys...)...)
	cmd.Dir = abs
	cmd.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return BuildConfig{}, fmt.Errorf("admit: digest: go env: %v %s", err, strings.TrimSpace(stderr.String()))
	}
	lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
	if len(lines) != len(keys) {
		return BuildConfig{}, fmt.Errorf("admit: digest: go env returned %d lines, want %d", len(lines), len(keys))
	}
	vals := map[string]string{}
	for i, k := range keys {
		vals[k] = lines[i]
	}
	if bad := explicitModfile(vals["GOFLAGS"]); bad != "" {
		return BuildConfig{}, fmt.Errorf("admit: digest: effective GOFLAGS carries %s (not admittable)", bad)
	}
	ver := exec.Command("go", "version")
	ver.Dir = abs
	ver.Env = os.Environ()
	raw, err := ver.Output()
	if err != nil {
		return BuildConfig{}, fmt.Errorf("admit: digest: go version: %w", err)
	}
	return BuildConfig{
		GOOS:       vals["GOOS"],
		GOARCH:     vals["GOARCH"],
		CGOEnabled: vals["CGO_ENABLED"],
		GOAMD64:    vals["GOAMD64"],
		GOARM:      vals["GOARM"],
		Tags:       tags,
		GOFLAGS:    vals["GOFLAGS"],
		Toolchain:  strings.TrimSpace(string(raw)),
	}, nil
}

// probeCgoToolchain binds the C compiler identity used for C sources:
// CC/CXX settings plus the compiler's --version line.
func probeCgoToolchain(abs string) (string, error) {
	cmd := exec.Command("go", "env", "CC", "CXX")
	cmd.Dir = abs
	cmd.Env = os.Environ()
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("admit: digest: cgo toolchain: %w", err)
	}
	lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return "", fmt.Errorf("admit: digest: cgo sources present but no C compiler configured")
	}
	cc := strings.Fields(lines[0])[0]
	ver := exec.Command(cc, "--version")
	ver.Dir = abs
	raw, err := ver.Output()
	if err != nil {
		return "", fmt.Errorf("admit: digest: cgo compiler %q --version: %w", cc, err)
	}
	first := strings.TrimSpace(strings.SplitN(string(raw), "\n", 2)[0])
	return "CC=" + lines[0] + " CXX=" + strings.Join(lines[1:], " ") + " version=" + first, nil
}

// listPackage is the `go list -json` subset the closure consumes.
type listPackage struct {
	Dir        string
	ImportPath string
	Module     *listModule
	// Goroot marks standard-library packages (the -json key is
	// "Goroot", not "Std" — there is no Std key on the wire).
	Goroot          bool
	GoFiles         []string
	CgoFiles        []string
	CFiles          []string
	CXXFiles        []string
	MFiles          []string
	HFiles          []string
	FFiles          []string
	SFiles          []string
	SwigFiles       []string
	SwigCXXFiles    []string
	SysoFiles       []string
	EmbedFiles      []string
	TestGoFiles     []string
	XTestGoFiles    []string
	TestEmbedFiles  []string
	XTestEmbedFiles []string
	IgnoredGoFiles  []string
	Error           *listError
}

type listModule struct {
	Path    string
	Version string
	Sum     string
	Main    bool
	// Dir is the resolved module directory. Replace is non-nil when the
	// module is resolved through a replace (local path or another module
	// identity); its Dir is the actual on-disk provenance.
	Dir     string
	Replace *listModule
}

type listError struct {
	Err string
}

// listClosure runs the full dependency closure listing for the target
// platform. Any package error fails the whole computation: partial
// closures never digest.
func listClosure(abs, tags, goflags string) ([]listPackage, error) {
	args := []string{"list", "-deps", "-test", "-e", "-json"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	args = append(args, "./...")
	cmd := exec.Command("go", args...)
	cmd.Dir = abs
	cmd.Env = append(os.Environ(), "GOFLAGS="+goflags)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// Exit status is advisory under -e: package Error fields decide.
	_ = cmd.Run()
	dec := json.NewDecoder(&stdout)
	var out []listPackage
	for dec.More() {
		var p listPackage
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("admit: digest: go list decode: %w (stderr: %s)", err, strings.TrimSpace(stderr.String()))
		}
		if p.Error != nil {
			return nil, fmt.Errorf("admit: digest: package %s: %s", p.ImportPath, p.Error.Err)
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("admit: digest: go list returned no packages (stderr: %s)", strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// pkgFileDisk resolves one listed file to its on-disk path.
func pkgFileDisk(p listPackage, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(p.Dir, name)
}

// isUnder reports whether diskPath sits inside the workspace root.
func isUnder(abs, diskPath string) bool {
	rel, err := filepath.Rel(abs, diskPath)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// hashPackageFile hashes one closure file, resolving its logical
// path. Unreadable inputs (including symlink loops, which surface as
// read errors) fail closed.
func hashPackageFile(abs string, p listPackage, name string) (ClosureFile, error) {
	var logical string
	diskPath := pkgFileDisk(p, name)
	raw, err := os.ReadFile(diskPath)
	if err != nil {
		return ClosureFile{}, fmt.Errorf("admit: digest: read %s: %w", diskPath, err)
	}
	if rel, err := filepath.Rel(abs, diskPath); err == nil && isUnder(abs, diskPath) {
		logical = filepath.ToSlash(rel)
	} else {
		ver := ""
		if p.Module != nil {
			ver = p.Module.Version
		}
		rel2, err := filepath.Rel(p.Dir, diskPath)
		if err != nil {
			rel2 = filepath.Base(diskPath)
		}
		logical = "external:" + p.ImportPath + "@" + ver + "/" + filepath.ToSlash(rel2)
	}
	return ClosureFile{Path: logical, SHA256: hexOf(raw)}, nil
}

func hexOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// buildDigestOf pins the canonical build-digest encoding
// (ClosureFormat). Field order and framing are fixed: any input
// change alters the digest, and equal digests mean equal inputs.
func buildDigestOf(c *Closure) string {
	var b strings.Builder
	b.WriteString(ClosureFormat + "\n")
	b.WriteString("manifest:" + c.ManifestSHA + "\n")
	b.WriteString("go.mod:" + c.GoModSHA + "\n")
	b.WriteString("go.sum:" + c.GoSumSHA + "\n")
	cfg := c.Config
	for _, kv := range [][2]string{
		{"goos", cfg.GOOS}, {"goarch", cfg.GOARCH}, {"cgo", cfg.CGOEnabled},
		{"goamd64", cfg.GOAMD64}, {"goarm", cfg.GOARM}, {"tags", cfg.Tags},
		{"goflags", cfg.GOFLAGS}, {"toolchain", cfg.Toolchain},
		{"cgo-toolchain", cfg.CgoToolchain},
	} {
		b.WriteString("config:" + kv[0] + "=" + kv[1] + "\n")
	}
	b.WriteString("files:\n")
	for _, f := range c.Files {
		b.WriteString(f.Path + "\n" + f.SHA256 + "\n")
	}
	return hexOf([]byte(b.String()))
}

// testDigestOf pins the INDEPENDENT test-closure digest: test-only
// inputs plus the toolchain/config they run under. A test-source
// change alters this digest and nothing else.
func testDigestOf(c *Closure) string {
	var b strings.Builder
	b.WriteString(ClosureFormat + "+test\n")
	cfg := c.Config
	for _, kv := range [][2]string{
		{"goos", cfg.GOOS}, {"goarch", cfg.GOARCH}, {"tags", cfg.Tags},
		{"goflags", cfg.GOFLAGS}, {"toolchain", cfg.Toolchain},
	} {
		b.WriteString("config:" + kv[0] + "=" + kv[1] + "\n")
	}
	b.WriteString("testfiles:\n")
	for _, f := range c.TestFiles {
		b.WriteString(f.Path + "\n" + f.SHA256 + "\n")
	}
	return hexOf([]byte(b.String()))
}

// Validation is the recorded admit-time snapshot: what validate saw
// and approved. Review and approve recompute live and compare;
// any drift refuses (stale admission never authorizes).
type Validation struct {
	Format      string        `json:"format"`
	AppID       string        `json:"appId"`
	ManifestSHA string        `json:"manifestSha"`
	BuildDigest string        `json:"buildDigest"`
	TestDigest  string        `json:"testDigest"`
	Config      BuildConfig   `json:"config"`
	Files       []ClosureFile `json:"files"`
	TestFiles   []ClosureFile `json:"testFiles"`
	At          string        `json:"at"`
}

// validationPath is workspace-local authority state (0600): the plane
// never sees it except inside the shipped admission record.
func validationPath(workspace string) string {
	return filepath.Join(workspace, ".studio", "validation.json")
}

// WriteValidation records the closure validate admitted.
func WriteValidation(workspace, appID string, c *Closure, at string) error {
	dir := filepath.Join(workspace, ".studio")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("admit: validation state dir: %w", err)
	}
	v := Validation{
		Format: ClosureFormat, AppID: appID,
		ManifestSHA: c.ManifestSHA, BuildDigest: c.BuildDigest,
		TestDigest: c.TestDigest, Config: c.Config,
		Files: c.Files, TestFiles: c.TestFiles, At: at,
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("admit: validation encode: %w", err)
	}
	if err := os.WriteFile(validationPath(workspace), append(raw, '\n'), 0o600); err != nil {
		return fmt.Errorf("admit: validation write: %w", err)
	}
	return nil
}

// ValidationExists reports whether a validation record is present
// (review consults it; approve requires it).
func ValidationExists(workspace string) bool {
	_, err := os.Lstat(validationPath(workspace))
	return err == nil
}

// ReadValidation loads the recorded snapshot. A missing record
// means validate never ran (callers refuse with the validate-first
// pointer); any other read error fails closed distinctly (a record
// that cannot be read is never treated as absent).
func ReadValidation(workspace string) (*Validation, error) {
	raw, err := os.ReadFile(validationPath(workspace))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("admit: no validation record (run validate first)")
		}
		return nil, fmt.Errorf("admit: read validation record: %w", err)
	}
	var v Validation
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("admit: corrupt validation record: %w", err)
	}
	if v.Format != ClosureFormat {
		return nil, fmt.Errorf("admit: validation format %q, want %q (re-validate)", v.Format, ClosureFormat)
	}
	return &v, nil
}

// Matches compares a live closure against the recorded snapshot: the
// manifest, build inputs, and effective config must be identical.
// Test-closure drift is reported distinctly — it invalidates
// crash-test evidence (RU-A5's gate), not the build approval itself.
func (v *Validation) Matches(live *Closure) error {
	if live.ManifestSHA != v.ManifestSHA {
		return fmt.Errorf("admit: manifest changed since validate (re-validate before review/approve)")
	}
	if live.BuildDigest != v.BuildDigest {
		return fmt.Errorf("admit: code or build config changed since validate (re-validate before review/approve)")
	}
	return nil
}

// TestMatches compares the live test closure: drift invalidates
// crash-test evidence bound to the recorded digest.
func (v *Validation) TestMatches(live *Closure) error {
	if live.TestDigest != v.TestDigest {
		return fmt.Errorf("admit: test sources changed since validate (crash-test evidence stale)")
	}
	return nil
}

// VerifyExtracted recomputes the closure over an extracted bundle
// directory (plane-side re-verification) and compares it to the
// shipped record. The plane never trusts the workspace: mismatch
// refuses.
func VerifyExtracted(srcDir string, v *Validation) error {
	live, err := Digest(srcDir, v.Config.Tags)
	if err != nil {
		return err
	}
	return v.Matches(live)
}
