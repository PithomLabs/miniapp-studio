package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func scrubRegistryEnv(t *testing.T) {
	t.Helper()
	for _, name := range secrets.StudioRegistry().Names() {
		t.Setenv(name, "")
		t.Setenv(name+"_FILE", "")
	}
}

func credRows(t *testing.T, out string) []map[string]string {
	t.Helper()
	var doc struct {
		Rows []map[string]string `json:"rows"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("cred-doctor output is not JSON: %v\n%.300s", err, out)
	}
	return doc.Rows
}

func rowByName(rows []map[string]string, name string) map[string]string {
	for _, r := range rows {
		if r["name"] == name {
			return r
		}
	}
	return nil
}

func TestConfigCredDoctorAllMissing(t *testing.T) {
	scrubRegistryEnv(t)
	var buf bytes.Buffer
	if err := runConfigCredDoctor([]string{"--format", "json"}, &buf); err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	rows := credRows(t, buf.String())
	if len(rows) == 0 {
		t.Fatal("no rows emitted")
	}
	for _, r := range rows {
		if r["name"] == "broker/enrollment" {
			if r["state"] != "skipped" {
				t.Errorf("broker row = %v, want skipped without flags", r)
			}
			continue
		}
		v, _ := secrets.StudioRegistry().Lookup(r["name"])
		want := "missing"
		if v.Default != "" {
			want = "ok" // compiled default resolves with empty env
		}
		if r["state"] != want {
			t.Errorf("row %s = %v, want %s", r["name"], r, want)
		}
	}
}

func TestConfigCredDoctorFileStates(t *testing.T) {
	scrubRegistryEnv(t)
	dir := t.TempDir()
	good := filepath.Join(dir, "good.env")
	if err := os.WriteFile(good, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	loose := filepath.Join(dir, "loose.env")
	if err := os.WriteFile(loose, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUDIO_DATABASE_URL_FILE", good)
	var buf bytes.Buffer
	if err := runConfigCredDoctor([]string{"--format", "json"}, &buf); err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	if r := rowByName(credRows(t, buf.String()), "STUDIO_DATABASE_URL"); r["state"] != "ok" {
		t.Errorf("0600 _FILE row = %v, want ok", r)
	}
	t.Setenv("STUDIO_DATABASE_URL_FILE", loose)
	buf.Reset()
	if err := runConfigCredDoctor([]string{"--format", "json"}, &buf); err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	if r := rowByName(credRows(t, buf.String()), "STUDIO_DATABASE_URL"); r["state"] != "failed" {
		t.Errorf("0644 _FILE row = %v, want failed", r)
	}
}

func TestConfigCredDoctorConflict(t *testing.T) {
	scrubRegistryEnv(t)
	t.Setenv("STUDIO_LISTEN", "127.0.0.1:8080")
	t.Setenv("STUDIO_LISTEN_FILE", "/tmp/x")
	var buf bytes.Buffer
	if err := runConfigCredDoctor([]string{"--format", "json"}, &buf); err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	if r := rowByName(credRows(t, buf.String()), "STUDIO_LISTEN"); r["state"] != "conflict" {
		t.Errorf("multi-source row = %v, want conflict", r)
	}
}

func TestConfigCredDoctorFileTargetStates(t *testing.T) {
	vars := []string{"STUDIO_OPERATORS_FILE", "MINIAPP_KEYS_FILE", "MINIAPP_GRANTS_FILE",
		"STUDIO_SPRITES_TOKEN_FILE", "STUDIO_OPERATOR_TOKEN_FILE"}
	run := func(t *testing.T, setup func(dir string)) map[string]string {
		t.Helper()
		scrubRegistryEnv(t)
		dir := t.TempDir()
		setup(dir)
		var buf bytes.Buffer
		if err := runConfigCredDoctor([]string{"--format", "json"}, &buf); err != nil {
			t.Fatalf("doctor errored: %v", err)
		}
		rows := credRows(t, buf.String())
		out := map[string]string{}
		for _, v := range vars {
			out[v] = rowByName(rows, v)["state"]
		}
		return out
	}
	mk := func(t *testing.T, dir, name, mode string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if mode == "loose" {
			if err := os.Chmod(p, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
	t.Run("0600 targets ok", func(t *testing.T) {
		states := run(t, func(dir string) {
			for _, v := range vars {
				t.Setenv(v, mk(t, dir, v, "strict"))
			}
		})
		for _, v := range vars {
			if states[v] != "ok" {
				t.Errorf("%s state = %q, want ok", v, states[v])
			}
		}
	})
	t.Run("loose targets failed", func(t *testing.T) {
		states := run(t, func(dir string) {
			for _, v := range vars {
				t.Setenv(v, mk(t, dir, v, "loose"))
			}
		})
		for _, v := range vars {
			if states[v] != "failed" {
				t.Errorf("%s state = %q, want failed", v, states[v])
			}
		}
	})
	t.Run("symlink and missing failed", func(t *testing.T) {
		states := run(t, func(dir string) {
			target := mk(t, dir, "target", "strict")
			link := filepath.Join(dir, "link")
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			t.Setenv("STUDIO_OPERATORS_FILE", link)
			t.Setenv("MINIAPP_KEYS_FILE", filepath.Join(dir, "missing.json"))
		})
		if states["STUDIO_OPERATORS_FILE"] != "failed" {
			t.Errorf("symlink state = %q, want failed", states["STUDIO_OPERATORS_FILE"])
		}
		if states["MINIAPP_KEYS_FILE"] != "failed" {
			t.Errorf("missing state = %q, want failed", states["MINIAPP_KEYS_FILE"])
		}
	})
}

func TestConfigCredDoctorBrokerUnknown(t *testing.T) {
	scrubRegistryEnv(t)
	bad := filepath.Join(t.TempDir(), "meta.json")
	if err := os.WriteFile(bad, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err := runConfigCredDoctor([]string{"--format", "json", "--tenant", "t",
		"--provider", "p", "--metadata-file", bad}, &buf)
	if err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	if r := rowByName(credRows(t, buf.String()), "broker/enrollment"); r["state"] != "unknown" {
		t.Errorf("broker row = %v, want unknown on bad metadata", r)
	}
}

func TestConfigCredDoctorNeverPrintsValues(t *testing.T) {
	scrubRegistryEnv(t)
	t.Setenv("OPENROUTER_API_KEY", "SECRET-XYZ-123")
	t.Setenv("STUDIO_DATABASE_URL", "postgres://user:SECRET-PW@h/db")
	var buf bytes.Buffer
	if err := runConfigCredDoctor([]string{"--format", "json"}, &buf); err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	for _, secret := range []string{"SECRET-XYZ-123", "SECRET-PW"} {
		if strings.Contains(buf.String(), secret) {
			t.Errorf("JSON output leaks secret material: %.300s", buf.String())
		}
	}
	buf.Reset()
	if err := runConfigCredDoctor([]string{"--format", "text"}, &buf); err != nil {
		t.Fatalf("doctor errored: %v", err)
	}
	for _, secret := range []string{"SECRET-XYZ-123", "SECRET-PW"} {
		if strings.Contains(buf.String(), secret) {
			t.Errorf("text output leaks secret material: %.300s", buf.String())
		}
	}
}
