package admit

import (
	"github.com/PithomLabs/miniapp-studio/dbenv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// configFixture writes one Miniapp source file to a temp dir for
// the rule unit tests (checkConfig takes explicit file lists).
func configFixture(t *testing.T, src string) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, []string{"main.go"}
}

func configRules(fs []Finding, rule string) []Finding {
	var out []Finding
	for _, f := range fs {
		if f.Rule == rule {
			out = append(out, f)
		}
	}
	return out
}

// TestConfigNoDotenv pins rule config/no-dotenv both directions:
// dotenv imports, tooling-only parse calls (any qualifier), and
// os reads of .env paths fail; process-env reads pass; and
// admit:allow escapes.
func TestConfigNoDotenv(t *testing.T) {
	cases := map[string]struct {
		src  string
		want int
	}{
		"dotenv-import": {
			"package main\n\nimport _ \"github.com/joho/godotenv\"\n\nvar _ = 1\n",
			1,
		},
		"dotenv-import-aliased": {
			"package main\n\nimport dotenv \"example.test/x/dotenv\"\n\nvar _ = dotenv.X\n",
			1,
		},
		"parse-call": {
			"package main\n\nimport \"github.com/PithomLabs/miniapp-studio/secrets\"\n\nvar _, _ = secrets.ParseDotEnv(nil, nil)\n",
			1,
		},
		"load-file-call": {
			"package main\n\nimport s \"github.com/PithomLabs/miniapp-studio/secrets\"\n\nvar _, _ = s.LoadDotEnvFile(\"dev.env\", nil)\n",
			1,
		},
		"readfile-env": {
			"package main\n\nimport \"os\"\n\nvar _, _ = os.ReadFile(\"./dev.env\")\n",
			1,
		},
		"open-env": {
			"package main\n\nimport \"os\"\n\nvar _, _ = os.Open(\".env\")\n",
			1,
		},
		"readfile-other": {
			"package main\n\nimport \"os\"\n\nvar _, _ = os.ReadFile(\"schema.sql\")\n",
			0,
		},
		"process-env": {
			"package main\n\nimport \"os\"\n\nvar _, _ = os.LookupEnv(\"APP_PORT\")\n",
			0,
		},
		"escape": {
			"package main\n\nimport \"os\"\n\nvar _, _ = os.ReadFile(\"./dev.env\") // admit:allow test-only fixture read\n",
			0,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := configFixture(t, tc.src)
			if got := configRules(checkConfig(dir, files), "config/no-dotenv"); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d (%v)", len(got), tc.want, got)
			}
		})
	}
}

// TestConfigNoSecretDefault pins rule config/no-secret-default:
// Secret:true with any non-empty Default (literal, const, or
// computed) fails; missing or empty defaults pass.
func TestConfigNoSecretDefault(t *testing.T) {
	cfg := "github.com/PithomLabs/miniapp-studio/t1/config"
	cases := map[string]struct {
		src  string
		want int
	}{
		"secret-default": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _ = cfg.Field{Name: \"DSN\", Secret: true, Default: \"postgres://x\"}\n",
			1,
		},
		"secret-default-aliased": {
			"package main\n\nimport c \"" + cfg + "\"\n\nvar _ = c.Field{Name: \"DSN\", Secret: true, Default: \"x\"}\n",
			1,
		},
		"secret-default-const": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _ = cfg.Field{Name: \"DSN\", Secret: true, Default: defaultDSN}\n",
			1, // unprovable statically — fails closed (fix: remove it)
		},
		"secret-no-default": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _ = cfg.Field{Name: \"DSN\", Secret: true, Required: true}\n",
			0,
		},
		"secret-empty-default": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _ = cfg.Field{Name: \"DSN\", Secret: true, Default: \"\"}\n",
			0, // empty == absent
		},
		"plain-default": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _ = cfg.Field{Name: \"PORT\", Default: \"8080\"}\n",
			0,
		},
		"other-struct": {
			"package main\n\nvar _ = Other{Name: \"DSN\", Secret: true, Default: \"x\"}\n",
			0, // not a config.Field literal
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := configFixture(t, tc.src)
			if got := configRules(checkConfig(dir, files), "config/no-secret-default"); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d (%v)", len(got), tc.want, got)
			}
		})
	}
}

