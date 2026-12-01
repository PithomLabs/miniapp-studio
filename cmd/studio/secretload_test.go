package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

func writeSecretTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "s")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func scrubDSNEnv(t *testing.T) {
	t.Helper()
	t.Setenv("STUDIO_OWNER_DATABASE_URL", "")
	t.Setenv("STUDIO_OWNER_DATABASE_URL_FILE", "")
	t.Setenv("TEST_DATABASE_URL", "")
}

func TestLoadCLISecretRegistered(t *testing.T) {
	reg := secrets.StudioRegistry()
	t.Run("env-only", func(t *testing.T) {
		scrubDSNEnv(t)
		t.Setenv("STUDIO_OWNER_DATABASE_URL", "postgres://env")
		v, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", "")
		if err != nil || v != "postgres://env" {
			t.Errorf("got %q, %v", v, err)
		}
	})
	t.Run("file-variant", func(t *testing.T) {
		scrubDSNEnv(t)
		t.Setenv("STUDIO_OWNER_DATABASE_URL_FILE", writeSecretTemp(t, "postgres://file\n"))
		v, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", "")
		if err != nil || v != "postgres://file" {
			t.Errorf("got %q, %v", v, err)
		}
	})
	t.Run("flag-only", func(t *testing.T) {
		scrubDSNEnv(t)
		v, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", writeSecretTemp(t, "postgres://flag\n"))
		if err != nil || v != "postgres://flag" {
			t.Errorf("got %q, %v", v, err)
		}
	})
	t.Run("flag-plus-env-refused", func(t *testing.T) {
		scrubDSNEnv(t)
		t.Setenv("STUDIO_OWNER_DATABASE_URL", "postgres://env")
		_, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", writeSecretTemp(t, "x"))
		if err == nil || !strings.Contains(err.Error(), "multiple sources") {
			t.Errorf("err = %v, want multiple-sources refusal", err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		scrubDSNEnv(t)
		_, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", "")
		if err == nil || !strings.Contains(err.Error(), "set STUDIO_OWNER_DATABASE_URL or --dsn-file") {
			t.Errorf("err = %v, want usage error", err)
		}
	})
}

func TestLoadCLISecretTripleConflict(t *testing.T) {
	reg := secrets.StudioRegistry()
	scrubDSNEnv(t)
	t.Setenv("STUDIO_OWNER_DATABASE_URL", "postgres://env")
	t.Setenv("STUDIO_OWNER_DATABASE_URL_FILE", "/tmp/dummy-file")
	_, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", writeSecretTemp(t, "x"))
	if err == nil || !strings.Contains(err.Error(), "multiple sources") {
		t.Errorf("flag+env+_FILE err = %v, want multiple-sources refusal", err)
	}
}

func TestLoadCLISecretFlagFilePair(t *testing.T) {
	reg := secrets.StudioRegistry()
	scrubDSNEnv(t)
	t.Setenv("STUDIO_OWNER_DATABASE_URL_FILE", "/tmp/dummy-file")
	_, err := loadCLISecret(reg, "STUDIO_OWNER_DATABASE_URL", "--dsn-file", writeSecretTemp(t, "x"))
	if err == nil || !strings.Contains(err.Error(), "multiple sources") {
		t.Errorf("flag+_FILE err = %v, want multiple-sources refusal", err)
	}
}

func TestLoadCLISecretUnknownName(t *testing.T) {
	reg := secrets.StudioRegistry()
	t.Setenv("EVIL_UNREGISTERED", "s3krit")
	if _, err := loadCLISecret(reg, "EVIL_UNREGISTERED", "--file", ""); err == nil ||
		!strings.Contains(err.Error(), "unknown variable") {
		t.Errorf("unregistered env-only err = %v, want unknown-variable refusal", err)
	}
	if _, err := loadCLISecret(reg, "EVIL_UNREGISTERED", "--file", writeSecretTemp(t, "x")); err == nil ||
		!strings.Contains(err.Error(), "unknown variable") {
		t.Errorf("unregistered with flag err = %v, want unknown-variable refusal", err)
	}
}

func TestLoadCLISecretBootstrap(t *testing.T) {
	reg := secrets.StudioRegistry()
	t.Run("env-only", func(t *testing.T) {
		scrubDSNEnv(t)
		t.Setenv("TEST_DATABASE_URL", "postgres://env")
		v, err := loadCLISecret(reg, "TEST_DATABASE_URL", "--dsn-file", "")
		if err != nil || v != "postgres://env" {
			t.Errorf("got %q, %v", v, err)
		}
	})
	t.Run("flag-plus-env-refused", func(t *testing.T) {
		scrubDSNEnv(t)
		t.Setenv("TEST_DATABASE_URL", "postgres://env")
		_, err := loadCLISecret(reg, "TEST_DATABASE_URL", "--dsn-file", writeSecretTemp(t, "x"))
		if err == nil || !strings.Contains(err.Error(), "multiple sources") {
			t.Errorf("err = %v, want multiple-sources refusal", err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		scrubDSNEnv(t)
		_, err := loadCLISecret(reg, "TEST_DATABASE_URL", "--dsn-file", "")
		if err == nil {
			t.Error("missing DSN accepted")
		}
	})
}
