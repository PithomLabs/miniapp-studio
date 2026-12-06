package dbenv

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMig(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationFingerprint(t *testing.T) {
	dir := t.TempDir()
	writeMig(t, dir, "000001_a.up.sql", "CREATE TABLE x;")
	writeMig(t, dir, "000001_a.down.sql", "DROP TABLE x;")
	writeMig(t, dir, "notes.txt", "ignored")
	a, err := MigrationFingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := MigrationFingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a != b || len(a) != 64 {
		t.Fatalf("unstable or malformed: %q vs %q", a, b)
	}
	writeMig(t, dir, "000002_b.up.sql", "ALTER TABLE x;")
	c, err := MigrationFingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c == a {
		t.Fatal("added migration did not change the fingerprint")
	}
	writeMig(t, dir, "000001_a.up.sql", "CREATE TABLE y;")
	d, err := MigrationFingerprint(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d == a || d == c {
		t.Fatal("mutated migration did not change the fingerprint")
	}
	if _, err := MigrationFingerprint(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing dir accepted")
	}
	empty := t.TempDir()
	if _, err := MigrationFingerprint(empty); err == nil {
		t.Fatal("empty dir accepted")
	}
}
