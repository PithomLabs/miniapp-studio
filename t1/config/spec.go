package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// SchemaVersionName is the reserved variable name (suffixed to the
// spec prefix) through which a deployed config declares the schema
// version it was written against. LoadSpec reads it for the
// downgrade check; it MUST NOT be a declared field, and it is
// exempt from unknown-key rejection.
const SchemaVersionName = "SCHEMA_VERSION"

var (
	prefixRe  = regexp.MustCompile(`^[A-Z][A-Z0-9]*_$`)
	nameChars = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	semverRe  = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
)

// validName enforces UPPER_SNAKE with optional __ nesting:
// starts uppercase alnum, single _ separators, __ nesting,
// never leading/trailing _ and never ___ runs.
func validName(n string) bool {
	if !nameChars.MatchString(n) {
		return false
	}
	if strings.HasSuffix(n, "_") {
		return false
	}
	if strings.Contains(n, "___") {
		return false
	}
	return true
}

// CheckFunc is one cross-field invariant over a loaded snapshot.
// Checks run after all values load; their errors join the load
// failure. Checks are code-only (never serialized); Snapshot
// carries them so Reload re-validates the candidate.
type CheckFunc func(Snapshot) error

// Source identifies the load provenance: Env is the profile the
// values belong to (dev, staging, production, ...), Name is the
// launcher/toolchain that projected the process environment.
type Source struct {
	Env  string
	Name string
}

// Validate enforces the Factor III schema rules: version present
// and strict-semver, prefix and names UPPER_SNAKE (names may nest
// with DOUBLE-UNDERSCORE segments), unique names, no declared
// SCHEMA_VERSION, Secret fields carry no defaults, types are
// known and well-formed (enum members, bounds placement,
// compilable formats). All violations join into one error.
func (s Spec) Validate() error {
	var errs []string
	if s.Version == "" {
		errs = append(errs, "version: required (strict semver major.minor.patch)")
	} else if _, err := parseSemver(s.Version); err != nil {
		errs = append(errs, fmt.Sprintf("version: %v", err))
	}
	if !prefixRe.MatchString(s.Prefix) {
		errs = append(errs, fmt.Sprintf("prefix %q: must be UPPER_SNAKE ending in _ (e.g. APP_)", s.Prefix))
	}
	seen := make(map[string]bool, len(s.Fields))
	for i := range s.Fields {
		f := &s.Fields[i]
		if !validName(f.Name) {
			errs = append(errs, fmt.Sprintf("field %q: name must be UPPER_SNAKE with optional __ nesting", f.Name))
		}
		if f.Name == SchemaVersionName {
			errs = append(errs, fmt.Sprintf("field %q: name is reserved for the deployed-config schema declaration", f.Name))
		}
		if seen[f.Name] {
			errs = append(errs, fmt.Sprintf("field %q: duplicate declaration", f.Name))
		}
		seen[f.Name] = true
		if f.Secret && f.Default != "" {
			errs = append(errs, fmt.Sprintf("field %q: Secret fields MUST NOT carry defaults (values arrive via broker/grants, never baked in)", f.Name))
		}
		errs = append(errs, f.validateType()...)
	}
	if len(errs) != 0 {
		return fmt.Errorf("config: invalid spec: %s", strings.Join(errs, "; "))
	}
	return nil
}

// Application roles for role-scoped schema checks (V3 §10:
// role{2a,2b,ui-edge}). The empty role skips the check (legacy /
// role-unaware loads).
const (
	RoleAgent  = "2a"
	RoleCore   = "2b"
	RoleUIEdge = "ui-edge"
)

// CheckRole enforces role-scoped schema rules. Role 2a (agent)
// and UI/Edge are both NON-authoritative: their Specs MUST NOT
// declare DB/authority fields — any Authority-marked field fails
// (R-03: ui-edge previously slipped through, which would have
// handed a presentation boundary authority declarations it must
// never hold). Only RoleCore (2b) may declare Authority fields.
// The empty role skips (legacy/role-unaware loads, documented
// above). Unknown non-empty roles fail closed (typos must not
// silently widen scope). The admit binding that supplies the
// role from the manifest lands with the G4 manifest role field
// (D-01); this check is the framework mechanism it will call —
// no admission role signal is fabricated before then.
func (s Spec) CheckRole(role string) error {
	switch role {
	case "", RoleCore:
		return nil
	case RoleAgent, RoleUIEdge:
		// Non-authoritative roles: enforced below.
	default:
		return fmt.Errorf("config: unknown role %q (want 2a|2b|ui-edge)", role)
	}
	var bad []string
	for i := range s.Fields {
		if s.Fields[i].Authority {
			bad = append(bad, s.Fields[i].Name)
		}
	}
	if len(bad) != 0 {
		return fmt.Errorf("config: role %s must not declare DB/authority fields: %s", role, strings.Join(bad, ", "))
	}
	return nil
}

// semver is a strict major.minor.patch triplet (no prerelease or
// build metadata — config schema versions stay comparable).
type semver struct {
	major, minor, patch int
}

func parseSemver(v string) (semver, error) {
	m := semverRe.FindStringSubmatch(v)
	if m == nil {
		return semver{}, fmt.Errorf("version %q: must be strict major.minor.patch", v)
	}
	nums := make([]int, 3)
	for i, part := range m[1:] {
		n, err := strconv.Atoi(part)
		if err != nil {
			return semver{}, fmt.Errorf("version %q: %v", v, err)
		}
		nums[i] = n
	}
	return semver{nums[0], nums[1], nums[2]}, nil
}

// Compatible enforces the downgrade rule between an artifact's
// schema version and the deployed config's declared version:
// same major required, and the config MUST NOT be written
// against a newer minor than the artifact implements (a newer
// config on an older artifact refuses; rollout ships new
// artifact + new config together). Patch differences pass
// (patches are clarifications only). Either side unparseable
// fails closed.
func Compatible(schema, config string) error {
	s, err := parseSemver(schema)
	if err != nil {
		return fmt.Errorf("config: schema %v", err)
	}
	c, err := parseSemver(config)
	if err != nil {
		return fmt.Errorf("config: deployed-config %v", err)
	}
	if c.major != s.major {
		return fmt.Errorf("config: schema major %d cannot serve config major %d (major bump = breaking; ship matching artifact + config)", s.major, c.major)
	}
	if c.minor > s.minor {
		return fmt.Errorf("config: schema %s refuses config written for newer %s (downgrade refused; ship matching artifact + config)", schema, config)
	}
	return nil
}
