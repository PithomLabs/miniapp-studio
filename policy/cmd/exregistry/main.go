// Command exregistry renders the EX traceability matrices from the
// canonical registry (policy/exregistry.json) into
// docs/architecture/ex-traceability.md. Run via repository tooling;
// drift is checked by policy tests (TestEXMatricesNoDrift).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/PithomLabs/miniapp-studio/policy"
)

func main() {
	root := flag.String("root", ".", "repository root")
	write := flag.Bool("write", false, "write docs/architecture/ex-traceability.md instead of stdout")
	flag.Parse()
	reg, err := policy.LoadEXRegistry()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	out := policy.RenderEXMatrices(reg)
	if !*write {
		fmt.Print(out)
		return
	}
	path := filepath.Join(*root, "docs", "architecture", "ex-traceability.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Fprintf(os.Stderr, "wrote %s\n", path)
}
