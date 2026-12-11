// Package config: implementation. Typed env-driven deploy config;
// see doc.go for the contract.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Field declares one configuration value.
type Field struct {
	// Name without prefix (lookup key is Prefix+Name).
	Name string
	// Default applies when the variable is absent or empty.
	// Secret fields MUST NOT carry defaults (spec validation
	// rejects them; LoadSpec refuses to run).
	Default string
	// Required fails Load when absent/empty and no default.
	Required bool
	// Secret marks values that must never print (refs + redaction).
	// Secret values are held in the snapshot's refs map: Get and
	// the typed getters refuse them and Redacted masks them.
	// Ref returns the RAW loaded value for handoff at the
	// broker/grants use boundary — it is NOT an opaque broker
	// reference, must never be logged or serialized into
	// diagnostics/evidence, and must never reach Role 2a.
	Secret bool
	// Desc documents purpose (surfaced in Spec).
	Desc string
	// Type selects value validation + the typed getter
	// (string/int/bool/duration/url/port/enum; "" = string).
	Type FieldType
	// Enum lists allowed values (TypeEnum only).
	Enum []string
	// Min/Max bound int/port values, or durations in
	// nanoseconds (HasBounds; int/port/duration only).
	Min, Max int64
	// HasBounds enables Min/Max enforcement.
	HasBounds bool
	// Format is a regexp enforced on string/url values.
	Format string
	// Authority marks DB/authority-bearing fields. Role 2a
	// Specs must not declare them (Spec.CheckRole).
	Authority bool
	// Reloadable allows the value to change under Reload.
	// Non-reloadable changes refuse (config change = new
	// process by default).
	Reloadable bool
}

// Snapshot is an immutable loaded configuration.
type Snapshot struct {
	prefix    string
	version   string
	fields    []Field
	values    map[string]string
	refs      map[string]string
	prov      Provenance
	checks    []CheckFunc
	envSchema string
}

// Lookup reads one raw variable (key includes prefix).
type Lookup func(key string) (string, bool)

// Load reads fields via lookup, applying defaults and enforcing
// required. All missing-required errors join (fail-fast with the
// complete report, never first-only). Empty value == absent.
//
// Load is the legacy entry point: it type-checks values and
// separates secrets into the refs map, but skips spec-shape
// validation, unknown-key rejection, schema-version checks, and
// provenance source recording. New code uses LoadSpec.
//
// Deprecated: compatibility shim only (R-02 disposition). The
// strict contract is LoadSpec/LoadEnvSpec; admission rule
// config/no-legacy-load forbids Load/LoadEnv in Miniapp
// production code. Retained for framework-internal/compat-test
// use until freeze-time removal; do not add new callers.
func Load(prefix string, fields []Field, lookup Lookup) (Snapshot, error) {
	return loadCore(Spec{Prefix: prefix, Fields: fields}, lookup, nil, Source{}, false)
}

// LoadEnv loads from the process environment (os.LookupEnv).
// Process env is the ONLY source: the app merges nothing (the
// launcher projects tooling-read files into the child env, and
// the secrets registry fails file-vs-env collisions).
//
// Deprecated: compatibility shim only (R-02 disposition) — use
// LoadEnvSpec for the strict path. See Load.
func LoadEnv(prefix string, fields []Field) (Snapshot, error) {
	return Load(prefix, fields, os.LookupEnv)
}

// LoadSpec loads a validated spec: spec-shape validation first,
// then values, then unknown-key rejection over keys (every
// PREFIX_* key must be declared or SCHEMA_VERSION), then the
// deployed-config downgrade check, then cross-field checks. The
// provenance record binds schema version + env/source + the
// non-secret digest.
func LoadSpec(spec Spec, lookup Lookup, keys []string, src Source) (Snapshot, error) {
	if err := spec.Validate(); err != nil {
		return Snapshot{}, err
	}
	// N-06/O-02: a nil key set would silently disable
	// unknown-key rejection (rejectUnknown iterates zero
	// times). Strict callers MUST pass the complete key set
	// (possibly empty-but-non-nil when the environment is
	// genuinely key-less); nil fails closed.
	if keys == nil {
		return Snapshot{}, fmt.Errorf("config: strict load requires a complete key set (keys=nil would disable unknown-key rejection)")
	}
	return loadCore(spec, lookup, keys, src, true)
}

