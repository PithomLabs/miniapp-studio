// Package agentenv is the single environment policy for untrusted agent
// processes: every agent spawn in Studio (gateway supervisor, delegated
// launcher, sandboxed runners) builds its child environment here and
// nowhere else. The rules are structural:
//
//  1. Never inherit: builders take explicit values, never os.Environ().
//  2. Fresh construction: output is exactly base + validated extras.
//  3. Secret names refuse: registry secret names, their _FILE siblings,
//     and credential-shaped segments never appear, by value inspection
//     of names (values are never inspected — names decide).
//  4. Bounded values: extras are size-capped so blobs can't smuggle.
package agentenv

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/PithomLabs/miniapp-studio/secrets"
)

// MaxExtraBytes caps one extras value.
const MaxExtraBytes = 8192

var rxName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// credentialSegments rejects any variable name containing one of these
// underscore-delimited segments (case-insensitive), in addition to the
// registry's exact secret names. Legitimate agent config (PATH, HOME,
// TMPDIR, LANG, proxy endpoint vars) never uses these segments.
var credentialSegments = map[string]bool{
	"KEY": true, "KEYS": true, "TOKEN": true, "TOKENS": true,
	"SECRET": true, "SECRETS": true, "PASSWORD": true, "PASSWD": true,
	"DSN": true, "CREDENTIAL": true, "CREDENTIALS": true,
	"PRIVATE": true, "AUTH": true,
}

// Vars maps variable names to explicit values for one child.
type Vars map[string]string

// Base returns the minimal non-secret foundation every agent child
// needs. Callers supply values from explicit, documented non-secret
// reads (e.g. PATH/HOME copies) — never by inheriting process env.
func Base(path, home, tmpdir string) Vars {
	return Vars{"PATH": path, "HOME": home, "TMPDIR": tmpdir, "LANG": "C.UTF-8"}
}

// BaseFromProcess builds Base from four explicitly named,
// policy-non-secret reads of the current process environment. This is
// the only sanctioned way to reuse ambient values, and only for
// same-identity spawns where the parent's PATH/HOME are already the
// child's. Cross-UID spawns must resolve the target identity's values
// (e.g. agent home) instead of calling this.
func BaseFromProcess() Vars {
	tmp := os.Getenv("TMPDIR")
	if tmp == "" {
		tmp = os.TempDir()
	}
	return Base(os.Getenv("PATH"), os.Getenv("HOME"), tmp)
}

// Build assembles the child environment: base first, then extras in
// KEY=value form. It refuses malformed entries, secret names, and
// oversized values. Output is sorted k=v pairs, deterministic.
func Build(base Vars, extras []string) ([]string, error) {
	out := map[string]string{}
	for k, v := range base {
		if err := checkName(k); err != nil {
			return nil, fmt.Errorf("agentenv: base: %w", err)
		}
		out[k] = v
	}
	for _, e := range extras {
		k, v, ok := strings.Cut(e, "=")
		if !ok {
			return nil, fmt.Errorf("agentenv: extra %q is not KEY=value", trunc(e))
		}
		if err := checkName(k); err != nil {
			return nil, fmt.Errorf("agentenv: extra: %w", err)
		}
		if len(v) > MaxExtraBytes {
			return nil, fmt.Errorf("agentenv: extra %q exceeds %d bytes", k, MaxExtraBytes)
		}
		out[k] = v
	}
	keys := make([]string, 0, len(out))
	for k := range out {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, k := range keys {
		env = append(env, k+"="+out[k])
	}
	return env, nil
}

// checkName validates one variable name against shape and secrecy.
func checkName(k string) error {
	if !rxName.MatchString(k) {
		return fmt.Errorf("invalid name %q", trunc(k))
	}
	upper := strings.ToUpper(k)
	for _, seg := range strings.Split(upper, "_") {
		if credentialSegments[seg] {
			return fmt.Errorf("credential-shaped name %q refused", trunc(k))
		}
	}
	if reg := secrets.StudioRegistry(); reg != nil {
		if v, ok := reg.Lookup(k); ok && v.Sensitivity == secrets.SensitivitySecret {
			return fmt.Errorf("secret name %q refused", trunc(k))
		}
		if strings.HasSuffix(k, "_FILE") {
			if v, ok := reg.Lookup(strings.TrimSuffix(k, "_FILE")); ok && v.Sensitivity == secrets.SensitivitySecret {
				return fmt.Errorf("secret-file name %q refused", trunc(k))
			}
		}
	}
	return nil
}

func trunc(s string) string {
	if len(s) > 64 {
		return s[:64] + "…"
	}
	return s
}