// TestConfigNoLegacyLoad pins rule config/no-legacy-load (R-02
// disposition): t1/config.Load/LoadEnv calls in Miniapp
// production code fail; the strict LoadSpec/LoadEnvSpec path,
// unrelated same-named packages, method calls on other
// receivers, admit:allow escapes, and _test.go files pass.
// Framework internals are covered by TestFrameworkDotenvClean,
// which runs checkConfig (including this rule) over sdk/
// runtime/t1/kernel production files asserting zero findings.
func TestConfigNoLegacyLoad(t *testing.T) {
	cfg := "github.com/PithomLabs/miniapp-studio/t1/config"
	cases := map[string]struct {
		src  string
		want int
	}{
		"legacy-load": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _, _ = cfg.Load(\"APP_\", nil, nil)\n",
			1,
		},
		"legacy-loadenv": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _, _ = cfg.LoadEnv(\"APP_\", nil)\n",
			1,
		},
		"legacy-unaliased": {
			"package main\n\nimport \"" + cfg + "\"\n\nvar _, _ = config.Load(\"APP_\", nil, nil)\n",
			1,
		},
		"legacy-dot-import": {
			"package main\n\nimport . \"" + cfg + "\"\n\nvar _, _ = Load(\"APP_\", nil, nil)\n",
			1,
		},
		"strict-loadspec": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _, _ = cfg.LoadSpec(cfg.Spec{}, nil, nil, cfg.Source{})\n",
			0,
		},
		"strict-loadenvspec": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _, _ = cfg.LoadEnvSpec(cfg.Spec{}, cfg.Source{})\n",
			0,
		},
		"other-package-load": {
			"package main\n\nimport oth \"example.test/config\"\n\nvar _, _ = oth.Load(\"APP_\", nil, nil)\n",
			0, // qualifier does not resolve to t1/config
		},
		"other-qualifier-named-config": {
			"package main\n\nimport \"example.test/config\"\n\nvar _, _ = config.Load(\"APP_\", nil, nil)\n",
			0, // same package NAME, different path: must not fire
		},
		"method-call": {
			"package main\n\nvar _, _ = snap.Load()\n",
			0, // receiver is not the t1/config qualifier
		},
		"escape": {
			"package main\n\nimport cfg \"" + cfg + "\"\n\nvar _, _ = cfg.Load(\"APP_\", nil, nil) // admit:allow compat fixture\n",
			0,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := configFixture(t, tc.src)
			if got := configRules(checkConfig(dir, files), "config/no-legacy-load"); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d (%v)", len(got), tc.want, got)
			}
		})
	}
	// Compatibility tests are always permitted: a _test.go file
	// exercising the legacy loaders produces no finding.
	dir := t.TempDir()
	src := "package main\n\nimport cfg \"" + cfg + "\"\n\nvar _, _ = cfg.Load(\"APP_\", nil, nil)\n"
	if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := configRules(checkConfig(dir, []string{"main_test.go"}), "config/no-legacy-load"); len(got) != 0 {
		t.Fatalf("test-file findings = %d, want 0 (%v)", len(got), got)
	}
}

// TestConfigNoManagedPostgres pins rule
// config/no-managed-postgres (G2-06): managed-host DSN
// literals and FLY_POSTGRES*/MANAGED_POSTGRES* env reads fail;
// Neon-shaped DSNs and ordinary DATABASE_URL reads pass;
// _test.go files are carved out by checkConfig.
func TestConfigNoManagedPostgres(t *testing.T) {
	cases := map[string]struct {
		src  string
		want int
	}{
		"dsn-fly-dev": {
			"package main\n\nvar _ = \"postgres://u:p@db.fly.dev:5432/app\"\n",
			1,
		},
		"dsn-proxy-fly": {
			"package main\n\nvar _ = \"postgresql://u:p@x.proxy.fly.dev/app\"\n",
			1,
		},
		"dsn-internal": {
			"package main\n\nvar _ = \"postgres://u:p@pg.internal/app\"\n",
			1,
		},
		"env-fly-postgres": {
			"package main\n\nimport \"os\"\n\nvar _ = os.Getenv(\"FLY_POSTGRES_URL\")\n",
			1,
		},
		"env-managed-postgres": {
			"package main\n\nimport \"os\"\n\nvar _, _ = os.LookupEnv(\"MANAGED_POSTGRES_DSN\")\n",
			1,
		},
		"dsn-neon-shaped": {
			"package main\n\nvar _ = \"postgres://u:p@ep-abc.aws.neon.tech/app?sslmode=verify-full\"\n",
			0,
		},
		"env-database-url": {
			"package main\n\nimport \"os\"\n\nvar _ = os.Getenv(\"DATABASE_URL\")\n",
			0,
		},
		"escape": {
			"package main\n\nvar _ = \"postgres://u:p@db.fly.dev:5432/app\" // admit:allow fixture documents the rule\n",
			0,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := configFixture(t, tc.src)
			if got := configRules(checkConfig(dir, files), "config/no-managed-postgres"); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d (%v)", len(got), tc.want, got)
			}
		})
	}
}

