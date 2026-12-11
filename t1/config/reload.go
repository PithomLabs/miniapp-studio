package config

import (
	"fmt"
	"strings"
)

// Reload re-reads the snapshot's declared fields and returns a NEW
// snapshot when every changed value is Reloadable. Any change to
// a non-reloadable value or ref refuses (config change = new
// process by default); a changed SCHEMA_VERSION declaration
// refuses (version change always restarts); cross-field checks
// re-run on the candidate. The receiver is never mutated, so the
// caller keeps the rollback simply by keeping the old snapshot.
//
// Reload skips unknown-key rejection (it sees values, not the
// key set): undeclared variables appearing between loads require
// a restart to take effect or fail. Concurrent Reloads are safe
// (snapshots are immutable; each returns an independent value).
func (s Snapshot) Reload(lookup Lookup) (Snapshot, error) {
	spec := Spec{Prefix: s.prefix, Version: s.version, Fields: s.fields, Checks: s.checks}
	values := make(map[string]string, len(spec.Fields))
	refs := make(map[string]string, len(spec.Fields))
	var errs []string
	for i := range spec.Fields {
		f := &spec.Fields[i]
		v, ok := lookup(spec.Prefix + f.Name)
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
	if len(errs) != 0 {
		return Snapshot{}, fmt.Errorf("config: reload failed: %s", strings.Join(errs, "; "))
	}
	if v, ok := lookup(spec.Prefix + SchemaVersionName); ok && v != "" {
		if v != s.envSchema {
			return Snapshot{}, fmt.Errorf("config: reload refuses SCHEMA_VERSION change %q -> %q (version change = new process)", s.envSchema, v)
		}
	} else if s.envSchema != "" {
		return Snapshot{}, fmt.Errorf("config: reload refuses dropped SCHEMA_VERSION (was %q; version change = new process)", s.envSchema)
	}
	var frozen []string
	for name, v := range values {
		if s.values[name] == v {
			continue
		}
		if !s.fieldReloadable(name) {
			frozen = append(frozen, name)
		}
	}
	for name, v := range refs {
		old, ok := s.refs[name]
		if ok && old == v {
			continue
		}
		if !s.fieldReloadable(name) {
			frozen = append(frozen, name)
		}
	}
	if len(frozen) != 0 {
		return Snapshot{}, fmt.Errorf("config: reload refuses non-reloadable change: %s (restart the process)", strings.Join(frozen, ", "))
	}
	cp := make([]Field, len(s.fields))
	copy(cp, s.fields)
	chk := make([]CheckFunc, len(s.checks))
	copy(chk, s.checks)
	next := Snapshot{
		prefix: s.prefix, version: s.version, fields: cp,
		values: values, refs: refs, checks: chk, envSchema: s.envSchema,
	}
	var checkErrs []string
	for _, c := range chk {
		if c == nil {
			continue
		}
		if err := c(next); err != nil {
			checkErrs = append(checkErrs, err.Error())
		}
	}
	if len(checkErrs) != 0 {
		return Snapshot{}, fmt.Errorf("config: reload invariant failed: %s", strings.Join(checkErrs, "; "))
	}
	next.prov = Provenance{
		SchemaVersion: s.version,
		Env:           s.prov.Env,
		Source:        s.prov.Source,
		Digest:        digestSnapshot(s.prefix, s.version, next.Redacted()),
	}
	return next, nil
}

func (s Snapshot) fieldReloadable(name string) bool {
	for i := range s.fields {
		if s.fields[i].Name == name {
			return s.fields[i].Reloadable
		}
	}
	return false
}
