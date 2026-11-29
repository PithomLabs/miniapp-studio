package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// DefaultReferencePath is the conventional reference location. It holds
// names, placeholders, and non-secret defaults only — never values.
func DefaultReferencePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "miniapp-studio", ".env")
}

// runConfigTemplate renders the registry reference file. Output is
// metadata-only (safe to generate agent-side). Existing files refuse
// without --force: never silently overwrite an owner's file.
func runConfigTemplate(args []string, out io.Writer) error {
	var dest string
	var force bool
	fs := flag.NewFlagSet("config template", flag.ContinueOnError)
	fs.StringVar(&dest, "out", "", "destination path (default ~/.config/miniapp-studio/.env)")
	fs.BoolVar(&force, "force", false, "overwrite an existing file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if dest == "" {
		dest = DefaultReferencePath()
		if dest == "" {
			return fmt.Errorf("config template: cannot resolve home directory (pass --out)")
		}
	}
	if _, err := os.Lstat(dest); err == nil && !force {
		return fmt.Errorf("config template: %q exists (refusing to overwrite; pass --force to regenerate)", dest)
	}
	content := secrets.StudioRegistry().RenderReference()
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return fmt.Errorf("config template: create dir: %w", err)
	}
	// 0600 by misuse-resistance, not by classification: the content is
	// value-free, but a mistakenly pasted secret deserves mode cover.
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".env-*")
	if err != nil {
		return fmt.Errorf("config template: temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return fmt.Errorf("config template: write: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("config template: chmod: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config template: close: %w", err)
	}
	if !force {
		if err := os.Link(tmpName, dest); err != nil {
			return fmt.Errorf("config template: %q exists (refusing to overwrite; pass --force to regenerate)", dest)
		}
	} else if err := os.Rename(tmpName, dest); err != nil {
		return fmt.Errorf("config template: install: %w", err)
	}
	fmt.Fprintf(out, "reference written to %s\n", dest)
	return nil
}
