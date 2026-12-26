// Command frameworkgen generates or validates the G3-09 framework
// contract manifest (framework-contract/v0.2.11.json)
// from canonical sources. It gathers only facts the policy package
// must not import (admit/connector constants, role/target matrix,
// git identity); all rendering/validation logic lives in policy.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/connector"
	"github.com/PithomLabs/miniapp-studio/policy"
)

// headSHA is recorded as source_commit: GENERATION provenance, not the
// release identity (the tag + modules.lock identify a release; check mode
// deliberately ignores source_commit because it moves every commit).
func headSHA(root string) (string, error) {
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func inputs(root, release string, frozen bool) (policy.FrameworkManifestInputs, error) {
	sha, err := headSHA(root)
	if err != nil {
		return policy.FrameworkManifestInputs{}, fmt.Errorf("frameworkgen: git HEAD: %w", err)
	}
	var pairs []policy.RoleTargetPair
	for _, role := range []string{admit.Role2a, admit.Role2b, admit.RoleUIEdge} {
		for _, target := range []string{admit.TargetSprite, admit.TargetMachine, admit.TargetLocal} {
			for _, iso := range []bool{false, true} {
				if admit.RoleTargetAllowed(role, target, iso) {
					pairs = append(pairs, policy.RoleTargetPair{Role: role, Target: target, Isolated: iso})
				}
			}
		}
	}
	return policy.FrameworkManifestInputs{
		SourceCommit: sha,
		Release:      release,
		Frozen:       frozen,
		APIVersions: map[string]string{
			"admit":               admit.AdmitVersion,
			"capability_contract": strconv.Itoa(connector.CapabilityContractVersion),
			"contract":            "v3",
			"spec":                "v4",
		},
		RoleTargets: pairs,
	}, nil
}

func main() {
	root := flag.String("root", ".", "repository root")
	write := flag.Bool("write", false, "write the manifest artifact")
	_ = flag.Bool("check", false, "validate the committed manifest (default mode)")
	release := flag.String("release", "v0.2.11", "release family the contract describes")
	out := flag.String("out", filepath.Join("framework-contract", "v0.2.11.json"), "manifest artifact path")
	freeze := flag.Bool("freeze", true, "emit a frozen release-contract (Owner-approved) instead of a candidate")
	flag.Parse()
	abs, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	in, err := inputs(abs, *release, *freeze)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	manifest, err := policy.BuildFrameworkManifest(abs, in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	path := *out
	if !filepath.IsAbs(path) {
		path = filepath.Join(abs, path)
	}
	if *write {
		raw, err := policy.MarshalFrameworkManifest(manifest)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Fprintf(os.Stderr, "wrote %s (kind=%s release=%s)\n", path, manifest.Kind, manifest.Release)
		return
	}
	// Check mode: regenerated candidate must validate, and the
	// committed manifest must equal regeneration except possibly
	// source_commit (provenance moves every commit; content
	// digests must still match the tree). We validate the
	// committed file directly, then compare content digests.
	committed, err := policy.LoadFrameworkManifest(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	errs := policy.ValidateFrameworkManifest(committed, abs)
	// Structural equality with regeneration (source_commit is
	// provenance and legitimately moves; everything else must not).
	a := committed
	b := manifest
	a.SourceCommit, a.Digest = "", ""
	b.SourceCommit, b.Digest = "", ""
	rawA, _ := policy.MarshalFrameworkManifest(a)
	rawB, _ := policy.MarshalFrameworkManifest(b)
	if string(rawA) != string(rawB) {
		errs = append(errs, "committed manifest differs structurally from regeneration (regenerate deliberately: go run ./cmd/frameworkgen -root . -write)")
	}
	for _, e := range errs {
		fmt.Fprintln(os.Stderr, "framework manifest:", e)
	}
	if len(errs) > 0 {
		os.Exit(1)
	}
	fmt.Println("framework:manifest OK (" + manifest.Kind + " " + manifest.Release + " matches canonical sources)")
}
