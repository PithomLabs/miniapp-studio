// v2.2 thin CLI: setup/status/doctor. Guidance + existing-logic reuse
// only — never a parallel workflow. Setup prints the MCP client
// config (never writes agent config); status is a DB-free one-screen
// overview; doctor runs dev diagnostics plus v2.2 surface checks.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
)

// toolkitFlag extracts --toolkit DIR / --toolkit=DIR without a
// FlagSet (dev doctor owns flag parsing for the default path).
// A bare trailing --toolkit yields ("", true); the missing dir
// then fails cleanly inside the check.
func toolkitFlag(args []string) (string, bool) {
	for i, a := range args {
		if a == "--toolkit" {
			if i+1 >= len(args) {
				return "", true
			}
			return args[i+1], true
		}
		if v, ok := strings.CutPrefix(a, "--toolkit="); ok {
			return v, true
		}
	}
	return "", false
}

// mcpConfigSnippet is the exact JSON an agent owner pastes into
// their MCP client config (stdio). Paths resolve at print time;
// nothing is written anywhere by this command.
type mcpConfigSnippet struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
	Note    string            `json:"note"`
}

func runVisionSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print machine-readable setup report")
	install := fs.String("install", "", "install the versioned local toolkit under DIR (self-verifying; skips prereq checks)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *install != "" {
		root, err := installToolkit(*install)
		if err != nil {
			return err
		}
		fmt.Printf("toolkit installed: %s\nverify: studio doctor --toolkit %s\n", root, root)
		return nil
	}
	type check struct {
		name   string
		ok     bool
		detail string
	}
	checks := []check{}
	// Hard prerequisites.
	for _, tool := range []string{"go", "docker", "task"} {
		_, err := exec.LookPath(tool)
		checks = append(checks, check{name: tool, ok: err == nil, detail: map[bool]string{true: "present", false: "missing (required)"}[err == nil]})
	}
	// Soft prerequisites (noted, never fatal here).
	for _, tool := range []string{"fly", "gh"} {
		_, err := exec.LookPath(tool)
		checks = append(checks, check{name: tool, ok: true, detail: map[bool]string{true: "present", false: "absent (needed only for Fly/GitHub legs)"}[err == nil]})
	}
	home, _ := os.UserHomeDir()
	meta := filepath.Join(home, ".config", "miniapp-studio", "dev-neon.json")
	dsn := filepath.Join(home, ".config", "miniapp-studio", "dev.dsn")
	_, metaErr := os.Stat(meta)
	_, dsnErr := os.Stat(dsn)
	checks = append(checks, check{name: "dev-binding", ok: metaErr == nil && dsnErr == nil,
		detail: map[bool]string{true: "bound", false: "missing (run task dev:bind)"}[metaErr == nil && dsnErr == nil]})
	latest, lerr := store.LatestVersion()
	checks = append(checks, check{name: "migration-chain", ok: lerr == nil, detail: fmt.Sprintf("latest=%d", latest)})
	exe, _ := os.Executable()
	snip := mcpConfigSnippet{
		Command: exe,
		Args:    []string{"mcp", "serve", "--dev", "--metadata-file", meta, "--dsn-file", dsn},
		Note:    "paste into your agent's MCP client config; Studio never writes it for you",
	}
	if *asJSON {
		out, _ := json.MarshalIndent(map[string]any{"checks": checks, "mcp_config": snip, "contract": mcp.FrameworkContractVersion}, "", "  ")
		fmt.Println(string(out))
	} else {
		fmt.Println("studio setup — v2.2 prerequisites + MCP config (prints only, changes nothing)")
		for _, c := range checks {
			mark := "ok"
			if !c.ok {
				mark = "MISSING"
			}
			fmt.Printf("  [%s] %s: %s\n", mark, c.name, c.detail)
		}
		fmt.Printf("  contract: %s\n", mcp.FrameworkContractVersion)
		raw, _ := json.MarshalIndent(snip, "", "  ")
		fmt.Printf("mcp_config (paste into agent config):\n%s\n", raw)
		fmt.Println("next: task dev:bind (if unbound) → task dev:serve-init → task vision:sos:bootstrap (scratch SOS) → point agent at the config above")
	}
	for _, c := range checks {
		if !c.ok && (c.name == "go" || c.name == "docker" || c.name == "task" || c.name == "dev-binding") {
			return fmt.Errorf("studio setup: %s %s", c.name, c.detail)
		}
	}
	return nil
}

func runVisionStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	latest, lerr := store.LatestVersion()
	skills := 0
	if entries, err := os.ReadDir("skills/catalog"); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				skills++
			}
		}
	}
	home, _ := os.UserHomeDir()
	_, metaErr := os.Stat(filepath.Join(home, ".config", "miniapp-studio", "dev-neon.json"))
	fmt.Println("studio status (DB-free overview; use doctor for live diagnostics)")
	fmt.Printf("  contract: %s\n", mcp.FrameworkContractVersion)
	if lerr == nil {
		fmt.Printf("  migrations: chain latest=%d\n", latest)
	} else {
		fmt.Printf("  migrations: unknown (%v)\n", lerr)
	}
	fmt.Printf("  skills catalog: %d entries\n", skills)
	fmt.Printf("  dev binding: %s\n", map[bool]string{true: "present", false: "absent (task dev:bind)"}[metaErr == nil])
	fmt.Printf("  mcp serve: available (studio mcp serve --dev ...)\n")
	return nil
}

func runVisionDoctor(args []string) error {
	if dir, ok := toolkitFlag(args); ok {
		if err := doctorToolkitCheck(dir); err != nil {
			return err
		}
		fmt.Println("doctor: toolkit bundle verified")
		return nil
	}
	// Deep diagnostics live in dev doctor; v2.2 adds surface checks.
	if err := runDevDoctor(args); err != nil {
		return err
	}
	fmt.Println("doctor: v2.2 surface checks")
	if mcp.FrameworkContractVersion == "" {
		return fmt.Errorf("doctor: framework contract version empty")
	}
	fmt.Printf("  contract: %s present\n", mcp.FrameworkContractVersion)
	if _, err := os.Stat("skills/catalog"); err != nil {
		return fmt.Errorf("doctor: skills catalog missing: %v", err)
	}
	fmt.Println("  skills catalog: present")
	fmt.Println("doctor: all checks pass")
	return nil
}