// LoadEnvSpec loads a validated spec from the process
// environment, with unknown-key rejection over the full
// environment key set.
func LoadEnvSpec(spec Spec, src Source) (Snapshot, error) {
	if err := spec.Validate(); err != nil {
		return Snapshot{}, err
	}
	keys := []string{} // non-nil even on empty env (N-06: nil would fail the strict guard)
	for _, kv := range os.Environ() {
		if i := strings.IndexByte(kv, '='); i >= 0 {
			keys = append(keys, kv[:i])
		}
	}
	return loadCore(spec, os.LookupEnv, keys, src, true)
}

// loadCore is the shared loader. strict enables unknown-key
// rejection, the schema-version downgrade check, cross-field
// checks, and source recording (spec-shape validation already
// ran in the strict callers; legacy Load stays lenient).
func loadCore(spec Spec, look Lookup, keys []string, src Source, strict bool) (Snapshot, error) {
	values := make(map[string]string, len(spec.Fields))
	refs := make(map[string]string, len(spec.Fields))
	var errs []string
	for i := range spec.Fields {
		f := &spec.Fields[i]
		v, ok := look(spec.Prefix + f.Name)
		if !ok || v == "" {
			v = f.Default
		}
		if f.Required && v == "" {
			errs = append(errs, fmt.Sprintf("missing required: %s", f.Name))
			continue
		}
		if err := f.checkValue(v); err != nil {
			errs = append(errs, err.Error())
			continue
		}
		if f.Secret {
			refs[f.Name] = v
			continue
		}
		values[f.Name] = v
	}
	envSchema := ""
	if strict {
		errs = append(errs, rejectUnknown(spec, keys)...)
		ver, err := checkDeployedVersion(spec, look)
		if err != nil {
			errs = append(errs, err.Error())
		} else {
			envSchema = ver
		}
	}
	if len(errs) != 0 {
		// Preserve the legacy missing-required shape when every
		// error is a missing-required, so legacy callers keep
		// their error contract; otherwise join the complete
		// report.
		var names []string
		onlyMissing := true
		for _, e := range errs {
			n, ok := strings.CutPrefix(e, "missing required: ")
			if !ok {
				onlyMissing = false
				break
			}
			names = append(names, n)
		}
		if onlyMissing {
			return Snapshot{}, fmt.Errorf("config: missing required: %s", strings.Join(names, ", "))
		}
		return Snapshot{}, fmt.Errorf("config: load failed: %s", strings.Join(errs, "; "))
	}
	cp := make([]Field, len(spec.Fields))
	copy(cp, spec.Fields)
	chk := make([]CheckFunc, len(spec.Checks))
	copy(chk, spec.Checks)
	snap := Snapshot{
		prefix: spec.Prefix, version: spec.Version, fields: cp,
		values: values, refs: refs, checks: chk, envSchema: envSchema,
	}
	if strict {
		var checkErrs []string
		for _, c := range chk {
			if c == nil {
				continue
			}
			if err := c(snap); err != nil {
				checkErrs = append(checkErrs, err.Error())
			}
		}
		if len(checkErrs) != 0 {
			return Snapshot{}, fmt.Errorf("config: invariant failed: %s", strings.Join(checkErrs, "; "))
		}
	}
	snap.prov = Provenance{
		SchemaVersion: spec.Version,
		Env:           src.Env,
		Source:        src.Name,
		Digest:        digestSnapshot(spec.Prefix, spec.Version, snap.Redacted()),
	}
	return snap, nil
}

// rejectUnknown fails every PREFIX_* key that is neither declared
// nor the reserved schema declaration.
func rejectUnknown(spec Spec, keys []string) []string {
	declared := make(map[string]bool, len(spec.Fields)+1)
	for i := range spec.Fields {
		declared[spec.Fields[i].Name] = true
	}
	declared[SchemaVersionName] = true
	var errs []string
	for _, k := range keys {
		name, ok := strings.CutPrefix(k, spec.Prefix)
		if !ok || name == "" {
			continue
		}
		if !declared[name] {
			errs = append(errs, fmt.Sprintf("unknown key: %s", k))
		}
	}
	return errs
}

