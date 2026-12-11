// Command skillsgen regenerates the framework bindings cited by
// skills/catalog skills from the canonical EX registry and
// Capability catalog (G3-02). Default mode checks for drift and
// exits 1 listing drifted files; -write regenerates in place.
// Orchestrated by task skills:gen / task skills:check.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/PithomLabs/miniapp-studio/policy"
)

func main() {
	root := flag.String("root", ".", "repository root")
	write := flag.Bool("write", false, "rewrite drifted skill files")
	flag.Parse()
	changed, err := policy.ApplySkillGeneration(*root, *write)
	if err != nil {
		fmt.Fprintln(os.Stderr, "skillsgen:", err)
		os.Exit(2)
	}
	if len(changed) == 0 {
		fmt.Println("skills: no drift (generated bindings match canonical sources)")
		return
	}
	for _, f := range changed {
		fmt.Println("drift:", f)
	}
	if !*write {
		fmt.Fprintln(os.Stderr, "skills: drift detected — regenerate with task skills:gen")
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "skills: regenerated %d file(s)\n", len(changed))
}
