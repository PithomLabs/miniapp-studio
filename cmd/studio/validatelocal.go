package main

// Advisory local validation (W3/NSP-03): `studio validate-local`
// runs the admit/ static subset over a Miniapp tree WITHOUT
// touching durable state, the network, or the database.
//
// Semantics (honest by construction):
//   - Exit 0 on every completed evaluation — findings NEVER
//     become failures. Only tooling problems (bad inputs,
//     unreadable files, bundle skew) return errors.
//   - Every verdict line carries an "advisory-" prefix and the
//     rules versions used; nothing here is authoritative.
//   - The toolkit bundle (--toolkit, required) MUST version-
//     match this binary or the run REFUSES (typed skew
//     error). Skew between a local bundle and the server
//     cannot be refused at code_register without a frozen-
//     contract change (no version fields on the wire), so
//     the refusal lives here, where both versions are
//     visible. That contract minor is explicitly deferred
//     (see W3 commit message), not silently dropped.

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

// rxDigest matches caller-attested snapshot digests.
var rxDigest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func runValidateLocal(args []string) error {
	fs := flag.NewFlagSet("validate-local", flag.ContinueOnError)
	toolkit := fs.String("toolkit", "", "installed toolkit bundle dir (required)")
	snapshot := fs.String("snapshot", "", "attested snapshot digest sha256:hex64 (required)")
	class := fs.String("class", "", "claimed execution class A|B|C|D (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) != 1 {
		return fmt.Errorf("usage: studio validate-local --toolkit DIR --snapshot DIGEST --class A|B|C|D <miniapps-tree>")
	}
	out, err := validateLocalRun(*toolkit, *snapshot, *class, rest[0])
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

// runValidateLocal evaluates target and renders the advisory
// report. Nil error means "evaluated" (findings included);
// non-nil means "could not evaluate" (inputs, files, skew).
func validateLocalRun(toolkitDir, snapshot, class, target string) (string, error) {
	if err := verifyToolkit(toolkitDir); err != nil {
		var ve *toolkitVersionError
		if errors.As(err, &ve) {
			return "", fmt.Errorf("validate-local: version skew (%s bundle %s, runner %s) — reinstall the toolkit",
				ve.what, ve.got, ve.want)
		}
		return "", err
	}
	if !rxDigest.MatchString(snapshot) {
		return "", fmt.Errorf("validate-local: snapshot digest %q is not sha256:hex64", snapshot)
	}
	switch class {
	case "A", "B", "C", "D":
	default:
		return "", fmt.Errorf("validate-local: class %q not in A|B|C|D", class)
	}
	manifest, err := os.ReadFile(filepath.Join(target, "miniapp.json"))
	if err != nil {
		return "", fmt.Errorf("validate-local: %s: %w", target, err)
	}
	profile, profileSource, err := admit.ResolveRuntimeProfile(target, nil)
	if err != nil {
		return "", fmt.Errorf("validate-local: %w", err)
	}
	verdict, err := admit.Verify(admit.VerifyRequest{
		SnapshotDigest: snapshot, Class: class,
		ContractVersion: "v3", Manifest: manifest, SrcDir: target,
		RuntimeProfile:       profile,
		RuntimeProfileSource: profileSource,
	})
	if err != nil {
		// The evaluation itself could not run: tooling error.
		return "", fmt.Errorf("validate-local: %w", err)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "validate-local ADVISORY (not authoritative; binding verdict comes from validate.run)\n")
	fmt.Fprintf(&sb, "  snapshot: %s\n  class: %s (claimed)\n  rules: admit %s / contract %s\n",
		snapshot, class, admit.AdmitVersion, mcp.FrameworkContractVersion)
	for _, v := range verdict.Validators {
		fmt.Fprintf(&sb, "  [advisory-%s] %s:\n", v.Verdict, v.Name)
		for _, f := range v.Details {
			fmt.Fprintf(&sb, "    - %s [%s] %s\n", f.File, f.Rule, f.Message)
		}
	}
	return sb.String(), nil
}