// checkDeployedVersion enforces the downgrade rule when the
// deployed config declares SCHEMA_VERSION. Absent = legacy
// unversioned config (allowed; the spec version still binds
// provenance).
func checkDeployedVersion(spec Spec, lookup Lookup) (string, error) {
	v, ok := lookup(spec.Prefix + SchemaVersionName)
	if !ok || v == "" {
		return "", nil
	}
	if err := Compatible(spec.Version, v); err != nil {
		return "", err
	}
	return v, nil
}

// Get returns the loaded value for a non-secret field ("" for
// unknown names — snapshots are closed over their declared
// fields — and "" for Secret fields, which travel only via Ref
// to the broker/grants boundary).
func (s Snapshot) Get(name string) string {
	if _, ok := s.refs[name]; ok {
		return ""
	}
	return s.values[name]
}

// Ref returns the raw loaded value of a Secret field, for
// handoff to the broker/grants use boundary. It is NOT an opaque
// broker reference (O-01): config stores the environment value
// verbatim, the broker resolves credentials from its own store,
// and Ref output must never be logged, serialized into
// evidence/diagnostics, or handed to Role 2a. Config never
// interprets refs; ok is false for undeclared names, non-secret
// fields, and secrets that never loaded a value.
func (s Snapshot) Ref(name string) (ref string, ok bool) {
	ref, ok = s.refs[name]
	return ref, ok
}

// MaskedValue is the redaction stand-in for secrets.
const MaskedValue = "<redacted>"

// Redacted returns a copy with secret values masked (keys kept so
// presence stays visible; mutating the copy cannot touch the
// snapshot).
func (s Snapshot) Redacted() map[string]string {
	out := make(map[string]string, len(s.values)+len(s.refs))
	for k, v := range s.values {
		out[k] = v
	}
	for k := range s.refs {
		out[k] = MaskedValue
	}
	return out
}

// String renders the snapshot from Redacted() only (R-06), so
// %v/%+v/%s formatting — logging, error wrapping, test output —
// can never expose a secret value held in refs. Keys are sorted
// for deterministic output.
func (s Snapshot) String() string {
	red := s.Redacted()
	keys := make([]string, 0, len(red))
	for k := range red {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "config.Snapshot{prefix:%q version:%q values:[", s.prefix, s.version)
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s=%s", k, red[k])
	}
	b.WriteString("]}")
	return b.String()
}

// GoString renders the snapshot from Redacted() only (R-06), so
// %#v formatting is held to the same redaction rule as String.
func (s Snapshot) GoString() string {
	red := s.Redacted()
	keys := make([]string, 0, len(red))
	for k := range red {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "config.Snapshot{prefix:%q, version:%q, values:map[string]string{", s.prefix, s.version)
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q:%q", k, red[k])
	}
	b.WriteString("}}")
	return b.String()
}

// MarshalJSON serializes the REDACTED rendering only (R-06):
// JSON logging/evidence paths get masked secrets by construction,
// never the refs map contents.
func (s Snapshot) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.Redacted())
}

// Spec is the machine-readable configuration declaration.
type Spec struct {
	Prefix string `json:"prefix"`
	// Version is the strict-semver schema version the artifact
	// implements (required by Validate/LoadSpec).
	Version string  `json:"version"`
	Fields  []Field `json:"fields"`
	// Checks are cross-field invariants (code-only: never
	// serialized, but carried by snapshots for Reload).
	Checks []CheckFunc `json:"-"`
}

// Spec returns a copy of the declaration (safe to serialize;
// Checks ride along for Reload fidelity but never serialize).
func (s Snapshot) Spec() Spec {
	cp := make([]Field, len(s.fields))
	copy(cp, s.fields)
	chk := make([]CheckFunc, len(s.checks))
	copy(chk, s.checks)
	return Spec{Prefix: s.prefix, Version: s.version, Fields: cp, Checks: chk}
}