// TestConfigNoEmbeddedDSN pins rule config/no-embedded-dsn
// (G2-07 Factor IV): postgres DSN literals in Miniapp
// production code fail for ANY host; env-driven config
// reads pass; test files are carved out by checkConfig.
func TestConfigNoEmbeddedDSN(t *testing.T) {
	cases := map[string]struct {
		src  string
		want int
	}{
		"dsn-literal-neon": {
			"package main\n\nvar _ = \"postgres://u:p@ep-abc.aws.neon.tech/db?sslmode=verify-full\"\n",
			1,
		},
		"dsn-literal-local": {
			"package main\n\nvar _ = \"postgres://u:p@localhost:5432/db\"\n",
			1,
		},
		"dsn-literal-postgresql": {
			"package main\n\nvar _ = \"postgresql://u:p@db.example.com/db\"\n",
			1,
		},
		"env-driven": {
			"package main\n\nimport \"os\"\n\nvar _ = os.Getenv(\"DATABASE_URL\")\n",
			0,
		},
		"no-dsn-mention": {
			"package main\n\nvar _ = \"postgres is a database\"\n",
			0,
		},
		"escape": {
			"package main\n\nvar _ = \"postgres://u:p@ep-abc.aws.neon.tech/db\" // admit:allow fixture documents the rule\n",
			0,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir, files := configFixture(t, tc.src)
			if got := configRules(checkConfig(dir, files), "config/no-embedded-dsn"); len(got) != tc.want {
				t.Fatalf("findings = %d, want %d (%v)", len(got), tc.want, got)
			}
		})
	}
}

// TestFrameworkDotenvClean proves the Factor III item-5 base with
// the admission rule itself: no dotenv loading in framework
// modules (sdk/runtime/t1/kernel). Tooling-side dotenv use
// (secrets/, cmd/) is the approved boundary and out of scope.
func TestFrameworkDotenvClean(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	root := filepath.Dir(filepath.Dir(file))
	for _, dir := range []string{"sdk", "runtime", "t1", "kernel"} {
		full := filepath.Join(root, dir)
		files, err := goFiles(full)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if len(files) == 0 {
			t.Fatalf("%s: no go files (scan misconfigured)", dir)
		}
		var prod []string
		for _, f := range files {
			if !strings.HasSuffix(f, "_test.go") {
				prod = append(prod, f)
			}
		}
		if findings := checkConfig(full, prod); len(findings) != 0 {
			t.Fatalf("%s: dotenv findings: %v", dir, findings)
		}
	}
}

// TestConfigNoManagedPostgresParity pins the admit-local
// managed-host mirror against the canonical dbenv definition
// (admit must not import dbenv in production code — policy
// TestNoProdDbenvImport confinement; tests may).
func TestConfigNoManagedPostgresParity(t *testing.T) {
	hosts := []string{
		"db.fly.dev", "x.proxy.fly.dev", "fly.dev", "app.fly.io", "fly.io",
		"pg.internal", "host.local", "db.svc.cluster.local",
		"ep-abc.aws.neon.tech", "ep-test-0001.invalid", "db.example.com", "localhost",
	}
	for _, h := range hosts {
		if got, want := isManagedPostgresHost(h), dbenv.IsManagedPostgresHost(h); got != want {
			t.Errorf("host %q: admit mirror = %v, dbenv canonical = %v (drift)", h, got, want)
		}
	}
}
